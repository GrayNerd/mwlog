# Handoff

## Current state
- Branch: `main`.
- App: MW Log (Wails v3 Go + Svelte). Builds with `wails3 build`; Go tests pass with `go test ./...`.
- Latest pushed commit before this docs update: `1e03abd` ("Add QSL/audio attachments, custom fields, logging import fields, and UI updates").

## Recently implemented
- **Logging CSV import** (`importLoggings.go`, `frontend/src/components/LoggingImportMapping.svelte`, `FCCImportDialog.svelte`):
  - Import dialog has **Logging Import** section with **Select CSV** button and last-import timestamp.
  - Mapping window (`#loggingimport`) supports delimiter input (default comma; supports `;`, `tab`, `|`) + Reload, Over Write/Append radios, DB-field comboboxes, 4 Notes comboboxes, plus QSL Info / QSL Sent / Paper QSL / Electronic QSL / Extra 1–4 mappings.
  - Result dialog shows `<n> Records Imported`; OK closes mapping and import windows; mapping has a Close button.
  - Country uses CSV value when present; only infers from state/province when empty.
  - CSV date/time interpreted in Settings time zone and stored as UTC.
  - Missing lat/long looked up from cached ISED city coordinates (`ISEDCities.json`, saved during ISED import from `city.dbf`; falls back to `ISEDData.json` station coords).
  - Missing distance/bearing/sunrise/sunset calculated at import time.
- **Sunrise/sunset in Go backend**: `CalculateSunTimes` in `importLoggings.go` (NOAA-style approximation, HHMM in configured zone); frontend no longer uses SunCalc.
- **Database fields added** (with startup migration in `app.go`):
  - `qsl_info TEXT`, `qsl_sent INTEGER`, `qsl_paper INTEGER`, `qsl_email INTEGER`
  - `qsl_attach BLOB`, `audio_attach BLOB`
  - `extra1`–`extra4 TEXT`
- **Logging form** (`frontend/src/components/LoggingForm.svelte`, `App.svelte`):
  - QSL Info single-line field same width as Notes; QSL Sent checkbox to its right.
  - Paper QSL / Electronic QSL checkboxes, Attach/View button for QSL blob (jpg/txt/pdf), Audio label with Load/Play button. Play loads an embedded HTML5 `<audio controls>` player.
  - Extra fields appear between Notes and QSL Info (2 per row, 2 rows) only when custom labels are set; separator lines above extra fields (when visible) and above QSL Info match button-row separator width.
  - Form height is auto-sized to fit visible fields; main window minimum height raised (980) so the FCC list still shows 10 rows.
  - Edit-mode buttons are right-aligned below a separator; Cancel renamed Clear.
  - Attachments use `attachments.go` bindings (`PickQSLAttachment`, `PickAudioAttachment`, `ViewQSLAttachment`, `GetAudioAttachmentDataURL`, `ClearPendingAttachments`). Pending blobs are saved with the next `AddLogging`; existing loggings update attachments directly.
- **Settings**: new **Custom** tab with Extra 1–4 label fields, persisted in `settings.json` (`extra1`–`extra4`); saving broadcasts `customFieldsChanged` to update the logging form live.
- **UI/theme fixes**: light-mode buttons match Import dialog OK button styling; FCC list source/list sizing; 10-row minimum height; mapping/import dialog widths/heights; status/error dialogs opaque; map marker lat/long=0 filtering.

## Files / areas
- `app.go`: logging struct/schema/queries, import dialog window, pending import/attachment state.
- `attachments.go`: native file pickers, blob storage/retrieval, QSL temp-file open, audio data URL/mime detection.
- `importLoggings.go`: CSV parsing/import, logging import time persistence, sun time calculations.
- `importISED.go`: ISED import + city coordinate cache.
- `settings.go`, `main.go`: custom labels, events.
- `frontend/src/App.svelte`: state wiring, custom labels, save/edit/reset, event subscriptions.
- `frontend/src/components/LoggingForm.svelte`: form layout, QSL/audio/custom fields.
- `frontend/src/components/LoggingImportMapping.svelte`, `FCCImportDialog.svelte`, `FCCList.svelte`, `SettingsDialog.svelte`, `theme.css`.

## Notes / caveats
- Existing databases are migrated automatically on startup by `updateDatabaseSchema`; old rows get default/empty new columns.
- QSL attachment viewer writes the blob to a temp file and opens it with the system viewer.
- Audio playback uses a base64 data URL in a native `<audio controls>` element (no external player library).
- ISED city lookup is most complete after an ISED import has created `ISEDCities.json`.
- Test CSVs live outside the repo: `/home/ken/tmp/mwlog/test1.csv` (20 rows with header) and `/home/ken/tmp/mwlog/test2.csv` (200 rows with header, 95% US/Canada, QSL/extra fields populated).
- Untracked build artifacts intentionally excluded: `build/linux/appimage/build/`, `build/linux/appimage/mwlog`, `build/linux/appimage/mwlog.png`.
