# HANDOFF

Working notes for whoever picks up **MW Log** next. Read this together with
`README.md` (user-facing docs), `USER-MANUAL.md` (step-by-step guide with
screen captures) and the source.

## Project at a glance

- **What:** desktop app for logging medium wave (MW) radio contacts.
- **Stack:** Go 1.26 + **Svelte 5 (runes mode)** + Wails v3.1.0 (CGO/SQLite),
  **Vite 8**, Tabulator 6 for tables, OpenLayers for the map window.
- **Repo:** https://github.com/GrayNerd/mwlog (branch `main`, public)
- **Remote:** `origin` via HTTPS with the GitHub CLI credential helper.
- **Latest at handoff:** see `git log -1`.
- **Tests:** Go tests exist (`go test ./...`, also with `-tags production`);
  there is no JS test suite. Also verify with `wails3 build` and manual UI
  checks via `wails3 dev`.

## Recent work (most recent first)

| Commit    | Summary                                                                  |
| --------- | ------------------------------------------------------------------------ |
| `0d9e2e3` | Tick-box columns marked `tickBox`, header-filter wiring testable, Space-key fix |
| `03ab211` | `filterMode: 'local'` on the LoggingList/ReferenceList tables             |
| `d60f9b6` | Map Filter/Legend, proof-based colours, PR fix, ol.css; Logbook cleanup   |
| `0402adc` | Update README/handoff; report legend, tab order, QSL field width          |
| `b4feb94` | Custom date calendars, balanced list heights, form layout, 768px minimum |
| `9e31d2f` | Code-review fixes: import coordinates, attachments, validation, buttons  |
| `695e9e6` | Shack choices refresh live; dark-mode buttons match the OK button        |
| `dcdb5e5` | Frontend to Svelte 5 runes; report/shack fields                          |
| `2990181` | Svelte 5 upgrade; QSL date fields and Days calculation                    |
| `a879ccb` | Docker cross-build setup; faster file dialogs; schema migration removed  |
| `7db1c75` | CSV logging import; sun calculations moved to the Go backend             |
| `3e6d407` | ISED import, hybrid station list, persisted map/list preferences          |

## Layout

### Go backend

| File                     | Responsibility                                                        |
| ------------------------ | --------------------------------------------------------------------- |
| `main.go`                | Wails entry point; registers typed events; embeds `frontend/dist`; main window 1200×1000, min 1200×768 |
| `app.go`                 | `App` service: windows/menu, SQLite log CRUD, model structs, shack coordinates helper |
| `appdata.go`             | Per-user data paths (`go-app-paths`) and legacy-file migration        |
| `appdata_dev.go`         | Development data directory (`mwlog-dev`, no `production` tag)         |
| `appdata_production.go`  | Production data directory (`mwlog`, `production` tag)                 |
| `settings.go`            | Settings model, defaults/validation, persistence, save events         |
| `settingswindow_*.go`    | Platform-specific settings-window behaviour                           |
| `titlebar_*.go`          | Platform-specific title-bar behaviour                                  |
| `hamlib.go`              | Hamlib constants/helpers; dummy-rig detection                         |
| `rigdaemon.go`           | `rigctld` daemon lifecycle                                            |
| `rigmodels.go`           | Hamlib rig model list for the Radio tab                               |
| `importFCC.go`           | FCC AM Query download/parse, distance/bearing maths, FCC cache        |
| `importISED.go`          | ISED archive download, `amstatio.dbf`/`city.dbf` parsing, city cache   |
| `importLoggings.go`      | Logging CSV selection/mapping/import; sun-time calculation for the frontend |
| `exportLoggings.go`      | Logging CSV export: date range, separator, save-file dialog, quoted fields |
| `reports.go`             | Report generation (formats, credits, ordering), last-run dates, printing |
| `windowgeometry.go`      | Per-window saved size/position (`WindowGeometry.json`), Save Now / on-exit |
| `logginglistlayout.go`   | Saved logging-list column order/widths/sort order (`LoggingListLayout.json`) |
| `referencelistlayout.go` | Saved reference-list column order/widths/sort order (`ReferenceListLayout.json`) |
| `logbooklayout.go`       | Saved Logbook column order/widths/visibility/sort order (`LogbookLayout.json`) |
| `tablesort.go`           | Shared persisted Tabulator sorter model and normalization            |
| `logbookreport.go`       | Logbook format lookup, row formatting in table order, and printing   |
| `attachments.go`         | QSL/audio attachment pickers, blob storage/view/delete, audio player window |
| `licence.go`             | Embedded MIT licence (`LICENSE` via `//go:embed`), `LicenceInfo` and the About window |
| `filedialog.go`          | File picker helper (zenity on Linux, Wails dialog fallback)            |
| `process_alive_*.go`     | Platform-specific process liveness checks                             |
| `*_test.go`              | Go unit tests (`app_test.go`, `appdata_test.go`, `importFCC_test.go`, `importISED_test.go`, `logginglistlayout_test.go`, `referencelistlayout_test.go`, `logbooklayout_test.go`) |
| `build/docker/Dockerfile.cross` | Zig-based cross-compile image (`wails-cross`) for Windows CGO builds |

### Frontend (`frontend/src`)

| File                              | Responsibility                                                   |
| --------------------------------- | ---------------------------------------------------------------- |
| `main.js`                         | Entry point; `mount()`s the root for `#settings`, `#map`, `#fccimport`, `#loggingimport`, `#export`, `#reports`, `#logbook`, `#audioplayer`, `#about` or the main window |
| `App.svelte`                      | Main window: form wiring, log CRUD, sun times, power, events      |
| `Map.svelte`                      | Map window (OpenLayers) with logged country/state shapes and station markers |
| `mapfilter.js`                    | Map colour categories plus Filter/Legend option and styling helpers |
| `components/*.svelte`             | Logging form/list, reference list, Logbook, frequency list, settings, import and mapping dialogs |
| `theme.js` / `theme.css`           | Themes, shared base button styling, apply helpers                  |
| `units.js`                        | Distance unit store, distance/coordinate/bearing formatting       |
| `timezone.js`                     | Time-zone list/store and UTC ↔ zone conversions                    |
| `dateformat.js`                   | Date-format store, formatting, and typed-date parsing              |
| `tablesort.js`                    | Tabulator sorter persistence/restore helpers                       |
| `logginglist.js`                  | Logging-list mode store/options and Dynamic/Persistent helpers      |
| `referencelist.js`                | Reference-list mode store/options and Dynamic/Persistent helpers    |
| `logbook.js`                      | Logbook mode store/options and Dynamic/Persistent helpers           |
| `logbookfilter.js`                | Logbook tick-box filter rule, tick-box detection and header-filter wiring |
| `city.js`                         | FCC-compatible city title-casing for manual entry                 |
| `countries.js`                    | Country reference list and matching                           |
| `frontend/bindings/`              | **Generated** Wails bindings — do not hand-edit                   |

Every window loads the same built frontend; the URL hash decides which root
component is mounted.

## Settings model (`settings.json`)

Production builds store this in the per-user data directory (Linux:
`~/.local/share/mwlog/`); development builds use
`~/.local/share/mwlog-dev/`. In both cases, legacy files found next to the
executable are migrated into the active directory on first run.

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
  "location": { "description": "", "latitude": "", "longitude": "" },
  "equipment": { "receiver": "DefaultReceiver", "antenna": "" },
  "locations": [],
  "receivers": [],
  "antennas": [],
  "extra1": "", "extra2": "", "extra3": "", "extra4": "",
  "report1": "", "report2": "", "report3": "", "report4": "",
  "report5": "", "report6": "",
  "credit1": "", "credit2": "", "credit3": "", "credit4": "", "credit5": "", "credit6": "",
  "formats": [],
  "format1": "", "format2": "", "format3": "", "format4": "", "format5": "", "format6": "",
  "timeZone1": "", "timeZone2": "", "timeZone3": "", "timeZone4": "", "timeZone5": "", "timeZone6": "",
  "showQslInfo": false,
  "saveWindowGeometry": false,
  "qslAttachLocation": "",
  "audioLoadLocation": "",
  "importCsvLocation": "",
  "exportCsvLocation": "",
  "reportsLocation": ""
}
```

- `theme`: **Light Mode** (`light`), **Blue Mode** (`blue`), or **Dark Mode**
  (`dark`). `themeVersion` marks the migrated key scheme; older files used
  `dark` for Blue Mode and `neutral` for Dark Mode.
- `distanceUnit`: `km` | `mi`.
- `timeZone`: any valid IANA time zone ID. The Settings dropdown uses a
  curated 75-zone list (`CURATED_TIME_ZONES` in `frontend/src/timezone.js`)
  covering all current UTC offsets, DST/non-DST variants, and unique
  half/quarter-hour zones; `withCurrentTimeZone()` appends any already-saved
  ID that is not in the list. Legacy keys (`Central`, `BritishColumbia`, etc.)
  migrate to their IANA IDs when settings load. `timeZone1`–`timeZone6` use the
  same IDs; blank remains blank.
- `dateFormat`: `YYYY-MM-DD` | `MM-DD-YYYY` | `DD-MM-YYYY`. Stored dates are
  always ISO; this only controls display and manual date entry.
- `loggingListMode`: `dynamic` (default; logging-list columns fit the table
  width and are locked) or `persistent` (movable and resizable columns). Saved
  order, widths and sort order live in `LoggingListLayout.json`; the order and
  sort order are used in both modes, while the saved widths are used only in
  Persistent mode. Save emits
  `loggingListModeChanged`; switching Persistent → Dynamic keeps the field
  order but recalculates widths for the current table width.
- `referenceListMode`: same `dynamic` (default) / `persistent` behavior for the
  reference list, saved in `ReferenceListLayout.json` with the sort order. Save emits
  `referenceListModeChanged`; switching Persistent → Dynamic keeps the field
  order but recalculates widths for the current table width.
- `logbookMode`: same `dynamic` (default) / `persistent` behavior for the
  Logbook window table, saved with hidden-column state and sort order in
  `LogbookLayout.json`. Save emits `logbookModeChanged`; switching Persistent
  → Dynamic keeps the field order, hidden columns and sort order but
  recalculates widths for the current table.
- `formats` / `logbookFormats`: arrays of `{ name, format }` templates for the
  Reporting and Logbook tabs. Formats use `{field}` placeholders (Logbook
  accepts every logging column except ID; Reports also accepts `{credit}`),
  date patterns, and `|` column separators. Legacy `\c` and tabs are migrated
  to `|`. `logbookFormatsChanged` carries `{ formats }` to the open Logbook
  window.
- `frequency10kHz` / `frequency9kHz`: channel plans shown in the main list
  (at least one always enabled).
- `locations` is an array of `{ name, latitude, longitude }` for the Location
  combobox; `receivers`/`antennas` are string arrays.
- `extra1`–`extra4`: labels for the logging form's custom fields.
- `report1`–`report6`: labels for the reporting box checkboxes, listed in the
  Organization column of the Reporting tab.
- `credit1`–`credit6`: Credit column values, substituted for `{credit}` in a
  report for the matching organization.
- `formats`: array of `{ name, format }` report templates from the Reporting
  tab's Formats box. `format` may contain `{field}` placeholders naming any
  loggings database column plus `{credit}`; unknown fields are rejected when
  generating a report. `format1`–`format6` select which named format each
  organization uses. `timeZone1`–`timeZone6` select each organization's report
  time zone (kept blank when unset; blank falls back to the global `timeZone`
  when generating) and drive the UTC-to-local date/time conversion and date
  filter for its report items.
- `showQslInfo`: whether the logging form shows its QSL block. Defaults to
  false (hidden); the Custom tab toggles it and Save emits
  `customFieldsChanged`, which also carries it.
- `qslAttachLocation` / `audioLoadLocation` / `importCsvLocation` /
  `exportCsvLocation` / `reportsLocation`: directories the QSL Attach, Audio
  Load, Import CSV, Export CSV and Reports Save As dialogs open in; empty uses
  the user's home directory. `ValidateQSLLocation` /
  `ValidateAudioLoadLocation` / `ValidateImportCSVLocation` /
  `ValidateExportCSVLocation` / `ValidateReportsLocation` / `SaveSettings`
  reject a non-empty value that is not an existing directory; the Settings
  window shows a Warning dialog. `ChooseDirectory` backs the Browse… buttons.
- Reports window Save As uses `ChooseReportFile` (defaults to
  `reportsLocation`) and `SaveReportFile` to write the preview's rows as text
  (tab-separated columns, blank line between loggings); Copy uses the Wails
  Clipboard API with the same text.
- `saveWindowGeometry`: save all open windows' size/position on exit; Save Now
  saves immediately. Geometry is stored per window name in `WindowGeometry.json`
  and applied when windows are created (closed windows keep their entries).
- Last report dates are runtime state in `ReportDates.json` (not settings).
- Validation/defaulting lives in `Settings.normalized()` in `settings.go`.

## Time, date, and display rules (important)

- **Logging times are stored in UTC** in `date_heard` / `time_heard` (string
  columns, `YYYY-MM-DD` and `HHMM`).
- The form (`formData.date`/`time`) shows **wall-clock time in the selected
  zone**; `App.updateDateTimeFields()` converts zone → UTC before submit and
  editing converts UTC → zone.
- **The clock button controls auto-update.** It is on at launch and refreshes
  Date/Time every minute. Any edit stops it (typing in any form field, picking
  a calendar date, choosing a country, selecting a frequency, double-clicking
  an FCC station, or opening a record for editing) so a tick cannot overwrite
  the time being entered; the icon shows the stopped state. Save and Clear
  restart it, unless the user stopped it with the clock button, in which case
  it stays stopped until they start it again.
- The log table converts UTC → zone in its Date/Time formatters and redraws
  when the zone changes.
- **Offsets follow IANA daylight saving rules** – settings accept any valid
  IANA zone ID; both the frontend (`Intl`) and backend (`time.LoadLocation`
  with embedded `time/tzdata`) apply DST for the date. There are no per-zone
  fixed-offset overrides.
- **Dates are stored ISO.** All logging date fields (main Date, Date Sent,
  Received) are text inputs showing the configured `dateFormat` with a
  built-in calendar popup (the WebKitGTK native date picker proved unreliable).
- **Sunrise/sunset are calculated by the Go backend** (`App.CalculateSunTimes`,
  NOAA-style approximation) and shown in the selected zone.
- **Distances** are stored in km; `formatDistance` converts to miles and
  rounds at display time.
- **Coordinates** are stored/displayed to **3 decimal places**. Editing them
  recalculates distance/bearing from the saved shack location and refreshes
  sun times.
- **Power** is selected from the FCC station’s day/night power using the
  logging time versus sunrise/sunset, stored in the `power` column.

## Loggings schema

`app.go` creates `loggings` with:

`id, call_sign, frequency, city, state, country, power, date_heard,
time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset,
qsl_info, qsl_sent, qsl_sent_date, qsl_paper, qsl_email, date_rcvd,
qsl_attach, audio_attach, extra1–extra4, report1–report6, location, receiver,
antenna`

Notes:

- The general startup schema-migration (`updateDatabaseSchema`) was
  **removed**; new columns in existing databases are managed by hand, except
  `ensureReportColumns`, which idempotently adds `report5`/`report6` because
  the report checkboxes depend on them. New databases get the full schema from
  `loggingTableSQL` in `app.go`.
- The database file is `mwlog.db` (was `radio_log.db`). Two startup steps in
  `appdata.go` keep existing data, and both are covered by `appdata_test.go`:
  - `migrateLogDatabaseName` → `renameLogDatabase` renames the old file **and
    its `-wal`/`-shm`/`-journal` sidecars** inside the data directory. An
    existing `mwlog.db` always wins, so it never overwrites newer data.
  - `migrateLegacyData` → `migrateLegacyDataFrom` copies files left next to the
    executable into the data directory, mapping `radio_log.db` to `mwlog.db`.
  Tests drive the path-based helpers with `t.TempDir()` and redirect
  `XDG_DATA_HOME` (Linux) so they never touch the real data directory; keep
  new migration logic in a helper that takes a directory, not `os.Executable()`
  / `appDataPath()`, or it cannot be tested.
- `report5` was removed from the app code (it may still exist in databases;
  drop it if desired).
- `AddLogging`/`UpdateLogging` validate non-empty call sign and frequency and
  must stay in sync with the generated bindings whenever the signature
  changes.

## Events

Registered in `main.go` (20 total): `frequencyUpdate`, `modeUpdate`,
`connectionStatus`, `radioRestarted`, `themeChanged`, `distanceUnitChanged`,
`timeZoneChanged`, `locationChanged`, `dateFormatChanged`,
`loggingListModeChanged`, `referenceListModeChanged`, `logbookModeChanged`,
`logbookFormatsChanged`, `frequencyStepsChanged`, `customFieldsChanged`
(`CustomFields`),
`shackChoicesChanged` (`ShackChoices`), `audioAttachmentChanged`
(`AudioAttachmentChange`), `qslAttachmentChanged` (`QSLAttachmentChange`),
`audioPlayerTarget` (`int`), `audioPlayerStop` (`struct{}`).

`App.SaveSettings` emits the display-related events when those values change.
Every window that shows themed chrome (`App`, Settings, Logbook, Reports,
Export, both import dialogs, the audio player and the Map) subscribes to
`themeChanged` and calls `applyTheme`; the Map window needs that subscription
too, since its Filter/Legend boxes and zoom control are styled entirely from the
CSS theme variables.
The main window subscribes and updates live. If you add a new display
preference, follow the same pattern (register in `main.go`, emit in
`settings.go`, subscribe in `App.svelte`).

## Build / verify

```bash
go test ./...                      # Go unit tests
go build ./...                     # backend compile (development variant)
go build -tags production ./...   # production variant
wails3 task test                   # Go + frontend tests in one command (same as CI)
wails3 task generate:bindings      # after Go model/service changes
cd frontend && npm run build      # Svelte/Vite build
cd frontend && npm test           # frontend unit tests (node --test)
wails3 dev                        # run with hot reload (development data)
wails3 build                      # production binary in bin/
```

`wails3 build` compiles with the `production` tag and uses the `mwlog` data
directory; `wails3 build DEV=true` and `wails3 dev` use `mwlog-dev`.

`go test ./...` and `go build ./...` work in a **fresh clone** with no frontend
build first. That is deliberate: `main.go` embeds `frontend/dist` with
`//go:embed`, which fails on a missing or empty directory, and git cannot store an
empty directory. So `frontend/dist/index.html` is a tracked placeholder page
(it explains that the frontend is unbuilt), and `.gitignore` ignores the rest of
the folder. A real frontend build overwrites the placeholder.

`task` itself is not installed here; `wails3` bundles its runner, so use
`wails3 task <name>`.

Bindings **must** be regenerated whenever an exported Go method or model
changes; otherwise the typed JS layer and `eventdata.d.ts` drift.

### CI

`.github/workflows/ci.yml` runs on every push to `main` and every pull request:
Go vet, gofmt, `go test ./...`, a production-tag compile, then the frontend tests
and build. It installs the cgo dependencies the Linux backend needs (`gtk4` and
`webkitgtk-6.0`, plus `x11`) because both go-sqlite3 and Wails compile C.

One step exists only to protect the fresh-clone property: it fails the job if
`frontend/dist/index.html` is not in the tree, because without it a clone cannot
compile at all.

### Windows cross-compile (CGO)

The Windows build needs CGO for SQLite, which requires the `wails-cross`
Docker image:

```bash
wails3 task setup:docker                                         # build wails-cross image
sg docker -c 'wails3 task windows:build CGO_ENABLED=1'           # or after `newgrp docker`
```

The image’s Zig wrappers pass `-fno-sanitize=all` (otherwise the go-sqlite3
objects fail to link with undefined `__ubsan_handle_*` symbols). Without
`CGO_ENABLED=1` the plain `GOOS=windows go build` path works but has no SQLite.

## Known caveats / gotchas

1. **Pre-timezone loggings:** before commit `9a53cbd`, form times were the
   host's local wall-clock. They are now treated as UTC, so old rows may
   appear shifted unless the host was already UTC. No migration was done.
2. **DST:** conversions use IANA zones and observe daylight saving time;
   Hawaii–Aleutian uses Pacific/Honolulu (no DST) and UTC is fixed. Ambiguous
   times at the fall-back hour resolve to one occurrence, as usual.
3. **FCC list distances** are computed at import time (now from the Settings
   shack coordinates). Changing the location does not rewrite cached
   `FCCData.json`; re-import to refresh it.
4. **Stored sunrise/sunset strings** reflect the zone at entry time. They are
   recomputed when a row is opened for edit, but not retroactively converted
   when the zone changes.
5. **Power** values are raw FCC power strings (usually kW values); they are
   not unit-normalized or validated.
6. **Attachments:** audio is capped at 20 MB (it crosses to the webview as a
   base64 data URL) and QSL files at 100 MB. QSL viewing writes a stable file
   to `<cache>/mwlog/qsl-<id>.<ext>`. Deleting a QSL is confirmed in an in-app
   **Warning** dialog on the logging form (Yes/No); Yes calls
   `DeleteQSLAttachment`, which clears `qsl_attach` (or the pending buffer for
   an unsaved logging) and emits `qslAttachmentChanged` so the View button
   reverts to Attach.
   Audio plays in its own window (`#audioplayer`, `ShowAudioPlayerWindow`), not
   on the logging form: the form's Play button only opens it. That window's
   **Delete** calls `DeleteAudioAttachment`, which clears `audio_attach` (or the
   pending buffer for an unsaved logging) and emits `audioAttachmentChanged` so
   the form's button reverts to Load. The form itself also has a Delete next to
   Load/Play, confirmed in the same **Warning** dialog as the QSL delete, so a
   clip can be removed without opening the player. One player window is reused
   — opening it
   for another logging emits `audioPlayerTarget` instead of stacking windows.
   The player row is hand-built (play/pause, times, seek) because WebKitGTK's
   native control cannot lose its 15 s skip, mute and gear buttons — page CSS
   targeting `::-webkit-media-controls-*` is ignored by WebKitGTK 6.0 (verified
   by rendering; even `display: none !important` on the play button does
   nothing). A close from the window manager stops playback via
   `audioPlayerStop` plus the page's own `pagehide`/`visibilitychange` guards.
7. **CSV import** skips rows without a call sign or frequency.
8. **Logbook tick-box columns** (QSL Sent, Paper QSL, Electronic QSL, the QSL and
   audio attachment indicators, the report checkboxes) show a checkbox in their
   header filter instead of a text field. Tabulator calls a header-filter
   function as `(cell, onRendered, success, cancel)`: return the element to
   render and apply the filter by calling `success(value)`, with `success("")` to
   clear it — calling `onRendered` with the value does nothing. Ticked stores
   `"checked"`, which `boolHeaderFilter` turns into "row value is non-zero".
   The rule, the column detection and the wiring all live in `logbookfilter.js`
   (`boolHeaderFilter`, `isBooleanColumn`, `withHeaderFilters`) so
   `logbookfilter.test.js` can cover them without a DOM.
   - **A tick box is marked with `tickBox: true`.** Do not detect it by
     comparing `headerFilterFunc` to `boolHeaderFilter`: commit 711740a did that
     and a local wrapper around the imported function failed the identity check,
     so every tick box silently got a text filter. `withHeaderFilters` consumes
     and deletes the marker, because `tickBox` is our own flag and not a
     Tabulator column option (Tabulator drops unknown keys without warning).
   - The checkbox element sets `headerFilterLiveFilter: false`. Tabulator's live
     filter reads `element.value` on every `keyup`, which is always `"on"` for a
     checkbox, so pressing Space with the box focused applied the filter `"on"`
     and emptied the table. The element also stops `mousedown`/`click` so the
     box does not toggle the sort or start a column move in Persistent mode.
   - Header filters are **not persisted**. `LogbookLayout.json` holds columns and
     sorters only; a checkbox is re-ticked after a table rebuild (mode switch or
     column-chooser change) purely from `captureHeaderFilters`/
     `restoreHeaderFilters`/`setHeaderFilterValue` in the same session. Adding a
     "clear filters" command later means clearing these boxes too, since nothing
     calls `clearHeaderFilter` today.
9. **Map colours and the Filter** live in `frontend/src/mapfilter.js`, not in
   `Map.svelte`, so they can be unit-tested (`npm test`). A shape's colour is
   the strongest proof still ticked: heard (green) → audio (blue) → eQSL
   (yellow) → paper (red). With **Domestic** ticked, US states and Canadian
   provinces are painted individually and the two country polygons only when a
   logging has no state; with it cleared, the subdivision shapes are not drawn
   and each country polygon carries the highlight. Adding a category means
   touching `CATEGORY_COLORS`, `FILTER_OPTIONS` and (if it is a new proof)
   `loggingFlags`; station markers read their fill from `CATEGORY_MARKER_FILLS`
   (same hues, near-opaque) and keep the fixed black outline, so a new category
   needs an entry there too.
   Every shape in the two subdivision GeoJSONs needs an entry in
   `US_STATE_CODES` / `CA_PROVINCE_CODES`. A missing one makes the shape's code
   fall back to its upper-cased name, which never matches the code saved in a
   logging — Puerto Rico was uncoloured for exactly this reason (the GeoJSON has
   a Puerto Rico shape, loggings save `PR`). `mapfilter.test.js` asserts every
   shape name has a mapping, so add the list entry when the GeoJSON gains one.
10. `Map.svelte` imports `ol/ol.css`. OpenLayers' stylesheet is the only source
    of `.ol-control { position: absolute }` and the zoom/attribution placement;
    without it the zoom control stays `position: static`, stretches to the full
    width of the map and any background on `.ol-zoom` paints a band across the
    top of the window. The component's `<style>` block extends `ol-zoom` with the
    app palette (panel background, themed buttons), which only works because
    `ol.css` supplies the geometry.
11. All Go files are `gofmt`-clean; run `gofmt -w .` after editing.
12. `bin/`, `node_modules/`, and the linuxdeploy/AppImage scratch output
    (`build/linux/appimage/build`, `*.AppImage`, and the copied binary/icon) are
    gitignored. The built binary and `bin/settings.json` are local artifacts, not
    source. `frontend/dist` is ignored **except** `frontend/dist/index.html`, the
    tracked placeholder that lets a fresh clone compile (see Build / verify).
13. **Licence and About.** `LICENSE` is the MIT text and is the single source of
    truth: `licence.go` embeds it with `//go:embed` and hands it to the About
    window (`#about`, menu item **About MW Log**), so the permission notice
    travels inside the binary. `appVersion`/`appCopyright` in `licence.go` mirror
    `info.version`/`info.copyright` in `build/config.yml`; `licence_test.go` fails
    if they drift or if the embedded text stops looking like a complete MIT
    licence. Third-party licences (Hamlib LGPL via `rigctld`, OpenLayers
    BSD-2-Clause, OSM ODbL and the rest) are listed in `thirdPartyCredits` and
    shown in the same window. Editing `frontend/package.json` metadata needs a
    matching `npm install --package-lock-only` so the lockfile root agrees.
    The project address (`appHomepage`, `https://github.com/GrayNerd/mwlog`) is
    also shown there. It is **not** an anchor: `OpenProjectHomepage` passes it to
    `Browser.OpenURL` so it opens in the system browser. A plain link would
    navigate the webview away from the app with no way back.
14. **The bundle identifier is `com.graynerd.mwlog`** (`info.productIdentifier`
    in `build/config.yml`). It reaches four places: `CFBundleIdentifier` in
    `build/darwin/Info.plist` and `Info.dev.plist`, the `assemblyIdentity` in
    `build/windows/wails.exe.manifest` (compiled into the exe by
    `wails3 generate syso`), and `<Identity Name>` / `<Application Id>` in the
    MSIX manifests. It is metadata only:
    - It does **not** affect the data directory. `appDataPath` uses
      `gap.NewScope(gap.User, appDataScopeName())`, so the folder is
      `<share>/mwlog` (or `mwlog-dev`) and changing the identifier never moves a
      user's database. `TestAppDataPathUsesScopeNameOnly` fails if a
      `NewVendorScope` switch ever leaks the id into the path.
    - It does **not** affect Windows installs: the NSIS installer keys off
      `INFO_COMPANYNAME`/`INFO_PRODUCTNAME` (install dir, shortcuts, uninstall
      key, Publisher), and the manifest's only `dependentAssembly` is
      Common-Controls.
    - On macOS it is the LaunchServices identity, so changing it makes the app a
      "different app" to Gatekeeper/TCC (permission grants are keyed on it) even
      though `settings.json` and `mwlog.db` are untouched.
    `companyName` ("GrayNerd") is a separate value: it names the Windows
    installer directory (`$PROGRAMFILES64\GrayNerd\MW Log`), the uninstall
    registry key (`…\Uninstall\GrayNerdMW Log`), the `Publisher` value, the
    Windows `CompanyName` resource, the nfpm `vendor` field and the MSIX
    `<PublisherDisplayName>`. It was changed from the old "ken" after confirming
    no releases or tags existed, so no install could be orphaned; changing it
    again once installers have shipped would leave the old directory and
    uninstall entry behind.
15. **Windows packaging (NSIS and MSIX).** `wails3 package` builds NSIS by
    default; `FORMAT=msix` switches to MSIX. Both read their identity from
    `build/config.yml`, so there is nothing to edit per format.
    - `build/windows/nsis/wails_tools.nsh` and `build/windows/info.json` are
      **generated** ("DO NOT EDIT"): `wails3 task common:update:build-assets`
      rewrites them, and it also pulls in unrelated template drift (it recreates
      `build/ios/`, adds WebView2 guards, changes the `info.json` locale key). If
      you only need a value change, edit the generated line directly and leave
      the rest alone.
    - `build/windows/msix/app_manifest.xml` and `template.xml` are **not read by
      the build**. `wails3 tool msix` generates `AppxManifest.xml` from
      `build/config.yml` plus `--publisher`, and only uses `build/` templates when
      `MANIFEST` is passed (the Taskfile now forwards it). The committed copies
      have been pointed at MW Log's identity so they are not misleading, but they
      remain inert scaffolding from `wails3 init`.
    - MSIX signing needs a certificate whose subject matches the `PUBLISHER`
      (`CN=…`) used for the package; otherwise it only installs in developer
      mode. Nothing is signed in this repository today.

## Possible next steps

- Store sunrise/sunset as UTC and convert on display, like logging times.
- Add JS tests for `timezone.js` and `dateformat.js` (the map helpers already
  have `mapfilter.test.js`).
- Migrate old loggings saved in host-local time (needs a decision on how to
  infer the original zone).
- Consider a configurable default report/label set in Settings.
- Consider virtualizing very large loggings lists if the user base grows.

## Quick manual checklist

- [ ] Change theme in Settings → all windows update (buttons share one style).
- [ ] Open **About MW Log** from the menu: version and copyright show, and the
      full MIT text and third-party credits are listed.
- [ ] Open Logbook (`Ctrl+L`): start/end dates default to earliest/latest,
      date and header filters update live, sorting works, the Columns list stays
      open across checkbox clicks and closes on Esc/Tab, and Dynamic/Persistent
      switching preserves order/hidden columns while resetting widths in Dynamic.
- [ ] In the Logbook header, tick and untick a **QSL Sent** checkbox: only ticked
      rows show, unticking restores every row, clicking it does not re-sort, and
      pressing Space (or typing) with the box focused leaves the table intact.
- [ ] Switch Logging List and Reference List between Dynamic and Persistent;
      reorder/resize in Persistent, restart, then switch back to Dynamic.
- [ ] Switch distance km/mi → form and tables update, whole numbers.
- [ ] Change Time Zone → form time shifts; log table times shift; sunrise/sunset
      shift for a selected station.
- [ ] Change Date Format and Save → form and log-list dates use the new format;
      date fields still round-trip through the calendar popups.
- [ ] Enter a time in a non-UTC zone, save, reopen for edit → same wall-clock.
- [ ] Clock starts on; editing a field stops it (icon changes); Save or Clear
      turns it back on; clicking the clock keeps it off until clicked again.
- [ ] Add a location/receiver/antenna with the “+” dialog → immediately available
      in the logging form comboboxes after Save.
- [ ] State/Province is validated only for US/Canadian stations.
- [ ] Select an FCC station → Power fills from day/night data.
- [ ] Editing latitude/longitude recalculates distance/bearing/sun times.
- [ ] Tick QSL Sent → Date Sent appears; tick Paper/Electronic → Received
      appears; both dates set → Days is calculated.
- [ ] Set a Report label in Settings → Reporting → its checkbox appears in the
      Reports box; add a Format in the Formats box and choose it for that
      organization → Reports (`Ctrl+R`) previews one formatted line per ticked
      logging dated on or after the chosen date, ordered by the format's first
      `{field}`, with `{credit}` filled in; Print opens the print dialog, saves
      today as the organization's last report date and leaves the report in
      the box.
- [ ] Attach a QSL file and an audio clip → Attach becomes View, Load becomes
      Play, and Play opens the separate Audio window (nothing on the form).
- [ ] Delete next to Attach/View or Load/Play → Warning dialog; No (or Escape)
      keeps the attachment, Yes removes it and the button reverts.
- [ ] In the Audio window, Close closes it and leaves the button as Play;
      Delete closes it and the form's button reverts to Load.
- [ ] Import a CSV via Import → Import CSV → Choose File → mapping → Import →
      row count dialog, and the log list refreshes.
- [ ] Export (`Ctrl+E`): set a date range, choose a file and separator, Export →
      the CSV has only the range's rows, oldest first, every field quoted, and
      it re-imports through the mapping window.
- [ ] Upgrade with a `radio_log.db` in the data directory → app starts with the
      old loggings and `mwlog.db` now exists (the old file is gone). The unit
      tests cover the rename, so this is a smoke check that startup calls it.
