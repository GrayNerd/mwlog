package main

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// logbookFieldLabels maps custom Extra and Report labels to their columns so
// Logbook formats can use either the label or a database column name.
func logbookFieldLabels(s Settings) map[string]string {
	labels := extraFieldLabels(s)
	reportLabels := []string{s.Report1, s.Report2, s.Report3, s.Report4, s.Report5, s.Report6}
	for i, label := range reportLabels {
		key := strings.ToLower(strings.TrimSpace(label))
		if key == "" {
			continue
		}
		if _, exists := labels[key]; !exists {
			labels[key] = fmt.Sprintf("report%d", i+1)
		}
	}
	return labels
}

// GenerateLogbookReport formats the selected logging IDs using the named
// Logbook format from Settings → Logbook. IDs are rendered in the supplied
// order (the Logbook table's current sort order); the format's field order
// does not affect row ordering. Dates and times are shown in the global
// Settings time zone, matching the Logbook table.
func (a *App) GenerateLogbookReport(formatName string, rowIDs []int) (*Report, error) {
	s := a.currentSettings()
	formatName = strings.TrimSpace(formatName)
	if formatName == "" {
		return nil, fmt.Errorf("no Logbook format is selected")
	}

	var format string
	found := false
	for _, f := range s.LogbookFormats {
		if strings.TrimSpace(f.Name) == formatName {
			format = f.Format
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("Logbook format %q was not found in Settings", formatName)
	}
	if strings.TrimSpace(format) == "" {
		return nil, fmt.Errorf("Logbook format %q is empty", formatName)
	}

	labels := logbookFieldLabels(s)
	if err := validateReportPlaceholders(format, labels, false, false); err != nil {
		return nil, err
	}

	loggings, err := a.GetAllLoggings()
	if err != nil {
		return nil, err
	}
	zone := s.TimeZone
	if zone == "" {
		zone = TimeZoneUTC
	}
	byID := make(map[int]Logging, len(loggings))
	for _, l := range loggings {
		l.DateHeard, l.TimeHeard = utcToZoneDateTime(l.DateHeard, l.TimeHeard, zone)
		byID[l.ID] = l
	}

	selected := make([]Logging, 0, len(rowIDs))
	for _, id := range rowIDs {
		if l, ok := byID[id]; ok {
			selected = append(selected, l)
		}
	}

	items := renderReportRows(format, selected, "", labels)
	return &Report{
		FormatName: formatName,
		Format:     format,
		Items:      items,
	}, nil
}

// PrintLogbook sends the open Logbook window to the printer through the
// platform's print dialog.
func (a *App) PrintLogbook() error {
	app := application.Get()
	if app == nil {
		return fmt.Errorf("printing is not available")
	}
	w, exists := app.Window.GetByName("logbook")
	if !exists {
		return fmt.Errorf("the Logbook window is not open")
	}
	return w.Print()
}

// EditLoggingInMainWindow loads logging into the main window's logging form
// for editing and brings that window to the foreground.
func (a *App) EditLoggingInMainWindow(logging Logging) error {
	app := application.Get()
	if app == nil {
		return fmt.Errorf("the main window is not available")
	}
	mainWindow, exists := app.Window.GetByName("main")
	if !exists {
		return fmt.Errorf("the main window is not open")
	}
	emitEvent("editLogging", logging)
	if mainWindow.IsMinimised() {
		mainWindow.Restore()
	}
	mainWindow.Show()
	mainWindow.Focus()
	return nil
}
