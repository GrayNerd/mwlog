package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// CSVRow represents FCC station data
type CSVRow struct {
	Khz       string  `json:"khz"`
	Country   string  `json:"country"`
	Station   string  `json:"station"`
	City      string  `json:"city"`
	State     string  `json:"state"`
	DayPower  string  `json:"dayPower"`
	NightPower string `json:"nightPower"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Distance  float64 `json:"distance"`
	Bearing   float64 `json:"bearing"`
	Status    string  `json:"status"`
}

// Your location coordinates - update these to your actual location
const (
	myLatitude  = 50.433234
	myLongitude = -104.541572
)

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

// ImportFCC imports a pipe-delimited CSV file and saves it to FCCData.json
func ImportFCC(ctx context.Context) ([]CSVRow, error) {
	// Open file dialog
	filePath, err := runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select FCC CSV File",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "CSV Files (*.csv)",
				Pattern:     "*.csv",
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("error opening file dialog: %w", err)
	}

	if filePath == "" {
		return nil, nil // User cancelled
	}

	// Parse the FCC file
	data, err := parseFCCFile(filePath)
	if err != nil {
		return nil, err
	}

	// Save to JSON
	if err := saveFCCData(data); err != nil {
		return nil, fmt.Errorf("error saving FCC data: %w", err)
	}

	return data, nil
}

// parseFCCFile parses the FCC CSV file
func parseFCCFile(filePath string) ([]CSVRow, error) {
	// Read the entire file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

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
		if strings.HasPrefix(line, "|") {
			line = line[1:]
		}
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

	return processFCCRecords(records)
}

// processFCCRecords processes the FCC records and converts them to CSVRow structs
func processFCCRecords(records [][]string) ([]CSVRow, error) {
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
		station := formatStationName(rawStation)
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
			country = strings.TrimSpace(info.record[11])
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
			distance = calculateDistance(myLatitude, myLongitude, latitude, longitude)
			bearing = calculateBearing(myLatitude, myLongitude, latitude, longitude)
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
			Khz:       paddedFrequency,
			Country:   country,
			Station:   info.station,
			City:      city,
			State:     state,
			DayPower:  dayPower,
			NightPower: nightPower,
			Latitude:  latitude,
			Longitude: longitude,
			Distance:  round(distance, 2),
			Bearing:   round(bearing, 1),
			Status:    info.status,
		}

		data = append(data, row)
	}

	fmt.Printf("Parsed %d FCC data rows\n", len(data))
	return data, nil
}

// saveFCCData saves the FCC data to FCCData.json in the executable directory
func saveFCCData(data []CSVRow) error {
	// Get the executable directory
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("error getting executable path: %w", err)
	}
	dir := filepath.Dir(exePath)
	jsonPath := filepath.Join(dir, "FCCData.json")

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

func formatStationName(station string) string {
	station = strings.TrimSpace(station)
	if station == "" {
		return ""
	}

	// If it's already in proper format, return as is
	if len(station) > 1 {
		firstChar := station[0:1]
		rest := station[1:]
		if strings.ToUpper(firstChar) == firstChar && strings.ToLower(rest) == rest {
			return station
		}
	}

	// For most stations, uppercase the first 3-4 characters and lowercase the rest
	if len(station) >= 3 {
		firstChar := strings.ToUpper(station[0:1])
		secondChar := strings.ToUpper(station[1:2])
		thirdChar := ""
		fourthChar := ""
		
		if len(station) >= 3 {
			thirdChar = strings.ToUpper(station[2:3])
		}
		if len(station) >= 4 {
			fourthChar = strings.ToUpper(station[3:4])
		}
		
		if firstChar == "K" || firstChar == "W" || firstChar == "C" || firstChar == "X" {
			if len(station) == 4 {
				return firstChar + secondChar + thirdChar + fourthChar
			} else if len(station) > 4 {
				if len(station) >= 4 {
					return firstChar + secondChar + thirdChar + fourthChar + strings.ToLower(station[4:])
				} else {
					return firstChar + secondChar + thirdChar + strings.ToLower(station[3:])
				}
			}
		}
	}

	// Fallback: First character uppercase, rest lowercase
	if len(station) == 1 {
		return strings.ToUpper(station)
	}
	return strings.ToUpper(station[0:1]) + strings.ToLower(station[1:])
}

func formatCityName(city string) string {
	city = strings.TrimSpace(city)
	if city == "" {
		return ""
	}

	// If it's already in proper case, return as is
	if len(city) > 1 {
		firstChar := city[0:1]
		if strings.ToUpper(firstChar) == firstChar {
			return city
		}
	}

	// Common city name exceptions
	exceptions := map[string]string{
		"ST.":  "St.",
		"STE.": "Ste.",
		"FT.":  "Ft.",
		"MT.":  "Mt.",
		" II":  " II",
		" III": " III",
		" IV":  " IV",
		"SAINT": "Saint",
		"FORT":  "Fort",
		"MOUNT": "Mount",
		"US":   "US",
	}

	words := strings.Fields(city)
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		
		if exception, exists := exceptions[lowerWord]; exists {
			words[i] = exception
		} else if strings.Contains(word, "-") {
			hyphenParts := strings.Split(word, "-")
			for j, part := range hyphenParts {
				if part != "" {
					hyphenParts[j] = strings.ToUpper(part[0:1]) + strings.ToLower(part[1:])
				}
			}
			words[i] = strings.Join(hyphenParts, "-")
		} else if strings.Contains(word, "'") {
			apostropheParts := strings.Split(word, "'")
			for j, part := range apostropheParts {
				if part != "" {
					apostropheParts[j] = strings.ToUpper(part[0:1]) + strings.ToLower(part[1:])
				}
			}
			words[i] = strings.Join(apostropheParts, "'")
		} else {
			words[i] = strings.ToUpper(word[0:1]) + strings.ToLower(word[1:])
		}
	}

	return strings.Join(words, " ")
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
	bearingDeg := (bearingRad * 180 / math.Pi + 360)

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