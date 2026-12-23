package main

import (
	"strings"
	"testing"
)

// TestGenerateLogbookReportFormatsAndPreservesOrder checks that Logbook
// formats use | columns, support fields and custom labels, and keep the exact
// row order supplied by the caller (the tabulator's order).
func TestGenerateLogbookReportFormatsAndPreservesOrder(t *testing.T) {
	app := newReportTestApp(t, Settings{
		TimeZone: TimeZoneCentral,
		Extra1:   "Exact Freq",
		Report1:  "IRCA-Dom",
		LogbookFormats: []ReportFormat{
			{
				Name:   "Logbook Standard",
				Format: `{CallSign}|{Frequency}|{DD/MM/YYYY}|{Time}|{Exact Freq}|{IRCA-Dom}|{QSLAttach}`,
			},
		},
	})
	addReportLogging(t, app, "AAA", "2027-01-01", "0420", [6]int{1, 0, 0, 0, 0, 0})
	addReportLogging(t, app, "BBB", "2026-12-22", "1400", [6]int{1, 0, 0, 0, 0, 0})
	if _, err := app.db.Exec(
		`UPDATE loggings SET frequency='770', extra1='770.001', qsl_attach=x'01' WHERE call_sign='AAA'`,
	); err != nil {
		t.Fatalf("could not update AAA: %v", err)
	}
	if _, err := app.db.Exec(
		`UPDATE loggings SET frequency='880', extra1='880.5' WHERE call_sign='BBB'`,
	); err != nil {
		t.Fatalf("could not update BBB: %v", err)
	}

	loggings, err := app.GetAllLoggings()
	if err != nil {
		t.Fatalf("GetAllLoggings returned an error: %v", err)
	}
	ids := map[string]int{}
	for _, l := range loggings {
		ids[l.CallSign] = l.ID
	}

	// Reverse the natural date order to prove the format's field order does
	// not reorder the rows; the supplied id order is preserved.
	report, err := app.GenerateLogbookReport("Logbook Standard", []int{ids["BBB"], ids["AAA"]})
	if err != nil {
		t.Fatalf("GenerateLogbookReport returned an error: %v", err)
	}
	want := []ReportRow{
		{Columns: []string{"BBB", "880", "22/12/2026", "0800", "880.5", "1", ""}},
		{Columns: []string{"AAA", "770", "31/12/2026", "2220", "770.001", "1", "1"}},
	}
	if len(report.Items) != len(want) {
		t.Fatalf("got %d rows %v, want %v", len(report.Items), report.Items, want)
	}
	for i := range want {
		if !equalStrings(report.Items[i].Columns, want[i].Columns) {
			t.Errorf("row %d = %v, want %v", i, report.Items[i].Columns, want[i].Columns)
		}
	}
}

// TestGenerateLogbookReportRejectsUnavailableFields checks that ID and credit
// are not accepted in Logbook formats and unknown fields are rejected.
func TestGenerateLogbookReportRejectsUnavailableFields(t *testing.T) {
	app := newReportTestApp(t, Settings{
		LogbookFormats: []ReportFormat{
			{Name: "ID", Format: `{id}`},
			{Name: "Credit", Format: `{credit}`},
			{Name: "Unknown", Format: `{not_a_field}`},
		},
	})
	for _, format := range []string{"ID", "Credit", "Unknown"} {
		if _, err := app.GenerateLogbookReport(format, []int{1}); err == nil ||
			!strings.Contains(err.Error(), "unknown field") {
			t.Errorf("GenerateLogbookReport(%q) error = %v, want unknown field", format, err)
		}
	}
	if _, err := app.GenerateLogbookReport("Missing", []int{1}); err == nil {
		t.Error("expected an error for a missing Logbook format")
	}
	if _, err := app.GenerateLogbookReport("", []int{1}); err == nil {
		t.Error("expected an error when no Logbook format is selected")
	}
}

// TestFormatSeparatorNormalization checks that legacy \c and tab column
// markers are migrated to the canonical | separator in settings.
func TestFormatSeparatorNormalization(t *testing.T) {
	settings := Settings{
		Formats: []ReportFormat{
			{Name: "Old report", Format: `{CallSign}\c{Frequency}`},
		},
		LogbookFormats: []ReportFormat{
			{Name: "Old logbook", Format: "{CallSign}\t{Frequency}"},
		},
	}.normalized()
	if settings.Formats[0].Format != `{CallSign}|{Frequency}` {
		t.Errorf("report format = %q, want pipe separator", settings.Formats[0].Format)
	}
	if settings.LogbookFormats[0].Format != `{CallSign}|{Frequency}` {
		t.Errorf("logbook format = %q, want pipe separator", settings.LogbookFormats[0].Format)
	}
}
