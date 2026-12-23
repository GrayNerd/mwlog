package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newReportTestApp returns an App backed by an in-memory loggings database
// with the given reporting settings already in force.
func newReportTestApp(t *testing.T, settings Settings) *App {
	t.Helper()
	db := openLoggingTestDB(t)
	if _, err := db.Exec(loggingTableSQL); err != nil {
		t.Fatalf("could not create the loggings table: %v", err)
	}
	app := &App{db: db, settings: settings.normalized()}
	return app
}

// addReportLogging inserts a logging with the given report flags.
func addReportLogging(t *testing.T, app *App, callSign, date, time string, reports [6]int) {
	t.Helper()
	if err := app.AddLogging(
		callSign, "1000", "City", "", "", "", date, time, "",
		"", "", "", "", "", "", "", 0, "", 0, 0, "", "", "", "", "",
		reports[0], reports[1], reports[2], reports[3], reports[4], reports[5],
		"", "", "",
	); err != nil {
		t.Fatalf("AddLogging(%s) returned an error: %v", callSign, err)
	}
}

// TestGenerateReportRendersFieldsAndCredit checks the generated lines: only
// loggings with the organization's report checkbox ticked, only inside the
// date range, ordered by the first placeholder, with {field} values and the
// organization's {credit} substituted.
func TestGenerateReportRendersFieldsAndCredit(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1: "Club A",
		Report2: "Club B",
		Credit1: "Credit One",
		Credit2: "Credit Two",
		Formats: []ReportFormat{
			{Name: "Standard", Format: "{call_sign} {frequency} kHz {date_heard} / {credit}"},
			{Name: "Credit First", Format: "{credit}: {call_sign}"},
		},
		Format1: "Standard",
		Format2: "Credit First",
	})

	addReportLogging(t, app, "ZZZ", "2026-02-01", "1200", [6]int{0, 1, 0, 0, 0, 0})
	addReportLogging(t, app, "AAA", "2026-01-15", "0900", [6]int{1, 0, 0, 0, 0, 0})
	addReportLogging(t, app, "MMM", "2026-01-20", "1000", [6]int{1, 0, 0, 0, 0, 0})
	addReportLogging(t, app, "OUT", "2025-12-31", "1000", [6]int{1, 0, 0, 0, 0, 0})

	report, err := app.GenerateReport(1, "2026-01-01", "2026-12-31")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	want := []ReportRow{
		{Columns: []string{"AAA", "1000 kHz 2026-01-15 / Credit One"}},
		{Columns: []string{"MMM", "1000 kHz 2026-01-20 / Credit One"}},
	}
	if len(report.Items) != len(want) {
		t.Fatalf("got %d items %v, want %d %v", len(report.Items), report.Items, len(want), want)
	}
	for i := range want {
		if !equalStrings(report.Items[i].Columns, want[i].Columns) {
			t.Errorf("item %d = %v, want %v", i, report.Items[i].Columns, want[i].Columns)
		}
	}

	// The second organization uses its own credit and checkbox flag.
	report2, err := app.GenerateReport(2, "", "")
	if err != nil {
		t.Fatalf("GenerateReport(2) returned an error: %v", err)
	}
	if len(report2.Items) != 1 ||
		!equalStrings(report2.Items[0].Columns, []string{"Credit Two", ": ZZZ"}) {
		t.Errorf("organization 2 report = %v, want [[Credit Two : ZZZ]]", report2.Items)
	}
}

// TestGenerateReportTabColumns checks that literal \c column markers in a
// format split the row into columns.
func TestGenerateReportTabColumns(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1: "Club A",
		Credit1: "KWB-SK",
		Formats: []ReportFormat{
			{
				Name:   "Tabbed",
				Format: `{frequency}\c{call_sign}\c{date_heard} {city} ({credit})`,
			},
			{
				Name:   "RealTab",
				Format: `{frequency}\c{call_sign}`,
			},
		},
		Format1: "Tabbed",
	})
	addReportLogging(t, app, "CHQR", "2027-01-01", "0420", [6]int{1, 0, 0, 0, 0, 0})
	// Give the row a frequency other than the default so the column is clear.
	if _, err := app.db.Exec("UPDATE loggings SET frequency='770' WHERE call_sign='CHQR'"); err != nil {
		t.Fatalf("could not set frequency: %v", err)
	}

	report, err := app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	want := []string{"770", "CHQR", "2027-01-01 City (KWB-SK)"}
	if len(report.Items) != 1 || !equalStrings(report.Items[0].Columns, want) {
		t.Errorf("tabbed report = %v, want one row with %v", report.Items, want)
	}

	app.settings.Format1 = "RealTab"
	report, err = app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport(RealTab) returned an error: %v", err)
	}
	if len(report.Items) != 1 || !equalStrings(report.Items[0].Columns, []string{"770", "CHQR"}) {
		t.Errorf("real-tab report = %v, want one row with [770 CHQR]", report.Items)
	}
}

// TestGenerateReportDatePatterns checks that a {date format} placeholder in
// place of date_heard formats that logging's stored date.
func TestGenerateReportDatePatterns(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1: "Club A",
		Credit1: "KWB-SK",
		Formats: []ReportFormat{
			{
				Name:   "Dates",
				Format: `{call_sign}\c{DD/MM/YYYY}\c{MMM DD}\c{YYYY-MM-DD}`,
			},
			{
				Name:   "First Date",
				Format: `{DD/MM/YYYY} {call_sign}`,
			},
		},
		Format1: "Dates",
	})
	addReportLogging(t, app, "CBK", "2026-12-22", "1200", [6]int{1, 0, 0, 0, 0, 0})

	report, err := app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	want := []string{"CBK", "22/12/2026", "DEC 22", "2026-12-22"}
	if len(report.Items) != 1 || !equalStrings(report.Items[0].Columns, want) {
		t.Errorf("date pattern report = %v, want one row with %v", report.Items, want)
	}

	app.settings.Format1 = "First Date"
	report, err = app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport(First Date) returned an error: %v", err)
	}
	if len(report.Items) != 1 ||
		!equalStrings(report.Items[0].Columns, []string{"22/12/2026", "CBK"}) {
		t.Errorf("first-date report = %v, want [[22/12/2026 CBK]]", report.Items)
	}
}

// TestGenerateReportConvertsUTCToTimeZone checks that report date/time
// fields (including date format patterns and the date filter) use wall-clock
// time in the selected time zone, like the logging form's Date/Time fields.
func TestGenerateReportConvertsUTCToTimeZone(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1:  "Club A",
		TimeZone: TimeZoneCentral,
		Formats: []ReportFormat{
			{Name: "TZ", Format: `{date_heard}\c{time_heard}\c{DD/MM/YYYY}\c{MMM DD}`},
		},
		Format1: "TZ",
	})
	// 2027-01-01 04:20 UTC is 2026-12-31 22:20 in Central (UTC-6).
	addReportLogging(t, app, "CBK", "2027-01-01", "0420", [6]int{1, 0, 0, 0, 0, 0})

	report, err := app.GenerateReport(1, "2026-12-31", "")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	want := []string{"2026-12-31", "2220", "31/12/2026", "DEC 31"}
	if len(report.Items) != 1 || !equalStrings(report.Items[0].Columns, want) {
		t.Errorf("timezone report = %v, want one row with %v", report.Items, want)
	}

	// Filtering uses the converted local date, so the same logging is before
	// 2027-01-01 locally even though its stored UTC date is 2027-01-01.
	report, err = app.GenerateReport(1, "2027-01-01", "")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	if len(report.Items) != 0 {
		t.Errorf("expected no rows from 2027-01-01 local, got %v", report.Items)
	}
}

// TestGenerateReportOrganizationTimeZone checks that an organization's own
// TimeZone setting selects the date/time conversion used for its report items,
// falling back to the global setting when unset.
func TestGenerateReportOrganizationTimeZone(t *testing.T) {
	app := newReportTestApp(t, Settings{
		TimeZone:  TimeZoneUTC,
		Report1:   "Org1",
		Report2:   "Org2",
		TimeZone2: TimeZoneCentral,
		Formats: []ReportFormat{
			{Name: "TZ", Format: `{Date} {Time}`},
		},
		Format1: "TZ",
		Format2: "TZ",
	})
	addReportLogging(t, app, "CBK", "2027-01-01", "0420", [6]int{1, 1, 0, 0, 0, 0})

	report1, err := app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport(1) returned an error: %v", err)
	}
	if len(report1.Items) != 1 ||
		!equalStrings(report1.Items[0].Columns, []string{"2027-01-01", "0420"}) {
		t.Errorf("org 1 report = %v, want UTC date/time", report1.Items)
	}

	report2, err := app.GenerateReport(2, "", "")
	if err != nil {
		t.Fatalf("GenerateReport(2) returned an error: %v", err)
	}
	if len(report2.Items) != 1 ||
		!equalStrings(report2.Items[0].Columns, []string{"2026-12-31", "2220"}) {
		t.Errorf("org 2 report = %v, want Central date/time", report2.Items)
	}
}

// TestGenerateReportImportFieldLabels checks that report placeholders accept
// the CSV import mapping labels (e.g. {CallSign}, {QSLInfo}, {DateSent}).
func TestGenerateReportImportFieldLabels(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1: "Club A",
		Formats: []ReportFormat{
			{
				Name: "Labels",
				Format: `{CallSign}\c{State}\c{QSLInfo}\c{QSLSent}\c{DateSent}\c` +
					`{PaperQSL}\c{ElectronicQSL}\c{DateRcvd}\c{Date}\c{Time}`,
			},
		},
		Format1: "Labels",
	})
	addReportLogging(t, app, "CBK", "2026-12-22", "1200", [6]int{1, 0, 0, 0, 0, 0})
	if _, err := app.db.Exec(
		`UPDATE loggings SET state='SK', qsl_info='via bureau', qsl_sent=1,
		 qsl_sent_date='2026-12-20', qsl_paper=1, qsl_email=0,
		 date_rcvd='2026-12-25' WHERE call_sign='CBK'`,
	); err != nil {
		t.Fatalf("could not set qsl fields: %v", err)
	}

	report, err := app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	want := []string{
		"CBK", "SK", "via bureau", "1", "2026-12-20",
		"1", "0", "2026-12-25", "2026-12-22", "1200",
	}
	if len(report.Items) != 1 || !equalStrings(report.Items[0].Columns, want) {
		t.Errorf("label report = %v, want one row with %v", report.Items, want)
	}
}

// TestGenerateReportExtraFieldLabels checks that the custom labels configured
// for extra1–extra4 can be used as placeholders for those fields.
func TestGenerateReportExtraFieldLabels(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1: "Club A",
		Extra1:  "blah",
		Extra2:  "Club ID",
		Formats: []ReportFormat{
			{Name: "Extras", Format: `{call_sign}\c{blah}\c{club id}`},
			{Name: "Case", Format: `{BLAH} {call_sign}`},
		},
		Format1: "Extras",
	})
	addReportLogging(t, app, "CBK", "2026-12-22", "1200", [6]int{1, 0, 0, 0, 0, 0})
	if _, err := app.db.Exec(
		"UPDATE loggings SET extra1='first value', extra2='second value' WHERE call_sign='CBK'",
	); err != nil {
		t.Fatalf("could not set extra fields: %v", err)
	}

	report, err := app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport returned an error: %v", err)
	}
	want := []string{"CBK", "first value", "second value"}
	if len(report.Items) != 1 || !equalStrings(report.Items[0].Columns, want) {
		t.Errorf("extra label report = %v, want one row with %v", report.Items, want)
	}

	app.settings.Format1 = "Case"
	report, err = app.GenerateReport(1, "", "")
	if err != nil {
		t.Fatalf("GenerateReport(Case) returned an error: %v", err)
	}
	if len(report.Items) != 1 ||
		!equalStrings(report.Items[0].Columns, []string{"first value", "CBK"}) {
		t.Errorf("case-insensitive label report = %v, want [[first value CBK]]", report.Items)
	}

	// An undefined custom label is still rejected.
	app.settings.Formats = append(app.settings.Formats, ReportFormat{Name: "Missing", Format: "{not_a_label}"})
	app.settings.Format1 = "Missing"
	if _, err := app.GenerateReport(1, "", ""); err == nil {
		t.Error("expected an error for an undefined custom label")
	}
}

// TestGenerateReportValidatesFormat checks that unknown placeholders and
// missing formats or organizations are rejected.
func TestGenerateReportValidatesFormat(t *testing.T) {
	app := newReportTestApp(t, Settings{
		Report1: "Club A",
		Formats: []ReportFormat{
			{Name: "Bad", Format: "{call_sign} {bogus_field}"},
		},
		Format1: "Bad",
	})

	if _, err := app.GenerateReport(1, "", ""); err == nil ||
		!strings.Contains(err.Error(), "unknown field {bogus_field}") {
		t.Errorf("expected an unknown-field error, got %v", err)
	}

	if _, err := app.GenerateReport(3, "", ""); err == nil {
		t.Error("expected an error for an organization with no label")
	}

	app.settings.Format1 = "Missing"
	if _, err := app.GenerateReport(1, "", ""); err == nil {
		t.Error("expected an error for a missing format")
	}

	app.settings.Format1 = ""
	if _, err := app.GenerateReport(1, "", ""); err == nil {
		t.Error("expected an error when no format is selected")
	}
}

// TestReportLastDateRoundTrip checks that the last run date is stored per
// organization in the data directory.
func TestReportLastDateRoundTrip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	app := &App{}

	if got, err := app.GetLastReportDate(1); err != nil || got != "" {
		t.Fatalf("initial last date = %q, %v; want empty", got, err)
	}
	if err := app.MarkReportRun(1, "2026-12-22"); err != nil {
		t.Fatalf("MarkReportRun returned an error: %v", err)
	}
	if err := app.MarkReportRun(2, "2026-11-01"); err != nil {
		t.Fatalf("MarkReportRun(2) returned an error: %v", err)
	}

	if got, _ := app.GetLastReportDate(1); got != "2026-12-22" {
		t.Errorf("organization 1 last date = %q, want 2026-12-22", got)
	}
	if got, _ := app.GetLastReportDate(2); got != "2026-11-01" {
		t.Errorf("organization 2 last date = %q, want 2026-11-01", got)
	}
	if _, err := app.GetLastReportDate(7); err == nil {
		t.Error("expected an error for an invalid organization")
	}
	if err := app.MarkReportRun(1, "not-a-date"); err == nil {
		t.Error("expected an error for an invalid date")
	}
}

// TestSaveReportFile checks that the Reports Save As writer stores the report
// text and rejects an empty path.
func TestSaveReportFile(t *testing.T) {
	app := &App{}
	path := filepath.Join(t.TempDir(), "report.txt")
	text := "770\tCHQR\t2027-01-01\n\n880\tCBK\t2027-01-02\n"

	if err := app.SaveReportFile("  "+path+"  ", text); err != nil {
		t.Fatalf("SaveReportFile returned an error: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read saved report: %v", err)
	}
	if string(got) != text {
		t.Errorf("saved report = %q, want %q", string(got), text)
	}

	if err := app.SaveReportFile("", text); err == nil {
		t.Error("expected an error for an empty path")
	}
	if err := app.SaveReportFile(filepath.Join(t.TempDir(), "missing", "report.txt"), text); err == nil {
		t.Error("expected an error when the target directory does not exist")
	}
}
