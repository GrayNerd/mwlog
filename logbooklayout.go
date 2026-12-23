package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// logbookLayoutFile stores the logbook's persisted column order and
// widths. It is runtime layout state (like WindowGeometry.json) rather than a
// preference, so it lives outside settings.json and survives restarts.
const logbookLayoutFile = "LogbookLayout.json"

// LogbookColumn is one column in the persisted logbook layout.
type LogbookColumn struct {
	Field  string `json:"field"`
	Width  int    `json:"width"`
	Hidden bool   `json:"hidden"`
}

// LogbookLayout is the saved order, widths and visibility of the logbook
// columns, plus the persisted sort order. Columns are ordered left to right;
// Width is in pixels and 0 means no width was saved for that field. Sorters
// keep Tabulator's sort priority order.
type LogbookLayout struct {
	Columns []LogbookColumn `json:"columns"`
	Sorters []TableSort     `json:"sorters"`
}

var logbookLayoutMu sync.Mutex

func logbookLayoutPath() (string, error) {
	return appDataPath(logbookLayoutFile)
}

// normalizeLogbookLayout trims field names, drops empty or duplicate
// entries, and keeps widths non-negative so a malformed file or request cannot
// produce an unusable layout.
func normalizeLogbookLayout(layout LogbookLayout) LogbookLayout {
	out := LogbookLayout{
		Columns: make([]LogbookColumn, 0, len(layout.Columns)),
		Sorters: normalizeTableSorts(layout.Sorters),
	}
	seen := make(map[string]bool, len(layout.Columns))
	for _, column := range layout.Columns {
		field := strings.TrimSpace(column.Field)
		if field == "" || seen[field] {
			continue
		}
		seen[field] = true
		width := column.Width
		if width < 0 {
			width = 0
		}
		out.Columns = append(out.Columns, LogbookColumn{
			Field:  field,
			Width:  width,
			Hidden: column.Hidden,
		})
	}
	return out
}

func readLogbookLayout() (LogbookLayout, error) {
	path, err := logbookLayoutPath()
	if err != nil {
		return LogbookLayout{Columns: []LogbookColumn{}, Sorters: []TableSort{}}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return LogbookLayout{Columns: []LogbookColumn{}, Sorters: []TableSort{}}, nil
		}
		return LogbookLayout{Columns: []LogbookColumn{}, Sorters: []TableSort{}}, err
	}
	var layout LogbookLayout
	if err := json.Unmarshal(data, &layout); err != nil {
		return LogbookLayout{Columns: []LogbookColumn{}, Sorters: []TableSort{}}, nil
	}
	return normalizeLogbookLayout(layout), nil
}

func writeLogbookLayout(layout LogbookLayout) error {
	path, err := logbookLayoutPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(normalizeLogbookLayout(layout), "", "  ")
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

// GetLogbookLayout returns the persisted logbook column order and
// widths. It is empty until a Persistent layout has been saved.
func (a *App) GetLogbookLayout() (LogbookLayout, error) {
	logbookLayoutMu.Lock()
	defer logbookLayoutMu.Unlock()
	return readLogbookLayout()
}

// SaveLogbookLayout records the logbook column order and widths so a
// Persistent layout (and any reordering) survives a restart.
func (a *App) SaveLogbookLayout(layout LogbookLayout) error {
	logbookLayoutMu.Lock()
	defer logbookLayoutMu.Unlock()
	return writeLogbookLayout(layout)
}
