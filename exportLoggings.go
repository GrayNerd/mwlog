package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// validExportSeparators are the CSV delimiters the export dialog offers.
var validExportSeparators = map[string]bool{
	",":  true,
	";":  true,
	"\t": true,
	"|":  true,
}

// loggingExportHeader names the exported CSV columns in the same vocabulary
// the logging import mapping recognises, so an export can be re-imported.
var loggingExportHeader = []string{
	"Date", "Time", "Frequency", "Call Sign", "City", "State", "Country",
	"Power", "Latitude", "Longitude", "Distance", "Bearing", "Sunrise",
	"Sunset", "QSL Info", "QSL Sent", "QSL Sent Date", "QSL Paper",
	"QSL Email", "Date Rcvd", "Extra 1", "Extra 2", "Extra 3", "Extra 4",
	"Report 1", "Report 2", "Report 3", "Report 4", "Report 5", "Report 6",
	"Location", "Receiver", "Antenna", "Notes",
}

// ChooseExportFile asks for the file to export to: an existing file may be
// overwritten or a new name typed. It returns "" when the user cancels.
func (a *App) ChooseExportFile() (string, error) {
	return chooseSaveFile("Export Loggings", "loggings.csv", a.currentSettings().ExportCSVLocation, true, []fileDialogFilter{
		{name: "CSV files", patterns: []string{"*.csv"}},
		{name: "All files", patterns: []string{"*"}},
	})
}

// ExportLoggings writes the loggings heard between fromDate and toDate
// (inclusive ISO dates; empty means unbounded) to path as CSV. Every field is
// quoted and the chosen separator is used. It returns the number of rows
// written.
func (a *App) ExportLoggings(fromDate, toDate, path, separator string) (int, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return 0, fmt.Errorf("choose a file to export to")
	}
	if !validExportSeparators[separator] {
		return 0, fmt.Errorf("unsupported CSV separator")
	}

	from, err := parseExportDate("start", fromDate)
	if err != nil {
		return 0, err
	}
	to, err := parseExportDate("end", toDate)
	if err != nil {
		return 0, err
	}
	if from != "" && to != "" && from > to {
		return 0, fmt.Errorf("the start date is after the end date")
	}

	loggings, err := a.GetAllLoggings()
	if err != nil {
		return 0, err
	}

	zone := a.currentSettings().TimeZone
	selected := make([]Logging, 0, len(loggings))
	for _, l := range loggings {
		// The dialog's dates are wall-clock in the selected zone; compare
		// against each logging's converted local date (DST-aware).
		localDate, _ := utcToZoneDateTime(l.DateHeard, l.TimeHeard, zone)
		if from != "" && localDate < from {
			continue
		}
		if to != "" && localDate > to {
			continue
		}
		selected = append(selected, l)
	}
	// The list comes newest-first; an export reads better oldest-first.
	sort.SliceStable(selected, func(i, j int) bool {
		if selected[i].DateHeard != selected[j].DateHeard {
			return selected[i].DateHeard < selected[j].DateHeard
		}
		return selected[i].TimeHeard < selected[j].TimeHeard
	})

	var b strings.Builder
	writeExportRow(&b, separator, loggingExportHeader)
	for _, l := range selected {
		writeExportRow(&b, separator, loggingExportRow(l))
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return 0, fmt.Errorf("could not write the export file: %w", err)
	}
	return len(selected), nil
}

// parseExportDate validates an optional ISO date from the export dialog.
func parseExportDate(name, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return "", fmt.Errorf("the %s date is not valid", name)
	}
	return value, nil
}

// loggingExportRow returns every exported value for one logging, in the order
// of loggingExportHeader.
func loggingExportRow(l Logging) []string {
	return []string{
		l.DateHeard, l.TimeHeard, l.Frequency, l.CallSign, l.City, l.State,
		l.Country, l.Power, l.Latitude, l.Longitude, l.Distance, l.Bearing,
		l.Sunrise, l.Sunset, l.QSLInfo, strconv.Itoa(l.QSLSent), l.QSLSentDate,
		strconv.Itoa(l.QSLPaper), strconv.Itoa(l.QSLEmail), l.DateRcvd,
		l.Extra1, l.Extra2, l.Extra3, l.Extra4,
		strconv.Itoa(l.Report1), strconv.Itoa(l.Report2), strconv.Itoa(l.Report3),
		strconv.Itoa(l.Report4), strconv.Itoa(l.Report5), strconv.Itoa(l.Report6),
		l.Location, l.Receiver, l.Antenna, l.Notes,
	}
}

// writeExportRow appends one CSV line with every field quoted, doubling any
// quote inside a value.
func writeExportRow(b *strings.Builder, separator string, values []string) {
	for i, value := range values {
		if i > 0 {
			b.WriteString(separator)
		}
		b.WriteByte('"')
		b.WriteString(strings.ReplaceAll(value, `"`, `""`))
		b.WriteByte('"')
	}
	b.WriteByte('\n')
}
