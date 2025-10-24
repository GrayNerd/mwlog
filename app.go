package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// App struct
type App struct {
	ctx context.Context
	db  *sql.DB
}

type Reception struct {
	ID            int    `json:"id"`
	CallSign      string `json:"callSign"`
	Frequency     string `json:"frequency"`
	City          string `json:"city"`
	State         string `json:"state"`
	Country       string `json:"country"`
	DateHeard     string `json:"dateHeard"`      // YYYY-MM-DD
	TimeHeard     string `json:"timeHeard"`      // HHMM
	SignalStrength string `json:"signalStrength"`
	Notes         string `json:"notes"`
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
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
		// Some other error occurred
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
	CREATE TABLE IF NOT EXISTS receptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		call_sign TEXT NOT NULL,
		frequency TEXT NOT NULL,
		city TEXT,
		state TEXT,
		country TEXT,
		date_heard TEXT NOT NULL,
		time_heard TEXT NOT NULL,
		signal_strength TEXT,
		notes TEXT
	);`
	
	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(fmt.Sprintf("Failed to create table: %v", err))
	}
	
	// Log database status
	if dbExists {
		fmt.Printf("✅ Database opened successfully: %s\n", dbPath)
		
		// Verify table exists and count records
		var tableExists bool
		err = db.QueryRow(`
			SELECT EXISTS (
				SELECT 1 FROM sqlite_master 
				WHERE type='table' AND name='receptions'
			)
		`).Scan(&tableExists)
		
		if err != nil {
			fmt.Printf("⚠️  Warning: Could not verify table existence: %v\n", err)
		} else if tableExists {
			var count int
			err = db.QueryRow("SELECT COUNT(*) FROM receptions").Scan(&count)
			if err != nil {
				fmt.Printf("📊 Table 'receptions' exists\n")
			} else {
				fmt.Printf("📊 Table 'receptions' exists with %d records\n", count)
			}
		} else {
			fmt.Printf("⚠️  Warning: Table 'receptions' does not exist, creating...\n")
			_, err = db.Exec(createTableSQL)
			if err != nil {
				panic(fmt.Sprintf("Failed to create table: %v", err))
			}
			fmt.Printf("✅ Table 'receptions' created successfully\n")
		}
	} else {
		fmt.Printf("✅ New database created: %s\n", dbPath)
		fmt.Printf("✅ Table 'receptions' created successfully\n")
	}
}

// tableExists checks if the receptions table exists
func (a *App) tableExists() (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT 1 FROM sqlite_master 
			WHERE type='table' AND name='receptions'
		)
	`
	err := a.db.QueryRow(query).Scan(&exists)
	return exists, err
}

// GetAllReceptions returns all receptions from the database
func (a *App) GetAllReceptions() ([]Reception, error) {
	// First check if table exists
	tableExists, err := a.tableExists()
	if err != nil {
		return nil, fmt.Errorf("failed to check table existence: %v", err)
	}
	
	if !tableExists {
		// Table doesn't exist, return empty array
		return []Reception{}, nil
	}
	
	query := `SELECT id, call_sign, frequency, city, state, country, date_heard, time_heard, signal_strength, notes 
	          FROM receptions 
	          ORDER BY date_heard DESC, time_heard DESC`
	rows, err := a.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query receptions: %v", err)
	}
	defer rows.Close()

	var receptions []Reception
	for rows.Next() {
		var r Reception
		err := rows.Scan(&r.ID, &r.CallSign, &r.Frequency, &r.City, &r.State, &r.Country, &r.DateHeard, &r.TimeHeard, &r.SignalStrength, &r.Notes)
		if err != nil {
			return nil, fmt.Errorf("failed to scan reception row: %v", err)
		}
		receptions = append(receptions, r)
	}
	
	// Check for errors from iterating over rows
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %v", err)
	}
	
	return receptions, nil
}

// AddReception adds a new reception to the database
func (a *App) AddReception(callSign, frequency, city, state, country, dateHeard, timeHeard, signalStrength, notes string) error {
	// Force callsign to uppercase
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	
	// Check if table exists
	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}
	
	if !tableExists {
		return fmt.Errorf("receptions table does not exist")
	}
	
	query := `INSERT INTO receptions (call_sign, frequency, city, state, country, date_heard, time_heard, signal_strength, notes) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = a.db.Exec(query, callSign, frequency, city, state, country, dateHeard, timeHeard, signalStrength, notes)
	if err != nil {
		return fmt.Errorf("failed to insert reception: %v", err)
	}
	return nil
}

// UpdateReception updates an existing reception
func (a *App) UpdateReception(id int, callSign, frequency, city, state, country, dateHeard, timeHeard, signalStrength, notes string) error {
	// Force callsign to uppercase
	callSign = strings.ToUpper(strings.TrimSpace(callSign))
	
	// Check if table exists
	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}
	
	if !tableExists {
		return fmt.Errorf("receptions table does not exist")
	}
	
	query := `UPDATE receptions 
	          SET call_sign=?, frequency=?, city=?, state=?, country=?, date_heard=?, time_heard=?, signal_strength=?, notes=? 
	          WHERE id=?`
	result, err := a.db.Exec(query, callSign, frequency, city, state, country, dateHeard, timeHeard, signalStrength, notes, id)
	if err != nil {
		return fmt.Errorf("failed to update reception: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("no reception found with ID %d", id)
	}
	
	return nil
}

// DeleteReception deletes a reception by ID
func (a *App) DeleteReception(id int) error {
	// Check if table exists
	tableExists, err := a.tableExists()
	if err != nil {
		return fmt.Errorf("failed to check table existence: %v", err)
	}
	
	if !tableExists {
		return fmt.Errorf("receptions table does not exist")
	}
	
	query := `DELETE FROM receptions WHERE id=?`
	result, err := a.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete reception: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("no reception found with ID %d", id)
	}
	
	return nil
}

// GetCurrentDateTime returns the current UTC date and time in the format needed for the form
func (a *App) GetCurrentDateTime() string {
	now := time.Now().UTC()
	
	// Format date as YYYY-MM-DD for the date input field
	datePart := now.Format("2006-01-02")
	
	// Format time as HHMM for the time input field (24-hour format, no colon)
	timePart := now.Format("1504")
	
	// Return as a string that can be parsed by the frontend
	// Format: "YYYY-MM-DD,HHMM"
	return fmt.Sprintf("%s,%s", datePart, timePart)
}