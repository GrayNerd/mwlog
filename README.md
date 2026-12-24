# MW Log

MW Log is a desktop application for logging medium wave (MW) radio contacts.
It is built with **Go** and **Svelte 5** using **Wails v3**, and provides a
fast, themeable interface for amateur radio operators and DX listeners to track
their MW band listening activities.

A step-by-step guide with screen captures is in
[USER-MANUAL.md](USER-MANUAL.md).

## Features

- **Real-time radio control** — connect to radios through Hamlib's `rigctld`,
  poll the current frequency/mode, and tune from the app.
- **MW frequency logging** — log contacts across the medium wave band
  (530–1700 kHz) with date/time, callsign, city, state/province, country,
  notes, QSL details (QSL Info, QSL Sent + Date Sent, Paper QSL,
  Electronic QSL + Received date, calculated Days), QSL/audio attachments,
  up to four custom extra fields, six report checkboxes, and the
  Location/Receiver/Antenna used. The frequency list can show the Americas
  10 kHz plan, the 9 kHz plan, or both.
- **QSL and audio attachments** — attach a JPG, TXT, or PDF QSL file and view
  it later; load an audio clip and play it in its own Audio window, where it can
  also be deleted. The whole QSL block can be hidden from Settings → Custom.
- **Custom logging fields** — define labels for four extra fields in Settings;
  labeled fields appear on the logging form and are stored/imported with each
  logging.
- **Report checkboxes** — up to six custom report fields (Settings → Reporting)
  appear in a box beside the QSL controls when labelled, in Organization and
  Credit columns. Each organization can be given a report format and printed
  from the **Reports** window (`Ctrl+R`).
- **Shack fields on the logging form** — Location, Receiver, and Antenna
  comboboxes use the lists saved in Settings and default to the selected
  Settings values.
- **Date pickers** — the logging Date, Date Sent, and Received fields show/accept
  dates in the Settings date format with built-in calendar popups.
- **Country autocomplete** — the logging form’s Country field searches a
  reference list; only countries from that list are accepted. The United
  States is listed as “United States” and mapped to the full GeoJSON name on
  the map.
- **FCC and ISED station databases** — download and search the FCC MW station
  database and Canada’s ISED AM table, filtered by frequency. The list can show
  FCC data, ISED data, or a hybrid that uses ISED for Canadian stations and FCC
  data for the rest. Double-click a station row to pre-fill the logging form;
  typing a call sign in the logging form looks it up in whichever list source
  is selected.
- **Map view** — colour logged countries and US states/Canadian provinces by
  the best proof held for them: green for **Heard Only**, blue for an **Audio
  Recording**, yellow for **eQSL** and red for **Paper QSL**. A **Filter**
  dropdown in the map's upper-right corner ticks the categories to show, and a
  **Legend** dropdown below it keys the colours. Ticking **Domestic** highlights
  individual US states and Canadian provinces; clearing it treats each country
  as a single shape. **Stations** shows or hides the station markers, and
  **Countries** shows or hides the country/state shading.
- **Logbook** — open a separate Logbook window (`Ctrl+L`) showing every logging
  in a filterable, sortable table. Filter by start/end date or by any column
  (tick-box columns get a checkbox filter), choose which columns are visible, use
  Dynamic or Persistent column layout,
  and print the currently filtered rows with a Logbook format defined in
  Settings → Logbook.
- **Location information** — automatic distance, bearing, sunrise and sunset
  for logged stations. Editing the latitude or longitude recalculates all four.
- **Saved shack details** — manage locations (with coordinates), receivers, and
  antennas as comboboxes, adding new entries through a small dialog.
- **Display preferences** — distances shown in kilometres or miles as whole
  numbers, coordinates shown to three decimal places, a selectable logging time
  zone, and three themes (Light, Blue, Dark).
- **UTC storage** — logging times are entered in the selected time zone but
  always stored as UTC and converted back for display.
- **Filtering** — filter log entries by callsign or frequency.
- **Local persistence** — log entries are stored in SQLite; settings and FCC
  data live in the per-user data directory.

## Requirements

- **Go 1.26 or newer**
- **Node.js 22.12 or newer and npm**
- **Wails v3 CLI**
  (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`)
- A **C compiler** (GCC/Clang), used by CGO for the SQLite driver
- **Hamlib** (optional, for radio control)
- On Linux, the GTK4/WebKitGTK libraries required by Wails v3

## Build

### From source

```bash
git clone <repository-url>
cd mwlog
wails3 build                 # production build
wails3 build DEV=true        # development build
```

Both commands install the frontend dependencies, generate bindings and assets,
and compile the binary into `bin/`. Development builds use a separate data
directory so they never modify your production log database or settings.

### Build tasks

Wails v3 uses a `Taskfile.yml`-based build system:

```bash
wails3 build                 # Build the production binary (uses mwlog data)
wails3 build DEV=true        # Build the development binary (uses mwlog-dev data)
wails3 dev                   # Run in development mode with hot reload
wails3 task run              # Run the built binary
wails3 task package          # Production package (AppImage/deb/rpm, .app/dmg, NSIS)
wails3 build GOOS=windows    # Production cross-compile
wails3 build DEV=true GOOS=windows  # Development cross-compile
```

## Usage

1. **Launch the application** — run `bin/mwlog`.
2. **Configure settings** — open the app menu and choose **Settings**
   (`Ctrl+S`). The dialog has four tabs:
   - **General** — shack details, frequency plans, distance units, and
     appearance.
   - **Radio** — rig model, polling, and CAT/serial configuration.
   - **Custom** — show or hide the QSL block and labels for the four extra
     logging-form fields.
   - **Reporting** — organizations, credits, and report formats.
   - **Logbook** — report-style formats for printing the Logbook window.
3. **Connect the radio** (optional) — make sure `rigctld` is running and the
   settings match your radio.
4. **Log a contact** — fill in the logging form:
   - date and time (UTC, auto-updating by default)
   - frequency (kHz)
   - callsign
   - city, state/province, country (city names use the same capitalization as
     data; type in Country to search the list and select an entry)
   - power (day or night power filled from the selected station based on
     the logging time)
   - notes
   - latitude and longitude (editing these recalculates distance, bearing,
     sunrise, and sunset)
   - QSL Info, QSL Sent (with Date Sent), Paper QSL, Electronic QSL (with
     Received date), calculated Days, QSL attachment (Attach/View, with a
     Delete button once attached), and an audio attachment (Load/Play, which
     opens the Audio window, with a Delete button once loaded)
   - report checkboxes whose labels are set in Settings
   - Location, Receiver, and Antenna comboboxes (from the Settings lists)
   - any custom extra fields whose labels are set in Settings
5. **Browse stations** — pick a frequency in the left panel to list
   matching stations, then double-click a row to pre-fill the form.
6. **Review logs** — every logged contact appears in the main table. An empty
   filter result leaves the table blank.
7. **Open the map** — choose **Map** (`Ctrl+M`) to see logged countries/states
   and station markers, coloured by the best proof held (green heard, blue with
   a recording, yellow eQSL, red paper QSL). The **Filter** dropdown in the
   upper-right corner picks which categories to show and whether US states and
   Canadian provinces are highlighted individually; **Legend** below it keys the
   colours. Station markers share the colours. Hover a marker to see its
   callsign, frequency, and city.
8. **Print a report** — choose **Reports** (`Ctrl+R`), pick an organization
   and the starting date, then **Print**.
9. **Open the logbook** — choose **Logbook** (`Ctrl+L`) for a separate window
   listing all loggings with date-range and per-column filtering, sorting, and
   a column chooser.

## Settings

### General

- **Shack Details**
  - **Location** — a combobox of saved locations. Selecting one copies its
    latitude/longitude into the fields below. The **+** button opens a dialog to
    add a location (name, latitude, longitude); the new entry is added to the
    combobox and selected.
  - **Latitude / Longitude** — coordinates for the selected location (also
    editable by hand).
  - **Receiver** and **Antenna** — comboboxes of saved names. Their **+**
    buttons open a single-field dialog to add a new name.
- **Miscellaneous**
  - **Frequencies** — choose which medium wave channel plans the main
    frequency list shows: **10 kHz** (Americas, 530–1700 kHz) and/or **9 kHz**
    (531–1602 kHz). **10 kHz** is enabled by default, and at least one plan
    always remains selected. The main list updates when settings are saved.
  - **Distance** — show distances in **Kilometers** or **Miles**. Distances are
    always displayed as whole numbers; changing the unit does not alter stored
    data.
  - **Date Format** — how dates are shown and entered in the logging form and
    logging list: **YYYY-MM-DD**, **MM-DD-YYYY**, or **DD-MM-YYYY**. Dates are
    always stored internally in ISO form.
  - **Time Zone** — an IANA time zone ID. The dropdown offers a compact list
    covering every current UTC offset (including half- and quarter-hour
    offsets), DST variants, and non-changing zones such as Saskatchewan,
    Yukon, Arizona, and `UTC`. Times are always stored in UTC; choosing a zone
    only changes entry and display. Sunrise and sunset are shown in the same
    zone. Old friendly names migrate when settings load; all zones follow their
    IANA daylight saving rules.
- **Appearance**
  - **Theme** — Light Mode, Blue Mode, or Dark Mode.
  - **Logging List** — **Dynamic** (default) fits the logging-list columns to
    the table width and keeps them fixed. **Persistent** lets you drag columns
    into a new order and resize them; that layout is saved and restored across
    restarts. The table's sort order is saved in either mode and restored with
    its header arrow on the next launch. Switching from Persistent back to
    Dynamic keeps the reordered fields but recalculates their widths for the
    current table width.
  - **Reference List** — the same **Dynamic** (default) / **Persistent**
    choices for the station reference table, with its own saved order, column
    widths and sort order.
  - **Logbook** — **Dynamic** (default) / **Persistent** choices for the
    Logbook window table. Logbook columns are resizable in both modes;
    Persistent also remembers column order, widths and hidden columns, and the
    sort order is remembered in either mode.
  - **Save Window Size/Position on Exit** — when ticked, the size and position
    of every open window are saved when the application exits. **Save Now**
    saves the currently open windows immediately. Closed windows keep their
    previously saved geometry. Saved geometry is restored when the application
    starts or a window is opened; otherwise the window's default size and
    position apply.

New combobox entries are kept in memory and saved with the rest of the form
when **Save Settings** is pressed.

### Custom

- **Show QSL Information** — when ticked, the logging form shows its QSL block
  (QSL Info, QSL Sent with Date Sent, Paper/Electronic QSL with the Received
  date and Days, the QSL Attach/View button, and the Audio Load/Play button,
  each with their Delete buttons). When unticked the block is hidden and the
  Reports box, if any report labels are set, shrinks to a single left-aligned
  row of entries. It is unticked by default.
- **File Locations** — **QSL Attach**, **Audio Load**, **Import CSV**,
  **Export CSV** and **Reports** are the directories the QSL Attach, Audio
  Load, Import CSV, Export CSV and Reports Save As file dialogs open in. Type a
  path directly or press **Browse…** to choose a directory. Leaving one empty
  uses the user's home directory; a path that is not an existing directory is
  rejected with a Warning dialog when saving.
- **Extra 1** to **Extra 4** — labels for the four custom logging fields.
  Entering a label displays that field on the logging form; leaving it empty
  hides the field. Labels and values are saved with the logging record.

### Reporting

- **Reporting** — four columns of six rows: **Organization** labels for
  **Report 1** to **Report 6** (they become the checkboxes in the logging
  form's **Reports** box), **Credit** values, a **Format** combobox that
  selects one of the named formats defined below for each organization, and a
  **TimeZone** combobox listing the Settings time zones. The organization's
  TimeZone controls the UTC-to-local conversion (and date filtering) of its
  report items. Empty Format and TimeZone comboboxes stay blank; a blank
  TimeZone falls back to the General time zone when the report is generated.
- **Formats** — named report line templates. **Add Format** adds a row with a
  **Name** (up to 15 characters) and a **Format** string (up to 200
  characters). Use `{field}` placeholders named like the CSV import mapping
  labels — for example `{CallSign}`, `{Frequency}`, `{Date}`, `{Time}`,
  `{State}`, `{QSLInfo}`, `{QSLSent}`, `{DateSent}`, `{PaperQSL}`,
  `{ElectronicQSL}`, `{DateRcvd}`, `{Notes}` — and `{credit}` for the
  organization row's Credit value. Database column names such as
  `{call_sign}` are still accepted. A date format pattern such as
  `{DD/MM/YYYY}` (22/12/2026) or `{MMM DD}` (DEC 22) can be used in place of
  the date field; tokens are `YYYY`, `YY`, `MMMM`, `MMM`, `MM`, `M`, `DD`,
  `DDD`, `D`. A custom label defined for `Extra 1`–`Extra 4` on the Custom
  tab can be used as a placeholder for that extra field (for example `{blah}`
  when Extra 1 is labelled `blah`). Use `|` to start a new report column
  (for example `{CallSign}|{Frequency}`). Typing `{` in a Format field shows
  a list of matching available fields; clicking one or pressing Tab on the
  highlighted field inserts the field and closing `}`; Extra 1–4 appear under
  their custom labels and the report checkboxes are not listed in the
  suggestions. Unknown placeholders are rejected when a report is generated.

### Logbook tab

The **Logbook** tab has the same **Formats** box as the Reporting tab, used for
printing the Logbook window. Formats use `{field}` placeholders for any logging
database field except `id` (including QSL fields, attachment indicators,
location/receiver/antenna, Extra 1–4, and Report 1–6), plus date format
patterns such as `{DD/MM/YYYY}`. Use `|` to start a new column. The available
fields list in the editor lists every database field except ID.

### Radio

The Radio tab describes the rig completely. On save the backend starts (or
restarts) its own `rigctld` daemon from these values, and reports Hamlib's own
error if the command line is rejected. A daemon that was not started by this
app is never restarted.

The CAT control box adapts to the selected backend:

- **Serial rigs** show a serial port list plus baud rate, data bits, stop bits,
  handshake, and optional DTR/RTS control lines.
- **Network backends** (Hamlib's *NET rigctl*) show a host:port address.
- **Port-less backends** need no connection settings.
- **Dummy backends** (Hamlib's *Dummy* and *Dummy No VFO*) are virtual. The app
  neither tunes nor polls them, so frequency selection only updates the log
  form.

## Radio control integration

MW Log talks to a `rigctld` daemon using Hamlib's network rig control protocol.
You can let the app manage its own daemon (configured from the Radio tab) or
connect to one you started yourself:

```bash
rigctld -m <model> -r <device> -p <port>
```

Set the address in the Radio tab (default `localhost:4532`). The app polls the
frequency at the configured interval (or never, if you choose *Never*).

## FCC and ISED databases

The FCC station data is downloaded from the FCC AM Query service (530–1700
kHz) and cached as `FCCData.json`; the Canadian data is extracted from the
ISED `baserad.zip` archive (`amstatio.dbf`) and cached as `ISEDData.json`.
Both live in the per-user data directory.

Choose **Import** (`Ctrl+I`) from the app menu, then press **Import FCC** or
**Import ISED** in the dialog. Each import replaces only its own
stored list and records the import date shown beside the button. On first run,
when no FCC station data exists yet, the dialog opens automatically.

The reference list header’s **FCC Data**, **ISED Data** and **Hybrid List**
buttons choose which stored list the table shows. **Hybrid List** uses ISED data for
Canadian stations and FCC data for all other countries. The logging form’s
call-sign lookup uses the same selected source: FCC only, ISED only, or the
hybrid combination.

ISED rows are filtered to valid call signs. US and Canadian rows must look
like a legal US (`K`/`W` plus two or three letters) or Canadian (`C` plus a
second letter B–K, or the historical `VO` prefix, plus two or three letters)
call sign with an optional numeric/hyphen/parenthesised transmitter suffix.
City names and other malformed entries such as `PROSSER` or calls with invalid
embedded numbers are skipped. A leading numeric prefix is handled as before:
rows whose digits are followed by a legal call sign (for example `850CFSR`)
are imported under that call sign with status **CP**, while US placeholders
built from the state code and the first two letters of the city (for example
`WA` + `Airway Heights` → `WAAI`) are still skipped. Other countries must
match the logging form's basic call-sign format (letters, numbers and hyphens,
at least one letter, no spaces, up to 12 characters). Stations with a zero
latitude or longitude take their coordinates from the matching province/city
row in `city.dbf`. When the table lists the same station on a frequency more
than once, later rows fill in missing details, and a zero day or night power
is replaced by a non-zero value from the later row.

## Logging CSV import

The **Import** dialog also has a **Logging Import** section for importing log
entries from a CSV file. Press **Import CSV** to open the mapping window, where
**Choose File…** picks the CSV (a file-name entry is available) and the
delimiter is set, then map CSV columns to logging fields.

- Choose **Append** to add rows after existing loggings, or **Over Write** to
  replace existing loggings before importing.
- Set the **Delimiter** (default `,`; also supports `;`, `tab`, `|`) and press
  **Reload** if the file uses a different separator.
- If the CSV has no recognizable header row, columns are named `Column 1`,
  `Column 2`, etc.
- The **Notes** field maps to one CSV column, like the other fields.
- Mappings are also available for **QSL Info**, **QSL Sent**, **Date Sent**,
  **Paper QSL**, **Electronic QSL**, **Date Rcvd**, **Extra 1–4**,
  **Report 1–6**, **Location**, **Receiver**, and **Antenna**. Checkbox fields
  accept values such as `1`, `true`, `yes`, `y`, `x`, `on`, or `checked`.
- Date and time values in the CSV are interpreted in the time zone selected in
  Settings and converted to UTC for storage (same as manual logging).
- If a row’s country is empty but state/province is present, the country is
  inferred from the state/province.
- If latitude or longitude is missing, coordinates are looked up from the ISED
  city table (cached during an ISED import; falls back to stored ISED station
  coordinates when available).
- Missing distance, bearing, sunrise, and sunset are calculated during import.
  Distance and bearing use the shack coordinates from Settings → General
  (falling back to the built-in default when unset).
- A last-import date/time is shown beside each import button.

## Logging CSV export

Choose **Export** (`Ctrl+E`) from the app menu to write loggings to a CSV
file:

- **Date Range** – optional **From**/**To** dates (with the logging form's
  calendar popup). Leave a date empty to include everything on that side.
- **File** – **Choose File…** opens a save dialog; pick an existing file to
  overwrite or type a new name.
- **CSV Separator** – comma, semicolon, tab or pipe.
- **Export** writes a header row plus every selected logging (oldest first),
  with every field surrounded by double quotes (`"`); quotes inside a value
  are doubled. The columns match the import mapping, so an export can be
  re-imported.

## Logbook

Choose **Logbook** (`Ctrl+L`) from the app menu to open the Logbook window. It
shows every logging in a table whose columns can be sorted and filtered
individually from their header fields. Above the table, **Start Date** and
**End Date** use the logging form's date controls and default to the earliest
and latest logging dates. Both date inputs debounce while typing.

The **Columns** combobox opens a checkbox list of every logging database field,
including QSL fields, attachments, shack fields, and the extra/report fields
whose labels are defined in Settings; checked fields are visible and unchecked
fields are hidden. Only the existing core fields start visible; all newer
fields start hidden. The list stays open while boxes are toggled and closes on
**Esc** or when tabbing to another field. The table uses the same
Dynamic/Persistent layout behavior as the other lists; Logbook columns can be
resized in either mode, and Persistent saves order, widths and hidden columns
in `LogbookLayout.json`. The current column sort order is saved there in either
mode and restored when the Logbook opens again.

Beside the Filter box is a **Print** box with a **Logbook Format** combobox
listing the formats defined on Settings → Logbook and a **Print** button. The
Print button opens the system print dialog and prints the currently filtered
rows in the same order as the Tabulator table (the format's field order does
not affect row sorting). Each `{field}` is replaced using the Logbook format,
and `|` starts a new printed column.

## Reports

Choose **Reports** (`Ctrl+R`) from the app menu to open the Reports window:

- **Organization:** combobox of the organizations (report labels) defined in
  Settings → Reporting. The window opens blank; selecting an organization
  fills **From Date:** with the last date a report was run for it.
- **From Date:** date selector (same text field and calendar as the logging
  form). Select another date to override the last-run date.
- Press **Generate** (beside the date selector) to build the report. Nothing is
  generated automatically when the form opens or the fields change. The
  preview then shows every logging whose report checkbox for that organization
  is ticked and whose date (in the selected time zone) is on or after the
  selected date, ordered by the first `{field}` placeholder in the
  organization's format. Dates and times in the report follow the logging
  form's rules: `date_heard`/`time_heard` and date-format placeholders are
  converted from stored UTC to the selected time zone. That first field becomes
  its own column and the rest forms a second. If the format contains `|`
  separators, each column-marker segment becomes its own column and the last
  column wraps. Each line is the format with every placeholder replaced by the
  logging's value (and `{credit}` by the organization's credit); a blank line
  separates loggings.
- **Copy** copies the report box's contents to the clipboard (columns separated
  by tabs, a blank line between loggings). **Save As** opens a file dialog and
  writes the same report text to a `.txt` file; the dialog starts in the
  Settings **Reports** file location (or the home directory when blank).
- **Print** opens the system print dialog and records today as the
  organization's last report date; the report stays visible in the box.
  **OK** (or the window's close button) closes the window without saving
  anything.

## Keyboard shortcuts

| Shortcut | Action              |
| -------- | ------------------- |
| `Ctrl+M` | Open the map window |
| `Ctrl+L` | Open the Logbook window |
| `Ctrl+R` | Open the Reports window |
| `Ctrl+S` | Open Settings       |
| `Ctrl+I` | Open the Import dialog |
| `Ctrl+E` | Open the Export dialog |
| `Ctrl+Q` | Exit                |

## Data and configuration

Settings, the log database, and cached FCC data are stored in the per-user data
directory resolved by `go-app-paths`. Production builds use
`~/.local/share/mwlog/` on Linux; development builds (`wails3 build DEV=true`
and `wails3 dev`) use `~/.local/share/mwlog-dev/` so they cannot overwrite
production data. On first start, files left next to the executable by older
versions are migrated into the active directory.

| File                    | Purpose                                       |
| ----------------------- | --------------------------------------------- |
| `settings.json`         | User preferences (see below)                  |
| `mwlog.db`              | SQLite database of logged contacts            |
| `FCCData.json`          | Cached FCC station data                       |
| `ISEDData.json`         | Cached ISED station data                      |
| `ISEDCities.json`       | Cached ISED city coordinate lookup            |
| `FCCImportTime.txt`     | Last FCC import timestamp                     |
| `ISEDImportTime.txt`    | Last ISED import timestamp                    |
| `LoggingImportTime.txt` | Last CSV logging import timestamp             |
| `ReferenceListSource.txt` | Last selected reference-list source         |
| `ReportDates.json`      | Last date a report was run for each organization |
| `WindowGeometry.json`   | Saved size and position for each window name  |
| `LoggingListLayout.json` | Saved logging-list column order, widths and sort order |
| `ReferenceListLayout.json` | Saved reference-list column order, widths and sort order |
| `LogbookLayout.json`    | Saved Logbook column order, widths, visibility and sort order |

Example `settings.json`:

```json
{
  "radioAddress": "localhost:4532",
  "rigModel": 0,
  "remoteAddress": "localhost:4532",
  "serialPort": "",
  "baudRate": 19200,
  "dataBits": "",
  "stopBits": "",
  "handshake": "",
  "dtr": "",
  "rts": "",
  "pollIntervalMs": 2000,
  "theme": "blue",
  "themeVersion": 2,
  "distanceUnit": "km",
  "timeZone": "UTC",
  "dateFormat": "YYYY-MM-DD",
  "loggingListMode": "dynamic",
  "referenceListMode": "dynamic",
  "logbookMode": "dynamic",
  "frequency10kHz": true,
  "frequency9kHz": false,
  "location": {
    "description": "",
    "latitude": "",
    "longitude": ""
  },
  "equipment": {
    "receiver": "DefaultReceiver",
    "antenna": ""
  },
  "locations": [],
  "receivers": [],
  "antennas": [],
  "extra1": "",
  "extra2": "",
  "extra3": "",
  "extra4": "",
  "report1": "",
  "report2": "",
  "report3": "",
  "report4": "",
  "report5": "",
  "report6": "",
  "credit1": "",
  "credit2": "",
  "credit3": "",
  "credit4": "",
  "credit5": "",
  "credit6": "",
  "formats": [],
  "logbookFormats": [],
  "format1": "",
  "format2": "",
  "format3": "",
  "format4": "",
  "format5": "",
  "format6": "",
  "timeZone1": "UTC",
  "timeZone2": "UTC",
  "timeZone3": "UTC",
  "timeZone4": "UTC",
  "timeZone5": "UTC",
  "timeZone6": "UTC",
  "showQslInfo": false,
  "saveWindowGeometry": false,
  "qslAttachLocation": "",
  "audioLoadLocation": "",
  "importCsvLocation": "",
  "exportCsvLocation": "",
  "reportsLocation": ""
}
```

`theme` is one of `light` (Light Mode), `blue` (Blue Mode), or `dark` (Dark Mode).
`distanceUnit` is `km` or `mi`. `timeZone` is any valid IANA time zone ID
(for example `America/Chicago`, `Europe/London`, or `Asia/Tokyo`); conversions
to and from stored UTC follow the zone's IANA daylight saving rules. The
Settings dropdown shows the curated list, and automatically adds an already
saved zone if it is not in that list.
`dateFormat` is `YYYY-MM-DD`, `MM-DD-YYYY`, or
`DD-MM-YYYY`; stored dates remain ISO. `loggingListMode`, `referenceListMode`
and `logbookMode` are `dynamic` (default; columns fit the table width and are
locked) or `persistent` (columns can be reordered and resized). Their order and
widths and sort order are saved in `LoggingListLayout.json`,
`ReferenceListLayout.json` and `LogbookLayout.json`; the Logbook layout also
records hidden columns.
`formats` and `logbookFormats` are the named report and Logbook templates from
the Reporting and Logbook tabs' Formats boxes. `frequency10kHz` and
`frequency9kHz` select the channel plans shown in the main frequency list; the
default is the 10 kHz plan, and at least one is always enabled. `extra1`–`extra4` hold the
custom labels for the logging form's extra fields (empty hides the field);
`report1`–`report6` hold the labels for the logging form's report checkboxes
(empty hides that checkbox), listed in the Organization column. `credit1`–`credit6` are the Credit column values. `formats` is the list of named report
templates (`name` and `format`), and `format1`–`format6` select which of those
names each organization uses. `timeZone1`–`timeZone6` select the report time
zone per organization (blank falls back to `timeZone` when generating).
`showQslInfo` controls whether the logging form
shows its QSL block. `saveWindowGeometry` controls saving all open windows'
size and position on exit (the Save Now button saves them immediately; saved
geometry lives in `WindowGeometry.json`). `qslAttachLocation`, `audioLoadLocation`,
`importCsvLocation`, `exportCsvLocation` and `reportsLocation` are the
directories the QSL Attach, Audio Load, Import CSV, Export CSV and Reports Save
As file dialogs open in (empty uses the user's home directory; otherwise each
must exist).

## Development

### Run in development mode

```bash
wails3 dev
```

This starts a development server with hot reload for the frontend.

### Regenerate frontend bindings

The frontend calls the Go backend through generated bindings in
`frontend/bindings/`. After changing exported methods or models on the `App`
service, regenerate them:

```bash
wails3 task generate:bindings
```

### Project structure

```text
mwlog/
├── main.go               # Wails application entry point and event registration
├── app.go                # App service: window/menu setup, log storage, model types
├── appdata.go            # Per-user data paths and legacy data migration
├── appdata_dev.go        # Development data directory (no production tag)
├── appdata_production.go # Production data directory (production tag)
├── settings.go           # Settings model, persistence, validation, save events
├── settingswindow_*.go   # Platform-specific settings-window behaviour
├── titlebar_*.go         # Platform-specific title-bar behaviour
├── hamlib.go             # Hamlib constants/helpers
├── rigdaemon.go          # rigctld daemon lifecycle
├── rigmodels.go          # Hamlib rig model list
├── importFCC.go          # FCC data import and distance/bearing maths
├── importISED.go         # ISED archive download and amstatio.dbf parsing
├── importLoggings.go     # Logging CSV selection/mapping/import and sun times
├── exportLoggings.go     # Logging CSV export (date range, separator, save dialog)
├── reports.go            # Report generation (formats, credits), last-run dates, printing
├── logbooklayout.go      # Saved Logbook column order/widths/visibility (LogbookLayout.json)
├── attachments.go        # QSL and audio attachment storage/view/play helpers
├── filedialog.go         # Native/zenity file picker helper
├── process_alive_*.go    # Platform-specific process checks
├── build/docker/         # Dockerfile for CGO cross-compilation (wails-cross)
├── Taskfile.yml          # Build system entry point
├── frontend/
│   ├── src/
│   │   ├── App.svelte            # Main window
│   │   ├── Map.svelte            # Map window: coverage and station markers
│   │   ├── mapfilter.js          # Map categories, colours, Filter/Legend options
│   │   ├── main.js               # Entry point (main vs. settings/map window)
│   │   ├── countries.js          # Country reference list and matching helpers
│   │   ├── theme.js / theme.css  # Shared theme palettes and helpers
│   │   ├── units.js              # Distance/coordinate formatting and store
│   │   └── components/
│   │       ├── LoggingForm.svelte
│   │       ├── LoggingList.svelte
│   │       ├── Logbook.svelte
│   │       ├── LoggingImportMapping.svelte
│   │       ├── ExportDialog.svelte
│   │       ├── ReportsDialog.svelte
│   │       ├── FCCImportDialog.svelte
│   │       ├── ReferenceList.svelte
│   │       ├── FreqList.svelte
│   │       └── SettingsDialog.svelte
│   ├── bindings/                 # Generated Wails v3 JS bindings
│   └── package.json
└── build/                        # Build configuration, icons, packaging assets
```

## Contributing

1. Fork the repository and create a feature branch.
2. Make your changes and build (`wails3 build` for production, or
   `wails3 build DEV=true` for development).
3. Run the tests with `wails3 task test` (Go and frontend, the same suites CI
   runs). `go test ./...` on its own also works straight from a fresh clone — no
   frontend build needed, because `frontend/dist/index.html` is a tracked
   placeholder that `wails3 build` later overwrites.
4. Commit, push, and open a pull request.

CI runs on every pull request: Go vet, gofmt, `go test ./...`, a production-tag
compile, and the frontend tests and build.

## License

MW Log is released under the MIT License. The full text is in
[LICENSE](LICENSE), and the same text is shown inside the application under
**About MW Log** in the menu.

Bundled and linked components keep their own licences: Wails, Svelte,
Tabulator, go-sqlite3 and SunCalc are MIT or BSD-licensed; Hamlib is LGPL-2.1
and is used through its `rigctld` daemon; OpenLayers is BSD-2-Clause; map data
is © OpenStreetMap contributors under the ODbL. The **About** window lists them
all.

## Acknowledgments

- Built with [Wails](https://wails.io/) — Go and web technologies.
- Uses [Hamlib](https://hamlib.github.io/) for radio control.
- FCC data integration for MW station information.
- [Tabulator](https://tabulator.info/) for data tables.
- [OpenLayers](https://openlayers.org/) for the map window.
- Map data © [OpenStreetMap](https://www.openstreetmap.org/copyright)
  contributors.
- [SunCalc](https://github.com/mourner/suncalc) for sunrise/sunset calculations.
