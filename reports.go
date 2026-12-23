package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// reportDatesFile stores the last date a report was run for each organization
// row (1–6), as a JSON object keyed by the organization number.
const reportDatesFile = "ReportDates.json"

// reportPlaceholderRE matches {field} placeholders in a report format.
var reportPlaceholderRE = regexp.MustCompile(`\{([^{}]+)\}`)

// reportFields are the loggings table columns a report format may reference,
// plus the "credit" entry supplied by the organization row being reported.
var reportFields = map[string]bool{
	"id": true, "call_sign": true, "frequency": true, "city": true,
	"state": true, "country": true, "power": true, "date_heard": true,
	"time_heard": true, "notes": true, "latitude": true, "longitude": true,
	"distance": true, "bearing": true, "sunrise": true, "sunset": true,
	"qsl_info": true, "qsl_sent": true, "qsl_sent_date": true,
	"qsl_paper": true, "qsl_email": true, "date_rcvd": true,
	"qsl_attach": true, "audio_attach": true,
	"extra1": true, "extra2": true, "extra3": true, "extra4": true,
	"report1": true, "report2": true, "report3": true, "report4": true,
	"report5": true, "report6": true,
	"location": true, "receiver": true, "antenna": true,
	"credit": true,
}

// reportFieldLabels maps the CSV import mapping labels (LoggingImportMapping)
// to loggings columns, so report formats can use the same field names, e.g.
// {CallSign}, {QSLInfo}, {DateSent}, {Date}, {Time}. Keys are lower-cased for
// case-insensitive matching.
var reportFieldLabels = map[string]string{
	"date": "date_heard", "time": "time_heard", "frequency": "frequency",
	"callsign": "call_sign", "city": "city", "state": "state",
	"country": "country", "power": "power", "latitude": "latitude",
	"longitude": "longitude", "distance": "distance", "bearing": "bearing",
	"sunrise": "sunrise", "sunset": "sunset", "qslinfo": "qsl_info",
	"qslsent": "qsl_sent", "datesent": "qsl_sent_date",
	"paperqsl": "qsl_paper", "electronicqsl": "qsl_email",
	"datercvd":  "date_rcvd",
	"qslattach": "qsl_attach", "audioattach": "audio_attach",
	"qsl attachment": "qsl_attach", "audio attachment": "audio_attach",
	"qslsentdate": "qsl_sent_date",
	"extra 1":     "extra1", "extra 2": "extra2",
	"extra 3": "extra3", "extra 4": "extra4",
	"report 1": "report1", "report 2": "report2", "report 3": "report3",
	"report 4": "report4", "report 5": "report5", "report 6": "report6",
	"location": "location", "receiver": "receiver", "antenna": "antenna",
	"notes": "notes",
}

// canonicalReportField resolves a report placeholder name to a loggings
// column: database column names, the import mapping labels (case-insensitive),
// and the custom labels defined for extra1–extra4 are accepted. "credit" is
// handled separately by the caller.
func canonicalReportField(name string, extraLabels map[string]string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if reportFields[trimmed] {
		return trimmed, true
	}
	lower := strings.ToLower(trimmed)
	if reportFields[lower] {
		return lower, true
	}
	if column, ok := reportFieldLabels[lower]; ok {
		return column, true
	}
	if column, ok := extraLabels[lower]; ok {
		return column, true
	}
	return "", false
}

// reportDateTokens are the date format tokens accepted inside a {pattern}
// placeholder in place of a database field name, for formatting date_heard.
// Longest tokens come first so scanning is greedy (YYYY before YY, etc.).
var reportDateTokens = []string{
	"YYYY", "MMMM", "DDDD", "MMM", "DDD", "YY", "MM", "DD", "M", "D",
}

// dateFormatPart is one piece of a parsed date format pattern: either a token
// or literal text.
type dateFormatPart struct {
	literal string
	token   string
}

// parseDateFormatPattern parses a placeholder like "DD/MM/YYYY" or "MMM DD"
// into tokens and literal text. Letters outside the supported date tokens make
// the pattern invalid, so an unknown field name is not mistaken for a date
// format. At least one token is required.
func parseDateFormatPattern(pattern string) ([]dateFormatPart, bool) {
	if strings.TrimSpace(pattern) == "" {
		return nil, false
	}
	runes := []rune(pattern)
	var parts []dateFormatPart
	var literal strings.Builder
	tokenCount := 0
	flushLiteral := func() {
		if literal.Len() > 0 {
			parts = append(parts, dateFormatPart{literal: literal.String()})
			literal.Reset()
		}
	}

	for i := 0; i < len(runes); {
		if !unicode.IsLetter(runes[i]) {
			literal.WriteRune(runes[i])
			i++
			continue
		}
		j := i
		for j < len(runes) && unicode.IsLetter(runes[j]) {
			j++
		}
		word := strings.ToUpper(string(runes[i:j]))
		for k := 0; k < len(word); {
			matched := ""
			for _, token := range reportDateTokens {
				if strings.HasPrefix(word[k:], token) {
					matched = token
					break
				}
			}
			if matched == "" {
				return nil, false
			}
			flushLiteral()
			parts = append(parts, dateFormatPart{token: matched})
			tokenCount++
			k += len(matched)
		}
		i = j
	}
	flushLiteral()
	if tokenCount == 0 {
		return nil, false
	}
	return parts, true
}

// formatReportDate renders value (a stored ISO YYYY-MM-DD date_heard) using a
// date format pattern such as "DD/MM/YYYY" or "MMM DD". The pattern is
// assumed valid; an unparsable date is returned unchanged.
func formatReportDate(value, pattern string) string {
	parts, ok := parseDateFormatPattern(pattern)
	if !ok {
		return value
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return value
	}
	var b strings.Builder
	for _, part := range parts {
		if part.token == "" {
			b.WriteString(part.literal)
			continue
		}
		switch part.token {
		case "YYYY":
			b.WriteString(fmt.Sprintf("%04d", t.Year()))
		case "YY":
			b.WriteString(fmt.Sprintf("%02d", t.Year()%100))
		case "MMMM":
			b.WriteString(strings.ToUpper(t.Month().String()))
		case "MMM":
			b.WriteString(strings.ToUpper(t.Month().String()[:3]))
		case "MM":
			b.WriteString(fmt.Sprintf("%02d", int(t.Month())))
		case "M":
			b.WriteString(strconv.Itoa(int(t.Month())))
		case "DDDD":
			b.WriteString(strings.ToUpper(t.Weekday().String()))
		case "DDD":
			b.WriteString(strings.ToUpper(t.Weekday().String()[:3]))
		case "DD":
			b.WriteString(fmt.Sprintf("%02d", t.Day()))
		case "D":
			b.WriteString(strconv.Itoa(t.Day()))
		}
	}
	return b.String()
}

// ReportRow is one logging in a generated report. Columns holds one cell per
// report column: formats with | separators produce one column per segment,
// while a format without separators gives the first field in column one and
// the rest of the line in column two.
type ReportRow struct {
	Columns []string `json:"columns"`
}

// Report is the generated output for one organization: the rendered rows and
// the template they came from.
type Report struct {
	Organization string      `json:"organization"`
	Credit       string      `json:"credit"`
	FormatName   string      `json:"formatName"`
	Format       string      `json:"format"`
	Items        []ReportRow `json:"items"`
}

// reportOrganizationLabel returns the organization (report checkbox) label
// for row organization (1–6).
func reportOrganizationLabel(s Settings, organization int) string {
	switch organization {
	case 1:
		return s.Report1
	case 2:
		return s.Report2
	case 3:
		return s.Report3
	case 4:
		return s.Report4
	case 5:
		return s.Report5
	case 6:
		return s.Report6
	}
	return ""
}

// reportOrganizationCredit returns the Credit column value paired with row
// organization (1–6).
func reportOrganizationCredit(s Settings, organization int) string {
	switch organization {
	case 1:
		return s.Credit1
	case 2:
		return s.Credit2
	case 3:
		return s.Credit3
	case 4:
		return s.Credit4
	case 5:
		return s.Credit5
	case 6:
		return s.Credit6
	}
	return ""
}

// reportOrganizationFormat returns the name of the format selected for row
// organization (1–6).
func reportOrganizationFormat(s Settings, organization int) string {
	switch organization {
	case 1:
		return s.Format1
	case 2:
		return s.Format2
	case 3:
		return s.Format3
	case 4:
		return s.Format4
	case 5:
		return s.Format5
	case 6:
		return s.Format6
	}
	return ""
}

// reportOrganizationTimeZone returns the time zone configured for the
// organization row (1–6), falling back to the global Settings time zone (then
// UTC) when empty or invalid.
func reportOrganizationTimeZone(s Settings, organization int) string {
	var zone string
	switch organization {
	case 1:
		zone = s.TimeZone1
	case 2:
		zone = s.TimeZone2
	case 3:
		zone = s.TimeZone3
	case 4:
		zone = s.TimeZone4
	case 5:
		zone = s.TimeZone5
	case 6:
		zone = s.TimeZone6
	}
	if canonical := canonicalTimeZone(zone); canonical != "" {
		return canonical
	}
	if canonical := canonicalTimeZone(s.TimeZone); canonical != "" {
		return canonical
	}
	return TimeZoneUTC
}

// loggingReportFlag returns the report checkbox value for organization (1–6).
func loggingReportFlag(l Logging, organization int) int {
	switch organization {
	case 1:
		return l.Report1
	case 2:
		return l.Report2
	case 3:
		return l.Report3
	case 4:
		return l.Report4
	case 5:
		return l.Report5
	case 6:
		return l.Report6
	}
	return 0
}

// extraFieldLabels maps each non-empty Settings custom label (Extra1–Extra4,
// lower-cased and trimmed) to its loggings column (extra1..extra4). The first
// label wins when two labels match.
func extraFieldLabels(s Settings) map[string]string {
	labels := map[string]string{}
	pairs := [][2]string{
		{s.Extra1, "extra1"},
		{s.Extra2, "extra2"},
		{s.Extra3, "extra3"},
		{s.Extra4, "extra4"},
	}
	for _, pair := range pairs {
		label := strings.ToLower(strings.TrimSpace(pair[0]))
		if label == "" {
			continue
		}
		if _, exists := labels[label]; !exists {
			labels[label] = pair[1]
		}
	}
	return labels
}

// loggingReportValue resolves one report field for a logging. The second
// result is false when field is not a loggings column, "credit", a configured
// extra-field label, an import mapping label, or a date format pattern.
func loggingReportValue(l Logging, field, credit string, extraLabels map[string]string) (string, bool) {
	trimmed := strings.TrimSpace(field)
	if strings.EqualFold(trimmed, "credit") {
		return credit, true
	}
	canonical, ok := canonicalReportField(trimmed, extraLabels)
	if !ok {
		// Any valid date format pattern may be used in place of date_heard,
		// for example {DD/MM/YYYY} or {MMM DD}.
		if _, isDate := parseDateFormatPattern(trimmed); isDate {
			return formatReportDate(l.DateHeard, trimmed), true
		}
		return "", false
	}
	switch canonical {
	case "id":
		return strconv.Itoa(l.ID), true
	case "call_sign":
		return l.CallSign, true
	case "frequency":
		return l.Frequency, true
	case "city":
		return l.City, true
	case "state":
		return l.State, true
	case "country":
		return l.Country, true
	case "power":
		return l.Power, true
	case "date_heard":
		return l.DateHeard, true
	case "time_heard":
		return l.TimeHeard, true
	case "notes":
		return l.Notes, true
	case "latitude":
		return l.Latitude, true
	case "longitude":
		return l.Longitude, true
	case "distance":
		return l.Distance, true
	case "bearing":
		return l.Bearing, true
	case "sunrise":
		return l.Sunrise, true
	case "sunset":
		return l.Sunset, true
	case "qsl_info":
		return l.QSLInfo, true
	case "qsl_sent":
		return strconv.Itoa(l.QSLSent), true
	case "qsl_sent_date":
		return l.QSLSentDate, true
	case "qsl_paper":
		return strconv.Itoa(l.QSLPaper), true
	case "qsl_email":
		return strconv.Itoa(l.QSLEmail), true
	case "date_rcvd":
		return l.DateRcvd, true
	case "qsl_attach":
		if l.HasQSLAttach {
			return "1", true
		}
		return "", true
	case "audio_attach":
		if l.HasAudioAttach {
			return "1", true
		}
		return "", true
	case "extra1":
		return l.Extra1, true
	case "extra2":
		return l.Extra2, true
	case "extra3":
		return l.Extra3, true
	case "extra4":
		return l.Extra4, true
	case "report1":
		return strconv.Itoa(l.Report1), true
	case "report2":
		return strconv.Itoa(l.Report2), true
	case "report3":
		return strconv.Itoa(l.Report3), true
	case "report4":
		return strconv.Itoa(l.Report4), true
	case "report5":
		return strconv.Itoa(l.Report5), true
	case "report6":
		return strconv.Itoa(l.Report6), true
	case "location":
		return l.Location, true
	case "receiver":
		return l.Receiver, true
	case "antenna":
		return l.Antenna, true
	}
	return "", false
}

// reportPlaceholders returns the field names referenced by format, in order
// of first appearance (with duplicates removed for validation output).
func reportPlaceholders(format string) []string {
	matches := reportPlaceholderRE.FindAllStringSubmatch(format, -1)
	names := make([]string, 0, len(matches))
	for _, match := range matches {
		names = append(names, strings.TrimSpace(match[1]))
	}
	return names
}

// compareReportValues orders two field values: numerically when both parse as
// numbers, otherwise as strings.
func compareReportValues(a, b string) int {
	an, aErr := strconv.ParseFloat(strings.TrimSpace(a), 64)
	bn, bErr := strconv.ParseFloat(strings.TrimSpace(b), 64)
	if aErr == nil && bErr == nil {
		switch {
		case an < bn:
			return -1
		case an > bn:
			return 1
		default:
			return 0
		}
	}
	return strings.Compare(a, b)
}

// normalizeFormatSeparators converts legacy column markers to the canonical
// | separator. Real tab characters are also converted so pasted formats work.
func normalizeFormatSeparators(format string) string {
	format = strings.ReplaceAll(format, `\c`, "|")
	format = strings.ReplaceAll(format, "\t", "|")
	return format
}

// splitReportColumns splits a format on its | column separators. A trailing
// separator is ignored.
func splitReportColumns(format string) []string {
	parts := strings.Split(normalizeFormatSeparators(format), "|")
	for len(parts) > 1 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// expandReportFormat substitutes every {field} placeholder in template with
// the logging's value (or the organization credit for {credit}).
func expandReportFormat(template string, l Logging, credit string, extraLabels map[string]string) string {
	return reportPlaceholderRE.ReplaceAllStringFunc(template, func(token string) string {
		name := strings.TrimSpace(token[1 : len(token)-1])
		value, ok := loggingReportValue(l, name, credit, extraLabels)
		if !ok {
			return token
		}
		return value
	})
}

// validateReportPlaceholders verifies that every {field} in format is a known
// database column label, an allowed date pattern, or (when allowCredit is
// true) the organization credit.
func validateReportPlaceholders(format string, labels map[string]string, allowCredit, allowID bool) error {
	for _, name := range reportPlaceholders(format) {
		trimmed := strings.TrimSpace(name)
		if strings.EqualFold(trimmed, "credit") {
			if allowCredit {
				continue
			}
			return fmt.Errorf("unknown field {%s} in the format", name)
		}
		canonical, ok := canonicalReportField(trimmed, labels)
		if ok {
			if canonical == "id" && !allowID {
				return fmt.Errorf("unknown field {%s} in the format", name)
			}
			continue
		}
		if _, ok := parseDateFormatPattern(trimmed); ok {
			continue
		}
		return fmt.Errorf("unknown field {%s} in the format", name)
	}
	return nil
}

// renderReportRows formats selected loggings into report columns. A | starts
// a new column; without one, the first placeholder forms column one and the
// rest of the line forms column two.
func renderReportRows(format string, selected []Logging, credit string, labels map[string]string) []ReportRow {
	tabColumns := splitReportColumns(format)
	useTabColumns := len(tabColumns) > 1

	var firstField string
	var restTemplate string
	if !useTabColumns {
		if loc := reportPlaceholderRE.FindStringSubmatchIndex(format); loc != nil {
			firstField = strings.TrimSpace(format[loc[2]:loc[3]])
			restTemplate = format[:loc[0]] + format[loc[1]:]
		} else {
			restTemplate = format
		}
	}

	items := make([]ReportRow, 0, len(selected))
	for _, l := range selected {
		var columns []string
		if useTabColumns {
			columns = make([]string, len(tabColumns))
			for i, segment := range tabColumns {
				columns[i] = strings.TrimSpace(expandReportFormat(segment, l, credit, labels))
			}
		} else if firstField != "" {
			first, _ := loggingReportValue(l, firstField, credit, labels)
			columns = []string{
				first,
				strings.TrimSpace(expandReportFormat(restTemplate, l, credit, labels)),
			}
		} else {
			columns = []string{strings.TrimSpace(expandReportFormat(restTemplate, l, credit, labels))}
		}
		items = append(items, ReportRow{Columns: columns})
	}
	return items
}

// GenerateReport renders the report for organization (1–6) using the format
// selected for it. Only loggings whose matching report checkbox is ticked and
// whose date_heard lies between fromDate and toDate (inclusive ISO dates,
// either may be empty for unbounded) are included. Items are ordered by the
// first {field} declared in the format. A | in the format starts a new report
// column; without column markers the first field forms column one and the rest
// of the format column two.
func (a *App) GenerateReport(organization int, fromDate, toDate string) (*Report, error) {
	if organization < 1 || organization > 6 {
		return nil, fmt.Errorf("invalid organization %d", organization)
	}
	s := a.currentSettings()

	label := strings.TrimSpace(reportOrganizationLabel(s, organization))
	if label == "" {
		return nil, fmt.Errorf("organization %d has no label in Settings", organization)
	}
	credit := reportOrganizationCredit(s, organization)

	formatName := strings.TrimSpace(reportOrganizationFormat(s, organization))
	if formatName == "" {
		return nil, fmt.Errorf("no format is selected for %s", label)
	}
	var format string
	found := false
	for _, f := range s.Formats {
		if strings.TrimSpace(f.Name) == formatName {
			format = f.Format
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("format %q was not found in Settings", formatName)
	}
	if strings.TrimSpace(format) == "" {
		return nil, fmt.Errorf("format %q is empty", formatName)
	}

	extraLabels := extraFieldLabels(s)
	if err := validateReportPlaceholders(format, extraLabels, true, true); err != nil {
		return nil, err
	}
	placeholders := reportPlaceholders(format)

	from, err := parseReportDate("start", fromDate)
	if err != nil {
		return nil, err
	}
	to, err := parseReportDate("end", toDate)
	if err != nil {
		return nil, err
	}
	if from != "" && to != "" && from > to {
		return nil, fmt.Errorf("the start date is after the end date")
	}

	loggings, err := a.GetAllLoggings()
	if err != nil {
		return nil, err
	}

	// Stored dates and times are UTC; reports show and filter them in the
	// organization's time zone (falling back to the global setting), matching
	// the logging form's Date and Time fields.
	reportZone := reportOrganizationTimeZone(s, organization)
	selected := make([]Logging, 0, len(loggings))
	for _, l := range loggings {
		l.DateHeard, l.TimeHeard = utcToZoneDateTime(l.DateHeard, l.TimeHeard, reportZone)
		if loggingReportFlag(l, organization) == 0 {
			continue
		}
		if from != "" && l.DateHeard < from {
			continue
		}
		if to != "" && l.DateHeard > to {
			continue
		}
		selected = append(selected, l)
	}

	// Order by the first placeholder declared in the format. Ties fall back to
	// date and time so the output is stable.
	if len(placeholders) > 0 {
		first := placeholders[0]
		sort.SliceStable(selected, func(i, j int) bool {
			ai, _ := loggingReportValue(selected[i], first, credit, extraLabels)
			aj, _ := loggingReportValue(selected[j], first, credit, extraLabels)
			if cmp := compareReportValues(ai, aj); cmp != 0 {
				return cmp < 0
			}
			if selected[i].DateHeard != selected[j].DateHeard {
				return selected[i].DateHeard < selected[j].DateHeard
			}
			if selected[i].TimeHeard != selected[j].TimeHeard {
				return selected[i].TimeHeard < selected[j].TimeHeard
			}
			return strings.Compare(selected[i].CallSign, selected[j].CallSign) < 0
		})
	}

	items := renderReportRows(format, selected, credit, extraLabels)

	return &Report{
		Organization: label,
		Credit:       credit,
		FormatName:   formatName,
		Format:       format,
		Items:        items,
	}, nil
}

// parseReportDate validates an optional ISO date used to bound a report.
func parseReportDate(name, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	if _, err := time.Parse("2006-01-02", value); err != nil {
		return "", fmt.Errorf("the %s date is not valid", name)
	}
	return value, nil
}

// reportDatesMu guards reads and writes of ReportDates.json.
var reportDatesMu sync.Mutex

func reportDatesPath() (string, error) {
	return appDataPath(reportDatesFile)
}

func readReportDates() (map[string]string, error) {
	path, err := reportDatesPath()
	if err != nil {
		return map[string]string{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return map[string]string{}, err
	}
	dates := map[string]string{}
	if err := json.Unmarshal(data, &dates); err != nil {
		return map[string]string{}, nil
	}
	return dates, nil
}

func writeReportDates(dates map[string]string) error {
	path, err := reportDatesPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(dates, "", "  ")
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

// GetLastReportDate returns the last date a report was run for organization
// (1–6) as an ISO date, or "" when no report has been run yet.
func (a *App) GetLastReportDate(organization int) (string, error) {
	if organization < 1 || organization > 6 {
		return "", fmt.Errorf("invalid organization %d", organization)
	}
	reportDatesMu.Lock()
	defer reportDatesMu.Unlock()
	dates, err := readReportDates()
	if err != nil {
		return "", err
	}
	return dates[strconv.Itoa(organization)], nil
}

// MarkReportRun records date (ISO YYYY-MM-DD) as the last date a report was
// run for organization (1–6).
func (a *App) MarkReportRun(organization int, date string) error {
	if organization < 1 || organization > 6 {
		return fmt.Errorf("invalid organization %d", organization)
	}
	iso, err := parseReportDate("report", date)
	if err != nil || iso == "" {
		return fmt.Errorf("the report date is not valid")
	}
	reportDatesMu.Lock()
	defer reportDatesMu.Unlock()
	dates, err := readReportDates()
	if err != nil {
		return err
	}
	dates[strconv.Itoa(organization)] = iso
	return writeReportDates(dates)
}

// PrintReports sends the open Reports window to the printer through the
// platform's print dialog.
func (a *App) PrintReports() error {
	app := application.Get()
	if app == nil {
		return fmt.Errorf("printing is not available")
	}
	w, exists := app.Window.GetByName("reports")
	if !exists {
		return fmt.Errorf("the Reports window is not open")
	}
	return w.Print()
}

// ChooseReportFile asks for the text file to save the generated report to.
// It opens in the Settings Reports location (or the home directory when that
// setting is blank) and returns "" when the user cancels.
func (a *App) ChooseReportFile() (string, error) {
	return chooseSaveFile("Save Report", "report.txt", a.currentSettings().ReportsLocation, true, []fileDialogFilter{
		{name: "Text files", patterns: []string{"*.txt"}},
		{name: "All files", patterns: []string{"*"}},
	})
}

// SaveReportFile writes text to path as the report's plain-text output.
func (a *App) SaveReportFile(path, text string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("choose a file to save the report to")
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return fmt.Errorf("could not write the report file: %w", err)
	}
	return nil
}
