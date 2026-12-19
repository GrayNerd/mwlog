package main

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// openLoggingTestDB returns an in-memory database for the loggings tests.
func openLoggingTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("could not open the test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// TestEnsureReportColumns checks that report5/report6 are added to a loggings
// table that predates them, that existing rows keep their values, and that a
// second run is a no-op.
func TestEnsureReportColumns(t *testing.T) {
	db := openLoggingTestDB(t)

	if _, err := db.Exec(`CREATE TABLE loggings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		call_sign TEXT NOT NULL,
		frequency TEXT NOT NULL,
		report1 INTEGER DEFAULT 0,
		report4 INTEGER DEFAULT 0
	)`); err != nil {
		t.Fatalf("could not create the old loggings table: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO loggings (call_sign, frequency, report1, report4) VALUES ('TEST', '1000', 1, 1)",
	); err != nil {
		t.Fatalf("could not insert a row: %v", err)
	}

	if err := ensureReportColumns(db); err != nil {
		t.Fatalf("ensureReportColumns returned an error: %v", err)
	}
	// Running it again must not fail on the columns it just added.
	if err := ensureReportColumns(db); err != nil {
		t.Fatalf("second ensureReportColumns returned an error: %v", err)
	}

	var report1, report4, report5, report6 int
	if err := db.QueryRow(
		"SELECT report1, report4, report5, report6 FROM loggings WHERE call_sign='TEST'",
	).Scan(&report1, &report4, &report5, &report6); err != nil {
		t.Fatalf("could not read the report columns: %v", err)
	}
	if report1 != 1 || report4 != 1 {
		t.Errorf("existing report values changed: report1=%d report4=%d", report1, report4)
	}
	if report5 != 0 || report6 != 0 {
		t.Errorf("expected the new columns to default to 0, got %d and %d", report5, report6)
	}
}

// TestLoggingReportRoundTrip checks that all six report flags survive being
// stored and read back.
func TestLoggingReportRoundTrip(t *testing.T) {
	db := openLoggingTestDB(t)
	if _, err := db.Exec(loggingTableSQL); err != nil {
		t.Fatalf("could not create the loggings table: %v", err)
	}
	app := &App{db: db}

	err := app.AddLogging(
		"TEST", "1000", "", "", "", "", "2026-01-01", "1200", "", "", "", "", "", "", "", "",
		0, "", 0, 0, "", "", "", "", "", 1, 0, 1, 0, 1, 0, "", "", "",
	)
	if err != nil {
		t.Fatalf("AddLogging returned an error: %v", err)
	}

	loggings, err := app.GetAllLoggings()
	if err != nil {
		t.Fatalf("GetAllLoggings returned an error: %v", err)
	}
	if len(loggings) != 1 {
		t.Fatalf("expected one logging, got %d", len(loggings))
	}

	got := loggings[0]
	want := [6]int{1, 0, 1, 0, 1, 0}
	have := [6]int{got.Report1, got.Report2, got.Report3, got.Report4, got.Report5, got.Report6}
	if have != want {
		t.Errorf("report flags did not round-trip: got %v, want %v", have, want)
	}
}

// TestFCCListSourceRoundTrip checks that the selected station list survives
// being written and read back, and that the default is the FCC list.
func TestFCCListSourceRoundTrip(t *testing.T) {
	app := &App{}

	if err := app.SetFCCListSource("hybrid"); err != nil {
		t.Fatalf("SetFCCListSource returned an error: %v", err)
	}

	got, err := app.GetFCCListSource()
	if err != nil {
		t.Fatalf("GetFCCListSource returned an error: %v", err)
	}
	if got != "hybrid" {
		t.Errorf("expected hybrid, got %q", got)
	}

	if err := app.SetFCCListSource("nonsense"); err == nil {
		t.Errorf("expected an invalid source to be rejected")
	}

	// Leave the shared development data directory on the default selection.
	if err := app.SetFCCListSource("fcc"); err != nil {
		t.Fatalf("could not reset the FCC list source: %v", err)
	}
}

// TestFCCListSourceFirstRun checks that a fresh installation (no saved source
// file) starts on the FCC list and that startup recreates the default file.
func TestFCCListSourceFirstRun(t *testing.T) {
	path, err := appDataPath(fccListSourceFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	app := &App{}
	got, err := app.GetFCCListSource()
	if err != nil {
		t.Fatalf("GetFCCListSource returned an error: %v", err)
	}
	if got != defaultFCCListSource {
		t.Errorf("expected %q on first run, got %q", defaultFCCListSource, got)
	}

	ensureFCCListSource()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("ensureFCCListSource did not create the default file: %v", err)
	}

	got, err = app.GetFCCListSource()
	if err != nil {
		t.Fatalf("GetFCCListSource returned an error after ensure: %v", err)
	}
	if got != defaultFCCListSource {
		t.Errorf("expected %q after ensure, got %q", defaultFCCListSource, got)
	}
}
