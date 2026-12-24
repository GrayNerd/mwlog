# MW Log User Manual

MW Log is a desktop application for logging medium wave (MW / AM) radio
contacts. It controls a radio through Hamlib, looks stations up in the FCC and
ISED databases, and keeps your log in a local SQLite database.

- [1. Starting the application](#1-starting-the-application)
- [2. The main window](#2-the-main-window)
- [3. Logging a contact](#3-logging-a-contact)
- [4. Editing and deleting loggings](#4-editing-and-deleting-loggings)
- [5. Reference list (FCC / ISED)](#5-reference-list-fcc--ised)
- [6. Settings](#6-settings)
- [7. Importing reference data and loggings](#7-importing-reference-data-and-loggings)
- [8. Map window](#8-map-window)
- [9. Reports window](#9-reports-window)
- [10. Logbook window](#10-logbook-window)
- [11. Keyboard shortcuts](#11-keyboard-shortcuts)
- [12. Data storage](#12-data-storage)

---

## 1. Starting the application

Run the built binary:

```bash
bin/mwlog
```

On first start the app creates its database and settings in the per-user data
directory (see [section 13](#13-data-storage)).

## 2. The main window

![Main window](docs/manual/main-window.png)

The main window has three areas:

1. **Frequency list** (left) – every MW channel (530–1700 kHz by default).
   Click a frequency to show the stations broadcasting on it and to tune the
   radio. The button above the list shows the radio connection state.
2. **Logging list** (top right) – your saved loggings. It is filtered by the
   frequency or call sign currently in the logging form. By default its columns
   resize to fit the table width; choose **Persistent** in Settings → Appearance
   to reorder columns by dragging their headers and resize them by dragging the
   column edges. That order and the widths are remembered across restarts.
3. **Logging form** (middle right) – where you enter a contact.
4. **Reference list** (bottom right) – FCC/ISED stations for the selected
   frequency. Double-click a row to pre-fill the form. By default its columns
   fit the table width; choose **Persistent** in Settings → Appearance to
   reorder and resize them, with the layout and sort order remembered across
   restarts.

## 3. Logging a contact

![Logging form](docs/manual/main-window.png)

Fill in the form from left to right:

| Field | Notes |
| --- | --- |
| **Clock button** | Toggles automatic date/time updating. |
| **Date / Time** | Date is entered in the format chosen in Settings; the time is `HHMM`. Both are stored as UTC. A small calendar button next to the date opens a date picker. |
| **Freq** | Frequency in kHz (530–1700). |
| **Callsign** | Required. |
| **City / State/Prov / Country** | Country is an autocomplete over the built-in country list; choosing a state or province fills the country in. |
| **Power** | Day or night power, filled automatically from the station based on the logging time. |
| **Latitude / Longitude** | Station coordinates. Editing them recalculates distance, bearing, sunrise and sunset. |
| **Notes** | Free text (up to 500 characters). |
| **Extra fields** | Custom fields appear only when their labels are set in Settings → Custom. |
| **QSL Info** | Free text. The QSL block below is only shown when **Show QSL Information** is ticked in Settings → Custom. |
| **QSL Sent / Date Sent** | Tick the checkbox to show the date-sent field. |
| **Paper QSL / Electronic QSL** | Ticking either shows the **Received** date field; **Days** is calculated from Date Sent and Received. |
| **Attach / View** | Attach a JPG, TXT or PDF QSL file; the button changes to **View** once one is saved. |
| **Audio / Load** | Load an audio file; the button changes to **Play**, which opens the audio in a separate **Audio** window with its own player. |
| **Reports** | Custom report checkboxes (labels set in Settings → Reporting). |
| **Location / Receiver / Antenna** | Comboboxes filled from the lists in Settings. |

Press **Add Logging** to save the entry (**Clear** empties the form). After a
save the form resets and the logging list refreshes.

## 4. Editing and deleting loggings

In the logging list, each row has **Edit** and **Delete** actions:

- **Edit** loads the row into the form; make your changes and press
  **Update Logging** (or **Clear** to cancel the edit).
- **Delete** asks for confirmation, then removes the entry.

## 5. Reference list (FCC / ISED)

![Reference list source options](docs/manual/main-window.png)

After selecting a frequency, matching stations are listed. Choose the data
source in the header:

- **FCC Data** – US FCC database.
- **ISED Data** – Canadian ISED database.
- **Hybrid List** – ISED for Canadian stations, FCC for everything else.

The choice is remembered between runs, and the logging form’s call-sign lookup
uses the same selected source. Double-click any station row to fill the logging
form with its call sign, frequency, city, state, country, coordinates, distance
and bearing.

## 6. Settings

Open **Settings** from the app menu (or press `Ctrl+S`). The tabs are General, Radio, Custom, Reporting, and Logbook.

### General

![Settings – General](docs/manual/settings-general.png)

- **Shack Details** – saved **Location** (with latitude/longitude),
  **Receiver** and **Antenna** comboboxes. Use **+** to add entries.
- **Miscellaneous** – frequency plans (10 kHz / 9 kHz), distance units,
  date format, and time zone (IANA time zone ID; the dropdown lists a compact worldwide selection).
- **Appearance** – Light, Blue or Dark theme; **Logging List**, **Reference
  List** and **Logbook** modes (**Dynamic** fits the columns to the table width
  and locks them; **Persistent** allows column reordering and resizing and
  remembers the layout across restarts; switching back to Dynamic keeps the
  reordered fields but resets widths to fit the table; sort order is remembered
  in either mode); **Save Window
  Size/Position on Exit** and **Save Now** for saving the size and position of
  all open windows (restored when windows open again).

### Radio

![Settings – Radio](docs/manual/settings-radio.png)

Choose the **Rig** model, **Polling** interval, and the connection details
(serial port settings or a network address). Saving starts or restarts the
app's own `rigctld` daemon.

### Custom

![Settings – Custom](docs/manual/settings-custom.png)

- **Logging Form** – **Show QSL Information** shows or hides the QSL block on
  the logging form (hidden by default).
- **Custom Logging Fields** – labels for **Extra 1–4**. A labelled field
  appears on the logging form.
- **File Locations** – **QSL Attach**, **Audio Load**, **Import CSV**,
  **Export CSV** and **Reports** are the directories the corresponding file
  dialogs start in. Enter a path directly or press **Browse…** to pick the
  directory; leaving one empty defaults to your home directory. An invalid path
  is rejected with a warning dialog when saving.

### Reporting

- **Reporting** – four columns: **Organization** labels for **Report 1–6**
  (shown as checkboxes in the **Reports** box on the logging form), **Credit**
  values, a **Format** combobox per organization selecting one of the named
  formats below, and a **TimeZone** combobox per organization selecting the
  time zone used to convert its report items' dates and times.
- **Formats** – press **Add Format** to define a report line template with a
  **Name** (up to 15 characters) and a **Format** string (up to 200
  characters). Use `{field}` placeholders named like the CSV import mapping
  labels (for example `{CallSign}`, `{Date}`, `{Time}`, `{QSLInfo}`,
  `{DateSent}`, `{State}`, `{Notes}`) and `{credit}` for the organization's
  credit; database column names such as `{call_sign}` are still accepted. A
  date pattern such as `{DD/MM/YYYY}` or `{MMM DD}` can replace the date field
  to format the date. A custom label for Extra 1–4 (Settings → Custom) can be
  used as a placeholder for that extra field. Typing `{` shows matching
  available fields; clicking one or pressing Tab on the highlighted field
  inserts it with the closing `}`. Extra 1–4 appear under their custom labels
  and report checkboxes are excluded from the suggestions. Use `|` to start a
  new report column (the last column wraps); Tab otherwise moves focus
  normally.

### Logbook

The **Logbook** tab contains a **Formats** box copied from the Reporting tab.
These formats are available in the Logbook window's **Logbook Format**
combobox when printing. Each format has a **Name** and **Format** string using
`{field}` placeholders for any logging database field except ID, including
QSL fields, QSL Attachment, Audio Attachment, Location, Receiver, Antenna,
Extra 1–4, and Report 1–6, plus date patterns such as `{DD/MM/YYYY}`. Typing
`{` shows matching fields. Use `|` to start a new printed column.

## 7. Importing reference data and loggings

Press `Ctrl+I` (or choose **Import** from the menu).

![Import dialog](docs/manual/import-dialog.png)

- **Reference Data** – **Import FCC** downloads the FCC AM station list;
  **Import ISED** downloads the Canadian ISED database. Each button shows the
  date/time of its last import.
- **Logging Import** – **Import CSV** opens the mapping window, where the CSV
  file is chosen and the delimiter set.

### Mapping a CSV import

![CSV mapping window](docs/manual/csv-mapping-window.png)

1. In the mapping window, press **Choose File…** and pick the CSV (the dialog
   has a file-name entry, so a path can be typed). Set the **Delimiter** and
   press **Reload** if the file uses a different separator.
2. Choose **Append** to keep existing loggings or **Over Write** to replace
   them.
3. Map each logging field to a CSV column. **Notes** maps to one column, like
   the other fields.
4. Press **Import**. A dialog reports how many records were imported; **OK**
   closes the mapping and import windows.

Missing values are filled where possible: the country is inferred from the
state/province, missing coordinates are looked up from the ISED city table,
and distance, bearing, sunrise and sunset are calculated. Dates and times in
the CSV are treated as being in the Settings time zone and stored as UTC.

### Exporting loggings

Press `Ctrl+E` (or choose **Export** from the menu) to write loggings to a CSV
file:

1. Optionally set a **From** and/or **To** date (the calendar button opens the
   same date picker as the logging form). An empty date means no limit on that
   side.
2. Press **Choose File…** and pick an existing file to overwrite or type a new
   name.
3. Choose the **CSV Separator** (comma, semicolon, tab or pipe).
4. Press **Export**. The file gets a header row and every logging in the range,
   oldest first, with every field surrounded by double quotes.

## 8. Map window

![Map window](docs/manual/map-window.png)

Open it with `Ctrl+M` or from the menu. Countries, US states and Canadian
provinces are shaded with the best proof you hold for them:

| Colour | Meaning |
| --- | --- |
| Green | **Heard Only**: a logging with nothing else attached |
| Blue | **Audio Recording**: a logging with an audio recording attached |
| Yellow | **eQSL**: a logging with Electronic QSL ticked |
| Red | **Paper QSL**: a logging with Paper QSL ticked |

A shape takes its strongest proof, so a state with both a paper QSL and a plain
logging is red while Paper QSL is being shown. Small circle markers show
individual logged stations, filled with the same colour as their own logging
and outlined in black – hover one to see its call sign, frequency and city.

**Filter** sits in the map's upper-right corner and looks like a closed
combobox. Click it (or its triangle) to expand its box over the list of
checkboxes, and click the triangle again to close it:

- **Heard Only**, **Audio Recording**, **eQSL**, **Paper QSL** – untick a
  category to leave those loggings (and their station markers) off the map. All
  four start ticked. A shape with several loggings falls back to the strongest
  category still ticked, so unticking Paper QSL after logging the same state
  twice keeps it green rather than erasing it.
- **Domestic** – ticked (the default) highlights each logged US state and
  Canadian province separately, as before. Unticked, the United States and
  Canada are each highlighted as a single country, so every state or province
  takes the country's own colour. Only applies while **Countries** is ticked.
- **Stations** – ticked (the default) shows the station markers; unticked hides
  them, leaving only the shaded countries and states.
- **Countries** – ticked (the default) colours the countries, states and
  provinces; unticked leaves every shape plain (its normal grey world-map
  look), so only the station markers are coloured. The category boxes above
  still decide which markers and shades appear.

**Legend** sits directly below the Filter box. Its box expands the same way and
shows a colour sample with the name of each category. The two boxes open
independently, so the Filter list and the Legend can be visible at the same
time.

## 9. Reports window

Open it with `Ctrl+R` (or choose **Reports** from the menu). The window opens
blank: no organization or date is selected and the report area is empty. Pick
an **Organization** (one of the labelled organizations from Settings →
Reporting); **From Date** is filled with the last date a report was run for
that organization, which you can use as displayed or change with the calendar
popup. Press **Generate** next to the date to build the report. The preview
lists every logging whose report checkbox is ticked for that organization on
or after the selected date, ordered by the first `{field}` in the
organization's format, with each placeholder replaced by the logging's value.
Stored UTC dates and times are shown in the selected time zone, matching the
logging form's Date and Time fields, and the date filter compares the
converted local date. The first field sits in its own column and the rest in a
second; `|` in the format starts additional columns and the last column wraps,
with a blank line between loggings. **Copy** copies the report box's contents
to the clipboard. **Save As** opens a file dialog and saves the same text to a
text file, starting in the Settings **Reports** location (or your home
directory when blank). **Print** opens the print dialog and saves today as the
organization's last report date; the report stays visible in the box. **OK**
(or the window's close button) closes the window without saving anything.

## 10. Logbook window

Open it with `Ctrl+L` or choose **Logbook** from the menu. The window shows
every logging in a Tabulator table. **Start Date** and **End Date** use the same
date fields and calendar popup as the logging form and default to the earliest
and latest logging dates; the table updates as you type with a short debounce.
Each column header has its own filter field and can sort the table. Columns that
hold a tick box (QSL Sent, Paper QSL, Electronic QSL, the QSL and audio
attachment indicators, and the report checkboxes) show a **checkbox** in the
header instead of a text field: tick it to keep only the rows with that box
ticked, and untick it to show every row again. Clicking the checkbox changes the
filter without changing the sort order. Header filters are not remembered when
the program restarts. The
**Columns** combobox opens a checkbox list of every logging database field,
including QSL fields, attachment indicators, location/receiver/antenna, and
the extra/report fields whose labels are defined in Settings. Checked fields
are shown and unchecked fields are hidden; only the original core fields start
visible, while all newer fields start hidden. The list stays open while
toggling boxes and closes on **Esc** or when tabbing to another field. Logbook
table columns follow the **Logbook** Dynamic/Persistent setting in Settings →
Appearance. Columns are resizable in either mode; in Persistent mode column
order, widths and hidden columns are remembered across restarts, and the
column sort order is remembered in either mode.

Beside the Filter box is a **Print** box. Choose a **Logbook Format** defined on
the Settings → Logbook tab and press **Print**. The currently filtered rows
are printed in the Tabulator's current sort order; the format's field order
does not change the row order. Use `|` in the format to start a new printed
column.

## 11. About and licence

Choose **About MW Log** from the menu (it sits just above **Exit**) to open the
About window. It shows the application version, the copyright line, a link to the
project page at <https://github.com/GrayNerd/mwlog> (clicking it opens your web
browser), the full text of the MIT License this copy of MW Log is released under,
and the third-party software and data the program is built from, with each one's
licence.

## 12. Keyboard shortcuts

| Shortcut | Action |
| --- | --- |
| `Ctrl+M` | Open the map window |
| `Ctrl+L` | Open the Logbook window |
| `Ctrl+R` | Open the Reports window |
| `Ctrl+S` | Open Settings |
| `Ctrl+I` | Open the Import dialog |
| `Ctrl+E` | Open the Export dialog |
| `Ctrl+Q` | Exit |

## 13. Data storage

Everything is stored per user:

| File | Purpose |
| --- | --- |
| `settings.json` | All preferences (see below) |
| `mwlog.db` | SQLite database of loggings |
| `FCCData.json` / `ISEDData.json` | Cached station lists |
| `ISEDCities.json` | Cached city coordinates used by imports |
| `FCCImportTime.txt` / `ISEDImportTime.txt` / `LoggingImportTime.txt` | Last import timestamps |
| `ReferenceListSource.txt` | Last reference-list source |
| `ReportDates.json` | Last report date per organization |
| `WindowGeometry.json` | Saved window sizes and positions |
| `LoggingListLayout.json` | Saved logging-list column order, widths and sort order |
| `ReferenceListLayout.json` | Saved reference-list column order, widths and sort order |
| `LogbookLayout.json` | Saved Logbook column order, widths, visibility and sort order |

On Linux these live in `~/.local/share/mwlog/` (production) or
`~/.local/share/mwlog-dev/` (development builds). Back up
`mwlog.db` and `settings.json` to preserve your log and preferences.
