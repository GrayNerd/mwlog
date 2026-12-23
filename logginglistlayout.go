package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// loggingListLayoutFile stores the logging list's persisted column order and
// widths. It is runtime layout state (like WindowGeometry.json) rather than a
// preference, so it lives outside settings.json and survives restarts.
const loggingListLayoutFile = "LoggingListLayout.json"

// LoggingListColumn is one column in the persisted logging list layout.
type LoggingListColumn struct {
	Field string `json:"field"`
	Width int    `json:"width"`
}

// LoggingListLayout is the saved order and widths of the logging list
// columns, plus the persisted sort order. Columns are ordered left to right;
// Width is in pixels and 0 means no width was saved for that field. Sorters
// keep Tabulator's sort priority order.
type LoggingListLayout struct {
	Columns []LoggingListColumn `json:"columns"`
	Sorters []TableSort         `json:"sorters"`
}

var loggingListLayoutMu sync.Mutex

func loggingListLayoutPath() (string, error) {
	return appDataPath(loggingListLayoutFile)
}

// normalizeLoggingListLayout trims field names, drops empty or duplicate
// entries, and keeps widths non-negative so a malformed file or request cannot
// produce an unusable layout.
func normalizeLoggingListLayout(layout LoggingListLayout) LoggingListLayout {
	out := LoggingListLayout{
		Columns: make([]LoggingListColumn, 0, len(layout.Columns)),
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
		out.Columns = append(out.Columns, LoggingListColumn{Field: field, Width: width})
	}
	return out
}

func readLoggingListLayout() (LoggingListLayout, error) {
	path, err := loggingListLayoutPath()
	if err != nil {
		return LoggingListLayout{Columns: []LoggingListColumn{}, Sorters: []TableSort{}}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return LoggingListLayout{Columns: []LoggingListColumn{}, Sorters: []TableSort{}}, nil
		}
		return LoggingListLayout{Columns: []LoggingListColumn{}, Sorters: []TableSort{}}, err
	}
	var layout LoggingListLayout
	if err := json.Unmarshal(data, &layout); err != nil {
		return LoggingListLayout{Columns: []LoggingListColumn{}, Sorters: []TableSort{}}, nil
	}
	return normalizeLoggingListLayout(layout), nil
}

func writeLoggingListLayout(layout LoggingListLayout) error {
	path, err := loggingListLayoutPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(normalizeLoggingListLayout(layout), "", "  ")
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

// GetLoggingListLayout returns the persisted logging list column order and
// widths. It is empty until a Persistent layout has been saved.
func (a *App) GetLoggingListLayout() (LoggingListLayout, error) {
	loggingListLayoutMu.Lock()
	defer loggingListLayoutMu.Unlock()
	return readLoggingListLayout()
}

// SaveLoggingListLayout records the logging list column order and widths so a
// Persistent layout (and any reordering) survives a restart.
func (a *App) SaveLoggingListLayout(layout LoggingListLayout) error {
	loggingListLayoutMu.Lock()
	defer loggingListLayoutMu.Unlock()
	return writeLoggingListLayout(layout)
}
