# HANDOFF

Working notes for whoever picks up **MW Log** next. Read this together with
`README.md` (user-facing docs) and the source.

## Project at a glance

- **What:** desktop app for logging medium wave (MW) radio contacts.
- **Stack:** Go 1.26 + Svelte 3 + Wails v3.1.0 (CGO/SQLite), Vite 3,
  Tabulator 6 for tables, SunCalc for sunrise/sunset.
- **Repo:** https://github.com/GrayNerd/mwlog (branch `main`, public)
- **Remote:** `origin` via HTTPS with the GitHub CLI credential helper.
- **Latest at handoff:** `32353db` — *Right-align log frequency/distance and
  left-align callsign*

There is no automated test suite; verification is `go build ./...`,
`npm run build`, and manual UI checks with `wails3 dev` / `wails3 build
DEV=true`.

## Recent work (most recent first)

| Commit    | Summary                                                              |
| --------- | -------------------------------------------------------------------- |
| `32353db` | Log table: Freq/Distance right-aligned, Callsign left-aligned        |
| `fe3a15c` | Sunrise/sunset shown in the selected time zone                       |
| `9a53cbd` | Selectable logging time zone; times stored UTC, displayed in zone    |
| `8d22542` | Compact form fields pinned to select height (date field fix)         |
| `ceeb6e0` | FCC table: Station left, numeric columns right, integer bearings     |
| `de5c786` | Saved shack details, distance units, docs rewrite, misc fixes        |

## Layout

### Go backend

| File                     | Responsibility                                                        |
| ------------------------ | --------------------------------------------------------------------- |
| `main.go`                | Wails app entry point; registers typed events; embeds `frontend/dist` |
| `app.go`                 | `App` service: window/menu, SQLite log CRUD, model structs            |
| `appdata.go`             | Per-user data paths (`go-app-paths`) and legacy-file migration        |
| `appdata_dev.go`         | Development data directory (`mwlog-dev`, no `production` tag)         |
| `appdata_production.go`  | Production data directory (`mwlog`, `production` tag)                 |
| `settings.go`            | Settings model, defaults/validation, persistence, save events         |
| `settingswindow_*.go`    | Platform-specific settings-window behaviour                           |
| `titlebar_*.go`          | Platform-specific title-bar behaviour                                 |
| `hamlib.go`              | Hamlib constants/helpers                                              |
| `rigdaemon.go`           | `rigctld` daemon lifecycle                                            |
| `rigmodels.go`           | Hamlib rig model list for the Radio tab                               |
| `importFCC.go`           | FCC CSV import, distance/bearing maths, `FCCData.json` cache          |

### Frontend

| File                              | Responsibility                                                  |
| --------------------------------- | --------------------------------------------------------------- |
| `frontend/src/main.js`            | Entry point; mounts `App` or `SettingsDialog` via `#settings`   |
| `frontend/src/App.svelte`         | Main window: form wiring, log CRUD, sun times, event handling    |
| `frontend/src/components/*.svelte`| Logging form/list, FCC list, frequency list, settings dialog     |
| `frontend/src/theme.js`           | Themes + preview/apply helpers                                   |
| `frontend/src/units.js`           | Distance unit store, distance/coordinate/bearing formatting      |
| `frontend/src/timezone.js`        | Time-zone list/store and UTC ↔ zone conversions                  |
| `frontend/bindings/`              | **Generated** Wails bindings — do not hand-edit                  |

The Settings window is a separate native window that loads the same built
frontend with `window.location.hash === "#settings"`.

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
  "theme": "dark",
  "distanceUnit": "km",
  "timeZone": "UTC",
  "location": { "description": "", "latitude": "", "longitude": "" },
  "equipment": { "receiver": "DefaultReceiver", "antenna": "" },
  "locations": [],
  "receivers": [],
  "antennas": []
}
```

- `theme`: `light` | `dark` (shown as "Blue Mode") | `neutral` ("Dark Mode").
- `distanceUnit`: `km` | `mi`.
- `timeZone`: `UTC`, `Newfoundland`, `Atlantic`, `Eastern`, `Central`,
  `Mountain`, `Pacific`, `Alaska`, `Hawaii-Aleutian`.
- `locations`: array of `{ name, latitude, longitude }` for the Location
  combobox; `receivers`/`antennas` are string arrays.
- Validation/defaulting lives in `Settings.normalized()` in `settings.go`.

## Time-zone and display rules (important)

- **Logging times are stored in UTC** in `date_heard` / `time_heard` (string
  columns, `YYYY-MM-DD` and `HHMM`).
- The form (`formData.date`/`time`) shows **wall-clock time in the selected
  zone**. `App.updateDateTimeFields()` converts zone → UTC before submit.
- Editing converts UTC → zone (`toZone`) before filling the form.
- The log table converts UTC → zone in its Date/Time formatters and redraws
  when the zone changes.
- **Offsets are fixed** (no DST), matching the labels the user asked for
  (e.g. Eastern is always UTC-5).
- `SunCalc` results are instants; they are formatted with `msToZone(...)` so
  sunrise/sunset follow the same zone. Editing a logging sets
  `selectedStationData` so they are recomputed in the current zone.
- **Distances** are stored in km (FCC data + loggings); `formatDistance`
  converts to miles and rounds to a whole number at display time.
- **Coordinates** are stored to 4 dp in loggings but **displayed to 2 dp**
  (`formatCoordinate`).

## Events

Registered in `main.go` (7 total): `frequencyUpdate`, `modeUpdate`,
`connectionStatus`, `radioRestarted`, `themeChanged`, `distanceUnitChanged`,
`timeZoneChanged`.

`App.SaveSettings` emits `themeChanged`, `distanceUnitChanged`, and
`timeZoneChanged` when those values change; the main window subscribes and
updates live. If you add a new display preference, follow the same pattern
(register in `main.go`, emit in `settings.go`, subscribe in `App.svelte`).

## Build / verify

```bash
go build ./...                      # backend compile (development variant)
go build -tags production ./...     # production variant
wails3 task generate:bindings       # after Go model/service changes
cd frontend && npm run build        # Svelte/Vite build
wails3 dev                          # run with hot reload (development data)
wails3 build                        # production binary in bin/
wails3 build DEV=true               # development binary in bin/
```

`wails3 build` compiles with the `production` tag and uses the `mwlog` data
directory. `wails3 build DEV=true` and `wails3 dev` compile without the
`production` tag and use `mwlog-dev`. Packaging tasks (`wails3 task package`,
installers) build production internally.

Bindings **must** be regenerated whenever an exported Go method or model
changes; otherwise the typed JS layer and `eventdata.d.ts` drift.

## Known caveats / gotchas

1. **Pre-timezone loggings:** before commit `9a53cbd`, form times were the
   host's local wall-clock. They are now treated as UTC, so old rows may
   appear shifted unless the host was already UTC. No migration was done.
2. **DST:** fixed offsets only; the selected zone does not observe daylight
   saving. This matches the requested labels but may surprise users.
3. **FCC distances** are computed at import time from the shack location.
   Changing the location (or its coordinates) does **not** recompute cached
   `FCCData.json`; re-import FCC data to refresh distances.
4. **Stored sunrise/sunset strings** reflect the zone at entry time. They are
   recomputed when a row is opened for edit (from its coordinates), but the
   stored strings are not retroactively converted when the zone changes.
5. **No tests.** Be careful with the conversion helpers; they are plain JS with
   no coverage.
6. All Go files are `gofmt`-clean; run `gofmt -w .` after editing.
7. `bin/`, `frontend/dist/`, `node_modules/` are gitignored. The built binary
   and `bin/settings.json` are local artifacts, not source.

## Possible next steps

- Add DST handling (IANA zones) as an opt-in beyond the fixed-offset list.
- Recompute FCC distances when the shack location changes (or compute on
  demand) instead of relying on the import-time cache.
- Store sunrise/sunset as UTC and convert on display, like logging times.
- Add unit tests for `timezone.js` conversions and Go `normalized()`.
- Consider editable comboboxes (input + datalist) for Location/Receiver/
  Antenna if free-text entry is wanted alongside the "+" dialogs.
- Migrate old loggings that were saved in host-local time (needs a decision on
  how to infer the original zone).

## Quick manual checklist

- [ ] Change theme in Settings → both windows update.
- [ ] Switch distance km/mi → form and both tables update, whole numbers.
- [ ] Change Time Zone → current form time shifts; log table times shift;
      sunrise/sunset shift for a selected station.
- [ ] Enter a time in a non-UTC zone, save, reopen for edit → same wall-clock.
- [ ] Add a location/receiver/antenna with the "+" dialog → appears selected,
      persists after Save.
- [ ] State/Province combobox shows the value once (no duplicate).
- [ ] Date field is the same height as the other entry fields.
- [ ] FCC table: Station left, numeric columns right; log table: Freq/Distance
      right, Callsign left.
