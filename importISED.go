package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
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

// isedImportURL is the ISED broadcast database archive. The AM station table
// inside it (amstatio.dbf) is the data imported by the ISED button.
const isedImportURL = "https://www.ic.gc.ca/engineering/BC_DBF_FILES/baserad.zip"

// isedDataFile caches the extracted ISED stations as JSON beside the FCC data.
const isedDataFile = "ISEDData.json"

// isedImportTimeFile stores the RFC 3339 timestamp of the last ISED import.
const isedImportTimeFile = "ISEDImportTime.txt"

// isedCitiesFile caches the city coordinate table extracted from the ISED
// archive (city.dbf). It is used when importing loggings to fill in missing
// latitude/longitude for a known province/state and city.
const isedCitiesFile = "ISEDCities.json"

// ImportISEDFromWeb downloads the ISED broadcast archive, extracts
// amstatio.dbf, converts it to the same shape as the FCC data, and replaces
// ISEDData.json. shackLat/shackLon are the listener's coordinates, used to
// precompute each station's distance and bearing. It returns the number of
// stations that were saved.
func ImportISEDFromWeb(shackLat, shackLon float64) (int, error) {
	client := &http.Client{Timeout: 5 * time.Minute}

	req, err := http.NewRequest(http.MethodGet, isedImportURL, nil)
	if err != nil {
		return 0, fmt.Errorf("could not build the ISED request: %w", err)
	}
	req.Header.Set("User-Agent", "mwlog/1.0 (ISED AM data import)")

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("could not download ISED data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("ISED download failed: %s", resp.Status)
	}

	// The full archive is around 27 MB; the limit guards against a runaway
	// response without truncating a legitimate one.
	content, err := io.ReadAll(io.LimitReader(resp.Body, 256<<20))
	if err != nil {
		return 0, fmt.Errorf("could not read ISED data: %w", err)
	}

	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return 0, fmt.Errorf("could not open the ISED archive: %w", err)
	}

	var dbfContent, cityContent []byte
	for _, file := range archive.File {
		switch strings.ToLower(filepath.Base(file.Name)) {
		case "amstatio.dbf", "city.dbf":
		default:
			continue
		}

		reader, err := file.Open()
		if err != nil {
			return 0, fmt.Errorf("could not open %s: %w", file.Name, err)
		}
		content, err := io.ReadAll(io.LimitReader(reader, 64<<20))
		reader.Close()
		if err != nil {
			return 0, fmt.Errorf("could not read %s: %w", file.Name, err)
		}

		if strings.EqualFold(filepath.Base(file.Name), "amstatio.dbf") {
			dbfContent = content
		} else {
			cityContent = content
		}
	}
	if dbfContent == nil {
		return 0, fmt.Errorf("the ISED archive did not contain amstatio.dbf")
	}

	cities, err := parseISEDCities(cityContent)
	if err != nil {
		return 0, err
	}
	if err := saveISEDCities(cities); err != nil {
		fmt.Printf("warning: could not save the ISED city table: %v\n", err)
	}

	data, err := parseISEDDBF(dbfContent, cities, shackLat, shackLon)
	if err != nil {
		return 0, err
	}
	if len(data) == 0 {
		return 0, fmt.Errorf("the ISED table contained no stations")
	}

	if err := saveCSVData(isedDataFile, data); err != nil {
		return 0, fmt.Errorf("error saving ISED data: %w", err)
	}
	if err := saveImportTime(isedImportTimeFile, time.Now().UTC()); err != nil {
		fmt.Printf("warning: could not record the ISED import time: %v\n", err)
	}

	return len(data), nil
}

// dbfField describes one column of a dBase file.
type dbfField struct {
	name   string
	typ    byte
	length int
	offset int
}

// readDBFRecords reads every live record from a dBase III file as strings in
// field order.
func readDBFRecords(content []byte) ([][]string, error) {
	if len(content) < 32 {
		return nil, fmt.Errorf("the ISED table is too short to be a dBase file")
	}

	count := int(binary.LittleEndian.Uint32(content[4:8]))
	headerLen := int(binary.LittleEndian.Uint16(content[8:10]))
	recordLen := int(binary.LittleEndian.Uint16(content[10:12]))

	if headerLen <= 32 || headerLen > len(content) || recordLen <= 0 {
		return nil, fmt.Errorf("the ISED table has an invalid dBase header")
	}

	var fields []dbfField
	offset := 1 // the record's first byte is the deletion flag
	for pos := 32; pos+32 <= headerLen; pos += 32 {
		if content[pos] == 0x0D {
			break
		}
		descriptor := content[pos : pos+32]
		length := int(descriptor[16])
		if length <= 0 {
			return nil, fmt.Errorf("the ISED table has an invalid field width")
		}
		fields = append(fields, dbfField{
			name:   strings.TrimRight(string(descriptor[:11]), "\x00 "),
			typ:    descriptor[11],
			length: length,
			offset: offset,
		})
		offset += length
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("the ISED table has no fields")
	}

	decoder := charmap.Windows1252.NewDecoder()
	rows := make([][]string, 0, count)
	for i := 0; i < count; i++ {
		start := headerLen + i*recordLen
		if start+recordLen > len(content) {
			break
		}
		record := content[start : start+recordLen]
		if record[0] == '*' {
			continue // deleted record
		}

		values := make([]string, len(fields))
		for j, field := range fields {
			end := field.offset + field.length
			if end > len(record) {
				end = len(record)
			}
			if field.offset >= len(record) {
				break
			}
			text, err := decoder.Bytes(record[field.offset:end])
			if err != nil {
				text = record[field.offset:end]
			}
			values[j] = strings.TrimSpace(string(text))
		}
		rows = append(rows, values)
	}

	return rows, nil
}

// cityCoordinate is the latitude/longitude reference for a city.
type cityCoordinate struct {
	latitude  float64
	longitude float64
}

// isedCityKey builds the lookup key used to match a station to a city.dbf
// row by province/state code and city name.
func isedCityKey(province, city string) string {
	return strings.ToUpper(strings.TrimSpace(province)) + "|" +
		strings.ToUpper(strings.TrimSpace(city))
}

// withCityCoordinates replaces missing station coordinates with the matching
// city.dbf reference, when one exists.
func withCityCoordinates(province, city string, latitude, longitude float64, cities map[string]cityCoordinate) (float64, float64) {
	if latitude != 0 && longitude != 0 {
		return latitude, longitude
	}
	if reference, ok := cities[isedCityKey(province, city)]; ok {
		return reference.latitude, reference.longitude
	}
	return latitude, longitude
}

// saveISEDCities caches the city.dbf coordinate table as JSON so other
// imports can reuse it without downloading the archive again.
func saveISEDCities(cities map[string]cityCoordinate) error {
	records := make([]isedCityRecord, 0, len(cities))
	for key, coord := range cities {
		parts := strings.SplitN(key, "|", 2)
		if len(parts) != 2 {
			continue
		}
		records = append(records, isedCityRecord{
			Province:  parts[0],
			City:      parts[1],
			Latitude:  coord.latitude,
			Longitude: coord.longitude,
		})
	}

	path, err := appDataPath(isedCitiesFile)
	if err != nil {
		return err
	}
	data, err := json.Marshal(records)
	if err != nil {
		return fmt.Errorf("could not marshal city table: %w", err)
	}
	return os.WriteFile(path, data, 0o644)
}

// LookupCityCoordinates returns the cached ISED city coordinates for a
// province/state and city. It returns nil when no match is found.
func (a *App) LookupCityCoordinates(state, city string) (map[string]float64, error) {
	state = strings.TrimSpace(state)
	city = strings.TrimSpace(city)
	if state == "" || city == "" {
		return nil, nil
	}

	cities, err := loadISEDCities()
	if err != nil {
		return nil, err
	}
	key := isedCityKey(state, city)
	coord, ok := cities[key]
	if !ok || coord.latitude == 0 || coord.longitude == 0 {
		return nil, nil
	}
	return map[string]float64{
		"latitude":  coord.latitude,
		"longitude": coord.longitude,
	}, nil
}

// loadISEDCities loads the cached city.dbf coordinate table. It returns an
// empty map when the cache does not exist yet.
func loadISEDCities() (map[string]cityCoordinate, error) {
	cities := make(map[string]cityCoordinate)

	path, err := appDataPath(isedCitiesFile)
	if err != nil {
		return cities, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cities, nil
		}
		return cities, fmt.Errorf("could not read city table: %w", err)
	}

	var records []isedCityRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return cities, fmt.Errorf("could not parse city table: %w", err)
	}

	for _, record := range records {
		key := isedCityKey(record.Province, record.City)
		if key == "|" || record.Latitude == 0 || record.Longitude == 0 {
			continue
		}
		cities[key] = cityCoordinate{latitude: record.Latitude, longitude: record.Longitude}
	}
	return cities, nil
}

// isedCityRecord is the JSON form of one city.dbf coordinate row.
type isedCityRecord struct {
	Province  string  `json:"province"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// parseISEDCities reads the city.dbf table, whose first columns are the
// province/state code and city name followed by the city's coordinates.
func parseISEDCities(content []byte) (map[string]cityCoordinate, error) {
	cities := make(map[string]cityCoordinate)
	if len(content) == 0 {
		return cities, nil
	}

	records, err := readDBFRecords(content)
	if err != nil {
		return nil, fmt.Errorf("could not read city.dbf: %w", err)
	}

	for _, fields := range records {
		if len(fields) < 4 {
			continue
		}
		province := strings.TrimSpace(fields[0])
		city := strings.TrimSpace(fields[1])
		if province == "" || city == "" {
			continue
		}

		latitude := parseDBFCoordinate(fields[2])
		longitude := -parseDBFCoordinate(fields[3])
		if latitude == 0 || longitude == 0 {
			continue
		}

		key := isedCityKey(province, city)
		if _, exists := cities[key]; !exists {
			cities[key] = cityCoordinate{latitude: latitude, longitude: longitude}
		}
	}

	return cities, nil
}

// parseISEDDBF converts the amstatio.dbf records to the FCC station shape.
// The field positions are the ISED table's own layout: 1 province, 2 city,
// 3 callsign, 4 frequency, 6 latitude, 7 longitude, 42 day power and
// 45 night power. Stations without coordinates borrow them from the matching
// city.dbf row.
func parseISEDDBF(content []byte, cities map[string]cityCoordinate, shackLat, shackLon float64) ([]CSVRow, error) {
	records, err := readDBFRecords(content)
	if err != nil {
		return nil, err
	}

	const requiredFields = 45
	var data []CSVRow
	// Rows can appear more than once for the same station and frequency (for
	// example a licensed facility and its application). Keep the first listing
	// and let later ones fill in what it is missing.
	index := make(map[string]int, len(records))

	for _, fields := range records {
		if len(fields) < requiredFields {
			continue
		}

		frequency, err := strconv.ParseFloat(fields[3], 64)
		if err != nil || frequency <= 0 {
			continue
		}

		province := fields[0]
		country := isedCountry(province)
		callSign, status, keep := normalizeISEDCallSign(country, fields[2], province, fields[1])
		if !keep {
			continue
		}

		latitude := parseDBFCoordinate(fields[5])
		longitude := -parseDBFCoordinate(fields[6])
		latitude, longitude = withCityCoordinates(province, fields[1], latitude, longitude, cities)

		row := CSVRow{
			Khz:        fmt.Sprintf("%5d", int(math.Round(frequency))),
			Country:    country,
			Station:    callSign,
			City:       formatCityName(fields[1]),
			State:      province,
			DayPower:   wattsToKilowatts(fields[41]),
			NightPower: wattsToKilowatts(fields[44]),
			Latitude:   latitude,
			Longitude:  longitude,
			Status:     status,
		}

		if latitude != 0 && longitude != 0 {
			row.Distance = round(calculateDistance(shackLat, shackLon, latitude, longitude), 2)
			row.Bearing = round(calculateBearing(shackLat, shackLon, latitude, longitude), 1)
		}

		if callSign == "" {
			data = append(data, row)
			continue
		}

		key := callSign + "|" + row.Khz
		if existing, ok := index[key]; ok {
			mergeISEDStation(&data[existing], row, shackLat, shackLon)
			continue
		}

		index[key] = len(data)
		data = append(data, row)
	}

	return data, nil
}

// mergeISEDStation fills gaps in the first listing of a station from a later
// listing. Present values win, except that a zero/missing power is replaced
// when the later listing has a usable one.
func mergeISEDStation(existing *CSVRow, next CSVRow, shackLat, shackLon float64) {
	if existing.City == "" {
		existing.City = next.City
	}
	if existing.State == "" {
		existing.State = next.State
	}
	if existing.Country == "" {
		existing.Country = next.Country
	}
	if existing.Status == "" {
		existing.Status = next.Status
	}

	mergedCoordinates := false
	if existing.Latitude == 0 && next.Latitude != 0 {
		existing.Latitude = next.Latitude
		mergedCoordinates = true
	}
	if existing.Longitude == 0 && next.Longitude != 0 {
		existing.Longitude = next.Longitude
		mergedCoordinates = true
	}
	if existing.Distance == 0 && next.Distance != 0 {
		existing.Distance = next.Distance
	}
	if existing.Bearing == 0 && next.Bearing != 0 {
		existing.Bearing = next.Bearing
	}

	mergePower(&existing.DayPower, next.DayPower)
	mergePower(&existing.NightPower, next.NightPower)

	// Filling in coordinates after the first listing had none needs the
	// distance and bearing recalculated from the combined position.
	if mergedCoordinates && existing.Latitude != 0 && existing.Longitude != 0 {
		if existing.Distance == 0 {
			existing.Distance = round(calculateDistance(shackLat, shackLon, existing.Latitude, existing.Longitude), 2)
		}
		if existing.Bearing == 0 {
			existing.Bearing = round(calculateBearing(shackLat, shackLon, existing.Latitude, existing.Longitude), 1)
		}
	}
}

// mergePower replaces a zero or missing power with a usable later value.
func mergePower(current *string, next string) {
	if *current == "" {
		*current = next
		return
	}

	value, err := strconv.ParseFloat(*current, 64)
	if err != nil || value != 0 {
		return
	}

	replacement, err := strconv.ParseFloat(next, 64)
	if err != nil || replacement == 0 {
		return
	}
	*current = next
}

// normalizeISEDCallSign applies the call sign rules for imported ISED rows.
// US and Canadian rows must resolve to a legal call sign: a leading numeric
// prefix (for example 850CFSR) is stripped and, when the rest is legal, stored
// with a "CP" status. Invalid entries such as city names ("PROSSER") and
// malformed numeric call signs are dropped; US placeholders built from the
// state code and city name (WA + Airway Heights -> WAAI) are also dropped.
// Other countries keep their call sign only when it matches the logging
// form's basic format (letters, numbers and hyphens, at least one letter, no
// spaces, at most 12 characters).
func normalizeISEDCallSign(country, callSign, state, city string) (string, string, bool) {
	callSign = strings.TrimSpace(callSign)
	if callSign == "" {
		return callSign, "", true
	}
	numericPrefix := startsWithDigit(callSign)

	switch country {
	case "United States":
		legal := callSign
		if numericPrefix {
			legal = strings.TrimSpace(strings.TrimLeft(callSign, "0123456789"))
		}
		if !isLegalUSCallSign(legal) {
			return "", "", false
		}
		if isStateCityPlaceholder(legal, state, city) {
			return "", "", false
		}
		if numericPrefix {
			return legal, "CP", true
		}
		return legal, "", true
	case "Canada":
		legal := callSign
		if numericPrefix {
			legal = strings.TrimSpace(strings.TrimLeft(callSign, "0123456789"))
		}
		if !isLegalCanadianCallSign(legal) {
			return "", "", false
		}
		if numericPrefix {
			return legal, "CP", true
		}
		return legal, "", true
	default:
		if !isValidISEDCallSignFormat(callSign) {
			return "", "", false
		}
		return callSign, "", true
	}
}

// isValidISEDCallSignFormat mirrors the logging form's call sign rules for
// non-US/Canadian rows: letters, numbers and hyphens, at least one letter, no
// spaces, and at most 12 characters.
func isValidISEDCallSignFormat(callSign string) bool {
	if callSign == "" || len(callSign) > 12 {
		return false
	}
	hasLetter := false
	for i := 0; i < len(callSign); i++ {
		c := callSign[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z':
			hasLetter = true
		case c >= '0' && c <= '9', c == '-':
		default:
			return false
		}
	}
	return hasLetter
}

// isStateCityPlaceholder reports whether a call sign is just the state code
// plus the first two letters of the city name, which marks a generated
// placeholder rather than a real station (for example WA + Airway Heights ->
// WAAI).
func isStateCityPlaceholder(callSign, state, city string) bool {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	state = strings.ToUpper(strings.TrimSpace(state))
	city = strings.ToUpper(strings.TrimSpace(city))
	if len(callSign) < 4 || len(state) != 2 || len(city) < 2 {
		return false
	}
	return callSign[:2] == state && callSign[len(callSign)-2:] == city[:2]
}

// startsWithDigit reports whether the first character of value is 0-9.
func startsWithDigit(value string) bool {
	return value != "" && value[0] >= '0' && value[0] <= '9'
}

// isLegalCanadianCallSign reports whether call sign looks like a Canadian AM
// broadcast call sign: a C prefix, a second letter in the broadcast block,
// two or three more letters, and an optional transmitter suffix such as "-3",
// "2" or "(1)". The historical Newfoundland VO prefix is also accepted.
func isLegalCanadianCallSign(callSign string) bool {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	if len(callSign) < 3 {
		return false
	}
	if callSign[0] == 'C' {
		if callSign[1] < 'B' || callSign[1] > 'K' {
			return false
		}
		return hasLegalCallSignBody(callSign, 1, 2, 3)
	}
	if strings.HasPrefix(callSign, "VO") {
		return hasLegalCallSignBody(callSign, 2, 2, 3)
	}
	return false
}

// isLegalUSCallSign reports whether call sign looks like a US AM broadcast
// call sign: a K or W prefix, two or three more letters, and an optional
// transmitter suffix.
func isLegalUSCallSign(callSign string) bool {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	if len(callSign) < 3 || (callSign[0] != 'K' && callSign[0] != 'W') {
		return false
	}
	return hasLegalCallSignBody(callSign, 1, 2, 3)
}

// hasLegalCallSignBody checks the letter run that follows the first
// prefixLength characters and any transmitter suffix after it.
func hasLegalCallSignBody(callSign string, prefixLength, minLetters, maxLetters int) bool {
	if len(callSign) > 12 || strings.ContainsAny(callSign, " \t\r\n") {
		return false
	}
	i := prefixLength
	for i < len(callSign) && callSign[i] >= 'A' && callSign[i] <= 'Z' {
		i++
	}
	letterCount := i - prefixLength
	if letterCount < minLetters || letterCount > maxLetters {
		return false
	}
	if i == len(callSign) {
		return true
	}

	suffix := callSign[i:]
	if strings.HasPrefix(suffix, "(") && strings.HasSuffix(suffix, ")") {
		return allDigits(suffix[1 : len(suffix)-1])
	}
	if strings.HasPrefix(suffix, "-") {
		suffix = suffix[1:]
		return suffix != "" && allAlphanumeric(suffix)
	}
	return allDigits(suffix)
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func allAlphanumeric(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			continue
		}
		return false
	}
	return true
}

// parseDBFCoordinate converts a dBase coordinate stored as DDMMSS (or
// DDDMMSS) to decimal degrees. Values that already contain a decimal point
// are treated as decimal degrees.
func parseDBFCoordinate(raw string) float64 {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 0
	}

	if strings.Contains(text, ".") {
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return 0
		}
		return value
	}

	value, err := strconv.Atoi(text)
	if err != nil {
		return 0
	}

	negative := value < 0
	if negative {
		value = -value
	}

	seconds := float64(value % 100)
	minutes := float64((value / 100) % 100)
	degrees := float64(value / 10000)
	decimal := degrees + minutes/60 + seconds/3600

	if negative {
		return -decimal
	}
	return decimal
}

// wattsToKilowatts renders an ISED power value (watts) in kW, matching the
// FCC data's power units.
func wattsToKilowatts(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}

	watts, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return ""
	}
	return strconv.FormatFloat(watts/1000, 'f', -1, 64)
}

// isedCountry maps the ISED table's two-letter province/state codes to the
// country names shown in the station list. The archive covers all of North
// America, so Canadian provinces, US states, the Mexican states and the other
// territories it lists each get a name.
func isedCountry(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))

	switch code {
	case "NF", "NL", "NS", "PE", "NB", "QC", "ON", "MB", "SK", "AB", "BC", "YT", "NT", "NU":
		return "Canada"
	case "AL", "AK", "AZ", "AR", "CA", "CO", "CT", "DE", "FL", "GA", "HI", "ID",
		"IL", "IN", "IA", "KS", "KY", "LA", "ME", "MD", "MA", "MI", "MN", "MS",
		"MO", "MT", "NE", "NV", "NH", "NJ", "NM", "NY", "NC", "ND", "OH", "OK",
		"OR", "PA", "RI", "SC", "SD", "TN", "TX", "UT", "VT", "VA", "WA", "WV",
		"WI", "WY", "DC", "PR", "VI", "GU":
		return "United States"
	case "CU":
		return "Cuba"
	case "GT":
		return "Guatemala"
	case "BA":
		return "Bahamas"
	case "GL":
		return "Greenland"
	case "FR":
		return "France"
	case "AG", "BJ", "CH", "CL", "CM", "CP", "CS", "DF", "DU", "GR", "JA",
		"MC", "ML", "MZ", "NA", "NO", "OA", "PU", "QR", "QT", "SI", "SL", "SO",
		"TA", "TB", "TC", "VE", "YC", "ZA":
		return "Mexico"
	default:
		return ""
	}
}
