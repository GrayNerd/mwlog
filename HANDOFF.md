# HANDOFF

Working notes for whoever picks up **MW Log** next. Read this together with
`README.md` (user-facing docs) and the source.

## Project at a glance

- **What:** desktop app for logging medium wave (MW) radio contacts.
- **Stack:** Go 1.26 + Svelte 3 + Wails v3.1.0 (CGO/SQLite), Vite 3,
  Tabulator 6 for tables, SunCalc for sunrise/sunset.
- **Repo:** https://github.com/GrayNerd/mwlog (branch `main`, public)
- **Remote:** `origin` via HTTPS with the GitHub CLI credential helper.
- **Latest at handoff:** see `git log -1`.

There is no automated test suite; verification is `go build ./...`,
`go build -tags production ./...`, `npm run build`, and manual UI checks with
`wails3 dev` / `wails3 build DEV=true`.

## Recent work (most recent first)

| Commit    | Summary                                                              |
| --------- | -------------------------------------------------------------------- |
| `d8515ff` | Restore production as the default `wails3 build`; DEV=true for dev   |
| `73aedbf` | Remove the ineffective Settings-window resize on open                 |
| `968e38d` | Adjust FCC/list column widths                                        |
| `dad639e` | Power field editable and skipped in tab order                        |
| `e3dd2f2` | Apply saved date-format changes live                                 |
| `ae395fe` | Align Settings longitude input with the Location combobox            |
| `5f80b50` | Configurable date display format (ISO/US/EU)                         |
| `ef31b9f` | FCC day/night Power field, field spacing, Freq label                 |
| `24291ea` | Validate state/province only for US and Canadian stations            |
| `b5cb0b8` | Three-decimal coordinates and logging-form alignment                 |
| `17516d4` | Match manual city capitalization to FCC import                       |
| `14bdcde` | Keep unlisted callsigns; make coordinates editable                   |
| `b63094c` | Treat Hamlib dummy rigs as virtual, non-polled rigs                  |
| `17f6e91` | Separate development (`mwlog-dev`) and production (`mwlog`) data     |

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
| `hamlib.go`              | Hamlib constants/helpers; dummy-rig detection                         |
| `rigdaemon.go`           | `rigctld` daemon lifecycle                                            |
| `rigmodels.go`           | Hamlib rig model list for the Radio tab                               |
| `importFCC.go`           | FCC CSV import, city formatting, distance/bearing maths, FCC cache    |

### Frontend

| File                              | Responsibility                                                  |
| --------------------------------- | --------------------------------------------------------------- |
| `frontend/src/main.js`            | Entry point; mounts `App` or `SettingsDialog` via `#settings`   |
| `frontend/src/App.svelte`         | Main window: form wiring, log CRUD, sun times, power, events     |
| `frontend/src/components/*.svelte`| Logging form/list, FCC list, frequency list, settings dialog     |
| `frontend/src/theme.js`           | Themes + preview/apply helpers                                   |
| `frontend/src/units.js`           | Distance unit store, distance/coordinate/bearing formatting      |
| `frontend/src/timezone.js`        | Time-zone list/store and UTC ↔ zone conversions                  |
| `frontend/src/dateformat.js`      | Date-format store, formatting, and typed-date parsing            |
| `frontend/src/city.js`            | FCC-compatible city title-casing for manual entry                |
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
  "theme": "blue",
  "themeVersion": 2,
  "distanceUnit": "km",
  "timeZone": "UTC",
  "dateFormat": "YYYY-MM-DD",
  "location": { "description": "", "latitude": "", "longitude": "" },
  "equipment": { "receiver": "DefaultReceiver", "antenna": "" },
  "locations": [],
  "receivers": [],
  "antennas": []
}
```

- `theme`: **Light Mode** (`light`), **Blue Mode** (`blue`), or **Dark Mode**
  (`dark`). `themeVersion` marks the migrated key scheme; older files used
  `dark` for Blue Mode and `neutral` for Dark Mode.
- `distanceUnit`: `km` | `mi`.
- `timeZone`: `UTC`, `Newfoundland`, `Atlantic`, `Eastern`, `Central`,
  `Mountain`, `Pacific`, `Alaska`, `Hawaii-Aleutian`.
- `dateFormat`: `YYYY-MM-DD` | `MM-DD-YYYY` | `DD-MM-YYYY`. Stored dates are
  always ISO; this only controls display and manual date entry.
- `locations`: array of `{ name, latitude, longitude }` for the Location
  combobox; `receivers`/`antennas` are string arrays.
- Validation/defaulting lives in `Settings.normalized()` in `settings.go`.

## Time, date, and display rules (important)

- **Logging times are stored in UTC** in `date_heard` / `time_heard` (string
  columns, `YYYY-MM-DD` and `HHMM`).
- The form (`formData.date`/`time`) shows **wall-clock time in the selected
  zone**. `App.updateDateTimeFields()` converts zone → UTC before submit.
- Editing converts UTC → zone (`toZone`) before filling the form.
- The log table converts UTC → zone in its Date/Time formatters and redraws
  when the zone changes.
- **Offsets are fixed** (no DST), matching the labels the user asked for
  (e.g. Eastern is always UTC-5).
- **Dates are stored ISO** (`YYYY-MM-DD`). The form/list display the selected
  `dateFormat`; the form date field is a text field parsed back to ISO. Invalid
  dates are rejected.
- `SunCalc` results are instants; they are formatted with `msToZone(...)` so
  sunrise/sunset follow the same zone.
- **Distances** are stored in km (FCC data + loggings); `formatDistance`
  converts to miles and rounds to a whole number at display time.
- **Coordinates** are stored/displayed to **3 decimal places**
  (`formatCoordinate`). Editing coordinates recalculates distance/bearing from
  the saved shack location and refreshes sunrise/sunset.
- **Power** is selected from the FCC station’s day/night power using the
  logging time versus sunrise/sunset. It is stored in the `power` string column,
  shown in the log list, and is editable by mouse but skipped in tab order.

## Loggings schema

`app.go` creates `loggings` with:

`id, call_sign, frequency, city, state, country, power, date_heard,
time_heard, notes, latitude, longitude, distance, bearing, sunrise, sunset`

`updateDatabaseSchema()` adds missing columns; `power` was added this way for
existing databases. `AddLogging`/`UpdateLogging` and the generated bindings must
stay in sync whenever this signature changes.

## Events

Registered in `main.go` (9 total): `frequencyUpdate`, `modeUpdate`,
`connectionStatus`, `radioRestarted`, `themeChanged`, `distanceUnitChanged`,
`timeZoneChanged`, `locationChanged`, `dateFormatChanged`.

`App.SaveSettings` emits the display-related events when those values change.
The main window subscribes and updates live. The main window also reloads the
saved date format on focus as a fallback when the Settings dialog closes. If you
add a new display preference, follow the same pattern (register in `main.go`,
emit in `settings.go`, subscribe in `App.svelte`).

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
3. **FCC list distances** are computed at import time from the historic
   hard-coded coordinates in `importFCC.go`. Changing the shack location does
   not rewrite cached `FCCData.json`; re-import to refresh that table. The
   logging form recalculates distance/bearing from the current saved shack
   location when coordinates are edited.
4. **Stored sunrise/sunset strings** reflect the zone at entry time. They are
   recomputed when a row is opened for edit (from its coordinates), but the
   stored strings are not retroactively converted when the zone changes.
5. **Date entry:** the form date control is intentionally a text field so the
   selected `dateFormat` can be shown. The native calendar picker is not
   available; invalid text prevents submission.
6. **Power** values are raw FCC power strings (usually kW values). They are
   not unit-normalized or validated.
7. **No tests.** Be careful with the conversion/date helpers; they are plain JS
   with no coverage.
8. All Go files are `gofmt`-clean; run `gofmt -w .` after editing.
9. `bin/`, `frontend/dist/`, `node_modules/` are gitignored. The built binary
   and `bin/settings.json` are local artifacts, not source.

## Possible next steps

- Add DST handling (IANA zones) as an opt-in beyond the fixed-offset list.
- Recompute/replace cached FCC distances instead of using the import-time
  coordinates.
- Store sunrise/sunset as UTC and convert on display, like logging times.
- Add unit tests for `timezone.js`, `dateformat.js`, and Go `normalized()`.
- Consider a custom date picker that preserves the configured display format.
- Consider editable comboboxes (input + datalist) for Location/Receiver/
  Antenna if free-text entry is wanted alongside the "+" dialogs.
- Migrate old loggings that were saved in host-local time (needs a decision on
  how to infer the original zone).

## Quick manual checklist

- [ ] Change theme in Settings → both windows update.
- [ ] Switch distance km/mi → form and both tables update, whole numbers.
- [ ] Change Time Zone → current form time shifts; log table times shift;
      sunrise/sunset shift for a selected station.
- [ ] Change Data Format and Save → form and log-list dates use the new format.
- [ ] Enter a time in a non-UTC zone, save, reopen for edit → same wall-clock.
- [ ] Add a location/receiver/antenna with the "+" dialog → appears selected,
      persists after Save. The dropdowns do not show a “Select...” entry.
- [ ] State/Province is validated only for US/Canadian stations.
- [ ] Select an FCC station → Power fills from day/night data; power can be
      clicked and edited but is skipped by Tab.
- [ ] Editing latitude/longitude recalculates distance/bearing/sun times.
- [ ] FCC table: Station left, numeric columns right; log table: Freq/Distance
      right, Callsign left.
