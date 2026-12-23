package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// TestApplySavedWindowGeometry checks that saved size/position override the
// defaults, and that a window without saved geometry keeps its defaults.
func TestApplySavedWindowGeometry(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	opts := application.WebviewWindowOptions{
		Width:           1200,
		Height:          1000,
		InitialPosition: application.WindowCentered,
	}
	applySavedWindowGeometry("main", &opts)
	if opts.Width != 1200 || opts.Height != 1000 || opts.InitialPosition != application.WindowCentered {
		t.Errorf("no saved geometry should leave defaults, got %+v", opts)
	}

	geom := map[string]WindowRect{
		"main": {Width: 1500, Height: 900, X: 40, Y: 60},
		"map":  {Width: 800, Height: 600, X: -100, Y: 20},
	}
	if err := writeWindowGeometry(geom); err != nil {
		t.Fatalf("writeWindowGeometry returned an error: %v", err)
	}

	app := &App{}
	if !app.HasSavedWindowGeometry("main") {
		t.Error("expected main window to have saved geometry")
	}
	if app.HasSavedWindowGeometry("reports") {
		t.Error("did not expect reports window to have saved geometry")
	}

	applySavedWindowGeometry("main", &opts)
	if opts.Width != 1500 || opts.Height != 900 ||
		opts.InitialPosition != application.WindowXY || opts.X != 40 || opts.Y != 60 {
		t.Errorf("saved geometry not applied: %+v", opts)
	}

	// A different window keeps its own saved geometry.
	mapOpts := application.WebviewWindowOptions{Width: 1024, Height: 768}
	applySavedWindowGeometry("map", &mapOpts)
	if mapOpts.Width != 800 || mapOpts.Height != 600 || mapOpts.X != -100 || mapOpts.Y != 20 {
		t.Errorf("map saved geometry not applied: %+v", mapOpts)
	}
}
