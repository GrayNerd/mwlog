package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoggingListLayoutRoundTrip checks that column order and widths survive
// saving and reading, with malformed duplicates and negative widths repaired.
func TestLoggingListLayoutRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	app := &App{}

	initial, err := app.GetLoggingListLayout()
	if err != nil {
		t.Fatalf("GetLoggingListLayout on empty data dir returned an error: %v", err)
	}
	if len(initial.Columns) != 0 {
		t.Errorf("initial layout = %v, want no columns", initial.Columns)
	}
	if len(initial.Sorters) != 0 {
		t.Errorf("initial sorters = %v, want none", initial.Sorters)
	}

	layout := LoggingListLayout{Columns: []LoggingListColumn{
		{Field: "callSign", Width: 150},
		{Field: " dateHeard ", Width: 110},
		{Field: "", Width: 80},
		{Field: "callSign", Width: 999},
		{Field: "notes", Width: -5},
	},
		Sorters: []TableSort{
			{Field: " dateHeard ", Dir: "DESC"},
			{Field: "", Dir: "asc"},
			{Field: "dateHeard", Dir: "asc"},
			{Field: "callSign", Dir: "sideways"},
			{Field: "city", Dir: "asc"},
		},
	}
	if err := app.SaveLoggingListLayout(layout); err != nil {
		t.Fatalf("SaveLoggingListLayout returned an error: %v", err)
	}

	got, err := app.GetLoggingListLayout()
	if err != nil {
		t.Fatalf("GetLoggingListLayout returned an error: %v", err)
	}
	want := []LoggingListColumn{
		{Field: "callSign", Width: 150},
		{Field: "dateHeard", Width: 110},
		{Field: "notes", Width: 0},
	}
	if len(got.Columns) != len(want) {
		t.Fatalf("layout columns = %v, want %v", got.Columns, want)
	}
	for i := range want {
		if got.Columns[i] != want[i] {
			t.Errorf("column %d = %+v, want %+v", i, got.Columns[i], want[i])
		}
	}

	wantSorters := []TableSort{{Field: "dateHeard", Dir: "desc"}, {Field: "city", Dir: "asc"}}
	if len(got.Sorters) != len(wantSorters) {
		t.Fatalf("layout sorters = %v, want %v", got.Sorters, wantSorters)
	}
	for i := range wantSorters {
		if got.Sorters[i] != wantSorters[i] {
			t.Errorf("sorter %d = %+v, want %+v", i, got.Sorters[i], wantSorters[i])
		}
	}

	// The layout is stored beside the other per-user data files.
	path, err := appDataPath(loggingListLayoutFile)
	if err != nil {
		t.Fatalf("appDataPath returned an error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("saved layout file %s is missing: %v", path, err)
	}

	// A malformed file reads as an empty layout instead of breaking startup.
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "LoggingListLayout.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatalf("could not write malformed layout: %v", err)
	}
	if got, err := app.GetLoggingListLayout(); err != nil || len(got.Columns) != 0 || len(got.Sorters) != 0 {
		t.Errorf("malformed layout = %v, %v; want empty layout", got, err)
	}
}
