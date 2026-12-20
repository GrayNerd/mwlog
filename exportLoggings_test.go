package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExportLoggingsFiltersByDateAndQuotes checks the CSV written for a date
// range: only matching loggings, oldest first, every field quoted and the
// chosen separator used.
func TestExportLoggingsFiltersByDateAndQuotes(t *testing.T) {
	db := openLoggingTestDB(t)
	if _, err := db.Exec(loggingTableSQL); err != nil {
		t.Fatalf("could not create the loggings table: %v", err)
	}
	app := &App{db: db}

	add := func(callSign, date string) {
		t.Helper()
		if err := app.AddLogging(
			callSign, "1000", "City", "", "", "", date, "1200", `note "quoted"`,
			"", "", "", "", "", "", "", 0, "", 0, 0, "", "", "", "", "",
			0, 0, 0, 0, 0, 0, "", "", "",
		); err != nil {
			t.Fatalf("AddLogging(%s) returned an error: %v", callSign, err)
		}
	}
	add("OLDER", "2026-01-01")
	add("INSIDE", "2026-02-01")
	add("NEWER", "2026-03-01")

	path := filepath.Join(t.TempDir(), "export.csv")
	count, err := app.ExportLoggings("2026-01-15", "2026-02-15", path, ";")
	if err != nil {
		t.Fatalf("ExportLoggings returned an error: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 logging in the range, got %d", count)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read the export: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(content), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected a header and one row, got %d lines", len(lines))
	}
	if !strings.HasPrefix(lines[0], `"Date";"Time";"Frequency";`) {
		t.Errorf("unexpected header: %s", lines[0])
	}
	if !strings.Contains(lines[1], `;"INSIDE";`) {
		t.Errorf("the row in the range is missing: %s", lines[1])
	}
	if strings.Contains(lines[1], "OLDER") || strings.Contains(lines[1], "NEWER") {
		t.Errorf("rows outside the range were exported: %s", lines[1])
	}
	if !strings.HasSuffix(lines[1], `;"note ""quoted"""`) {
		t.Errorf("quotes inside a value were not doubled: %s", lines[1])
	}
}

// TestExportLoggingsValidatesInput checks the guards for a missing file, an
// unknown separator and an inverted date range.
func TestExportLoggingsValidatesInput(t *testing.T) {
	db := openLoggingTestDB(t)
	if _, err := db.Exec(loggingTableSQL); err != nil {
		t.Fatalf("could not create the loggings table: %v", err)
	}
	app := &App{db: db}
	path := filepath.Join(t.TempDir(), "export.csv")

	if _, err := app.ExportLoggings("", "", "", ","); err == nil {
		t.Error("expected an error when no file is chosen")
	}
	if _, err := app.ExportLoggings("", "", path, ":"); err == nil {
		t.Error("expected an error for an unsupported separator")
	}
	if _, err := app.ExportLoggings("2026-02-01", "2026-01-01", path, ","); err == nil {
		t.Error("expected an error when the start date is after the end date")
	}
	if _, err := app.ExportLoggings("not-a-date", "", path, ","); err == nil {
		t.Error("expected an error for an invalid date")
	}
}
