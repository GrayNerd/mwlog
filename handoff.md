# Handoff

## Current state
- Branch: `main`; latest pushed commit: `b4feb94` (plus uncommitted docs update and small LoggingForm refinements).
- App: MW Log — **Wails v3** + **Go 1.26** + **Svelte 5 (runes mode) / Vite 8**.
- Build: `wails3 build` → `bin/mwlog`; tests: `go test ./...`; frontend: `cd frontend && npm run build`.
- Development builds (`wails3 dev`) use `~/.local/share/mwlog-dev/`; production uses `~/.local/share/mwlog/` (separate databases/settings).

## Architecture / key files
- **Backend (Go)**
  - `main.go`: Wails app/window setup (min size 1200×768), event registration.
  - `app.go`: `App` service, SQLite `loggings` schema/queries (`GetAllLoggings`, `AddLogging`, `UpdateLogging`, `DeleteLogging`, `shackCoordinates`), import windows, pending CSV/attachment state.
  - `settings.go`: `Settings` model (radio/general/custom/report labels/equipment), load/save, events `themeChanged`, `distanceUnitChanged`, `timeZoneChanged`, `dateFormatChanged`, `frequencyStepsChanged`, `locationChanged`, `customFieldsChanged`, `shackChoicesChanged` (with `CustomFields`, `ShackChoices` payloads).
  - `importFCC.go`: FCC AM Query download/parse, sun/distance helpers, import timestamps; `ImportFCCFromWeb(shackLat, shackLon)`.
  - `importISED.go`: ISED zip (`amstatio.dbf`, `city.dbf`) parsing, city coordinate cache (`ISEDCities.json`), callsign/duplicate/power rules; `ImportISEDFromWeb(shackLat, shackLon)`.
  - `importLoggings.go`: CSV logging import (`SelectLoggingCSVFile`, `ReloadLoggingImportSelection`, `ImportLoggingCSV`), delimiter autodetect/selection, status/date/checkbox/extra/report/shack-field mappings, UTC conversion, ISED city lookup fallback, `CalculateSunTimes` (NOAA-style sun times for frontend).
  - `attachments.go`: QSL/audio file pickers (zenity on Linux via `filedialog.go`), pending blobs cleared only after successful insert, blob storage/retrieval, QSL temp-file viewer (`<cache>/mwlog/qsl-<id>.<ext>`), audio data URL (20 MB cap; QSL 100 MB cap).
  - `filedialog.go`: zenity-preferred file dialog on Linux (stderr distinguishes cancel from failure), Wails dialog fallback.
  - `process_alive_unix.go` / `process_alive_windows.go`, `settingswindow_linux.go` / `settingswindow_stub.go`, `titlebar_linux.go` / `titlebar_stub.go`: platform helpers.
  - `build/docker/Dockerfile.cross`: Zig-based cross-compile image (`wails-cross`); `Taskfile.yml` has `setup:docker`; Windows CGO build: `sg docker -c 'wails3 task windows:build CGO_ENABLED=1'` or after `newgrp docker`. Windows Zig wrappers include `-fno-sanitize=all` (fixes UBSan link errors for go-sqlite3).
- **Frontend (`frontend/src`, Svelte 5 runes)**
  - `main.js`: `mount(Root, { target })` selects root by hash (`#settings`, `#fccimport`, `#loggingimport`, `#map`, main).
  - `App.svelte`: main window state ($state/$derived/$effect), logging table refresh debounced 250 ms, child callback props, Settings change events (`customFieldsChanged`, `shackChoicesChanged`, etc.), logging form/custom labels/shack choices.
  - `components/LoggingForm.svelte`: two-column field grid + lat/long box, custom extra fields (between Notes and QSL Info), QSL Info + QSL Sent (Date Sent) row, QSL actions row (Paper/Electronic QSL, Received, Days, Attach/View, Audio Load/Play + embedded player), Reports fieldset box (right of QSL row when labelled), custom calendar popups for Date/Date Sent/Received (Settings date format), Location/Receiver/Antenna comboboxes in button row, Add/Update/Clear buttons.
  - `components/LoggingList.svelte`: Tabulator logging list, exports `refreshTable`, callback props for table init/ref/edit/delete.
  - `components/FCCList.svelte`: FCC/ISED/Hybrid station table, persists source (`FCCListSource.txt`), `onLogStation` callback.
  - `components/FreqList.svelte`: frequency table + rig status, `onFrequencySelected` callback.
  - `components/SettingsDialog.svelte`: General / Radio / Custom tabs; Custom has Custom Logging Fields (Extra 1–4) and Reporting (Report 1–4) boxes; shack lists persisted on Save.
  - `components/FCCImportDialog.svelte`: Import dialog with Reference Data (Import FCC/ISED + last dates) and Logging Import (Select CSV + last date).
  - `components/LoggingImportMapping.svelte`: mapping window (delimiter+Reload, Over Write/Append, field/column mapping incl. Notes ×4, QSL dates, extras, reports, shack fields), result dialog; OK closes both mapping and import windows.
  - `theme.css` / `theme.js`: Light/Blue/Dark palettes; shared base `button` styling in `theme.css` (no `!important` component overrides); light-mode logging form text black with blue labels.
  - `dateformat.js`, `timezone.js`, `units.js`, `countries.js`, `city.js`: shared stores/helpers.
  - `Map.svelte`: OpenLayers map window with logged markers/tooltips.
- **Database fields** (current `loggings` columns): standard fields + `power`, `qsl_info`, `qsl_sent`, `qsl_sent_date`, `qsl_paper`, `qsl_email`, `date_rcvd`, `qsl_attach`, `audio_attach`, `extra1`–`extra4`, `report1`–`report4`, `location`, `receiver`, `antenna`.
  - Note: the startup schema migration (`updateDatabaseSchema`) was removed; existing DBs were updated manually/added by user. New databases get all columns from `CREATE TABLE`.
  - `report5` was removed from the app code (left in DB for user to drop).

## Known conventions / caveats
- Frontend uses Svelte 5 runes (`$props`, `$state`/`$state.raw`, `$derived`, `$effect`, callback props) and modern event attributes (`onclick`, etc.); no `createEventDispatcher`/`export let`/`$:`.
- `Tabulator`/OpenLayers instances are kept in `$state.raw`; tables fill flex card containers (`flex: 1 1 0; min-height: 0`).
- Main list cards: Logging list and FCC list both `flex: 1 1 0; min-height: 120px` sharing spare height; `.content-area` scrolls vertically as fallback at very small heights.
- Logging form fields use 1.4rem height; labels 0.8rem / weight 400; field text weight 400 (Location/Receiver/Antenna comboboxes weight 350).
- Native `<input type="date">` was unreliable in WebKitGTK inside the form; all logging dates now use text inputs in Settings date format with custom calendar popups.
- Import distance/bearing use Settings shack coordinates (`shackCoordinates`), falling back to `myLatitude/myLongitude` in `importFCC.go`.
- `AddLogging`/`UpdateLogging` validate non-empty call sign & frequency; CSV import skips rows missing them.
- Test CSVs (outside repo): `/home/ken/tmp/mwlog/test1.csv`, `/home/ken/tmp/mwlog/test2.csv`.
- Untracked build artifacts intentionally not committed: `build/linux/appimage/build/`, `build/linux/appimage/mwlog`, `build/linux/appimage/mwlog.png`.
