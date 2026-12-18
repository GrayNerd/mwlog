package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

// Your location coordinates - update these to your actual location
const (
	myLatitude  = 50.433234
	myLongitude = -104.541572
)

// fccImportURL is the FCC AM Query result page for the whole medium wave band
// (530-1700 kHz), returned as a pipe-delimited list. It is the same data that
// used to be saved by hand and imported from a CSV file.
const fccImportURL = "https://transition.fcc.gov/fcc-bin/amq?call=&filenumber=&state=&city=&freq=530&fre2=1700&type=0&facid=&class=&hours=&list=4&NextTab=Results+to+Next+Page%2FTab&dist=&dlat2=&mlat2=&slat2=&NS=N&dlon2=&mlon2=&slon2=&EW=W&size=9"

// stationPowerInfo holds power information for a station
type stationPowerInfo struct {
	station    string
	frequency  string
	dayPower   string
	nightPower string
	unlPower   string
	unlInfo    string
	status     string
	record     []string
	index      int
}

// ImportFCCFromWeb downloads the FCC AM Query result and replaces
// FCCData.json with it. shackLat/shackLon are the listener's coordinates,
// used to precompute each station's distance and bearing. It returns the
// number of stations that were saved.
func ImportFCCFromWeb(shackLat, shackLon float64) (int, error) {
	client := &http.Client{Timeout: 3 * time.Minute}

	req, err := http.NewRequest(http.MethodGet, fccImportURL, nil)
	if err != nil {
		return 0, fmt.Errorf("could not build the FCC request: %w", err)
	}
	req.Header.Set("User-Agent", "mwlog/1.0 (FCC AM data import)")

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("could not download FCC data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("FCC download failed: %s", resp.Status)
	}

	// The full AM list is around 10 MB; the limit guards against a runaway
	// response without truncating a legitimate one.
	content, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return 0, fmt.Errorf("could not read FCC data: %w", err)
	}

	data, err := parseFCCContent(content, shackLat, shackLon)
	if err != nil {
		return 0, err
	}
	if len(data) == 0 {
		return 0, fmt.Errorf("the FCC download contained no stations")
	}

	if err := saveFCCData(data); err != nil {
		return 0, fmt.Errorf("error saving FCC data: %w", err)
	}

	// Record when this list was downloaded for the import dialog.
	if err := saveFCCImportTime(time.Now().UTC()); err != nil {
		fmt.Printf("warning: could not record the FCC import time: %v\n", err)
	}

	return len(data), nil
}

// fccImportTimeFile stores the RFC 3339 timestamp of the last FCC import
// beside the imported data.
const fccImportTimeFile = "FCCImportTime.txt"

// saveFCCImportTime writes the timestamp of a successful import.
func saveFCCImportTime(at time.Time) error {
	return saveImportTime(fccImportTimeFile, at)
}

// readFCCImportTime returns the timestamp of the last import as an RFC 3339
// string, or an empty string when no import has been recorded yet. When the
// timestamp file predates this feature, the data file's modification time is
// used instead.
func readFCCImportTime() (string, error) {
	return readImportTime(fccImportTimeFile, "FCCData.json")
}

// saveImportTime writes the timestamp of a successful import to fileName.
func saveImportTime(fileName string, at time.Time) error {
	path, err := appDataPath(fileName)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(at.UTC().Format(time.RFC3339)+"\n"), 0o644)
}

// readImportTime returns the timestamp recorded in timeFile as an RFC 3339
// string, or an empty string when no import has been recorded yet. When the
// timestamp file is absent, the data file's modification time is used.
func readImportTime(timeFile, dataFile string) (string, error) {
	path, err := appDataPath(timeFile)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(path)
	if err == nil {
		return strings.TrimSpace(string(content)), nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}

	dataPath, err := appDataPath(dataFile)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dataPath)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return info.ModTime().UTC().Format(time.RFC3339), nil
}

// parseFCCContent parses the pipe-delimited FCC records held in content.
// Distance and bearing are measured from shackLat/shackLon.
func parseFCCContent(content []byte, shackLat, shackLon float64) ([]CSVRow, error) {
	// Convert from Windows-1252 to UTF-8
	decoder := charmap.Windows1252.NewDecoder()
	utf8Content, err := decoder.Bytes(content)
	if err != nil {
		return nil, fmt.Errorf("error converting to UTF-8: %w", err)
	}

	// Split into lines and remove the first pipe character from each line
	lines := strings.Split(string(utf8Content), "\n")
	var processedLines []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Remove the first pipe character if it exists at the start of the line
		line = strings.TrimPrefix(line, "|")
		processedLines = append(processedLines, line)
	}

	// Join the processed lines back together
	processedContent := strings.Join(processedLines, "\n")

	// Create a reader from the processed content
	reader := csv.NewReader(strings.NewReader(processedContent))
	reader.Comma = '|'          // Use pipe character as delimiter
	reader.FieldsPerRecord = -1 // Allow variable number of fields
	reader.TrimLeadingSpace = true
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error parsing CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("CSV file is empty")
	}

	return processFCCRecords(records, shackLat, shackLon)
}

// processFCCRecords processes the FCC records and converts them to CSVRow
// structs, measuring distance and bearing from shackLat/shackLon.
func processFCCRecords(records [][]string, shackLat, shackLon float64) ([]CSVRow, error) {
	stationData := make(map[string]*stationPowerInfo)
	var orderedStations []string

	// Process records to build station power information
	for i, record := range records {
		// Skip header/metadata rows
		if isHeaderRow(record) {
			continue
		}

		// Skip empty rows
		if len(record) == 0 || (len(record) == 1 && strings.TrimSpace(record[0]) == "") {
			continue
		}

		// Ensure we have enough fields for latitude/longitude
		if len(record) < 26 {
			// Pad with empty strings if needed
			for len(record) < 26 {
				record = append(record, "")
			}
		}

		rawStation := strings.TrimSpace(record[0])
		station := rawStation
		frequency := parseFrequency(strings.TrimSpace(record[1]))
		powerType := strings.TrimSpace(record[4])
		power := strings.TrimSpace(record[13])
		status := getStatusField(record)

		// Initialize station data if not exists
		if existing, exists := stationData[station+frequency]; !exists {
			stationData[station+frequency] = &stationPowerInfo{
				station:   station,
				frequency: frequency,
				status:    status,
			}
			orderedStations = append(orderedStations, station+frequency)
		} else {
			// Station already exists - check if we should replace with this record based on status priority
			currentPriority := stationPriority(existing.status)
			newPriority := stationPriority(status)

			if newPriority > currentPriority {
				// Replace with higher priority record (LIC over CP)
				existing.status = status
				existing.record = record
				existing.index = i
				// Reset power information since we're replacing the base record
				existing.dayPower = ""
				existing.nightPower = ""
				existing.unlPower = ""
				existing.unlInfo = ""
			}
		}

		info := stationData[station+frequency]

		// Store power information based on type
		switch strings.ToUpper(powerType) {
		case "DAY":
			info.dayPower = parsePower(power)
		case "NIG":
			info.nightPower = parsePower(power)
		case "UNL":
			// For UNL stations, store the power value to use for both day and night
			info.unlPower = power
			if len(record) > 12 {
				info.unlInfo = strings.TrimSpace(record[12])
			}
		}

		// Store record data
		info.record = record
		info.index = i
	}

	// Second pass: convert to CSVRow structs
	var data []CSVRow
	for _, key := range orderedStations {
		info := stationData[key]

		// Get city and state from fields 10 and 11
		city, state := buildCityStateFields(info.record)

		// Get country from field 12 (index 11)
		country := ""
		if len(info.record) > 11 {
			country = getLongName(strings.TrimSpace(info.record[11]))
		}

		// Check if coordinate fields contain dashes
		hasDash := hasDashInCoordinateFields(info.record)

		// Parse latitude and longitude only if no dash is present in coordinate fields
		var latitude, longitude float64
		if !hasDash {
			latitude, _ = parseLatitude(info.record)
			longitude, _ = parseLongitude(info.record)
		}

		// Calculate distance and bearing only if coordinates are valid and no dash was found
		distance := 0.0
		bearing := 0.0
		if !hasDash && latitude != 0 && longitude != 0 {
			distance = calculateDistance(shackLat, shackLon, latitude, longitude)
			bearing = calculateBearing(shackLat, shackLon, latitude, longitude)
		}

		// Pad frequency to 5 characters with leading spaces
		paddedFrequency := fmt.Sprintf("%5s", info.frequency)

		// Determine day and night power values
		dayPower := info.dayPower
		nightPower := info.nightPower

		// Handle UNL case - use the same power for both day and night
		if info.unlPower != "" {
			power := parsePower(info.unlPower)
			if power != "" {
				dayPower = power
				nightPower = power
			} else {
				dayPower = "UNL"
				nightPower = "UNL"
			}
		}

		// Create CSVRow
		row := CSVRow{
			Khz:        paddedFrequency,
			Country:    country,
			Station:    info.station,
			City:       city,
			State:      state,
			DayPower:   dayPower,
			NightPower: nightPower,
			Latitude:   latitude,
			Longitude:  longitude,
			Distance:   round(distance, 2),
			Bearing:    round(bearing, 1),
			Status:     info.status,
		}

		data = append(data, row)
	}

	fmt.Printf("Parsed %d FCC data rows\n", len(data))
	return data, nil
}

// saveFCCData saves the FCC data to FCCData.json in the per-user data
// directory.
// saveFCCData saves the FCC data to FCCData.json in the per-user data
// directory.
func saveFCCData(data []CSVRow) error {
	return saveCSVData("FCCData.json", data)
}

// saveCSVData writes station rows to fileName in the per-user data directory.
func saveCSVData(fileName string, data []CSVRow) error {
	jsonPath, err := appDataPath(fileName)
	if err != nil {
		return fmt.Errorf("error getting %s path: %w", fileName, err)
	}
	if err := os.MkdirAll(filepath.Dir(jsonPath), 0o755); err != nil {
		return fmt.Errorf("error creating data directory: %w", err)
	}

	// Convert to JSON
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling JSON: %w", err)
	}

	// Write to file
	err = os.WriteFile(jsonPath, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("error writing JSON file: %w", err)
	}

	fmt.Printf("Saved %d records to %s\n", len(data), jsonPath)
	return nil
}

// Helper functions (copied from example.go)

func isHeaderRow(record []string) bool {
	if len(record) == 0 {
		return false
	}
	firstField := strings.ToLower(strings.TrimSpace(record[0]))
	return strings.Contains(firstField, "station") || strings.Contains(firstField, "call") ||
		strings.Contains(firstField, "frequency") || strings.Contains(firstField, "freq")
}

func getStatusField(record []string) string {
	if len(record) < 10 {
		return ""
	}
	return strings.TrimSpace(record[8])
}

func parseFrequency(freqField string) string {
	if freqField == "" {
		return ""
	}
	cleaned := strings.ReplaceAll(freqField, "kHz", "")
	cleaned = strings.ReplaceAll(cleaned, "KHZ", "")
	cleaned = strings.TrimSpace(cleaned)

	var result strings.Builder
	for _, char := range cleaned {
		if (char >= '0' && char <= '9') || char == '.' {
			result.WriteRune(char)
		}
	}
	return result.String()
}

func parsePower(powerField string) string {
	if powerField == "" {
		return ""
	}
	cleaned := strings.ReplaceAll(powerField, "kW", "")
	cleaned = strings.ReplaceAll(cleaned, "KW", "")
	cleaned = strings.TrimSpace(cleaned)

	var result strings.Builder
	for _, char := range cleaned {
		if (char >= '0' && char <= '9') || char == '.' {
			result.WriteRune(char)
		}
	}
	return result.String()
}

func buildCityStateFields(record []string) (string, string) {
	if len(record) < 12 {
		return "", ""
	}
	rawCity := strings.TrimSpace(record[9])
	city := formatCityName(rawCity)
	state := strings.TrimSpace(record[10])
	// The FCC feed still uses the retired Newfoundland abbreviation "NF";
	// store the current "NL" code instead.
	if strings.EqualFold(state, "NF") {
		state = "NL"
	}
	return city, state
}

func stationPriority(status string) int {
	status = strings.ToUpper(strings.TrimSpace(status))
	switch status {
	case "LIC":
		return 3
	case "CP":
		return 2
	default:
		return 1
	}
}

func hasDashInCoordinateFields(record []string) bool {
	if len(record) < 26 {
		return false
	}
	for i := 17; i <= 20; i++ {
		if strings.Contains(record[i], "-") {
			return true
		}
	}
	for i := 21; i <= 24; i++ {
		if strings.Contains(record[i], "-") {
			return true
		}
	}
	return false
}

func parseLatitude(record []string) (float64, error) {
	if len(record) < 22 {
		return 0, nil
	}
	latDir := strings.TrimSpace(record[18])
	latDeg := strings.TrimSpace(record[19])
	latMin := strings.TrimSpace(record[20])
	latSec := strings.TrimSpace(record[21])

	if latDeg == "" && latMin == "" && latSec == "" && latDir == "" {
		return 0, nil
	}
	if latDeg == "" || latMin == "" || latSec == "" || latDir == "" {
		return 0, fmt.Errorf("incomplete latitude data: %s°%s'%s\"%s", latDeg, latMin, latSec, latDir)
	}

	latDir = strings.ToUpper(latDir)
	if latDir != "N" && latDir != "S" {
		return 0, fmt.Errorf("invalid latitude direction: %s (must be N or S)", latDir)
	}

	return parseDMS(latDeg, latMin, latSec, latDir)
}

func parseLongitude(record []string) (float64, error) {
	if len(record) < 26 {
		return 0, nil
	}
	lonDir := strings.TrimSpace(record[22])
	lonDeg := strings.TrimSpace(record[23])
	lonMin := strings.TrimSpace(record[24])
	lonSec := strings.TrimSpace(record[25])

	if lonDeg == "" && lonMin == "" && lonSec == "" && lonDir == "" {
		return 0, nil
	}
	if lonDeg == "" || lonMin == "" || lonSec == "" || lonDir == "" {
		return 0, fmt.Errorf("incomplete longitude data: %s°%s'%s\"%s", lonDeg, lonMin, lonSec, lonDir)
	}

	lonDir = strings.ToUpper(lonDir)
	if lonDir != "E" && lonDir != "W" {
		return 0, fmt.Errorf("invalid longitude direction: %s (must be E or W)", lonDir)
	}

	return parseDMS(lonDeg, lonMin, lonSec, lonDir)
}

func parseDMS(degrees, minutes, seconds, direction string) (float64, error) {
	degStr := strings.ReplaceAll(strings.TrimSpace(degrees), " ", "")
	deg, err := strconv.ParseFloat(degStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid degrees: '%s'", degrees)
	}

	minStr := strings.ReplaceAll(strings.TrimSpace(minutes), " ", "")
	min, err := strconv.ParseFloat(minStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid minutes: '%s'", minutes)
	}

	sec := 0.0
	secStr := strings.ReplaceAll(strings.TrimSpace(seconds), " ", "")
	if secStr != "" {
		sec, err = strconv.ParseFloat(secStr, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid seconds: '%s'", seconds)
		}
	}

	decimal := deg + min/60.0 + sec/3600.0

	direction = strings.ToUpper(strings.TrimSpace(direction))
	if direction == "S" || direction == "W" {
		decimal = -decimal
	}

	return decimal, nil
}

func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0 // Earth's radius in kilometers

	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	dLat := lat2Rad - lat1Rad
	dLon := lon2Rad - lon1Rad

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

func calculateBearing(lat1, lon1, lat2, lon2 float64) float64 {
	lat1Rad := lat1 * math.Pi / 180
	lon1Rad := lon1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	lon2Rad := lon2 * math.Pi / 180

	y := math.Sin(lon2Rad-lon1Rad) * math.Cos(lat2Rad)
	x := math.Cos(lat1Rad)*math.Sin(lat2Rad) -
		math.Sin(lat1Rad)*math.Cos(lat2Rad)*math.Cos(lon2Rad-lon1Rad)

	bearingRad := math.Atan2(y, x)
	bearingDeg := (bearingRad*180/math.Pi + 360)

	for bearingDeg >= 360 {
		bearingDeg -= 360
	}
	for bearingDeg < 0 {
		bearingDeg += 360
	}

	return bearingDeg
}

func round(value float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(value*ratio) / ratio
}

func getLongName(code string) string {
	countryCodes := map[string]string{
		"US": "United States",
		"CA": "Canada",
		"MX": "Mexico",
		"ES": "El Salvador",
		"CU": "Cuba",
		"PR": "Puerto Rico",
		"VI": "U.S. Virgin Islands",
		"DO": "Dominican Republic",
		"GT": "Guatemala",
		"HN": "Honduras",
		"NI": "Nicaragua",
		"CR": "Costa Rica",
		"PA": "Panama",
		"PM": "Panama",
		"JM": "Jamaica",
		"BS": "Bahamas",
		"HT": "Haiti",
		"BB": "Barbados",
		"AG": "Antigua and Barbuda",
		"DM": "Dominica",
		"LC": "Saint Lucia",
		"VC": "Saint Vincent and the Grenadines",
		"GD": "Grenada",
		"TT": "Trinidad and Tobago",
		"KY": "Cayman Islands",
		"BM": "Bermuda",
		"AW": "Aruba",
		"AN": "Netherlands Antilles",
		"KN": "Saint Kitts and Nevis",
		"BR": "Brazil",
		"AR": "Argentina",
		"CI": "Chile",
		"CO": "Colombia",
		"VE": "Venezuela",
		"PE": "Peru",
		"EC": "Ecuador",
		"UY": "Uruguay",
		"PY": "Paraguay",
		"BL": "Bolivia",
		"SR": "Suriname",
		"GY": "Guyana",
		"FK": "Falkland Islands",
		"SC": "South Georgia and the South Sandwich Islands?",
		"NA": "Netherlands Antilles",
	}
	if name, exists := countryCodes[code]; exists {
		return name
	}
	return code
}

func formatCityName(city string) string {
	if city == "" {
		return city
	}

	// Common city name exceptions and special cases
	specialCases := map[string]string{
		// Cities with "Saint" prefix
		"SAINT LOUIS":      "St. Louis",
		"SAINT PAUL":       "St. Paul",
		"SAINT PETERSBURG": "St. Petersburg",
		"SAINT CLOUD":      "St. Cloud",

		// Cities with common prefixes/suffixes
		"FORT LAUDERDALE": "Fort Lauderdale",
		"FORT WORTH":      "Fort Worth",
		"FORT WAYNE":      "Fort Wayne",
		"EL PASO":         "El Paso",
		"LAS VEGAS":       "Las Vegas",
		"LOS ANGELES":     "Los Angeles",
		"SAN FRANCISCO":   "San Francisco",
		"SAN DIEGO":       "San Diego",
		"SAN ANTONIO":     "San Antonio",
		"SAN JOSE":        "San Jose",
		"SANTA FE":        "Santa Fe",
		"SANTA MONICA":    "Santa Monica",
		"SANTA BARBARA":   "Santa Barbara",

		// Cities with "Mc" or "Mac" prefixes
		"MCALLEN": "McAllen",
		"MACON":   "Macon",

		// Cities with common conjunctions
		"PASO ROBLES":    "Paso Robles",
		"RIO DE JANEIRO": "Rio de Janeiro",

		// Well-known cities that don't follow standard rules
		"NEW YORK":       "New York",
		"NEW ORLEANS":    "New Orleans",
		"NEW DELHI":      "New Delhi",
		"KANSAS CITY":    "Kansas City",
		"OKLAHOMA CITY":  "Oklahoma City",
		"SALT LAKE CITY": "Salt Lake City",
		"IOWA CITY":      "Iowa City",
		"JEFFERSON CITY": "Jefferson City",
		"CAPE TOWN":      "Cape Town",
		"QUEBEC CITY":    "Quebec City",
		"DEKALB":         "DeKalb",

		// Cities with hyphens
		"WINSTON-SALEM":     "Winston-Salem",
		"COQUITLAM-LANGLEY": "Coquitlam-Langley",

		// Cities with apostrophes
		"COEUR D'ALENE": "Coeur d'Alene",
		"SIDI BOUZID":   "Sidi Bouzid",
	}

	// Check for special cases first
	if formatted, exists := specialCases[city]; exists {
		return formatted
	}

	// Handle common patterns
	words := strings.Fields(city)
	for i, word := range words {
		if len(word) == 0 {
			continue
		}

		// Convert to lowercase first
		word = strings.ToLower(word)

		// Handle hyphenated words
		if strings.Contains(word, "-") {
			hyphenParts := strings.Split(word, "-")
			for j, part := range hyphenParts {
				if len(part) > 0 {
					hyphenParts[j] = strings.ToUpper(part[:1]) + part[1:]
				}
			}
			words[i] = strings.Join(hyphenParts, "-")
			continue
		}

		// Capitalize the first letter
		words[i] = strings.ToUpper(word[:1]) + word[1:]

		// Handle common prefixes and suffixes
		switch strings.ToUpper(word) {
		case "DE", "DU", "LA", "LE", "VAN", "VON", "DI", "DA", "DEL", "DOS", "DER", "AL":
			if i > 0 { // Don't lowercase if it's the first word
				words[i] = strings.ToLower(word)
			}
		case "AND", "OR", "THE", "OF", "IN", "ON", "AT", "BY", "FOR", "WITH", "TO", "FROM":
			if i > 0 && i < len(words)-1 { // Don't lowercase if it's first or last word
				words[i] = strings.ToLower(word)
			}
		}
	}
	return strings.Join(words, " ")
}
