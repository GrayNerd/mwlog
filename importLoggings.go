package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// loggingImportTimeFile stores the RFC 3339 timestamp of the last logging CSV
// import.
const loggingImportTimeFile = "LoggingImportTime.txt"

// readLoggingImportTime returns the time of the last logging import as an RFC
// 3339 string, or an empty string when none has been recorded.
func readLoggingImportTime() (string, error) {
	path, err := appDataPath(loggingImportTimeFile)
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(content)), nil
}

// LoggingImportSelection is the CSV file chosen for a logging import. The
// mapping window reads it back after it opens.
type LoggingImportSelection struct {
	Path      string   `json:"path"`
	Headers   []string `json:"headers"`
	TotalRows int      `json:"totalRows"`
	HasHeader bool     `json:"hasHeader"`
	Mode      string   `json:"mode"`
}

// LoggingImportMapping describes which CSV columns fill which logging fields.
// Column indexes are 0-based; -1 means the field is not mapped.
type LoggingImportMapping struct {
	Path        string `json:"path"`
	Mode        string `json:"mode"` // "overwrite" or "append"
	Date        int    `json:"date"`
	Time        int    `json:"time"`
	Frequency   int    `json:"frequency"`
	CallSign    int    `json:"callSign"`
	City        int    `json:"city"`
	State       int    `json:"state"`
	Country     int    `json:"country"`
	Power       int    `json:"power"`
	Latitude    int    `json:"latitude"`
	Longitude   int    `json:"longitude"`
	Distance    int    `json:"distance"`
	Bearing     int    `json:"bearing"`
	Sunrise     int    `json:"sunrise"`
	Sunset      int    `json:"sunset"`
	Notes       []int  `json:"notes"`
	QSLInfo     int    `json:"qslInfo"`
	QSLSent     int    `json:"qslSent"`
	QSLSentDate int    `json:"qslSentDate"`
	QSLPaper    int    `json:"qslPaper"`
	QSLEmail    int    `json:"qslEmail"`
	DateRcvd    int    `json:"dateRcvd"`
	Extra1      int    `json:"extra1"`
	Extra2      int    `json:"extra2"`
	Extra3      int    `json:"extra3"`
	Extra4      int    `json:"extra4"`
	Report1     int    `json:"report1"`
	Report2     int    `json:"report2"`
	Report3     int    `json:"report3"`
	Report4     int    `json:"report4"`
	Report5     int    `json:"report5"`
	Report6     int    `json:"report6"`
	Location    int    `json:"location"`
	Receiver    int    `json:"receiver"`
	Antenna     int    `json:"antenna"`
}

// loggingFieldNames are the CSV header names that identify a logging export.
// If the first row contains any of these, it is treated as the header row.
var loggingFieldNames = map[string]bool{
	"date": true, "time": true, "frequency": true, "freq": true,
	"callsign": true, "call_sign": true, "call": true,
	"city": true, "state": true, "state/prov": true, "province": true,
	"country": true, "power": true, "latitude": true, "lat": true,
	"longitude": true, "lon": true, "long": true,
	"distance": true, "bearing": true, "sunrise": true, "sunset": true,
	"notes": true, "note": true, "dateheard": true, "date_heard": true,
	"timeheard": true, "time_heard": true,
	"qslinfo": true, "qsl_info": true, "qslsent": true, "qsl_sent": true,
	"qslsentdate": true, "qsl_sent_date": true, "datesent": true,
	"qslpaper": true, "qsl_paper": true, "qslemail": true, "qsl_email": true,
	"datercvd": true, "date_rcvd": true, "datereceived": true,
	"extra1": true, "extra2": true, "extra3": true, "extra4": true,
	"report1": true, "report2": true, "report3": true, "report4": true,
	"report5": true, "report6": true,
	"location": true, "receiver": true, "antenna": true,
}

// importedBool converts a mapped CSV value to 0/1 for the checkbox columns.
func importedBool(value string) int {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y", "x", "on", "checked":
		return 1
	default:
		return 0
	}
}

// ChooseLoggingImportFile opens a file dialog for a CSV, reads the chosen file
// using delimiter, stores it for the mapping window and returns the selection
// (nil when the user cancels).
func (a *App) ChooseLoggingImportFile(delimiter string) (*LoggingImportSelection, error) {
	// The save-style dialog is used for its Name field, matching the Export
	// dialog: the user can type or paste a path instead of only browsing.
	path, err := chooseSaveFile("Import Loggings", "loggings.csv", a.currentSettings().ImportCSVLocation, false, []fileDialogFilter{
		{name: "CSV files", patterns: []string{"*.csv", "*.tsv", "*.txt"}},
		{name: "All files", patterns: []string{"*"}},
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	if info, statErr := os.Stat(path); statErr != nil || info.IsDir() {
		return nil, fmt.Errorf("no CSV file found at %s", path)
	}

	selection, rows, err := readLoggingCSV(path, delimiterRune(delimiter))
	if err != nil {
		return nil, err
	}

	a.pendingLoggingMu.Lock()
	a.pendingLoggingImport = selection
	a.pendingLoggingRows = rows
	a.pendingLoggingMu.Unlock()

	application.Get().Event.Emit("loggingImportSelectionChanged", selection.Path)
	return selection, nil
}

// GetLoggingImportSelection returns the CSV currently waiting to be mapped.
func (a *App) GetLoggingImportSelection() (*LoggingImportSelection, error) {
	a.pendingLoggingMu.Lock()
	defer a.pendingLoggingMu.Unlock()
	if a.pendingLoggingImport == nil {
		return nil, fmt.Errorf("no CSV file has been selected")
	}
	// Return a copy so the frontend can't mutate our state.
	copy := *a.pendingLoggingImport
	copy.Headers = append([]string{}, a.pendingLoggingImport.Headers...)
	return &copy, nil
}

// delimiterRune turns the mapping window's delimiter text into the rune the
// CSV reader uses. Empty means comma.
func delimiterRune(delimiter string) rune {
	// A literal tab is the common case and would be trimmed away below.
	if delimiter == "\t" {
		return '\t'
	}
	trimmed := strings.TrimSpace(delimiter)
	if trimmed == "" {
		return ','
	}
	switch strings.ToLower(trimmed) {
	case "\\t", "tab":
		return '\t'
	case "\\s", "semicolon":
		return ';'
	}
	return []rune(trimmed)[0]
}

// ReloadLoggingImportSelection re-reads the selected CSV using the given
// delimiter (defaults to comma when empty) and updates the pending import.
func (a *App) ReloadLoggingImportSelection(delimiter string) (*LoggingImportSelection, error) {
	a.pendingLoggingMu.Lock()
	current := a.pendingLoggingImport
	a.pendingLoggingMu.Unlock()
	if current == nil {
		return nil, fmt.Errorf("no CSV file has been selected")
	}

	selection, rows, err := readLoggingCSV(current.Path, delimiterRune(delimiter))
	if err != nil {
		return nil, err
	}
	selection.Mode = current.Mode

	a.pendingLoggingMu.Lock()
	a.pendingLoggingImport = selection
	a.pendingLoggingRows = rows
	a.pendingLoggingMu.Unlock()

	out := *selection
	out.Headers = append([]string{}, selection.Headers...)
	return &out, nil
}

// CloseLoggingImportWindows closes the mapping and import dialog windows.
func (a *App) CloseLoggingImportWindows() {
	if w, exists := application.Get().Window.GetByName("loggingimport"); exists {
		w.Close()
	}
	if w, exists := application.Get().Window.GetByName("fccimport"); exists {
		w.Close()
	}
}

// ShowLoggingImportMappingWindow opens the mapping window (or focuses it).
func (a *App) ShowLoggingImportMappingWindow() {
	if w, exists := application.Get().Window.GetByName("loggingimport"); exists {
		w.Focus()
		return
	}

	opts := application.WebviewWindowOptions{
		Name:             "loggingimport",
		Title:            "Import Loggings",
		Width:            500,
		Height:           620,
		MinWidth:         440,
		MinHeight:        520,
		InitialPosition:  application.WindowCentered,
		URL:              "/#loggingimport",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("loggingimport", &opts)
	win := application.Get().Window.NewWithOptions(opts)
	configureSettingsWindow(win)
}

// readLoggingCSV loads a CSV file and determines its headers. If the first row
// looks like a header (it contains a known logging field name), it is used as
// the header and the remaining rows are data. Otherwise columns are named
// "Column 1", "Column 2", etc. and every row is treated as data.
func readLoggingCSV(path string, delimiter rune) (*LoggingImportSelection, [][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("could not open CSV file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true
	if delimiter == 0 {
		delimiter = ','
	}
	reader.Comma = delimiter

	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("could not read CSV file: %w", err)
	}
	// Drop leading/trailing empty rows.
	cleaned := make([][]string, 0, len(records))
	for _, row := range records {
		empty := true
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				empty = false
				break
			}
		}
		if !empty {
			cleaned = append(cleaned, row)
		}
	}
	records = cleaned
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("the CSV file is empty")
	}

	hasHeader := looksLikeHeader(records[0])
	headers := make([]string, 0, len(records[0]))
	dataRows := records

	if hasHeader {
		for i, name := range records[0] {
			name = strings.TrimSpace(name)
			if name == "" {
				name = fmt.Sprintf("Column %d", i+1)
			}
			headers = append(headers, name)
		}
		if len(records) > 1 {
			dataRows = records[1:]
		} else {
			dataRows = [][]string{}
		}
	} else {
		maxCols := 0
		for _, row := range records {
			if len(row) > maxCols {
				maxCols = len(row)
			}
		}
		for i := 0; i < maxCols; i++ {
			headers = append(headers, fmt.Sprintf("Column %d", i+1))
		}
		dataRows = records
	}

	return &LoggingImportSelection{
		Path:      path,
		Headers:   headers,
		TotalRows: len(dataRows),
		HasHeader: hasHeader,
	}, dataRows, nil
}

func looksLikeHeader(row []string) bool {
	for _, cell := range row {
		name := strings.ToLower(strings.TrimSpace(cell))
		name = strings.ReplaceAll(name, " ", "_")
		if loggingFieldNames[name] {
			return true
		}
		// Also accept common display names.
		switch name {
		case "call_sign", "date_heard", "time_heard", "state/prov", "state_prov":
			return true
		}
	}
	return false
}

// ImportLoggingCSV imports the currently selected CSV using the provided
// column mapping. It returns the number of records imported.
func (a *App) ImportLoggingCSV(mapping LoggingImportMapping) (int, error) {
	mode := strings.ToLower(strings.TrimSpace(mapping.Mode))
	if mode != "overwrite" && mode != "append" {
		return 0, fmt.Errorf("import mode must be Overwrite or Append")
	}

	a.pendingLoggingMu.Lock()
	selection := a.pendingLoggingImport
	rows := a.pendingLoggingRows
	a.pendingLoggingMu.Unlock()

	if selection == nil || rows == nil {
		return 0, fmt.Errorf("no CSV file has been selected")
	}
	if strings.TrimSpace(mapping.Path) != "" && mapping.Path != selection.Path {
		return 0, fmt.Errorf("the selected CSV file has changed; please choose it again")
	}

	cities, err := loadISEDCities()
	if err != nil {
		fmt.Printf("warning: could not load ISED city table: %v\n", err)
		cities = map[string]cityCoordinate{}
	}
	// Fall back to station coordinates from the stored ISED data when the
	// city.dbf cache is not available yet.
	if len(cities) == 0 {
		cities = loadCityLookupFromISEDData()
	}

	settings := a.currentSettings()
	timeZone := settings.TimeZone
	shackLat, shackLon := shackCoordinates(settings.Location)

	imported := 0

	tx, err := a.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("could not start import transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if mode == "overwrite" {
		if _, err := tx.Exec("DELETE FROM loggings"); err != nil {
			return 0, fmt.Errorf("could not clear existing loggings: %w", err)
		}
	}

	stmt, err := tx.Prepare(`INSERT INTO loggings (call_sign, frequency, city, state, country, power, date_heard, time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qsl_info, qsl_sent, qsl_sent_date, qsl_paper, qsl_email, date_rcvd, extra1, extra2, extra3, extra4, report1, report2, report3, report4, report5, report6, location, receiver, antenna)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return 0, fmt.Errorf("could not prepare logging insert: %w", err)
	}
	defer stmt.Close()

	for _, row := range rows {
		// Skip completely empty rows.
		empty := true
		for _, cell := range row {
			if strings.TrimSpace(cell) != "" {
				empty = false
				break
			}
		}
		if empty {
			continue
		}

		callSign := strings.ToUpper(strings.TrimSpace(mappedValue(row, mapping.CallSign)))
		frequency := strings.TrimSpace(mappedValue(row, mapping.Frequency))
		city := strings.TrimSpace(mappedValue(row, mapping.City))
		state := strings.ToUpper(strings.TrimSpace(mappedValue(row, mapping.State)))
		country := strings.TrimSpace(mappedValue(row, mapping.Country))
		power := strings.TrimSpace(mappedValue(row, mapping.Power))
		localDate := strings.TrimSpace(mappedValue(row, mapping.Date))
		localTime := strings.TrimSpace(mappedValue(row, mapping.Time))
		latitude := strings.TrimSpace(mappedValue(row, mapping.Latitude))
		longitude := strings.TrimSpace(mappedValue(row, mapping.Longitude))
		distance := strings.TrimSpace(mappedValue(row, mapping.Distance))
		bearing := strings.TrimSpace(mappedValue(row, mapping.Bearing))
		sunrise := strings.TrimSpace(mappedValue(row, mapping.Sunrise))
		sunset := strings.TrimSpace(mappedValue(row, mapping.Sunset))
		notes := buildImportedNotes(row, mapping.Notes)
		qslInfo := strings.TrimSpace(mappedValue(row, mapping.QSLInfo))
		qslSent := importedBool(mappedValue(row, mapping.QSLSent))
		qslSentDate := normalizeImportedDate(mappedValue(row, mapping.QSLSentDate))
		qslPaper := importedBool(mappedValue(row, mapping.QSLPaper))
		qslEmail := importedBool(mappedValue(row, mapping.QSLEmail))
		dateRcvd := normalizeImportedDate(mappedValue(row, mapping.DateRcvd))
		extra1 := strings.TrimSpace(mappedValue(row, mapping.Extra1))
		extra2 := strings.TrimSpace(mappedValue(row, mapping.Extra2))
		extra3 := strings.TrimSpace(mappedValue(row, mapping.Extra3))
		extra4 := strings.TrimSpace(mappedValue(row, mapping.Extra4))
		report1 := importedBool(mappedValue(row, mapping.Report1))
		report2 := importedBool(mappedValue(row, mapping.Report2))
		report3 := importedBool(mappedValue(row, mapping.Report3))
		report4 := importedBool(mappedValue(row, mapping.Report4))
		report5 := importedBool(mappedValue(row, mapping.Report5))
		report6 := importedBool(mappedValue(row, mapping.Report6))
		location := strings.TrimSpace(mappedValue(row, mapping.Location))
		receiver := strings.TrimSpace(mappedValue(row, mapping.Receiver))
		antenna := strings.TrimSpace(mappedValue(row, mapping.Antenna))

		// Determine country from state/province when missing.
		if country == "" && state != "" {
			if c := isedCountry(state); c != "" {
				country = c
			}
		}

		// Fill missing coordinates from the ISED city table.
		latVal, latOK := parseOptionalFloat(latitude)
		lonVal, lonOK := parseOptionalFloat(longitude)
		missingCoords := !latOK || !lonOK || (latVal == 0 || lonVal == 0)
		if missingCoords && state != "" && city != "" {
			if coord, ok := cities[isedCityKey(state, city)]; ok {
				latVal = coord.latitude
				lonVal = coord.longitude
				latitude = formatCoord(latVal)
				longitude = formatCoord(lonVal)
				latOK = true
				lonOK = true
			}
		}

		// Calculate distance/bearing when missing and coordinates are known.
		if latOK && lonOK && latVal != 0 && lonVal != 0 {
			if distance == "" {
				distance = strconv.FormatFloat(round(calculateDistance(shackLat, shackLon, latVal, lonVal), 2), 'f', -1, 64)
			}
			if bearing == "" {
				bearing = strconv.FormatFloat(round(calculateBearing(shackLat, shackLon, latVal, lonVal), 1), 'f', -1, 64)
			}
		}

		// Calculate sunrise/sunset when missing. Use the CSV's local date
		// (same zone as Settings) for the solar calculation.
		if (sunrise == "" || sunset == "") && latOK && lonOK && latVal != 0 && lonVal != 0 && localDate != "" {
			sr, ss := calculateSunriseSunset(localDate, latVal, lonVal, timeZone)
			if sunrise == "" {
				sunrise = sr
			}
			if sunset == "" {
				sunset = ss
			}
		}

		// The CSV date/time are in the configured Settings time zone; convert
		// to UTC for storage, the same way the logging form does.
		dateHeard, timeHeard := convertImportDateTimeToUTC(localDate, localTime, timeZone)

		// call_sign and frequency are required columns; skip incomplete rows
		// rather than importing blanks.
		if callSign == "" || frequency == "" {
			fmt.Printf("warning: skipping CSV row %d: call sign and frequency are required\n", imported+1)
			continue
		}

		if _, err := stmt.Exec(callSign, frequency, city, state, country, power, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qslInfo, qslSent, qslSentDate, qslPaper, qslEmail, dateRcvd, extra1, extra2, extra3, extra4, report1, report2, report3, report4, report5, report6, location, receiver, antenna); err != nil {
			return 0, fmt.Errorf("could not import row %d: %w", imported+1, err)
		}
		imported++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("could not save imported loggings: %w", err)
	}
	committed = true

	if err := saveImportTime(loggingImportTimeFile, time.Now().UTC()); err != nil {
		fmt.Printf("warning: could not record the logging import time: %v\n", err)
	}

	application.Get().Event.Emit("loggingsImported", imported)
	return imported, nil
}

func mappedValue(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return row[index]
}

func buildImportedNotes(row []string, indexes []int) string {
	parts := make([]string, 0, 4)
	for i, idx := range indexes {
		if i >= 4 {
			break
		}
		value := strings.TrimSpace(mappedValue(row, idx))
		if value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, " ")
}

func parseOptionalFloat(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, false
	}
	return n, true
}

func formatCoord(value float64) string {
	return strconv.FormatFloat(value, 'f', 6, 64)
}

// loadCityLookupFromISEDData builds a city coordinate lookup from the saved
// ISED station list. It is used as a fallback when the city.dbf cache is not
// present.
func loadCityLookupFromISEDData() map[string]cityCoordinate {
	cities := make(map[string]cityCoordinate)

	path, err := appDataPath(isedDataFile)
	if err != nil {
		return cities
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return cities
	}

	var stations []struct {
		City      string  `json:"city"`
		State     string  `json:"state"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	if err := json.Unmarshal(data, &stations); err != nil {
		return cities
	}
	for _, s := range stations {
		if s.Latitude == 0 || s.Longitude == 0 || s.State == "" || s.City == "" {
			continue
		}
		key := isedCityKey(s.State, s.City)
		if _, exists := cities[key]; !exists {
			cities[key] = cityCoordinate{latitude: s.Latitude, longitude: s.Longitude}
		}
	}
	return cities
}

// timeZoneOffsets is the standard-time fallback used only if loading the
// embedded IANA zone database fails for a configured time zone.
var timeZoneOffsets = map[string]int{
	"UTC":             0,
	"Newfoundland":    -210,
	"Atlantic":        -240,
	"Eastern":         -300,
	"Central":         -360,
	"Mountain":        -420,
	"Pacific":         -480,
	"Alaska":          -540,
	"Hawaii-Aleutian": -600,
	"Saskatchewan":    -360,
	"Alberta":         -420,
	"BritishColumbia": -480,
	"Yukon":           -420,
	"Arizona":         -420,
}

// calculateSunriseSunset returns sunrise and sunset as HHMM in the given
// display zone. It returns "N/A" when the value cannot be calculated.
func calculateSunriseSunset(dateStr string, lat, lon float64, zone string) (string, string) {
	t, err := parseImportDate(dateStr)
	if err != nil {
		return "N/A", "N/A"
	}
	sunrise := sunEventUTC(t, lat, lon, true)
	sunset := sunEventUTC(t, lat, lon, false)
	return formatSunTime(sunrise, t, zone), formatSunTime(sunset, t, zone)
}

func parseImportDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	formats := []string{
		"2006-01-02",
		"01/02/2006",
		"1/2/2006",
		"2006/01/02",
		"02-Jan-2006",
		"2-Jan-2006",
		"Jan 2, 2006",
		"January 2, 2006",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported date %q", value)
}

func formatSunTime(utcMinutes float64, date time.Time, zone string) string {
	if math.IsNaN(utcMinutes) || math.IsInf(utcMinutes, 0) {
		return "N/A"
	}
	minutes := int(math.Round(utcMinutes))
	utc := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC).
		Add(time.Duration(minutes) * time.Minute)
	return utc.In(timeZoneLocation(zone)).Format("1504")
}

// sunEventUTC calculates sunrise (rise=true) or sunset (rise=false) in minutes
// from midnight UTC using the NOAA solar calculator approximation.
func sunEventUTC(date time.Time, lat, lon float64, rise bool) float64 {
	// Day of year
	N := float64(date.UTC().YearDay())
	lngHour := lon / 15.0

	var t float64
	if rise {
		t = N + ((6 - lngHour) / 24)
	} else {
		t = N + ((18 - lngHour) / 24)
	}

	M := (0.9856 * t) - 3.289
	L := M + (1.916 * math.Sin(deg2rad(M))) + (0.020 * math.Sin(deg2rad(2*M))) + 282.634
	L = mod360(L)

	RA := rad2deg(math.Atan(0.91764 * math.Tan(deg2rad(L))))
	RA = mod360(RA)

	Lquadrant := math.Floor(L/90) * 90
	RAquadrant := math.Floor(RA/90) * 90
	RA = RA + (Lquadrant - RAquadrant)
	RA = RA / 15

	sinDec := 0.39782 * math.Sin(deg2rad(L))
	cosDec := math.Cos(math.Asin(sinDec))

	cosH := (math.Cos(deg2rad(90.833)) - (sinDec * math.Sin(deg2rad(lat)))) / (cosDec * math.Cos(deg2rad(lat)))
	if cosH > 1 || cosH < -1 {
		return math.NaN() // no sunrise/sunset
	}

	var H float64
	if rise {
		H = 360 - rad2deg(math.Acos(cosH))
	} else {
		H = rad2deg(math.Acos(cosH))
	}
	H = H / 15

	T := H + RA - (0.06571 * t) - 6.622
	UT := math.Mod(T-lngHour, 24)
	if UT < 0 {
		UT += 24
	}
	return UT * 60
}

func deg2rad(d float64) float64 { return d * math.Pi / 180 }
func rad2deg(r float64) float64 { return r * 180 / math.Pi }
func mod360(d float64) float64 {
	d = math.Mod(d, 360)
	if d < 0 {
		d += 360
	}
	return d
}

// convertImportDateTimeToUTC converts a wall-clock date/time in the given
// Settings time zone to the UTC strings stored in the database. This mirrors
// the frontend's toUtc/wallToUtcMs behavior.
func convertImportDateTimeToUTC(dateStr, timeStr, zone string) (string, string) {
	dateStr = strings.TrimSpace(dateStr)
	timeStr = strings.TrimSpace(timeStr)
	if dateStr == "" && timeStr == "" {
		return "", ""
	}

	t, err := parseImportDate(dateStr)
	if err != nil {
		// Can't parse the date; keep the original values.
		return dateStr, normalizeImportTime(timeStr)
	}

	hour, minute, ok := parseImportTime(timeStr)
	if !ok {
		// Keep the normalized date but preserve the original time.
		return t.Format("2006-01-02"), normalizeImportTime(timeStr)
	}

	// Treat the wall-clock value as local time in the selected zone; Go
	// resolves the zone's daylight saving offset for that date.
	loc := timeZoneLocation(zone)
	wall := time.Date(t.Year(), t.Month(), t.Day(), hour, minute, 0, 0, loc)
	utc := wall.UTC()
	return utc.Format("2006-01-02"), utc.Format("1504")
}

func parseImportTime(value string) (int, int, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, 0, false
	}
	// Accept HHMM, HH:MM, H:MM.
	if strings.Contains(value, ":") {
		parts := strings.SplitN(value, ":", 2)
		if len(parts) != 2 {
			return 0, 0, false
		}
		h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, 0, false
		}
		return h, m, true
	}
	// Digits only: HMM or HHMM.
	if len(value) == 3 {
		value = "0" + value
	}
	if len(value) != 4 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(value[:2])
	m, err2 := strconv.Atoi(value[2:])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

func normalizeImportTime(value string) string {
	value = strings.TrimSpace(value)
	if h, m, ok := parseImportTime(value); ok {
		return fmt.Sprintf("%02d%02d", h, m)
	}
	return value
}

// SunTimes is the sunrise/sunset result returned to the frontend.
type SunTimes struct {
	Sunrise string `json:"sunrise"`
	Sunset  string `json:"sunset"`
}

// CalculateSunTimes calculates sunrise and sunset for the given date and
// coordinates, formatted as HHMM in the configured display time zone.
func (a *App) CalculateSunTimes(date, latitude, longitude string) SunTimes {
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(latitude), 64)
	lon, err2 := strconv.ParseFloat(strings.TrimSpace(longitude), 64)
	if err1 != nil || err2 != nil || strings.TrimSpace(date) == "" {
		return SunTimes{Sunrise: "N/A", Sunset: "N/A"}
	}
	sr, ss := calculateSunriseSunset(date, lat, lon, a.currentSettings().TimeZone)
	return SunTimes{Sunrise: sr, Sunset: ss}
}

func detectCSVDelimiter(path string) rune {
	f, err := os.Open(path)
	if err != nil {
		return ','
	}
	defer f.Close()

	buf := make([]byte, 4096)
	n, _ := f.Read(buf)
	sample := string(buf[:n])
	// Use the first non-empty line.
	line := sample
	if idx := strings.IndexAny(sample, "\r\n"); idx >= 0 {
		line = sample[:idx]
	}

	candidates := []rune{',', ';', '\t', '|'}
	best := ','
	bestCount := 0
	for _, c := range candidates {
		count := strings.Count(line, string(c))
		if count > bestCount {
			bestCount = count
			best = c
		}
	}
	if bestCount == 0 {
		return ','
	}
	return best
}

// normalizeImportedDate converts common CSV date spellings for the Date Sent
// column to ISO YYYY-MM-DD; unrecognised values are kept trimmed.
func normalizeImportedDate(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if t, err := parseImportDate(value); err == nil {
		return t.Format("2006-01-02")
	}
	return value
}
