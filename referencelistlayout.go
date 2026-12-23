package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// referenceListLayoutFile stores the reference list's persisted column order and
// widths. It is runtime layout state (like WindowGeometry.json) rather than a
// preference, so it lives outside settings.json and survives restarts.
const referenceListLayoutFile = "ReferenceListLayout.json"

// ReferenceListColumn is one column in the persisted reference list layout.
type ReferenceListColumn struct {
	Field string `json:"field"`
	Width int    `json:"width"`
}

// ReferenceListLayout is the saved order and widths of the reference list
// columns, plus the persisted sort order. Columns are ordered left to right;
// Width is in pixels and 0 means no width was saved for that field. Sorters
// keep Tabulator's sort priority order.
type ReferenceListLayout struct {
	Columns []ReferenceListColumn `json:"columns"`
	Sorters []TableSort           `json:"sorters"`
}

var referenceListLayoutMu sync.Mutex

func referenceListLayoutPath() (string, error) {
	return appDataPath(referenceListLayoutFile)
}

// normalizeReferenceListLayout trims field names, drops empty or duplicate
// entries, and keeps widths non-negative so a malformed file or request cannot
// produce an unusable layout.
func normalizeReferenceListLayout(layout ReferenceListLayout) ReferenceListLayout {
	out := ReferenceListLayout{
		Columns: make([]ReferenceListColumn, 0, len(layout.Columns)),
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
		out.Columns = append(out.Columns, ReferenceListColumn{Field: field, Width: width})
	}
	return out
}

func readReferenceListLayout() (ReferenceListLayout, error) {
	path, err := referenceListLayoutPath()
	if err != nil {
		return ReferenceListLayout{Columns: []ReferenceListColumn{}, Sorters: []TableSort{}}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ReferenceListLayout{Columns: []ReferenceListColumn{}, Sorters: []TableSort{}}, nil
		}
		return ReferenceListLayout{Columns: []ReferenceListColumn{}, Sorters: []TableSort{}}, err
	}
	var layout ReferenceListLayout
	if err := json.Unmarshal(data, &layout); err != nil {
		return ReferenceListLayout{Columns: []ReferenceListColumn{}, Sorters: []TableSort{}}, nil
	}
	return normalizeReferenceListLayout(layout), nil
}

func writeReferenceListLayout(layout ReferenceListLayout) error {
	path, err := referenceListLayoutPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(normalizeReferenceListLayout(layout), "", "  ")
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

// GetReferenceListLayout returns the persisted reference list column order and
// widths. It is empty until a Persistent layout has been saved.
func (a *App) GetReferenceListLayout() (ReferenceListLayout, error) {
	referenceListLayoutMu.Lock()
	defer referenceListLayoutMu.Unlock()
	return readReferenceListLayout()
}

// SaveReferenceListLayout records the reference list column order and widths so a
// Persistent layout (and any reordering) survives a restart.
func (a *App) SaveReferenceListLayout(layout ReferenceListLayout) error {
	referenceListLayoutMu.Lock()
	defer referenceListLayoutMu.Unlock()
	return writeReferenceListLayout(layout)
}
