# Handoff

## Current state
- Branch: `main` (pushed at commit `3e6d407` before this work; this session adds uncommitted changes described below).
- App: MW Log (Wails v3 Go + Svelte). Builds with `wails3 build`; Go tests pass with `go test ./...`.

## What changed in this session
- **Logging CSV import** (Import dialog -> “Logging Import”):
  - `frontend/src/components/FCCImportDialog.svelte`: added Logging Import box with **Import Loggings** button (opens CSV picker). Overwrite/Append moved to mapping screen.
  - `importLoggings.go`: backend CSV parsing/import. `SelectLoggingCSVFile()` opens file picker, parses CSV (default comma; delimiter selectable in UI), stores pending selection, opens mapping window. `ReloadLoggingImportSelection(delimiter)` reparses. `ImportLoggingCSV(mapping)` imports rows.
  - `frontend/src/components/LoggingImportMapping.svelte`: mapping window (`#loggingimport`). Shows delimiter input (default `,`, supports `;`, `tab`, `|`) + Reload, file/row/column counts, Over Write/Append radios, DB-field-to-CSV-column comboboxes, 4 Notes comboboxes (joined with spaces), Import/Close buttons. Confirmation dialog shows `<n> Records Imported`; OK closes mapping + import dialog on success, dismisses on error.
  - `frontend/src/main.js`: mounts `#loggingimport` route.
  - `app.go`: import dialog title/size adjusted; pending logging import state on App.
- **Import behavior rules**:
  - Overwrite clears loggings then inserts; Append inserts.
  - CSV date/time treated as Settings time zone and converted to UTC for storage (same as manual logging). Original local date used for sun calculation.
  - Country is taken from CSV when non-empty; only inferred from state/province when CSV country is empty.
  - Missing lat/long looked up from cached ISED city table (`ISEDCities.json`, saved during ISED import from `city.dbf`) with fallback to stored `ISEDData.json` station coordinates.
  - Missing distance/bearing/sunrise/sunset calculated at import time.
- **Sunrise/sunset moved to Go backend**:
  - `importLoggings.go`: `CalculateSunTimes` + NOAA-style calculation (`HHMM` in configured display zone).
  - `frontend/src/App.svelte`: removed `SunCalc` usage; calls backend `CalculateSunTimes`; refreshes on timezone changes. `suncalc` npm dep is now unused in code.
- **ISED city cache**: `importISED.go` saves `ISEDCities.json` during ISED import for logging-import coordinate lookup.
- **Map**: logged-station markers skip lat/long 0 (from earlier in session, now in this commit set).
- **Bindings regenerated** (`frontend/bindings/*`) after Go method changes.

## Notes / caveats
- The mapping window is reused if already open; backend emits `loggingImportSelectionChanged` so it reloads.
- City-coordinate lookup for logging import is best after an ISED import (creates `ISEDCities.json`); fallback uses `ISEDData.json`.
- Sunrise/sunset calculation is NOAA approximation in Go (not identical to former SunCalc JS).
- Test files created outside repo: `/home/ken/tmp/mwlog/test1.csv` (20 rows, header) and `/home/ken/tmp/mwlog/test2.csv` (20 rows, no header).
- Untracked build artifacts left uncommitted: `build/linux/appimage/build/`, `build/linux/appimage/mwlog`, `build/linux/appimage/mwlog.png`.
