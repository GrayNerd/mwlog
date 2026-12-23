package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// windowGeometryFile stores the last saved size and position of each window,
// keyed by the window's Wails Name (main, settings, map, reports, export,
// fccimport, loggingimport, audioplayer). Entries for windows that are not
// open when saving are left untouched.
const windowGeometryFile = "WindowGeometry.json"

// WindowRect is a saved window's outer size and position.
type WindowRect struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	X      int `json:"x"`
	Y      int `json:"y"`
}

var windowGeometryMu sync.Mutex

func windowGeometryPath() (string, error) {
	return appDataPath(windowGeometryFile)
}

// loadWindowGeometry reads the geometry file; a missing or malformed file is
// treated as empty.
func loadWindowGeometry() (map[string]WindowRect, error) {
	path, err := windowGeometryPath()
	if err != nil {
		return map[string]WindowRect{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]WindowRect{}, nil
		}
		return map[string]WindowRect{}, err
	}
	geom := map[string]WindowRect{}
	if err := json.Unmarshal(data, &geom); err != nil {
		return map[string]WindowRect{}, nil
	}
	return geom, nil
}

// writeWindowGeometry writes the geometry file atomically.
func writeWindowGeometry(geom map[string]WindowRect) error {
	path, err := windowGeometryPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(geom, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// savedWindowGeometry returns the saved rectangle for the named window, if
// one exists.
func savedWindowGeometry(name string) (WindowRect, bool) {
	windowGeometryMu.Lock()
	defer windowGeometryMu.Unlock()
	geom, err := loadWindowGeometry()
	if err != nil {
		return WindowRect{}, false
	}
	rect, ok := geom[name]
	if !ok || rect.Width <= 0 || rect.Height <= 0 {
		return WindowRect{}, false
	}
	return rect, true
}

// applySavedWindowGeometry overrides opts with the saved size and position for
// the named window, when one exists; otherwise the defaults in opts are kept.
func applySavedWindowGeometry(name string, opts *application.WebviewWindowOptions) {
	if opts == nil {
		return
	}
	rect, ok := savedWindowGeometry(name)
	if !ok {
		return
	}
	opts.Width = rect.Width
	opts.Height = rect.Height
	opts.InitialPosition = application.WindowXY
	opts.X = rect.X
	opts.Y = rect.Y
}

// HasSavedWindowGeometry reports whether a saved geometry exists for the named
// window (used by the Settings window to skip its automatic content sizing).
func (a *App) HasSavedWindowGeometry(name string) bool {
	_, ok := savedWindowGeometry(name)
	return ok
}

// saveOpenWindowGeometry records the current size and position of every open
// window. Saved entries for windows that are not open stay as they were.
func saveOpenWindowGeometry() error {
	app := application.Get()
	if app == nil {
		return fmt.Errorf("application is not available")
	}
	captured := map[string]WindowRect{}
	for _, w := range app.Window.GetAll() {
		if w == nil {
			continue
		}
		name := strings.TrimSpace(w.Name())
		if name == "" {
			continue
		}
		width, height := w.Size()
		x, y := w.Position()
		if width <= 0 || height <= 0 {
			continue
		}
		captured[name] = WindowRect{Width: width, Height: height, X: x, Y: y}
	}
	if len(captured) == 0 {
		return fmt.Errorf("no open windows to save")
	}

	windowGeometryMu.Lock()
	defer windowGeometryMu.Unlock()
	geom, err := loadWindowGeometry()
	if err != nil {
		geom = map[string]WindowRect{}
	}
	for name, rect := range captured {
		geom[name] = rect
	}
	return writeWindowGeometry(geom)
}

// SaveWindowGeometryNow saves the size and position of all open windows. Bound
// to the Save Now button in Settings -> General -> Appearance.
func (a *App) SaveWindowGeometryNow() error {
	return saveOpenWindowGeometry()
}

// saveWindowGeometryOnExit saves the open windows' geometry when the user
// enabled Save Window Size/Position on Exit.
func (a *App) saveWindowGeometryOnExit() {
	if !a.currentSettings().SaveWindowGeometry {
		return
	}
	if err := saveOpenWindowGeometry(); err != nil {
		log.Printf("Window geometry: could not save on exit: %v", err)
	}
}
