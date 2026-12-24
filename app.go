package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// loggingTableSQL creates the loggings table. Columns added after a database
// was created are handled by ensureReportColumns (and by hand for the rest).
const loggingTableSQL = `
	CREATE TABLE IF NOT EXISTS loggings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		call_sign TEXT NOT NULL,
		frequency TEXT NOT NULL,
		city TEXT,
		state TEXT,
		country TEXT,
		power TEXT,
		date_heard TEXT NOT NULL,
		time_heard TEXT NOT NULL,
		notes TEXT,
		latitude TEXT,
		longitude TEXT,
		distance TEXT,
		bearing TEXT,
		sunrise TEXT,
		sunset TEXT,
		qsl_info TEXT,
		qsl_sent INTEGER DEFAULT 0,
		qsl_sent_date TEXT,
		qsl_paper INTEGER DEFAULT 0,
		qsl_email INTEGER DEFAULT 0,
		date_rcvd TEXT,
		qsl_attach BLOB,
		audio_attach BLOB,
		extra1 TEXT,
		extra2 TEXT,
		extra3 TEXT,
		extra4 TEXT,
		report1 INTEGER DEFAULT 0,
		report2 INTEGER DEFAULT 0,
		report3 INTEGER DEFAULT 0,
		report4 INTEGER DEFAULT 0,
		report5 INTEGER DEFAULT 0,
		report6 INTEGER DEFAULT 0,
		location TEXT,
		receiver TEXT,
		antenna TEXT
	);`

// App struct
type App struct {
	ctx context.Context
	db  *sql.DB

	// config holds the running rigctld endpoint every rig command is sent to.
	config RadioConfig

	// isConnected records whether the last rig command reached the daemon.
	isConnected bool

	// settings holds the persisted user preferences loaded from
	// settings.json in the app-data directory at startup. settingsMu guards
	// access from service calls and the poll goroutine.
	settings   Settings
	settingsMu sync.Mutex

	// pollWake interrupts the frequency poll loop when the polling interval
	// or the daemon changes, so new settings apply without waiting out the
	// old interval.
	pollWake chan struct{}

	lastMode string

	// pendingLoggingImport holds the CSV selected for the logging import
	// mapping window.
	pendingLoggingImport *LoggingImportSelection
	pendingLoggingRows   [][]string
	pendingLoggingMu     sync.Mutex

	// Attachments chosen for a new logging before it has been saved.
	pendingQSL      []byte
	pendingQSLSet   bool
	pendingAudio    []byte
	pendingAudioSet bool
	// audioPlayerTarget is the logging the audio player window is showing.
	// It is guarded by pendingAttachMu alongside the pending attachments.
	audioPlayerTarget int
	pendingAttachMu   sync.Mutex
}

type LocationConfig struct {
	Description string `json:"description"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
}

// LocationEntry is a saved shack location offered in the Settings window's
// Location combobox. Selecting it copies these coordinates into the form.
type LocationEntry struct {
	Name      string `json:"name"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

type EquipmentConfig struct {
	Receiver string `json:"receiver"`
	Antenna  string `json:"antenna"`
}

// shackCoordinates returns the listener's coordinates for distance and
// bearing calculations. Unset or unparsable values fall back to the built-in
// default location.
func shackCoordinates(location LocationConfig) (float64, float64) {
	lat, latErr := strconv.ParseFloat(strings.TrimSpace(location.Latitude), 64)
	lon, lonErr := strconv.ParseFloat(strings.TrimSpace(location.Longitude), 64)
	if latErr != nil || lonErr != nil || math.Abs(lat) > 90 || math.Abs(lon) > 180 {
		return myLatitude, myLongitude
	}
	return lat, lon
}

type Logging struct {
	ID             int    `json:"id"`
	CallSign       string `json:"callSign"`
	Frequency      string `json:"frequency"`
	City           string `json:"city"`
	State          string `json:"state"`
	Country        string `json:"country"`
	Power          string `json:"power"`
	DateHeard      string `json:"dateHeard"`
	TimeHeard      string `json:"timeHeard"`
	Notes          string `json:"notes"`
	Latitude       string `json:"latitude"`
	Longitude      string `json:"longitude"`
	Distance       string `json:"distance"`
	Bearing        string `json:"bearing"`
	Sunrise        string `json:"sunrise"`
	Sunset         string `json:"sunset"`
	QSLInfo        string `json:"qslInfo"`
	QSLSent        int    `json:"qslSent"`
	QSLSentDate    string `json:"qslSentDate"`
	QSLPaper       int    `json:"qslPaper"`
	QSLEmail       int    `json:"qslEmail"`
	DateRcvd       string `json:"dateRcvd"`
	Extra1         string `json:"extra1"`
	Extra2         string `json:"extra2"`
	Extra3         string `json:"extra3"`
	Extra4         string `json:"extra4"`
	Report1        int    `json:"report1"`
	Report2        int    `json:"report2"`
	Report3        int    `json:"report3"`
	Report4        int    `json:"report4"`
	Report5        int    `json:"report5"`
	Report6        int    `json:"report6"`
	Location       string `json:"location"`
	Receiver       string `json:"receiver"`
	Antenna        string `json:"antenna"`
	HasQSLAttach   bool   `json:"hasQslAttach"`
	HasAudioAttach bool   `json:"hasAudioAttach"`
}

// LoggingChange is the payload of the loggingsChanged event. Action is
// "added", "updated", or "deleted"; ID identifies the affected logging.
type LoggingChange struct {
	Action string `json:"action"`
	ID     int    `json:"id"`
}

// CSVRow represents FCC station data
type CSVRow struct {
	Khz        string  `json:"khz"`
	Country    string  `json:"country"`
	Station    string  `json:"station"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	DayPower   string  `json:"dayPower"`
	NightPower string  `json:"nightPower"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Distance   float64 `json:"distance"`
	Bearing    float64 `json:"bearing"`
	Status     string  `json:"status"`
}

type FCCStation struct {
	Khz        string  `json:"khz"`
	Country    string  `json:"country"`
	Station    string  `json:"station"`
	City       string  `json:"city"`
	State      string  `json:"state"`
	DayPower   string  `json:"dayPower"`
	NightPower string  `json:"nightPower"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Distance   float64 `json:"distance"`
	Bearing    float64 `json:"bearing"`
	Status     string  `json:"status"`
}

// ShowSettingsDialog opens the settings window (or focuses it if already open).
// It is used by the app menu and its CmdOrCtrl+s accelerator.
func (a *App) ShowSettingsDialog() {
	// If the settings window is already open, just focus it
	if w, exists := application.Get().Window.GetByName("settings"); exists {
		w.Focus()
		return
	}

	// Create the settings window pointing at the "#settings" route
	// (frontend/src/main.js renders the settings UI when that hash is present).
	// Without saved geometry the frontend sizes it to its content and locks
	// the width; the height can be dragged larger so a long tab can be shown
	// without scrolling. With saved geometry the frontend keeps that size.
	opts := application.WebviewWindowOptions{
		Name:             "settings",
		Title:            "Settings",
		Width:            640,
		Height:           640,
		InitialPosition:  application.WindowCentered,
		URL:              "/#settings",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		// The Settings window is a dialog: it gets no menu of its own (an
		// empty one, so it does not fall back to the application menu).
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("settings", &opts)
	win := application.Get().Window.NewWithOptions(opts)
	// Present it as a transient dialog so the window manager does not offer a
	// minimise button on a fixed-size settings window.
	configureSettingsWindow(win)
	// Force an initial resize so WebKit lays the fixed-size window out with
	// the correct viewport before the frontend sizes it to its content.
	go func() {
		// time.Sleep(150 * time.Millisecond)
		// win.SetSize(642, 642)
		// win.SetSize(640, 640)
	}()
}

// ShowMapWindow opens the map in a separate window (or focuses it if already
// open). It is used by the app menu.
func (a *App) ShowMapWindow() {
	// If the map window is already open, just focus it
	if w, exists := application.Get().Window.GetByName("map"); exists {
		w.Focus()
		return
	}

	// The Map window loads the "#map" route, which
	// frontend/src/main.js mounts with the Map component. It is resizable and
	// gets an empty per-window menu so it does not fall back to the app menu.
	opts := application.WebviewWindowOptions{
		Name:             "map",
		Title:            "Map",
		Width:            1024,
		Height:           768,
		InitialPosition:  application.WindowCentered,
		URL:              "/#map",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("map", &opts)
	application.Get().Window.NewWithOptions(opts)
}

// ShowLogbookWindow opens the Logbook window (or focuses it if already open).
// It is used by the app menu and shows all loggings in a filterable table.
func (a *App) ShowLogbookWindow() {
	if w, exists := application.Get().Window.GetByName("logbook"); exists {
		w.Focus()
		return
	}

	app := application.Get()
	opts := application.WebviewWindowOptions{
		Name:             "logbook",
		Title:            "Logbook",
		Width:            1200,
		Height:           800,
		InitialPosition:  application.WindowCentered,
		URL:              "/#logbook",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("logbook", &opts)
	// Keep the Logbook window on one monitor and stop a saved or runaway
	// resize from growing it past the screen work area.
	var screen *application.Screen
	if opts.InitialPosition == application.WindowXY {
		screen = app.Screen.ScreenNearestDipPoint(application.Point{X: opts.X, Y: opts.Y})
	} else {
		screen = app.Screen.GetPrimary()
	}
	if screen != nil && screen.WorkArea.Width > 0 && screen.WorkArea.Height > 0 {
		opts.MaxWidth = screen.WorkArea.Width
		opts.MaxHeight = screen.WorkArea.Height
		if opts.Width > opts.MaxWidth {
			opts.Width = opts.MaxWidth
		}
		if opts.Height > opts.MaxHeight {
			opts.Height = opts.MaxHeight
		}
	}
	app.Window.NewWithOptions(opts)
}

// ShowFCCImportDialog opens the import dialog (or focuses it if already
// open). The dialog downloads FCC/ISED reference data and imports logging CSVs.
func (a *App) ShowFCCImportDialog() {
	if w, exists := application.Get().Window.GetByName("fccimport"); exists {
		w.Focus()
		return
	}

	opts := application.WebviewWindowOptions{
		Name:             "fccimport",
		Title:            "Import",
		Width:            500,
		Height:           290,
		DisableResize:    true,
		InitialPosition:  application.WindowCentered,
		URL:              "/#fccimport",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		// Like the Settings window, this dialog gets an empty menu so it does
		// not fall back to the application menu.
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("fccimport", &opts)
	win := application.Get().Window.NewWithOptions(opts)
	// Present it as a transient dialog so the window manager does not offer a
	// minimise button on a fixed-size window.
	configureSettingsWindow(win)
}

// ShowReportsWindow opens the Reports window (or focuses it if already open).
// It generates and prints a report for one organization from a chosen date.
func (a *App) ShowReportsWindow() {
	if w, exists := application.Get().Window.GetByName("reports"); exists {
		w.Focus()
		return
	}

	opts := application.WebviewWindowOptions{
		Name:             "reports",
		Title:            "Reports",
		Width:            680,
		Height:           620,
		MinWidth:         480,
		MinHeight:        400,
		InitialPosition:  application.WindowCentered,
		URL:              "/#reports",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("reports", &opts)
	application.Get().Window.NewWithOptions(opts)
}

// ShowExportDialog opens the logging export dialog (or focuses it if already
// open). It writes a CSV of some or all loggings to a file the user picks.
func (a *App) ShowExportDialog() {
	if w, exists := application.Get().Window.GetByName("export"); exists {
		w.Focus()
		return
	}

	opts := application.WebviewWindowOptions{
		Name:             "export",
		Title:            "Export CSV",
		Width:            460,
		Height:           250,
		DisableResize:    true,
		InitialPosition:  application.WindowCentered,
		URL:              "/#export",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		// Like the other dialogs, an empty menu keeps the application menu
		// from being inherited on Linux.
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("export", &opts)
	win := application.Get().Window.NewWithOptions(opts)
	// Present it as a transient dialog so the window manager does not offer a
	// minimise button on a fixed-size window.
	configureSettingsWindow(win)
}

// ImportFCCFromWeb downloads the FCC AM list and replaces the stored FCC data.
// It returns the number of stations that were saved.
func (a *App) ImportFCCFromWeb() (int, error) {
	shackLat, shackLon := shackCoordinates(a.currentSettings().Location)
	count, err := ImportFCCFromWeb(shackLat, shackLon)
	if err != nil {
		return 0, err
	}

	// Tell the main window to reload its copy of the list.
	application.Get().Event.Emit("fccDataImported", count)
	return count, nil
}

// GetFCCImportTime returns when the FCC data was last imported as an RFC 3339
// timestamp, or an empty string when it has never been imported.
func (a *App) GetFCCImportTime() (string, error) {
	return readFCCImportTime()
}

// ImportISEDFromWeb downloads the ISED archive and replaces the stored ISED
// station data. It returns the number of stations that were saved.
func (a *App) ImportISEDFromWeb() (int, error) {
	shackLat, shackLon := shackCoordinates(a.currentSettings().Location)
	count, err := ImportISEDFromWeb(shackLat, shackLon)
	if err != nil {
		return 0, err
	}

	// Tell the main window to reload its copy of the list.
	application.Get().Event.Emit("isedDataImported", count)
	return count, nil
}

// GetISEDImportTime returns when the ISED data was last imported as an RFC
// 3339 timestamp, or an empty string when it has never been imported.
func (a *App) GetISEDImportTime() (string, error) {
	return readImportTime(isedImportTimeFile, isedDataFile)
}

// GetLoggingImportTime returns when loggings were last imported from CSV as an
// RFC 3339 timestamp, or an empty string when they never have been.
func (a *App) GetLoggingImportTime() (string, error) {
	return readLoggingImportTime()
}

func NewApp() *App {
	return &App{
		pollWake: make(chan struct{}, 1),
	}
}

// ServiceStartup is called when the service starts. The context is saved
// so the poll goroutine can watch for shutdown.
//
// The startup flow mirrors the Frequency Browser app: data files are
// migrated into the per-user data directory, settings are loaded from
// there, an already-running rigctld is adopted (or one is started from the
// saved Radio settings), the log database is opened, and the backend radio
// poll goroutine is started.
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.ctx = ctx

	// Keep existing data across the database's rename, then migrate any
	// files from the old next-to-the-executable layout into the per-user
	// data directory.
	migrateLogDatabaseName()
	migrateLegacyData()

	// A fresh installation starts on the FCC list. Migrate the old source
	// filename first so an existing choice survives the rename.
	migrateReferenceListSource()
	ensureReferenceListSource()

	// Load persisted settings before any window exists: the radio address
	// configures the rigctld connection and the poll interval drives the
	// radio poll goroutine. A missing file is created with defaults.
	a.settings = loadSettings()
	a.config.Address = a.settings.RadioAddress
	a.config.Model = a.settings.RigModel
	applyThemeBackground(a.settings.Theme)
	log.Printf("Settings: loaded (radio %s, rig model %d, poll %d ms)",
		a.settings.RadioAddress, a.settings.RigModel, a.settings.PollIntervalMs)

	// Adopt an already-running rigctld, or start one from the saved Radio
	// settings. A failure here is not fatal: the app is still usable without
	// a radio, and the Settings window reports what went wrong.
	if err := a.ensureDaemon(); err != nil {
		log.Printf("rigctld: %v", err)
	}

	// Database file path in the per-user data directory.
	dbPath, err := appDataPath(logDatabaseFile)
	if err != nil {
		return fmt.Errorf("failed to resolve database path: %w", err)
	}

	// Check if database file exists
	dbExists := false
	if _, err := os.Stat(dbPath); err == nil {
		dbExists = true
		fmt.Printf("✅ Database file exists: %s\n", dbPath)
	} else if os.IsNotExist(err) {
		fmt.Printf("📝 Database file does not exist, will create: %s\n", dbPath)
	}

	// Initialize database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Test database connection
	if err = db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	a.db = db

	// Create table if it doesn't exist
	_, err = db.Exec(loggingTableSQL)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	// CREATE TABLE IF NOT EXISTS leaves an older table untouched, so add the
	// report columns introduced after it was created.
	if err = ensureReportColumns(db); err != nil {
		return fmt.Errorf("failed to update the loggings table: %w", err)
	}

	// Log database status
	if dbExists {
		fmt.Printf("✅ Database opened successfully: %s\n", dbPath)

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM loggings").Scan(&count); err == nil {
			fmt.Printf("📊 Table 'loggings' exists with %d records\n", count)
		} else {
			fmt.Printf("📊 Table 'loggings' exists\n")
		}
	} else {
		fmt.Printf("✅ New database created: %s\n", dbPath)
		fmt.Printf("✅ Table 'loggings' created successfully\n")
	}

	// Start the backend radio poll loop: it reads the rig's frequency and
	// mode at the configured interval and emits the events the windows
	// listen for (frequencyUpdate, modeUpdate, connectionStatus).
	go a.pollRadioFrequency()

	return nil
}

// ensureReportColumns adds the report columns that postdate an existing
// loggings table. It is idempotent: a column already present is left alone
// (the old report5 column some databases still carry is kept, not dropped).
func ensureReportColumns(db *sql.DB) error {
	for _, column := range []string{"report5", "report6"} {
		var exists bool
		if err := db.QueryRow(
			"SELECT EXISTS (SELECT 1 FROM pragma_table_info('loggings') WHERE name = ?)",
			column,
		).Scan(&exists); err != nil {
			return fmt.Errorf("failed to check for column %s: %w", column, err)
		}
		if exists {
			continue
		}
		if _, err := db.Exec(
			fmt.Sprintf("ALTER TABLE loggings ADD COLUMN %s INTEGER DEFAULT 0", column),
		); err != nil {
			return fmt.Errorf("failed to add column %s: %w", column, err)
		}
		fmt.Printf("✅ Added column '%s' to loggings table\n", column)
	}
	return nil
}

// FindClosestMWFrequency finds the closest MW frequency to the radio's current frequency
func (a *App) FindClosestMWFrequency() (float64, error) {
	currentFreq, err := a.GetCurrentFrequency()
	if err != nil {
		return 0, err
	}

	// MW frequencies (530-170"MHz in 10 kHz steps)
	mwFrequencies := generateMWFrequencies()
	closestFreq := mwFrequencies[0]
	smallestDiff := math.Abs(currentFreq - closestFreq)

	for _, freq := range mwFrequencies {
		diff := math.Abs(currentFreq - freq)
		if diff < smallestDiff {
			smallestDiff = diff
			closestFreq = freq
		}
	}
	return closestFreq, nil
}

func generateMWFrequencies() []float64 {
	var freqs []float64
	for i := 530; i <= 1700; i += 10 {
		freqs = append(freqs, float64(i))
	}
	return freqs
}

// Database functions
func (a *App) tableExists() (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT 1 FROM sqlite_master 
			WHERE type='table' AND name='loggings'
		)
	`
	err := a.db.QueryRow(query).Scan(&exists)
	return exists, err
}

func (a *App) GetAllLoggings() ([]Logging, error) {
	tableExists, err := a.tableExists()
	if err != nil {
		return nil, fmt.Errorf("failed to check table existence: %v", err)
	}

	if !tableExists {
		return []Logging{}, nil
	}

	query := `SELECT id, call_sign, frequency, city, state, country, power, date_heard, time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset,
              COALESCE(qsl_info, ''), COALESCE(qsl_sent, 0), COALESCE(qsl_sent_date, ''), COALESCE(qsl_paper, 0), COALESCE(qsl_email, 0), COALESCE(date_rcvd, ''),
              COALESCE(extra1, ''), COALESCE(extra2, ''), COALESCE(extra3, ''), COALESCE(extra4, ''),
              COALESCE(report1, 0), COALESCE(report2, 0), COALESCE(report3, 0), COALESCE(report4, 0),
              COALESCE(report5, 0), COALESCE(report6, 0),
              COALESCE(location, ''), COALESCE(receiver, ''), COALESCE(antenna, ''),
              CASE WHEN qsl_attach IS NOT NULL AND length(qsl_attach) > 0 THEN 1 ELSE 0 END,
              CASE WHEN audio_attach IS NOT NULL AND length(audio_attach) > 0 THEN 1 ELSE 0 END
              FROM loggings 
              ORDER BY date_heard DESC, time_heard DESC`
	rows, err := a.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query loggings: %v", err)
	}
	defer rows.Close()

	var loggings []Logging
	for rows.Next() {
		var l Logging
		// Use sql.NullString for fields that might be NULL
		var (
			city, state, country, power, notes                      sql.NullString
			latitude, longitude, distance, bearing, sunrise, sunset sql.NullString
		)

		var (
			qslSent, qslPaper, qslEmail, hasQSL, hasAudio int
			report1, report2, report3, report4            int
			report5, report6                              int
			extra1, extra2, extra3, extra4                string
		)
		err := rows.Scan(
			&l.ID,
			&l.CallSign,
			&l.Frequency,
			&city,
			&state,
			&country,
			&power,
			&l.DateHeard,
			&l.TimeHeard,
			&notes,
			&latitude,
			&longitude,
			&distance,
			&bearing,
			&sunrise,
			&sunset,
			&l.QSLInfo,
			&qslSent,
			&l.QSLSentDate,
			&qslPaper,
			&qslEmail,
			&l.DateRcvd,
			&extra1,
			&extra2,
			&extra3,
			&extra4,
			&report1,
			&report2,
			&report3,
			&report4,
			&report5,
			&report6,
			&l.Location,
			&l.Receiver,
			&l.Antenna,
			&hasQSL,
			&hasAudio,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan logging row: %v", err)
		}

		// Convert NullString to regular string
		l.City = city.String
		l.State = state.String
		l.Country = country.String
		l.Power = power.String
		l.Notes = notes.String
		l.Latitude = latitude.String
		l.Longitude = longitude.String
		l.Distance = distance.String
		l.Bearing = bearing.String
		l.Sunrise = sunrise.String
		l.Sunset = sunset.String
		l.QSLSent = qslSent
		l.QSLPaper = qslPaper
		l.QSLEmail = qslEmail
		l.Extra1 = extra1
		l.Extra2 = extra2
		l.Extra3 = extra3
		l.Extra4 = extra4
		l.Report1 = report1
		l.Report2 = report2
		l.Report3 = report3
		l.Report4 = report4
		l.Report5 = report5
		l.Report6 = report6
		l.HasQSLAttach = hasQSL != 0
		l.HasAudioAttach = hasAudio != 0

		loggings = append(loggings, l)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return loggings, nil
}

func (a *App) AddLogging(callSign, frequency, city, state, country, power, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qslInfo string, qslSent int, qslSentDate string, qslPaper, qslEmail int, dateRcvd string, extra1, extra2, extra3, extra4 string, report1, report2, report3, report4, report5, report6 int, location, receiver, antenna string) error {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	frequency = strings.TrimSpace(frequency)
	if callSign == "" {
		return fmt.Errorf("call sign is required")
	}
	if frequency == "" {
		return fmt.Errorf("frequency is required")
	}

	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}

	if !tableExists {
		return fmt.Errorf("loggings table does not exist")
	}

	qslBlob, audioBlob := a.pendingAttachments()

	query := `INSERT INTO loggings (call_sign, frequency, city, state, country, power, date_heard, time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qsl_info, qsl_sent, qsl_sent_date, qsl_paper, qsl_email, date_rcvd, extra1, extra2, extra3, extra4, report1, report2, report3, report4, report5, report6, location, receiver, antenna, qsl_attach, audio_attach)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := a.db.Exec(query, callSign, frequency, city, state, country, power, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qslInfo, qslSent, qslSentDate, qslPaper, qslEmail, dateRcvd, extra1, extra2, extra3, extra4, report1, report2, report3, report4, report5, report6, location, receiver, antenna, qslBlob, audioBlob)
	if err != nil {
		return fmt.Errorf("failed to insert logging: %v", err)
	}
	// The attachments are part of the saved row now.
	a.ClearPendingAttachments()
	id, _ := result.LastInsertId()
	emitEvent("loggingsChanged", LoggingChange{Action: "added", ID: int(id)})
	return nil
}

func (a *App) UpdateLogging(id int, callSign, frequency, city, state, country, power, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qslInfo string, qslSent int, qslSentDate string, qslPaper, qslEmail int, dateRcvd string, extra1, extra2, extra3, extra4 string, report1, report2, report3, report4, report5, report6 int, location, receiver, antenna string) error {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	frequency = strings.TrimSpace(frequency)
	if callSign == "" {
		return fmt.Errorf("call sign is required")
	}
	if frequency == "" {
		return fmt.Errorf("frequency is required")
	}

	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}

	if !tableExists {
		return fmt.Errorf("loggings table does not exist")
	}

	query := `UPDATE loggings 
	          SET call_sign=?, frequency=?, city=?, state=?, country=?, power=?, date_heard=?,
			      time_heard=?, notes=?, latitude=?, longitude=?, distance=?, bearing=?, sunrise=?, sunset=?,
			      qsl_info=?, qsl_sent=?, qsl_sent_date=?, qsl_paper=?, qsl_email=?, date_rcvd=?, extra1=?, extra2=?, extra3=?, extra4=?,
			      report1=?, report2=?, report3=?, report4=?, report5=?, report6=?, location=?, receiver=?, antenna=?
	          WHERE id=?`
	result, err := a.db.Exec(query, callSign, frequency, city, state, country, power, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset, qslInfo, qslSent, qslSentDate, qslPaper, qslEmail, dateRcvd, extra1, extra2, extra3, extra4, report1, report2, report3, report4, report5, report6, location, receiver, antenna, id)
	if err != nil {
		return fmt.Errorf("failed to update logging: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no logging found with ID %d", id)
	}

	emitEvent("loggingsChanged", LoggingChange{Action: "updated", ID: id})
	return nil
}

func (a *App) DeleteLogging(id int) error {
	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}

	if !tableExists {
		return fmt.Errorf("loggings table does not exist")
	}

	query := `DELETE FROM loggings WHERE id=?`
	result, err := a.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete logging: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no logging found with ID %d", id)
	}

	emitEvent("loggingsChanged", LoggingChange{Action: "deleted", ID: id})
	return nil
}

func (a *App) GetCurrentDateTime() string {
	now := time.Now().UTC()
	datePart := now.Format("2006-01-02")
	timePart := now.Format("1504")
	return fmt.Sprintf("%s,%s", datePart, timePart)
}

func (a *App) GetFormattedDate() string {
	return time.Now().UTC().Format("2006-01-02")
}

func (a *App) GetFormattedTime() string {
	return time.Now().UTC().Format("1504")
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown() {
	a.saveWindowGeometryOnExit()
	if a.db != nil {
		a.db.Close()
	}
	application.Get().Quit()
}

// ServiceShutdown stops the rigctld daemon when this app started it (a
// daemon that was already running is left alone), and closes the log
// database.
func (a *App) ServiceShutdown() error {
	a.stopDaemon()
	if a.db != nil {
		a.db.Close()
		fmt.Println("Database connection closed")
	}
	return nil
}

// LoadReferenceList loads FCC data from a JSON file in the per-user data
// directory.
func (a *App) LoadReferenceList() ([]FCCStation, error) {
	fccDataPath, err := appDataPath("FCCData.json")
	if err != nil {
		return nil, fmt.Errorf("failed to resolve FCC data path: %v", err)
	}

	// Check if file exists
	if _, err := os.Stat(fccDataPath); os.IsNotExist(err) {
		log.Printf("📝 FCC data file not found: %s", fccDataPath)
		return []FCCStation{}, nil // Return empty array if file doesn't exist
	}

	// Read the JSON file
	data, err := os.ReadFile(fccDataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read FCC data file: %v", err)
	}

	// Parse JSON data
	var fccStations []FCCStation
	err = json.Unmarshal(data, &fccStations)
	if err != nil {
		return nil, fmt.Errorf("failed to parse FCC JSON data: %v", err)
	}

	log.Printf("✅ Loaded %d FCC stations from %s", len(fccStations), fccDataPath)
	return fccStations, nil
}

// LoadISEDList loads the ISED station data from ISEDData.json in the per-user
// data directory.
func (a *App) LoadISEDList() ([]FCCStation, error) {
	isedDataPath, err := appDataPath(isedDataFile)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve ISED data path: %v", err)
	}

	if _, err := os.Stat(isedDataPath); os.IsNotExist(err) {
		log.Printf("📝 ISED data file not found: %s", isedDataPath)
		return []FCCStation{}, nil
	}

	data, err := os.ReadFile(isedDataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read ISED data file: %v", err)
	}

	var stations []FCCStation
	if err := json.Unmarshal(data, &stations); err != nil {
		return nil, fmt.Errorf("failed to parse ISED JSON data: %v", err)
	}

	log.Printf("✅ Loaded %d ISED stations from %s", len(stations), isedDataPath)
	return stations, nil
}

// SaveReferenceList saves FCC data to a JSON file in the per-user data directory.
func (a *App) SaveReferenceList(stations []FCCStation) error {
	fccDataPath, err := appDataPath("FCCData.json")
	if err != nil {
		return fmt.Errorf("failed to resolve FCC data path: %v", err)
	}

	// Convert to JSON
	data, err := json.MarshalIndent(stations, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal FCC data: %v", err)
	}

	// Write to file
	err = os.WriteFile(fccDataPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write FCC data file: %v", err)
	}

	log.Printf("✅ Saved %d FCC stations to %s", len(stations), fccDataPath)
	return nil
}

// GetFCCDataPath returns the path to the FCC data file in the per-user data
// directory.
func (a *App) GetFCCDataPath() (string, error) {
	return appDataPath("FCCData.json")
}

// referenceListSourceFile stores which station list (FCC, ISED or hybrid) the
// reference list was last showing, so the choice survives a restart.
const referenceListSourceFile = "ReferenceListSource.txt"

// legacyReferenceListSourceFile is the previous name of the source file; it
// is migrated to referenceListSourceFile on startup.
const legacyReferenceListSourceFile = "FCCListSource.txt"

// defaultReferenceListSource is the list shown on first run, before the user
// has chosen one.
const defaultReferenceListSource = "fcc"

// validReferenceListSources are the list choices accepted from the frontend.
var validReferenceListSources = map[string]bool{
	"fcc":    true,
	"ised":   true,
	"hybrid": true,
}

// migrateReferenceListSource copies the old source-file name to the new one,
// keeping an existing new file and removing the old file after a successful
// copy.
func migrateReferenceListSource() {
	oldPath, err := appDataPath(legacyReferenceListSourceFile)
	if err != nil {
		return
	}
	newPath, err := appDataPath(referenceListSourceFile)
	if err != nil {
		return
	}
	if _, err := os.Stat(newPath); err == nil {
		return
	}
	data, err := os.ReadFile(oldPath)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o755); err != nil {
		return
	}
	if err := os.WriteFile(newPath, data, 0o644); err != nil {
		return
	}
	_ = os.Remove(oldPath)
}

// ensureReferenceListSource writes the first-run default so a fresh
// installation always starts on the FCC list.
func ensureReferenceListSource() {
	path, err := appDataPath(referenceListSourceFile)
	if err != nil {
		return
	}
	if _, err := os.Stat(path); err == nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	_ = os.WriteFile(path, []byte(defaultReferenceListSource+"\n"), 0o644)
}

// GetReferenceListSource returns the last selected reference list source,
// defaulting to the FCC list.
func (a *App) GetReferenceListSource() (string, error) {
	path, err := appDataPath(referenceListSourceFile)
	if err != nil {
		return defaultReferenceListSource, err
	}

	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return defaultReferenceListSource, nil
	}
	if err != nil {
		return defaultReferenceListSource, err
	}

	source := strings.TrimSpace(string(content))
	if !validReferenceListSources[source] {
		return defaultReferenceListSource, nil
	}
	return source, nil
}

// SetReferenceListSource records the selected reference list source.
func (a *App) SetReferenceListSource(source string) error {
	source = strings.ToLower(strings.TrimSpace(source))
	if !validReferenceListSources[source] {
		return fmt.Errorf("invalid reference list source: %q", source)
	}

	path, err := appDataPath(referenceListSourceFile)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(source+"\n"), 0o644)
}

// setupMenu builds the application menu. Linux shows it as a hamburger button
// in the window's native header bar; the items are kept flat so the menu works
// the same way in a primary-menu popover.
func (a *App) setupMenu() *application.Menu {
	appMenu := application.NewMenu()

	appMenu.Add("Map").
		SetAccelerator("CmdOrCtrl+m").
		OnClick(func(ctx *application.Context) {
			a.ShowMapWindow()
		})
	appMenu.Add("Logbook").
		SetAccelerator("CmdOrCtrl+l").
		OnClick(func(ctx *application.Context) {
			a.ShowLogbookWindow()
		})
	appMenu.Add("Reports").
		SetAccelerator("CmdOrCtrl+r").
		OnClick(func(ctx *application.Context) {
			a.ShowReportsWindow()
		})
	appMenu.Add("Import").
		SetAccelerator("CmdOrCtrl+i").
		OnClick(func(ctx *application.Context) {
			a.ShowFCCImportDialog()
		})
	appMenu.Add("Export CSV").
		SetAccelerator("CmdOrCtrl+e").
		OnClick(func(ctx *application.Context) {
			a.ShowExportDialog()
		})
	appMenu.Add("Settings").
		SetAccelerator("CmdOrCtrl+s").
		OnClick(func(ctx *application.Context) {
			a.ShowSettingsDialog()
		})
	appMenu.AddSeparator()
	appMenu.Add("About MW Log").
		OnClick(func(ctx *application.Context) {
			a.ShowAboutDialog()
		})
	appMenu.Add("Exit").
		SetAccelerator("CmdOrCtrl+q").
		OnClick(func(ctx *application.Context) {
			a.Shutdown()
		})

	return appMenu
}
