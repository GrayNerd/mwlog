package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx         context.Context
	db          *sql.DB
	rigAddress  string
	isConnected bool
	mu          sync.RWMutex
	config      Config // Embedding the Config struct
}

type RigControlConfig struct {
	Host                 string `json:"host"`
	Port                 int    `json:"port"`
	PollingInterval      int    `json:"pollingInterval"`
	ReconnectionAttempts int    `json:"reconnectionAttempts"`
	ReconnectionInterval int    `json:"reconnectionInterval"`
}

type LocationConfig struct {
	Description string `json:"description"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
}

type PropagationConfig struct {
	GreylineWidth int `json:"greylineWidth"`
}

type EquipmentConfig struct {
	Receiver string `json:"receiver"`
	Antenna  string `json:"antenna"`
}

type Config struct {
	RigControl  RigControlConfig  `json:"rigControl"`
	Location    LocationConfig    `json:"location"`
	Propagation PropagationConfig `json:"propagation"`
	Equipment   EquipmentConfig   `json:"equipment"`
}

type Logging struct {
	ID        int    `json:"id"`
	CallSign  string `json:"callSign"`
	Frequency string `json:"frequency"`
	City      string `json:"city"`
	State     string `json:"state"`
	Country   string `json:"country"`
	DateHeard string `json:"dateHeard"`
	TimeHeard string `json:"timeHeard"`
	Notes     string `json:"notes"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Distance  string `json:"distance"`
	Bearing   string `json:"bearing"`
	Sunrise   string `json:"sunrise"`
	Sunset    string `json:"sunset"`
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

func (a *App) LoadSettings() (Config, error) {
	// Get the executable directory
	exePath, err := os.Executable()
	if err != nil {
		return Config{}, fmt.Errorf("failed to get executable path: %v", err)
	}
	exeDir := filepath.Dir(exePath)

	// Settings file path in the same directory as executable
	settingsPath := filepath.Join(exeDir, "settings.json")

	// Check if settings file exists
	if _, err := os.Stat(settingsPath); os.IsNotExist(err) {
		// Return default settings if file doesn't exist
		s := Config{}
		s.RigControl.Host = "localhost"
		s.RigControl.Port = 4532
		s.RigControl.PollingInterval = 2000
		s.RigControl.ReconnectionAttempts = 5
		s.RigControl.ReconnectionInterval = 5000
		s.Location.Latitude = ""
		s.Location.Longitude = ""
		s.Location.Description = ""
		s.Propagation.GreylineWidth = 1
		s.Equipment.Receiver = "DefaultReceiver"
		s.Equipment.Antenna = ""
		return s, nil
	}

	// Read the settings file
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		return Config{}, fmt.Errorf("failed to read settings file: %v", err)
	}

	// Parse JSON data
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, fmt.Errorf("failed to parse settings JSON: %v", err)
	}

	// Update the app config with loaded settings
	a.config = config

	return config, nil
}

func (a *App) SaveSettings(config Config) error {
	// Get the executable directory
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %v", err)
	}
	exeDir := filepath.Dir(exePath)

	// Settings file path in the same directory as executable
	settingsPath := filepath.Join(exeDir, "settings.json")

	// Convert to JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %v", err)
	}

	// Write to file
	err = os.WriteFile(settingsPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write settings file: %v", err)
	}

	// Update the app config with saved settings
	a.config = config

	// If rig address changed, update and test connection
	newRigAddress := fmt.Sprintf("%s:%d", config.RigControl.Host, config.RigControl.Port)
	if a.rigAddress != newRigAddress {
		a.rigAddress = newRigAddress
		// Test the new connection
		go a.testInitialConnection()
	}

	return nil
}

func (a *App) GetConfig() Config {
	// Return a copy of the current config
	return a.config
}

func (a *App) ShowSettingsDialog() {
	// Emit an event to open the settings dialog in the frontend
	runtime.EventsEmit(a.ctx, "showSettingsDialog", nil)
}

func NewApp() *App {
	return &App{
		config: Config{}, // Initialize with empty config, will be populated on startup
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Get the executable directory
	exePath, err := os.Executable()
	if err != nil {
		panic(fmt.Sprintf("Failed to get executable path: %v", err))
	}
	exeDir := filepath.Dir(exePath)

	// Load settings first - this will update a.config directly
	_, err = a.LoadSettings()
	if err != nil {
		log.Printf("⚠️  Warning: Failed to load settings: %v", err)
		// Use default settings if loading fails - these will be in a.config
		a.config.RigControl.Host = "localhost"
		a.config.RigControl.Port = 4532
		a.config.RigControl.PollingInterval = 2000
		a.config.RigControl.ReconnectionAttempts = 5
		a.config.RigControl.ReconnectionInterval = 5000
		a.config.Location.Latitude = ""
		a.config.Location.Longitude = ""
		a.config.Location.Description = ""
		a.config.Propagation.GreylineWidth = 1
		a.config.Equipment.Receiver = "DefaultReceiver"
		a.config.Equipment.Antenna = ""
	} else {
		log.Printf("✅ Settings loaded successfully")
	}

	// Set the rig address from loaded settings
	a.rigAddress = fmt.Sprintf("%s:%d", a.config.RigControl.Host, a.config.RigControl.Port)

	// Database file path in the same directory as executable
	dbPath := filepath.Join(exeDir, "radio_log.db")

	// Check if database file exists
	dbExists := false
	if _, err := os.Stat(dbPath); err == nil {
		dbExists = true
		fmt.Printf("✅ Database file exists: %s\n", dbPath)
	} else if os.IsNotExist(err) {
		fmt.Printf("📝 Database file does not exist, will create: %s\n", dbPath)
	} else {
		panic(fmt.Sprintf("Failed to check database file: %v", err))
	}

	// Initialize database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		panic(fmt.Sprintf("Failed to open database: %v", err))
	}
	a.db = db

	// Test database connection
	err = db.Ping()
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to database: %v", err))
	}

	// Create table if it doesn't exist
	createTableSQL := `
CREATE TABLE IF NOT EXISTS loggings (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	call_sign TEXT NOT NULL,
	frequency TEXT NOT NULL,
	city TEXT,
	state TEXT,
	country TEXT,
	date_heard TEXT NOT NULL,
	time_heard TEXT NOT NULL,
	notes TEXT,
	latitude TEXT,
	longitude TEXT,
	distance TEXT,
	bearing TEXT,
	sunrise TEXT,
	sunset TEXT
);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(fmt.Sprintf("Failed to create table: %v", err))
	}

	// Update database schema to ensure new columns exist
	err = a.updateDatabaseSchema()
	if err != nil {
		log.Printf("⚠️ Warning: Failed to update database schema: %v", err)
	} else {
		log.Printf("✅ Database schema updated successfully")
	}

	// Test rigctld connection (non-blocking)
	go a.testInitialConnection()

	// Log database status
	if dbExists {
		fmt.Printf("✅ Database opened successfully: %s\n", dbPath)

		var tableExists bool
		err = db.QueryRow(`
			SELECT EXISTS (
				SELECT 1 FROM sqlite_master
				WHERE type='table' AND name='loggings'
			)
		`).Scan(&tableExists)

		if err != nil {
			fmt.Printf("⚠️ Warning: Could not verify table existence: %v\n", err)
		} else if tableExists {
			var count int
			err = db.QueryRow("SELECT COUNT(*) FROM loggings").Scan(&count)
			if err != nil {
				fmt.Printf("📊 Table 'loggings' exists\n")
			} else {
				fmt.Printf("📊 Table 'loggings' exists with %d records\n", count)
			}
		} else {
			fmt.Printf("⚠️  Warning: Table 'loggings' does not exist, creating...\n")
			_, err = db.Exec(createTableSQL)
			if err != nil {
				panic(fmt.Sprintf("Failed to create table: %v", err))
			}
			fmt.Printf("✅ Table 'loggings' created successfully\n")
		}
	} else {
		fmt.Printf("✅ New database created: %s\n", dbPath)
		fmt.Printf("✅ Table 'loggings' created successfully\n")
	}
}

// updateDatabaseSchema updates the database schema to add new columns if they don't exist
func (a *App) updateDatabaseSchema() error {
	// List of columns to add if they don't exist
	columnsToAdd := []string{}

	for _, column := range columnsToAdd {
		// Check if column exists
		var exists bool
		checkQuery := `
			SELECT EXISTS (
				SELECT 1 FROM pragma_table_info('loggings') 
				WHERE name = ?
			)
		`
		err := a.db.QueryRow(checkQuery, column).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check if column %s exists: %v", column, err)
		}

		// Add column if it doesn't exist
		if !exists {
			alterQuery := fmt.Sprintf("ALTER TABLE loggings ADD COLUMN %s TEXT", column)
			_, err = a.db.Exec(alterQuery)
			if err != nil {
				return fmt.Errorf("failed to add column %s: %v", column, err)
			}
			fmt.Printf("✅ Added column '%s' to loggings table\n", column)
		} else {
			fmt.Printf("✅ Column '%s' already exists\n", column)
		}
	}

	return nil
}

// testInitialConnection tests connection without blocking startup
func (a *App) testInitialConnection() {
	_, err := a.GetCurrentFrequency()
	if err != nil {
		log.Printf("⚠️  Could not connect to rigctld at %s: %v", a.rigAddress, err)
	} else {
		a.mu.Lock()
		a.isConnected = true
		a.mu.Unlock()
		log.Printf("✅ Connected to rigctld at %s", a.rigAddress)
	}
}

// Hamlib integration functions
func (a *App) sendRigCommand(command string) (string, error) {
	conn, err := net.Dial("tcp", a.rigAddress)
	if err != nil {
		a.mu.Lock()
		a.isConnected = false
		a.mu.Unlock()
		return "", fmt.Errorf("failed to connect to rigctld: %v", err)
	}
	defer conn.Close()

	// Set read timeout
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Send command
	_, err = conn.Write([]byte(command + "\n"))
	if err != nil {
		a.mu.Lock()
		a.isConnected = false
		a.mu.Unlock()
		return "", fmt.Errorf("failed to send command: %v", err)
	}

	// Use bufio.Reader to read until newline
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		a.mu.Lock()
		a.isConnected = false
		a.mu.Unlock()
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	// Trim whitespace/newline and mark as connected
	response = strings.TrimSpace(response)
	a.mu.Lock()
	a.isConnected = true
	a.mu.Unlock()

	// Check for rigctl error response (starts with RPRT)
	if strings.HasPrefix(response, "RPRT") {
		parts := strings.Split(response, " ")
		if len(parts) > 1 {
			if errorCode, err := strconv.Atoi(parts[1]); err == nil && errorCode != 0 {
				return "", fmt.Errorf("rig error: %d", errorCode)
			}
		}
	}

	return response, nil
}

func (a *App) getFrequency() (float64, error) {
	response, err := a.sendRigCommand("f")
	if err != nil {
		return 0, err
	}

	// Parse frequency response (in Hz)
	frequencyHz, err := strconv.ParseFloat(response, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse frequency: %v", err)
	}

	// Convert Hz to kHz
	frequencykHz := frequencyHz / 1000.0

	return frequencykHz, nil
}

func (a *App) getMode() (string, error) {
	response, err := a.sendRigCommand("m")
	if err != nil {
		return "", err
	}

	// Mode response format: "MODE PASSBAND"
	parts := strings.Split(response, " ")
	if len(parts) > 0 {
		return parts[0], nil
	}

	return response, nil
}

// GetCurrentFrequency returns the current frequency from the radio in kHz
func (a *App) GetCurrentFrequency() (float64, error) {
	return a.getFrequency()
}

// SetFrequency sets the radio to a specific frequency (in kHz)
func (a *App) SetFrequency(frequencykHz float64) error {
	// Convert kHz to Hz
	frequencyHz := int(frequencykHz * 1000)
	_, err := a.sendRigCommand(fmt.Sprintf("F %d", frequencyHz))
	return err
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

// GetRigStatus returns the connection status of the rig
func (a *App) GetRigStatus() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.isConnected
}

// GetRigAddress returns the current rigctld address
func (a *App) GetRigAddress() string {
	return a.rigAddress
}

// SetRigAddress sets a new rigctld address and tests the connection
func (a *App) SetRigAddress(address string) error {
	oldAddress := a.rigAddress
	a.rigAddress = address

	// Test connection with new address
	_, err := a.GetCurrentFrequency()
	if err != nil {
		// Revert if new address fails
		a.rigAddress = oldAddress
		return fmt.Errorf("failed to connect to %s: %v", address, err)
	}

	a.mu.Lock()
	a.isConnected = true
	a.mu.Unlock()
	return nil
}

// TestRigConnection tests the connection to rigctld
func (a *App) TestRigConnection() (bool, error) {
	_, err := a.GetCurrentFrequency()
	if err != nil {
		a.mu.Lock()
		a.isConnected = false
		a.mu.Unlock()
		return false, err
	}
	a.mu.Lock()
	a.isConnected = true
	a.mu.Unlock()
	return true, nil
}

// AttemptReconnection attempts to reconnect to the radio
func (a *App) AttemptReconnection() (bool, error) {
	log.Printf("Attempting to reconnect to rigctld at %s...", a.rigAddress)
	connected, err := a.TestRigConnection()
	if connected {
		log.Printf("✅ Successfully reconnected to rigctld at %s", a.rigAddress)
	} else {
		log.Printf("❌ Failed to reconnect to rigctld at %s: %v", a.rigAddress, err)
	}
	return connected, err
}

// GetMode returns the current radio mode
func (a *App) GetMode() (string, error) {
	return a.getMode()
}

// SendCustomCommand sends a custom command to rigctld
func (a *App) SendCustomCommand(command string) (string, error) {
	return a.sendRigCommand(command)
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

	query := `SELECT id, call_sign, frequency, city, state, country, date_heard, time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset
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
			city, state, country, notes                             sql.NullString
			latitude, longitude, distance, bearing, sunrise, sunset sql.NullString
		)

		err := rows.Scan(
			&l.ID,
			&l.CallSign,
			&l.Frequency,
			&city,
			&state,
			&country,
			&l.DateHeard,
			&l.TimeHeard,
			&notes,
			&latitude,
			&longitude,
			&distance,
			&bearing,
			&sunrise,
			&sunset,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan logging row: %v", err)
		}

		// Convert NullString to regular string
		l.City = city.String
		l.State = state.String
		l.Country = country.String
		l.Notes = notes.String
		l.Latitude = latitude.String
		l.Longitude = longitude.String
		l.Distance = distance.String
		l.Bearing = bearing.String
		l.Sunrise = sunrise.String
		l.Sunset = sunset.String

		loggings = append(loggings, l)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}

	return loggings, nil
}

func (a *App) AddLogging(callSign, frequency, city, state, country, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset string) error {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))

	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}

	if !tableExists {
		return fmt.Errorf("loggings table does not exist")
	}

	query := `INSERT INTO loggings (call_sign, frequency, city, state, country, date_heard, time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = a.db.Exec(query, callSign, frequency, city, state, country, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset)
	if err != nil {
		return fmt.Errorf("failed to insert logging: %v", err)
	}
	return nil
}

func (a *App) UpdateLogging(id int, callSign, frequency, city, state, country, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset string) error {
	callSign = strings.ToUpper(strings.TrimSpace(callSign))

	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}

	if !tableExists {
		return fmt.Errorf("loggings table does not exist")
	}

	query := `UPDATE loggings 
	          SET call_sign=?, frequency=?, city=?, state=?, country=?, date_heard=?,
			      time_heard=?, notes=?, latitude=?, longitude=?, distance=?, bearing=?, sunrise=?, sunset=?
	          WHERE id=?`
	result, err := a.db.Exec(query, callSign, frequency, city, state, country, dateHeard, timeHeard, notes, latitude, longitude, distance, bearing, sunrise, sunset, id)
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

	return nil
}

func (a *App) GetCurrentDateTime() string {
	now := time.Now()
	datePart := now.Format("2006-01-02")
	timePart := now.Format("1504")
	return fmt.Sprintf("%s,%s", datePart, timePart)
}

func (a *App) GetFormattedDate() string {
    now := time.Now()
    return now.Format("2006-01-02")
}

func (a *App) GetFormattedTime() string {
    now := time.Now()
    return now.Format("1504")
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown() {
	if a.db != nil {
		a.db.Close()
	}
	runtime.Quit(a.ctx)
}

// ImportFCCData is the wrapper function for the menu item
func (a *App) ImportFCCData() {
	data, err := ImportFCC(a.ctx)
	if err != nil {
		runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
			Type:    runtime.ErrorDialog,
			Title:   "Import Error",
			Message: fmt.Sprintf("Failed to import FCC data: %v", err),
		})
		return
	}

	if data != nil {
		runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
			Type:    runtime.InfoDialog,
			Title:   "Import Successful",
			Message: fmt.Sprintf("Successfully imported %d FCC stations", len(data)),
		})

		// Emit event to notify frontend about new FCC data
		runtime.EventsEmit(a.ctx, "fccDataImported", data)
	}
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		a.db.Close()
		fmt.Println("Database connection closed")
	}
}

// LoadFCCList loads FCC data from a JSON file
func (a *App) LoadFCCList() ([]FCCStation, error) {
	// Get the executable directory
	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable path: %v", err)
	}
	exeDir := filepath.Dir(exePath)

	// Look for FCC data file in the same directory as executable - CORRECTED FILENAME
	fccDataPath := filepath.Join(exeDir, "FCCData.json")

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

// SaveFCCList saves FCC data to a JSON file
func (a *App) SaveFCCList(stations []FCCStation) error {
	// Get the executable directory
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %v", err)
	}
	exeDir := filepath.Dir(exePath)

	// Save FCC data file in the same directory as executable - CORRECTED FILENAME
	fccDataPath := filepath.Join(exeDir, "FCCData.json")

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

// GetFCCDataPath returns the path to the FCC data file
func (a *App) GetFCCDataPath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %v", err)
	}
	exeDir := filepath.Dir(exePath)
	return filepath.Join(exeDir, "FCCData.json"), nil // CORRECTED FILENAME
}

func (a *App) setupMenu() *menu.Menu {
	appMenu := menu.NewMenu()

	// File menu
	fileMenu := appMenu.AddSubmenu("File")
	fileMenu.AddText("Import FCC Data", keys.CmdOrCtrl("i"), func(_ *menu.CallbackData) {
		go a.ImportFCCData()
	})
	fileMenu.AddText("Settings", keys.CmdOrCtrl("s"), func(_ *menu.CallbackData) {
		a.ShowSettingsDialog()
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("Exit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		a.Shutdown()
	})

	// View menu
	viewMenu := appMenu.AddSubmenu("View")
	viewMenu.AddText("Refresh", keys.CmdOrCtrl("r"), func(_ *menu.CallbackData) {
		// You can add refresh functionality here
		runtime.EventsEmit(a.ctx, "refresh")
	})

	return appMenu
}
