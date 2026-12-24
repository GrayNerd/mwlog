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

// settingsFileName is the name of the persisted settings file. It lives in
// the per-user data directory (on Linux ~/.local/share/mwlog/), as resolved
// by go-app-paths.
const settingsFileName = "settings.json"

// Defaults for settings the config file may not specify.
const (
	// defaultRadioAddress is the rigctld endpoint this app talks to: its own
	// loopback daemon, or one adopted from whatever is already listening.
	defaultRadioAddress = "localhost:4532"

	// defaultRemoteAddress is what the Network Address field is pre-filled
	// with for a network backend (hamlib's "NET rigctl"). It uses the name
	// "localhost" rather than this machine's IP: a network rig usually runs
	// on the same host, and localhost keeps working when the machine's
	// address changes.
	defaultRemoteAddress = "localhost:4532"

	// First-run defaults for the radio tab.
	defaultBaudRate       = 19200
	defaultPollIntervalMs = 2000
)

// Theme values accepted by Settings.Theme.
const (
	ThemeLight = "light"
	// ThemeBlue is the original blue-tinted dark palette, shown as "Blue
	// Mode".
	ThemeBlue = "blue"
	// ThemeDark is the grey-only dark palette, shown as "Dark Mode".
	ThemeDark = "dark"
	// currentThemeVersion marks settings that already use ThemeBlue "blue"
	// and ThemeDark "dark"; older files are migrated on load.
	currentThemeVersion = 2
)

// Distance units accepted by Settings.DistanceUnit. Distances are stored in
// kilometres and converted for display.
const (
	DistanceKilometers = "km"
	DistanceMiles      = "mi"
)

// Logging list layout modes accepted by Settings.LoggingListMode. Dynamic fits
// the columns to the table width and locks them; Persistent lets the user drag
// and resize columns and remembers the layout.
const (
	LoggingListDynamic    = "dynamic"
	LoggingListPersistent = "persistent"
)

// Reference list layout modes accepted by Settings.ReferenceListMode. They
// behave like the logging list modes: Dynamic fits the columns to the table
// width and locks them; Persistent lets the user reorder and resize columns
// and remembers the layout.
const (
	ReferenceListDynamic    = "dynamic"
	ReferenceListPersistent = "persistent"
)

// Logbook layout modes accepted by Settings.LogbookMode. They behave like the
// other list modes: Dynamic fits the columns to the table width and locks them;
// Persistent lets the user reorder and resize columns and remembers the layout.
const (
	LogbookDynamic    = "dynamic"
	LogbookPersistent = "persistent"
)

// Time zones accepted by Settings.TimeZone, stored as IANA time zone IDs.
// Logging times are always stored in UTC and converted to the selected zone
// for entry and display; IANA zones apply daylight saving rules from tzdata.
const (
	TimeZoneUTC            = "UTC"
	TimeZoneNewfoundland   = "America/St_Johns"
	TimeZoneAtlantic       = "America/Halifax"
	TimeZoneEastern        = "America/New_York"
	TimeZoneCentral        = "America/Chicago"
	TimeZoneMountain       = "America/Denver"
	TimeZonePacific        = "America/Los_Angeles"
	TimeZoneAlaska         = "America/Anchorage"
	TimeZoneHawaiiAleutian = "Pacific/Honolulu"
	// Additional common North American zones; all are resolved through IANA
	// time-zone data.
	TimeZoneSaskatchewan    = "America/Regina"
	TimeZoneAlberta         = "America/Edmonton"
	TimeZoneBritishColumbia = "America/Vancouver"
	TimeZoneYukon           = "America/Whitehorse"
	TimeZoneArizona         = "America/Phoenix"
)

// Date formats accepted by Settings.DateFormat. Dates are stored in ISO form;
// this only controls how the logging form and list display and accept them.
const (
	DateFormatISO = "YYYY-MM-DD"
	DateFormatUS  = "MM-DD-YYYY"
	DateFormatEU  = "DD-MM-YYYY"
)

var dateFormatChoices = []string{
	DateFormatISO,
	DateFormatUS,
	DateFormatEU,
}

// baudRateChoices are the serial speeds offered in the Radio tab.
var baudRateChoices = []int{1200, 2400, 4800, 9600, 14400, 19200, 28800, 38400, 57600, 76800, 115200}

// pollIntervalChoices are the rig polling speeds offered in the Radio tab, in
// milliseconds. A stored value of 0 means "Never": the rig is not polled.
var pollIntervalChoices = []int{250, 500, 1000, 2000, 5000}

// FrequencySteps is the payload of the frequencyStepsChanged event. It tells
// the main window which MW channel spacings the frequency list should show.
type FrequencySteps struct {
	Frequency10kHz bool `json:"frequency10kHz"`
	Frequency9kHz  bool `json:"frequency9kHz"`
}

// ReportFormat is one named report or Logbook template defined in Settings.
// Format is a line template with {field} placeholders naming loggings
// columns; a | starts a new column.
type ReportFormat struct {
	Name   string `json:"name"`
	Format string `json:"format"`
}

// LogbookFormatsPayload is the payload of the logbookFormatsChanged event.
type LogbookFormatsPayload struct {
	Formats []ReportFormat `json:"formats"`
}

// Settings holds every persisted user preference. The Radio fields mirror the
// Frequency Browser application so both apps configure hamlib identically;
// the Location and Equipment sections are MW Log's own.
type Settings struct {
	// RadioAddress is the host:port of the rigctld daemon spoken to through
	// hamlib's "hamlib net rigctl" client protocol. The app adopts a daemon
	// already listening there, or starts one of its own on that endpoint.
	RadioAddress string `json:"radioAddress"`

	// RigModel is hamlib's internal model number for the attached radio, the
	// value rigctld's -m option takes (3078 is the Icom IC-7610). Zero means
	// the radio has not been configured yet, in which case no daemon is
	// started and the app only adopts one that is already running.
	RigModel int `json:"rigModel"`

	// RemoteAddress is the host:port of a rigctld daemon to control when the
	// chosen rig model is hamlib's "NET rigctl" backend. That backend has no
	// serial port: its -r argument is the address of the remote daemon.
	RemoteAddress string `json:"remoteAddress"`

	// SerialPort and the parameters below are passed straight through to
	// rigctld. An empty value means "Default": that option is left off the
	// command line so hamlib's own default applies.
	SerialPort string `json:"serialPort"` // e.g. /dev/ttyUSB0
	BaudRate   int    `json:"baudRate"`   // one of baudRateChoices
	DataBits   string `json:"dataBits"`   // "" (default) | "7" | "8"
	StopBits   string `json:"stopBits"`   // "" (default) | "1" | "2"
	Handshake  string `json:"handshake"`  // "" (default) | "None" | "XONXOFF" | "Hardware"
	DTR        string `json:"dtr"`        // "" (blank) | "High" | "Low"
	RTS        string `json:"rts"`        // "" (blank) | "High" | "Low"

	// PollIntervalMs is how often the rig frequency is read: one of
	// pollIntervalChoices, or 0 for "Never" (no polling at all).
	PollIntervalMs int `json:"pollIntervalMs"`

	// Theme is the window colour scheme: "light", "blue" (the original
	// blue-tinted palette, shown as "Blue Mode"), or "dark" (the grey-only
	// palette shown as "Dark Mode"). Both windows read it, and the main window
	// switches live when a saved change emits themeChanged.
	Theme string `json:"theme"`

	// ThemeVersion records the theme-key migration. Files written before it
	// existed used "dark" for Blue Mode and "neutral" for Dark Mode.
	ThemeVersion int `json:"themeVersion"`

	// DistanceUnit is how distances are shown in the main window: "km" or
	// "mi". Distances are stored in kilometres and converted for display.
	DistanceUnit string `json:"distanceUnit"`

	// TimeZone is the zone used to enter and display logging times. Times are
	// always stored in UTC; this only affects entry and display.
	TimeZone string `json:"timeZone"`

	// DateFormat controls how dates are shown and accepted in the logging
	// form and list. Dates are stored in ISO form regardless of this value.
	DateFormat string `json:"dateFormat"`

	// LoggingListMode controls the logging list table: "dynamic" fits the
	// columns to the table width and locks them (the default); "persistent"
	// lets the user reorder and resize columns and keeps that layout.
	LoggingListMode string `json:"loggingListMode"`

	// ReferenceListMode controls the reference list table the same way.
	ReferenceListMode string `json:"referenceListMode"`

	// LogbookMode controls the Logbook window table the same way.
	LogbookMode string `json:"logbookMode"`

	// Frequency10kHz and Frequency9kHz choose which MW channel spacings the
	// main frequency list shows. The Americas 10 kHz plan is on by default;
	// at least one spacing is always enabled.
	Frequency10kHz bool `json:"frequency10kHz"`
	Frequency9kHz  bool `json:"frequency9kHz"`

	// MW Log's own settings sections.
	Location  LocationConfig  `json:"location"`
	Equipment EquipmentConfig `json:"equipment"`

	// Saved choices for the Shack Details comboboxes. Each location carries
	// the coordinates copied into the form when it is selected.
	Locations []LocationEntry `json:"locations"`
	Receivers []string        `json:"receivers"`
	Antennas  []string        `json:"antennas"`

	// Custom logging form labels for the four extra fields. An empty label
	// hides that extra field.
	Extra1 string `json:"extra1"`
	Extra2 string `json:"extra2"`
	Extra3 string `json:"extra3"`
	Extra4 string `json:"extra4"`

	// Labels for the report checkboxes on the logging form. An empty label
	// hides that checkbox; the first three sit under Organization, the last
	// three under Credit.
	Report1 string `json:"report1"`
	Report2 string `json:"report2"`
	Report3 string `json:"report3"`
	Report4 string `json:"report4"`
	Report5 string `json:"report5"`
	Report6 string `json:"report6"`

	// Credit1–Credit6 are the free-form Credit column entries in the Reporting
	// settings, one per organization row.
	Credit1 string `json:"credit1"`
	Credit2 string `json:"credit2"`
	Credit3 string `json:"credit3"`
	Credit4 string `json:"credit4"`
	Credit5 string `json:"credit5"`
	Credit6 string `json:"credit6"`

	// Formats are the named report templates defined in the Reporting tab's
	// Formats box. Format1–Format6 select which of them each organization row
	// uses when a report is generated.
	Formats []ReportFormat `json:"formats"`

	// LogbookFormats are the named templates defined in the Logbook tab's
	// Formats box, selected in the Logbook window when printing.
	LogbookFormats []ReportFormat `json:"logbookFormats"`
	Format1        string         `json:"format1"`
	Format2        string         `json:"format2"`
	Format3        string         `json:"format3"`
	Format4        string         `json:"format4"`
	Format5        string         `json:"format5"`
	Format6        string         `json:"format6"`

	// TimeZone1–TimeZone6 select the time zone used for each organization's
	// report item dates and times. Empty or invalid values fall back to the
	// global TimeZone setting.
	TimeZone1 string `json:"timeZone1"`
	TimeZone2 string `json:"timeZone2"`
	TimeZone3 string `json:"timeZone3"`
	TimeZone4 string `json:"timeZone4"`
	TimeZone5 string `json:"timeZone5"`
	TimeZone6 string `json:"timeZone6"`

	// ShowQSLInfo controls whether the logging form shows the QSL block: QSL
	// Info, the sent/paper/email flags with their dates, and the QSL and audio
	// attachment buttons. Off by default; the Custom tab toggles it.
	ShowQSLInfo bool `json:"showQslInfo"`

	// SaveWindowGeometry controls whether the size and position of all open
	// windows are saved when the application exits. The Save Now button in
	// Appearance saves them immediately regardless.
	SaveWindowGeometry bool `json:"saveWindowGeometry"`

	// QSLAttachLocation is the directory the QSL Attach file dialog opens in.
	// Empty defaults to the user's home directory; a non-empty value must be
	// an existing directory.
	QSLAttachLocation string `json:"qslAttachLocation"`

	// AudioLoadLocation is the directory the Audio Load file dialog opens in.
	// Empty defaults to the user's home directory; a non-empty value must be
	// an existing directory.
	AudioLoadLocation string `json:"audioLoadLocation"`

	// ImportCSVLocation and ExportCSVLocation are the directories the Import
	// CSV and Export CSV file dialogs open in. Empty defaults to the user's
	// home directory; a non-empty value must be an existing directory.
	ImportCSVLocation string `json:"importCsvLocation"`
	ExportCSVLocation string `json:"exportCsvLocation"`

	// ReportsLocation is the directory the Reports window's Save As file
	// dialog opens in. Empty defaults to the user's home directory; a
	// non-empty value must be an existing directory.
	ReportsLocation string `json:"reportsLocation"`
}

// CustomFields is the payload of customFieldsChanged.
type CustomFields struct {
	Extra1 string `json:"extra1"`
	Extra2 string `json:"extra2"`
	Extra3 string `json:"extra3"`
	Extra4 string `json:"extra4"`

	// Labels for the report checkboxes on the logging form. An empty label
	// hides that checkbox.
	Report1 string `json:"report1"`
	Report2 string `json:"report2"`
	Report3 string `json:"report3"`
	Report4 string `json:"report4"`
	Report5 string `json:"report5"`
	Report6 string `json:"report6"`

	// ShowQSLInfo reports whether the logging form should show its QSL block.
	ShowQSLInfo bool `json:"showQslInfo"`
}

// equalStrings reports whether two string slices hold the same values in the
// same order.
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalReportFormats(a, b []ReportFormat) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// equalLocationEntries reports whether two saved location lists are equal.
func equalLocationEntries(a, b []LocationEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ShackChoices is the payload of the shackChoicesChanged event. It carries
// the saved Location/Receiver/Antenna lists and the current selections so the
// logging form's comboboxes stay current without a restart.
type ShackChoices struct {
	Locations []string `json:"locations"`
	Receivers []string `json:"receivers"`
	Antennas  []string `json:"antennas"`
	Location  string   `json:"location"`
	Receiver  string   `json:"receiver"`
	Antenna   string   `json:"antenna"`
}

// legacyConfig is the shape of the settings file MW Log wrote before the
// hamlib rework. It is only read for migration into Settings.
type legacyConfig struct {
	RigControl struct {
		Host                 string `json:"host"`
		Port                 int    `json:"port"`
		PollingInterval      int    `json:"pollingInterval"`
		ReconnectionAttempts int    `json:"reconnectionAttempts"`
		ReconnectionInterval int    `json:"reconnectionInterval"`
	} `json:"rigControl"`
	Location  LocationConfig  `json:"location"`
	Equipment EquipmentConfig `json:"equipment"`
}

// defaultSettings returns the settings used on first run and as the fallback
// for values missing from the file.
func defaultSettings() Settings {
	return Settings{
		RadioAddress:      defaultRadioAddress,
		RigModel:          0,
		RemoteAddress:     defaultRemoteAddress,
		BaudRate:          defaultBaudRate,
		PollIntervalMs:    defaultPollIntervalMs,
		Theme:             ThemeBlue,
		ThemeVersion:      currentThemeVersion,
		DistanceUnit:      DistanceKilometers,
		TimeZone:          TimeZoneUTC,
		DateFormat:        DateFormatISO,
		LoggingListMode:   LoggingListDynamic,
		ReferenceListMode: ReferenceListDynamic,
		LogbookMode:       LogbookDynamic,
		Frequency10kHz:    true,
		Frequency9kHz:     false,
		Location: LocationConfig{
			// Empty coordinates mean "not set"; the logging features treat
			// them accordingly.
			Description: "",
			Latitude:    "",
			Longitude:   "",
		},
		Equipment:      EquipmentConfig{Receiver: "DefaultReceiver", Antenna: ""},
		Locations:      []LocationEntry{},
		Receivers:      []string{},
		Antennas:       []string{},
		Formats:        []ReportFormat{},
		LogbookFormats: []ReportFormat{},
	}
}

var (
	settingsPathOnce  sync.Once
	settingsPathValue string
	settingsPathErr   error
)

// settingsPath resolves the settings file location once per process, from the
// per-user data directory resolved by go-app-paths.
func settingsPath() (string, error) {
	settingsPathOnce.Do(func() {
		p, err := appDataPath(settingsFileName)
		if err != nil {
			settingsPathErr = fmt.Errorf("could not resolve settings path: %w", err)
			return
		}
		settingsPathValue = p
	})
	return settingsPathValue, settingsPathErr
}

// applyLegacyConfig folds the old rigControl section (host, port and a raw
// polling interval) into the new settings, so an existing settings.json keeps
// working after the migration to the app-data directory and the new Radio
// tab.
func applyLegacyConfig(s Settings, legacy legacyConfig) Settings {
	if s.RadioAddress == defaultRadioAddress &&
		legacy.RigControl.Host != "" && legacy.RigControl.Port > 0 {
		s.RadioAddress = fmt.Sprintf("%s:%d", legacy.RigControl.Host, legacy.RigControl.Port)
	}
	if containsInt(pollIntervalChoices, legacy.RigControl.PollingInterval) {
		s.PollIntervalMs = legacy.RigControl.PollingInterval
	}
	return s
}

// normalized repairs values that are absent or nonsensical, so a hand-edited
// or partially written config still yields a usable result.
func (s Settings) normalized() Settings {
	if s.RadioAddress == "" {
		s.RadioAddress = defaultRadioAddress
	}
	if s.Theme != ThemeLight && s.Theme != ThemeBlue && s.Theme != ThemeDark {
		s.Theme = ThemeBlue
	}
	s.ThemeVersion = currentThemeVersion
	if s.DistanceUnit != DistanceKilometers && s.DistanceUnit != DistanceMiles {
		s.DistanceUnit = DistanceKilometers
	}
	if canonical := canonicalTimeZone(s.TimeZone); canonical != "" {
		s.TimeZone = canonical
	} else {
		s.TimeZone = TimeZoneUTC
	}
	for _, zone := range []*string{
		&s.TimeZone1, &s.TimeZone2, &s.TimeZone3,
		&s.TimeZone4, &s.TimeZone5, &s.TimeZone6,
	} {
		if canonical := canonicalTimeZone(*zone); canonical != "" {
			*zone = canonical
		} else {
			*zone = ""
		}
	}
	if !containsString(dateFormatChoices, s.DateFormat) {
		s.DateFormat = DateFormatISO
	}
	if s.LoggingListMode != LoggingListDynamic && s.LoggingListMode != LoggingListPersistent {
		s.LoggingListMode = LoggingListDynamic
	}
	if s.ReferenceListMode != ReferenceListDynamic && s.ReferenceListMode != ReferenceListPersistent {
		s.ReferenceListMode = ReferenceListDynamic
	}
	if s.LogbookMode != LogbookDynamic && s.LogbookMode != LogbookPersistent {
		s.LogbookMode = LogbookDynamic
	}
	if !s.Frequency10kHz && !s.Frequency9kHz {
		s.Frequency10kHz = true
	}
	s = normalizeRadio(s)
	if s.Equipment.Receiver == "" {
		s.Equipment.Receiver = "DefaultReceiver"
	}
	if s.Locations == nil {
		s.Locations = []LocationEntry{}
	}
	if s.Receivers == nil {
		s.Receivers = []string{}
	}
	if s.Antennas == nil {
		s.Antennas = []string{}
	}
	if s.Formats == nil {
		s.Formats = []ReportFormat{}
	}
	for i := range s.Formats {
		s.Formats[i].Format = normalizeFormatSeparators(s.Formats[i].Format)
	}
	if s.LogbookFormats == nil {
		s.LogbookFormats = []ReportFormat{}
	}
	for i := range s.LogbookFormats {
		s.LogbookFormats[i].Format = normalizeFormatSeparators(s.LogbookFormats[i].Format)
	}
	s.QSLAttachLocation = strings.TrimSpace(s.QSLAttachLocation)
	s.AudioLoadLocation = strings.TrimSpace(s.AudioLoadLocation)
	s.ImportCSVLocation = strings.TrimSpace(s.ImportCSVLocation)
	s.ExportCSVLocation = strings.TrimSpace(s.ExportCSVLocation)
	s.ReportsLocation = strings.TrimSpace(s.ReportsLocation)
	return s
}

// normalizeRadio repairs the Radio tab's values, so a hand-edited config or a
// version of hamlib without a given option still yields a usable daemon
// command line. Unknown choices fall back to "Default" (the option is
// omitted).
func normalizeRadio(s Settings) Settings {
	if s.RigModel < 0 {
		s.RigModel = 0
	}
	if !containsInt(baudRateChoices, s.BaudRate) {
		s.BaudRate = defaultBaudRate
	}
	if !validOrDefault(s.DataBits, "7", "8") {
		s.DataBits = ""
	}
	if !validOrDefault(s.StopBits, "1", "2") {
		s.StopBits = ""
	}
	if !validOrDefault(s.Handshake, "None", "XONXOFF", "Hardware") {
		s.Handshake = ""
	}
	if !validOrDefault(s.DTR, "High", "Low") {
		s.DTR = ""
	}
	if !validOrDefault(s.RTS, "High", "Low") {
		s.RTS = ""
	}
	s.RemoteAddress = strings.TrimSpace(s.RemoteAddress)
	if s.PollIntervalMs != 0 && !containsInt(pollIntervalChoices, s.PollIntervalMs) {
		s.PollIntervalMs = defaultPollIntervalMs
	}
	return s
}

func containsInt(values []int, want int) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// validOrDefault reports whether v is empty ("Default") or one of allowed.
func validOrDefault(v string, allowed ...string) bool {
	if v == "" {
		return true
	}
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

// themeBackground returns the native window background colour matching the
// theme, so a window does not flash the wrong colour before the webview
// paints.
func themeBackground(theme string) application.RGBA {
	switch theme {
	case ThemeLight:
		return application.NewRGB(244, 246, 249)
	case ThemeDark:
		return application.NewRGB(30, 30, 30)
	default:
		// ThemeBlue (and the dark default) use the blue-tinted background.
		return application.NewRGB(26, 26, 46)
	}
}

// applyThemeBackground repaints every open window's native background to
// match the theme, so resizing or loading the webview never exposes a flash
// of the other palette. It is a no-op before the application exists.
func applyThemeBackground(theme string) {
	app := application.Get()
	if app == nil {
		return
	}
	background := themeBackground(theme)
	for _, w := range app.Window.GetAll() {
		w.SetBackgroundColour(background)
	}
}

// radioChanged reports whether any Radio tab field differs, which is what
// decides if the daemon has to be restarted.
func radioChanged(before, after Settings) bool {
	return before.RigModel != after.RigModel ||
		before.RemoteAddress != after.RemoteAddress ||
		before.SerialPort != after.SerialPort ||
		before.BaudRate != after.BaudRate ||
		before.DataBits != after.DataBits ||
		before.StopBits != after.StopBits ||
		before.Handshake != after.Handshake ||
		before.DTR != after.DTR ||
		before.RTS != after.RTS
}

// migrateLegacyTheme converts the pre-versioning theme keys to the current
// values while preserving the palette each user had selected.
func migrateLegacyTheme(s Settings) Settings {
	switch s.Theme {
	case "dark":
		// The old "dark" key meant the blue-tinted Blue Mode.
		s.Theme = ThemeBlue
	case "neutral":
		// The old "neutral" key meant the grey-only Dark Mode.
		s.Theme = ThemeDark
	}
	s.ThemeVersion = currentThemeVersion
	return s
}

// loadSettings reads the settings file, creating it with defaults when it
// does not exist. A missing, unreadable, or malformed file never stops
// startup: the defaults are used instead.
func loadSettings() Settings {
	path, err := settingsPath()
	if err != nil {
		log.Println("Settings:", err)
		return defaultSettings()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			def := defaultSettings()
			if saveErr := saveSettings(def); saveErr != nil {
				log.Printf("Settings: could not create %s: %v", path, saveErr)
			} else {
				log.Printf("Settings: created %s with defaults", path)
			}
			return def
		}
		log.Printf("Settings: could not read %s: %v", path, err)
		return defaultSettings()
	}

	loaded := defaultSettings()
	if err := json.Unmarshal(data, &loaded); err != nil {
		log.Printf("Settings: could not parse %s: %v", path, err)
		return defaultSettings()
	}

	// Settings written before themeVersion existed used the old theme keys.
	// Inspect the raw object so a missing field can be distinguished from the
	// default value supplied above.
	var raw map[string]json.RawMessage
	if rawErr := json.Unmarshal(data, &raw); rawErr == nil {
		if _, hasVersion := raw["themeVersion"]; !hasVersion {
			loaded = migrateLegacyTheme(loaded)
		}
	}

	// The pre-hamlib-rework file carried a "rigControl" section instead of
	// the flat Radio fields; fold it in so an old settings.json continues to
	// point the app at the same daemon, polled at the same rate.
	var legacy legacyConfig
	if legacyErr := json.Unmarshal(data, &legacy); legacyErr == nil {
		loaded = applyLegacyConfig(loaded, legacy)
	}

	return loaded.normalized()
}

// saveSettings writes the settings atomically: a temporary file in the same
// directory is renamed over the target, so an interrupted write cannot leave
// a truncated file behind.
func saveSettings(s Settings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("could not create settings directory: %w", err)
	}

	data, err := json.MarshalIndent(s.normalized(), "", "  ")
	if err != nil {
		return fmt.Errorf("could not encode settings: %w", err)
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("could not write settings: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("could not save settings: %w", err)
	}
	return nil
}

// emitEvent sends a backend event to the open windows. It is a no-op when no
// application exists yet, so service methods stay usable from tests.
func emitEvent(name string, data any) {
	app := application.Get()
	if app == nil {
		return
	}
	app.Event.Emit(name, data)
}

// currentSettings returns a copy of the live settings.
func (a *App) currentSettings() Settings {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.settings
}

// validateDirectoryLocation accepts an empty value or an existing directory.
func validateDirectoryLocation(label, path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%s location is not an existing directory: %s", label, path)
	}
	return nil
}

func validateQSLLocation(path string) error {
	return validateDirectoryLocation("QSL Attach", path)
}

func validateAudioLoadLocation(path string) error {
	return validateDirectoryLocation("Audio Load", path)
}

func validateImportCSVLocation(path string) error {
	return validateDirectoryLocation("Import CSV", path)
}

func validateExportCSVLocation(path string) error {
	return validateDirectoryLocation("Export CSV", path)
}

func validateReportsLocation(path string) error {
	return validateDirectoryLocation("Reports", path)
}

// ValidateQSLLocation reports whether path is acceptable for the Settings
// window's QSL Attach location field (empty, or an existing directory).
func (a *App) ValidateQSLLocation(path string) error {
	return validateQSLLocation(path)
}

// ValidateAudioLoadLocation reports whether path is acceptable for the
// Settings window's Audio Load location field (empty, or an existing
// directory).
func (a *App) ValidateAudioLoadLocation(path string) error {
	return validateAudioLoadLocation(path)
}

// ValidateImportCSVLocation reports whether path is acceptable for the
// Settings window's Import CSV location field (empty, or an existing
// directory).
func (a *App) ValidateImportCSVLocation(path string) error {
	return validateImportCSVLocation(path)
}

// ValidateExportCSVLocation reports whether path is acceptable for the
// Settings window's Export CSV location field (empty, or an existing
// directory).
func (a *App) ValidateExportCSVLocation(path string) error {
	return validateExportCSVLocation(path)
}

// ValidateReportsLocation reports whether path is acceptable for the Settings
// window's Reports location field (empty, or an existing directory).
func (a *App) ValidateReportsLocation(path string) error {
	return validateReportsLocation(path)
}

// GetSettings returns the current settings for the Settings window.
func (a *App) GetSettings() Settings {
	return a.currentSettings()
}

// PreviewDistanceUnit broadcasts a live distance-unit choice to the open
// windows while the Settings radio button is being changed. It does not
// modify or persist the saved settings.
func (a *App) PreviewDistanceUnit(unit string) {
	if unit != DistanceMiles {
		unit = DistanceKilometers
	}
	emitEvent("distanceUnitChanged", unit)
}

// SaveSettings validates and applies new settings from the Settings window and
// persists them.
//
// When a Radio field changed the rigctld daemon is restarted with the new
// options, and the save only takes effect once that daemon is up: a rejected
// command line (wrong rig for the port, unplugged adapter) reverts everything
// and returns hamlib's own message, which the dialog shows verbatim.
func (a *App) SaveSettings(s Settings) error {
	s = s.normalized()
	if err := validateQSLLocation(s.QSLAttachLocation); err != nil {
		return err
	}
	if err := validateAudioLoadLocation(s.AudioLoadLocation); err != nil {
		return err
	}
	if err := validateImportCSVLocation(s.ImportCSVLocation); err != nil {
		return err
	}
	if err := validateExportCSVLocation(s.ExportCSVLocation); err != nil {
		return err
	}
	if err := validateReportsLocation(s.ReportsLocation); err != nil {
		return err
	}

	a.settingsMu.Lock()
	previous := a.settings
	a.settings = s
	a.settingsMu.Unlock()
	// The rig client always talks to the address in the settings, whether or
	// not this save touched the Radio tab.
	a.config.Address = s.RadioAddress

	// Pressing Save must leave a working daemon behind: restart it when the
	// options changed, and start one if none is running (for example on a
	// first run, or after it failed to come up). A daemon that was not
	// started by this app is never restarted.
	needDaemon := radioChanged(previous, s) ||
		(s.RigModel > 0 && !a.probeDaemon(s.RadioAddress))

	if needDaemon {
		if err := a.restartDaemon(s); err != nil {
			// The old daemon is already gone, so put the previous settings
			// back in force and restart from them: a rejected change must not
			// leave the app with no radio at all.
			a.settingsMu.Lock()
			a.settings = previous
			a.config.Address = previous.RadioAddress
			a.settingsMu.Unlock()
			if restoreErr := a.restartDaemon(previous); restoreErr != nil {
				log.Printf("rigctld: could not restore the previous daemon: %v", restoreErr)
			}
			return err
		}
	}

	if err := saveSettings(s); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		return err
	}

	if needDaemon || previous.PollIntervalMs != s.PollIntervalMs {
		// Wake the poll loop so a changed interval (or "Never") applies at
		// once.
		a.wakePolling()
	}
	if needDaemon {
		emitEvent("radioRestarted", true)
	}
	if previous.Theme != s.Theme {
		// Tell the open main window about the new theme so it switches
		// immediately instead of waiting for a restart.
		applyThemeBackground(s.Theme)
		emitEvent("themeChanged", s.Theme)
	}
	if previous.DistanceUnit != s.DistanceUnit {
		// Tell the open main window to switch distance units immediately.
		emitEvent("distanceUnitChanged", s.DistanceUnit)
	}
	if previous.TimeZone != s.TimeZone {
		// Tell the open main window to switch time zones immediately.
		emitEvent("timeZoneChanged", s.TimeZone)
	}
	if previous.DateFormat != s.DateFormat {
		// Tell the open main window to switch date formats immediately.
		emitEvent("dateFormatChanged", s.DateFormat)
	}
	if previous.LoggingListMode != s.LoggingListMode {
		// Tell the open main window to switch the logging list between the
		// dynamic and persistent column layouts immediately.
		emitEvent("loggingListModeChanged", s.LoggingListMode)
	}
	if previous.ReferenceListMode != s.ReferenceListMode {
		// Tell the open main window to switch the reference list between the
		// dynamic and persistent column layouts immediately.
		emitEvent("referenceListModeChanged", s.ReferenceListMode)
	}
	if previous.LogbookMode != s.LogbookMode {
		// Tell the open Logbook window to switch between the dynamic and
		// persistent column layouts immediately.
		emitEvent("logbookModeChanged", s.LogbookMode)
	}
	if previous.Frequency10kHz != s.Frequency10kHz ||
		previous.Frequency9kHz != s.Frequency9kHz {
		// Tell the open main window which MW channel spacings to list.
		emitEvent("frequencyStepsChanged", FrequencySteps{
			Frequency10kHz: s.Frequency10kHz,
			Frequency9kHz:  s.Frequency9kHz,
		})
	}
	if previous.Location != s.Location {
		// Keep the main window's shack coordinates current for distance and
		// bearing calculations.
		emitEvent("locationChanged", s.Location)
	}
	if previous.Location != s.Location ||
		previous.Equipment != s.Equipment ||
		!equalLocationEntries(previous.Locations, s.Locations) ||
		!equalStrings(previous.Receivers, s.Receivers) ||
		!equalStrings(previous.Antennas, s.Antennas) {
		// Refresh the logging form's Location/Receiver/Antenna comboboxes.
		locationNames := make([]string, 0, len(s.Locations))
		for _, entry := range s.Locations {
			locationNames = append(locationNames, entry.Name)
		}
		emitEvent("shackChoicesChanged", ShackChoices{
			Locations: locationNames,
			Receivers: s.Receivers,
			Antennas:  s.Antennas,
			Location:  s.Location.Description,
			Receiver:  s.Equipment.Receiver,
			Antenna:   s.Equipment.Antenna,
		})
	}
	if previous.Extra1 != s.Extra1 || previous.Extra2 != s.Extra2 ||
		previous.Extra3 != s.Extra3 || previous.Extra4 != s.Extra4 ||
		previous.Report1 != s.Report1 || previous.Report2 != s.Report2 ||
		previous.Report3 != s.Report3 || previous.Report4 != s.Report4 ||
		previous.Report5 != s.Report5 || previous.Report6 != s.Report6 ||
		previous.ShowQSLInfo != s.ShowQSLInfo {
		emitEvent("customFieldsChanged", CustomFields{
			Extra1:      s.Extra1,
			Extra2:      s.Extra2,
			Extra3:      s.Extra3,
			Extra4:      s.Extra4,
			Report1:     s.Report1,
			Report2:     s.Report2,
			Report3:     s.Report3,
			Report4:     s.Report4,
			Report5:     s.Report5,
			Report6:     s.Report6,
			ShowQSLInfo: s.ShowQSLInfo,
		})
	}
	if !equalReportFormats(previous.LogbookFormats, s.LogbookFormats) {
		emitEvent("logbookFormatsChanged", LogbookFormatsPayload{Formats: s.LogbookFormats})
	}

	return nil
}
