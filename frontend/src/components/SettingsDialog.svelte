<script>
  // Settings window logic. Two tabs (General, Radio) over the shared
  // Cancel/Save footer. The Radio tab mirrors the Frequency
  // Browser application: the rig is described completely and the backend
  // starts or restarts the rigctld daemon from these values when Save is
  // pressed, reporting hamlib's own error when it refuses.
  import {
    GetSettings,
    SaveSettings,
    GetRigModels,
    GetSerialPorts,
    GetDaemonStatus,
    GetRigctlVersion,
    TestConnection,
    ChooseDirectory,
    ValidateQSLLocation,
    ValidateAudioLoadLocation,
    ValidateImportCSVLocation,
    ValidateExportCSVLocation,
    ValidateReportsLocation,
    SaveWindowGeometryNow,
    HasSavedWindowGeometry,
    PreviewDistanceUnit,
  } from "../../bindings/mwlog/app.js";
  import { Window } from "@wailsio/runtime";
  import { onMount, onDestroy, tick } from "svelte";
  import { applyTheme, DEFAULT_THEME, THEME_OPTIONS } from "../theme.js";
  import {
    DISTANCE_KM,
    DISTANCE_MILES,
    DISTANCE_OPTIONS,
    formatCoordinate,
  } from "../units.js";
  import {
    DEFAULT_TIMEZONE,
    withCurrentTimeZone,
  } from "../timezone.js";
  import {
    DATE_FORMAT_OPTIONS,
    DEFAULT_DATE_FORMAT,
  } from "../dateformat.js";
  import {
    DEFAULT_LOGGING_LIST_MODE,
    LOGGING_LIST_MODE_OPTIONS,
    normalizeLoggingListMode,
  } from "../logginglist.js";
  import {
    DEFAULT_REFERENCE_LIST_MODE,
    REFERENCE_LIST_MODE_OPTIONS,
    normalizeReferenceListMode,
  } from "../referencelist.js";
  import {
    DEFAULT_LOGBOOK_MODE,
    LOGBOOK_MODE_OPTIONS,
    normalizeLogbookMode,
  } from "../logbook.js";

  const DEFAULT_REMOTE_ADDRESS = "localhost:4532";
  const pollChoices = [250, 500, 1000, 2000, 5000];
  const baudChoices = [
    1200, 2400, 4800, 9600, 14400, 19200, 28800, 38400, 57600, 76800, 115200,
  ];

  let loading = $state(true);
  let saving = $state(false);
  let savedDistanceUnit = DISTANCE_KM;
  let savedSettings = false;
  let settingsWindow = $state();
  let layoutReady = false;
  let windowSized = false;
  let fitAttempts = 0;
  let message = $state("");
  let messageIsError = $state(false);
  let testResult = $state(""); // "" | "ok" | "fail"
  let testError = $state("");
  let testingConnection = $state(false);
  let testSequence = 0;
  let activeTab = $state("general"); // Default to General tab

  // The settings as last loaded or saved; the form edits `settings` and Save
  // sends the whole object back.
  let settings = $state({
    radioAddress: "localhost:4532",
    rigModel: 0,
    remoteAddress: DEFAULT_REMOTE_ADDRESS,
    serialPort: "",
    baudRate: 19200,
    dataBits: "",
    stopBits: "",
    handshake: "",
    dtr: "",
    rts: "",
    pollIntervalMs: 2000,
    theme: DEFAULT_THEME,
    themeVersion: 2,
    distanceUnit: DISTANCE_KM,
    timeZone: DEFAULT_TIMEZONE,
    dateFormat: DEFAULT_DATE_FORMAT,
    loggingListMode: DEFAULT_LOGGING_LIST_MODE,
    referenceListMode: DEFAULT_REFERENCE_LIST_MODE,
    logbookMode: DEFAULT_LOGBOOK_MODE,
    frequency10kHz: true,
    frequency9kHz: false,
    location: { description: "", latitude: "", longitude: "" },
    equipment: { receiver: "", antenna: "" },
    locations: [],
    receivers: [],
    antennas: [],
    extra1: "",
    extra2: "",
    extra3: "",
    extra4: "",
    report1: "",
    report2: "",
    report3: "",
    report4: "",
    report5: "",
    report6: "",
    credit1: "",
    credit2: "",
    credit3: "",
    credit4: "",
    credit5: "",
    credit6: "",
    formats: [],
    logbookFormats: [],
    format1: "",
    format2: "",
    format3: "",
    format4: "",
    format5: "",
    format6: "",
    timeZone1: "",
    timeZone2: "",
    timeZone3: "",
    timeZone4: "",
    timeZone5: "",
    timeZone6: "",
    showQslInfo: false,
    qslAttachLocation: "",
    audioLoadLocation: "",
    importCsvLocation: "",
    exportCsvLocation: "",
    reportsLocation: "",
    saveWindowGeometry: false,
  });

  // Combobox choices for the Shack Details fields. The saved lists come from
  // the backend; the currently selected value is always offered as an option
  // even when it predates the lists.
  let locationOptions = $derived(
    withCurrentLocation(settings.locations, settings.location)
  );
  let receiverOptions = $derived(
    withCurrentName(settings.receivers, settings.equipment.receiver)
  );
  let antennaOptions = $derived(
    withCurrentName(settings.antennas, settings.equipment.antenna)
  );

  function withCurrentLocation(list, selected) {
    const entries = (list || []).slice();
    const name = selected && selected.description;
    if (name && !entries.some((entry) => entry.name === name)) {
      entries.push({
        name,
        latitude: selected.latitude,
        longitude: selected.longitude,
      });
    }
    return entries;
  }

  function withCurrentName(list, current) {
    const names = (list || []).slice();
    if (current && !names.includes(current)) {
      names.push(current);
    }
    return names;
  }

  // normalizeCoordinateField shows a latitude or longitude with the same three
  // decimal places used elsewhere in the app once the field loses focus.
  function normalizeCoordinateField(target, key, event) {
    const formatted = formatCoordinate(event.target.value);
    event.target.value = formatted;
    target[key] = formatted;
  }

  // The frequency list needs at least one spacing, so clearing the last
  // checkbox falls back to the Americas 10 kHz plan.
  function ensureFrequencyChoice() {
    if (!settings.frequency10kHz && !settings.frequency9kHz) {
      settings.frequency10kHz = true;
    }
  }

  // Format names offered by the Reporting column's Format comboboxes: every
  // named entry in the Formats box, plus any name already selected so a
  // renamed/removed format stays visible rather than silently changing.
  let formatNames = $derived.by(() => {
    const names = [];
    const add = (value) => {
      const name = String(value ?? "");
      if (name.trim() && !names.includes(name)) names.push(name);
    };
    for (const fmt of settings.formats || []) add(fmt?.name);
    for (const selected of [
      settings.format1,
      settings.format2,
      settings.format3,
      settings.format4,
      settings.format5,
      settings.format6,
    ]) {
      add(selected);
    }
    return names;
  });

  function normalizeFormatText(value) {
    return String(value || "")
      .replace(/\t/g, "|")
      .split("\\c")
      .join("|");
  }

  function formatList(kind) {
    return kind === "logbook" ? settings.logbookFormats : settings.formats;
  }

  function formatFieldId(kind, index) {
    return kind === "logbook"
      ? `logbook-format-text-${index}`
      : `format-text-${index}`;
  }

  function addFormat(kind = "report") {
    const next = [...(formatList(kind) || []), { name: "", format: "" }];
    if (kind === "logbook") settings.logbookFormats = next;
    else settings.formats = next;
  }

  function removeFormat(kind, index) {
    const list = formatList(kind) || [];
    const removed = list[index];
    const removedName = removed?.name || "";
    const next = list.filter((_, i) => i !== index);
    if (kind === "logbook") {
      settings.logbookFormats = next;
      return;
    }
    settings.formats = next;
    // A removed format can no longer be selected for an organization.
    if (removedName) {
      for (const key of ["format1", "format2", "format3", "format4", "format5", "format6"]) {
        if (settings[key] === removedName) settings[key] = "";
      }
    }
  }

  // In the Format field, Tab accepts the highlighted suggestion when the
  // field dropdown is open; otherwise it behaves normally (moves focus).
  // Arrow keys move the highlighted suggestion.
  async function handleFormatKeydown(event, kind, index) {
    if (
      !fieldSuggest ||
      fieldSuggest.kind !== kind ||
      fieldSuggest.index !== index
    ) {
      return;
    }
    const count = fieldSuggest.fields.length;
    if (event.key === "ArrowDown" || event.key === "ArrowRight") {
      event.preventDefault();
      fieldSuggest = {
        ...fieldSuggest,
        active: (fieldSuggest.active + 1) % count,
      };
      return;
    }
    if (event.key === "ArrowUp" || event.key === "ArrowLeft") {
      event.preventDefault();
      fieldSuggest = {
        ...fieldSuggest,
        active: (fieldSuggest.active - 1 + count) % count,
      };
      return;
    }
    if (event.key === "Tab") {
      const field =
        fieldSuggest.fields[fieldSuggest.active] ?? fieldSuggest.fields[0];
      if (field) {
        event.preventDefault();
        await chooseSuggestedField(field);
      }
    }
  }

  function handleFormatInput(event, kind, index) {
    const el = event.currentTarget;
    const raw = el.value;
    activeFormatIndex = index;
    const list = formatList(kind);
    if (!raw.includes("\t")) {
      list[index].format = raw;
      updateFieldSuggest(kind, index, raw, el.selectionStart ?? raw.length);
      return;
    }
    // A pasted tab is shown as | (column separator) too.
    const start = el.selectionStart ?? raw.length;
    const next = raw.replace(/\t/g, "|");
    list[index].format = next;
    el.value = next;
    el.selectionStart = el.selectionEnd = start;
    updateFieldSuggest(kind, index, next, start);
  }

  // The add-entry dialog opened by the "+" buttons beside the comboboxes.
  let entryDialog = $state(null);
  let entryDialogError = $state("");
  function openEntryDialog(kind) {
    entryDialogError = "";
    const titles = {
      location: "Add Location",
      receiver: "Add Receiver",
      antenna: "Add Antenna",
    };
    entryDialog = {
      kind,
      title: titles[kind],
      name: "",
      latitude: "",
      longitude: "",
    };
  }

  function closeEntryDialog() {
    entryDialog = null;
    entryDialogError = "";
  }

  // Copies a selected location's saved coordinates into the form.
  function onLocationChange(event) {
    const name = event.target.value;
    settings.location.description = name;
    const entry = (settings.locations || []).find(
      (item) => item.name === name
    );
    if (entry) {
      settings.location.latitude = formatCoordinate(entry.latitude);
      settings.location.longitude = formatCoordinate(entry.longitude);
    }
  }

  // Adds the dialog's entry to its combobox and selects it. Entries persist
  // with the rest of the form when Save Settings is pressed.
  function addEntry() {
    if (!entryDialog) return;
    const name = (entryDialog.name || "").trim();
    if (!name) {
      entryDialogError = "Enter a name.";
      return;
    }

    if (entryDialog.kind === "location") {
      const entry = {
        name,
        latitude: formatCoordinate(entryDialog.latitude),
        longitude: formatCoordinate(entryDialog.longitude),
      };
      const entries = (settings.locations || []).slice();
      const existing = entries.findIndex((item) => item.name === name);
      if (existing >= 0) entries[existing] = entry;
      else entries.push(entry);
      settings.locations = entries;
      settings.location.description = name;
      settings.location.latitude = entry.latitude;
      settings.location.longitude = entry.longitude;
    } else {
      const key = entryDialog.kind === "receiver" ? "receivers" : "antennas";
      const names = (settings[key] || []).slice();
      if (!names.includes(name)) names.push(name);
      settings[key] = names;
      if (entryDialog.kind === "receiver") {
        settings.equipment.receiver = name;
      } else {
        settings.equipment.antenna = name;
      }
    }

    closeEntryDialog();
  }

  // Rig list grouped by manufacturer: [{ mfg, models: [{id, model, portType}] }]
  let rigGroups = $state([]);
  // Port type per rig model ("RS-232", "Network link", "None", ...), from the
  // rig list. A backend with no serial port must not be given one: rigctld
  // would start and then never answer, which shows up as an i/o timeout on
  // every tune.
  let rigPortTypes = $state.raw(new Map());
  let savedModelMissing = $state(0); // keep a saved rig selectable when hamlib dropped it

  let serialPorts = $state([]);
  let hamlibVersion = $state("");
  let daemonHint = $state(""); // tooltip on the Save button

  function show(text, isError) {
    message = text;
    messageIsError = isError;
  }

  // Warning dialog used to reject an invalid File Locations path.
  let warningMessage = $state("");
  let warningButton = $state();

  // fieldSuggest is the inline suggestion list shown when the user types "{"
  // in a Format field; availableReportFields are the placeholders it offers.
  // Report checkboxes are excluded and Extra 1–4 appear under their
  // user-defined labels.
  let activeFormatIndex = $state(0);
  let fieldSuggest = $state(null);

  let availableReportFields = $derived.by(() => {
    const fields = [
      "Date",
      "Time",
      "Frequency",
      "CallSign",
      "City",
      "State",
      "Country",
      "Power",
      "Latitude",
      "Longitude",
      "Distance",
      "Bearing",
      "Sunrise",
      "Sunset",
      "QSLInfo",
      "QSLSent",
      "DateSent",
      "PaperQSL",
      "ElectronicQSL",
      "DateRcvd",
      "Location",
      "Receiver",
      "Antenna",
      "Notes",
      "Credit",
    ];
    for (const label of [
      settings.extra1,
      settings.extra2,
      settings.extra3,
      settings.extra4,
    ]) {
      const name = String(label || "").trim();
      if (name && !fields.includes(name)) fields.push(name);
    }
    return fields;
  });

  let availableLogbookFields = $derived.by(() => {
    const fields = [
      "Date",
      "Time",
      "Frequency",
      "CallSign",
      "City",
      "State",
      "Country",
      "Power",
      "Latitude",
      "Longitude",
      "Distance",
      "Bearing",
      "Sunrise",
      "Sunset",
      "QSLInfo",
      "QSLSent",
      "DateSent",
      "PaperQSL",
      "ElectronicQSL",
      "DateRcvd",
      "QSLAttach",
      "AudioAttach",
      "Location",
      "Receiver",
      "Antenna",
      "Notes",
    ];
    const add = (value) => {
      const name = String(value ?? "").trim();
      if (name && !fields.includes(name)) fields.push(name);
    };
    for (const [key, fallback] of [
      ["extra1", "Extra 1"],
      ["extra2", "Extra 2"],
      ["extra3", "Extra 3"],
      ["extra4", "Extra 4"],
    ]) {
      add(String(settings[key] || "").trim() || fallback);
    }
    for (const [key, fallback] of [
      ["report1", "Report 1"],
      ["report2", "Report 2"],
      ["report3", "Report 3"],
      ["report4", "Report 4"],
      ["report5", "Report 5"],
      ["report6", "Report 6"],
    ]) {
      add(String(settings[key] || "").trim() || fallback);
    }
    return fields;
  });

  function formatToken(field) {
    return `{${field}}`;
  }

  // updateFieldSuggest shows the available fields when the text before the
  // cursor has an unmatched "{", filtered by what has been typed after it.
  function updateFieldSuggest(kind, index, value, cursor) {
    const before = value.slice(0, cursor);
    const open = before.lastIndexOf("{");
    if (open === -1 || before.slice(open + 1).includes("}")) {
      fieldSuggest = null;
      return;
    }
    const prefix = before.slice(open + 1).trim().toLowerCase();
    const compactPrefix = prefix.replace(/\s+/g, "");
    const sourceFields =
      kind === "logbook" ? availableLogbookFields : availableReportFields;
    const fields = sourceFields.filter((field) => {
      const lower = field.toLowerCase();
      return (
        lower.startsWith(prefix) ||
        lower.replace(/\s+/g, "").startsWith(compactPrefix)
      );
    });
    if (fields.length === 0) {
      fieldSuggest = null;
      return;
    }
    fieldSuggest = { kind, index, start: open, end: cursor, fields, active: 0 };
  }

  async function chooseSuggestedField(field) {
    if (!fieldSuggest) return;
    const { kind, index, start, end } = fieldSuggest;
    const list = formatList(kind);
    const value = list[index].format ?? "";
    const token = formatToken(field);
    list[index].format = value.slice(0, start) + token + value.slice(end);
    fieldSuggest = null;
    await tick();
    const el = document.getElementById(formatFieldId(kind, index));
    if (el) {
      el.focus();
      const pos = start + token.length;
      el.selectionStart = pos;
      el.selectionEnd = pos;
    }
  }


  function showWarning(text) {
    warningMessage = text;
    tick().then(() => warningButton?.focus());
  }

  function closeWarning() {
    warningMessage = "";
  }

  async function browseFileLocation(field, title) {
    try {
      const picked = await ChooseDirectory(title, settings[field] || "");
      if (picked) {
        settings[field] = picked;
      }
    } catch (err) {
      showWarning(`Could not choose a directory: ${err.message || err}`);
    }
  }

  async function saveWindowGeometryNow() {
    try {
      await SaveWindowGeometryNow();
      show("Window sizes and positions saved.", false);
    } catch (err) {
      show(
        `Could not save window sizes and positions: ${err.message || err}`,
        true
      );
    }
  }

  // A network backend (hamlib's NET rigctl, or any other network link) is
  // driven by the address of another rigctld rather than by a serial device,
  // so the CAT control box swaps its serial controls for a host:port field.
  let networkBackend = $derived(
    rigPortTypes.get(Number(settings.rigModel)) === "Network link"
  );

  // When measuring the window height the Radio tab is forced into its
  // tallest form (serial port controls plus every serial parameter), so the
  // fixed-size window is tall enough whichever backend is saved. Otherwise a
  // network rig would measure a short tab and leave the serial layout clipped
  // after the rig is changed.
  let measuringRadio = $state(false);

  // A backend with no port at all ("None") cannot take a serial port either,
  // but it does not take a network address: it has nothing to configure.
  let noPortBackend = $derived(
    rigPortTypes.get(Number(settings.rigModel)) === "None"
  );

  // Hamlib's Dummy backends are virtual rigs: the backend neither polls nor
  // tunes them, so the frequency list only drives the log form.
  let dummyBackend = $derived([1, 6].includes(Number(settings.rigModel)));

  // Which CAT-control fields to render. During the one-time height
  // measurement the serial form is shown even when the saved rig is a
  // network backend.
  let showSerialControls = $derived(
    measuringRadio || (!networkBackend && !noPortBackend)
  );
  let showNetworkControls = $derived(!measuringRadio && networkBackend);

  // Preview the theme as soon as it is picked, so the window shows the
  // choice before it is saved. The main window follows the saved value when
  // Save is pressed (the backend emits themeChanged).
  $effect(() => {
    if (!loading) applyTheme(settings.theme);
  });

  // Fills the Rig dropdown from Hamlib's own model list, grouped by
  // manufacturer. The option value is hamlib's internal model number, which is
  // exactly what rigctld's -m option takes.
  async function loadRigModels() {
    let models = [];
    try {
      models = (await GetRigModels()) || [];
    } catch (err) {
      show(`Could not read the rig list from hamlib: ${err.message || err}`, true);
    }

    const portTypes = new Map();
    for (const model of models) {
      if (model && model.portType) {
        portTypes.set(Number(model.id), model.portType);
      }
    }
    rigPortTypes = portTypes;

    const groups = [];
    const byMfg = new Map();
    for (const model of models) {
      const mfg = model.mfg || "Other";
      if (!byMfg.has(mfg)) {
        const group = { mfg, models: [] };
        byMfg.set(mfg, group);
        groups.push(group);
      }
      byMfg.get(mfg).models.push(model);
    }

    // Keep the saved rig selectable even when this hamlib build no longer
    // lists it, so saving another field cannot silently drop it.
    savedModelMissing = 0;
    if (
      settings.rigModel > 0 &&
      !models.some((m) => Number(m.id) === Number(settings.rigModel))
    ) {
      savedModelMissing = settings.rigModel;
      groups.push({
        mfg: "Saved (not in this hamlib build)",
        models: [{ id: settings.rigModel, model: `Model ${settings.rigModel}`, portType: "" }],
      });
    }

    rigGroups = groups;
  }

  // Fills the Serial Port dropdown from the devices this machine exposes,
  // keeping a saved port that is currently unplugged so the setting is not
  // lost.
  async function loadSerialPorts() {
    let ports = [];
    try {
      ports = (await GetSerialPorts()) || [];
    } catch (err) {
      console.warn("Could not list serial ports:", err);
    }
    if (
      settings.serialPort &&
      !ports.some((p) => p.path === settings.serialPort)
    ) {
      ports = [
        { path: settings.serialPort, label: `${settings.serialPort} (not connected)` },
        ...ports,
      ];
    }
    serialPorts = ports;
  }

  // Shows which Hamlib is installed, from `rigctl -V`. This is the hamlib the
  // daemon will be started from, so it explains which rig models are
  // available.
  async function loadHamlibVersion() {
    try {
      hamlibVersion = (await GetRigctlVersion()) || "";
    } catch (err) {
      hamlibVersion = "Hamlib version unavailable";
      console.warn("Could not read the rigctl version:", err);
    }
  }

  // The Save button carries the daemon state as a tooltip, so the "external
  // daemon is not restarted" warning is visible where it matters.
  async function refreshDaemonStatus() {
    try {
      const status = await GetDaemonStatus();
      if (!status || !status.running) {
        daemonHint =
          "No rigctld daemon is running. Save starts one with these settings.";
        return;
      }
      const owner = status.owned
        ? `started by this app (pid ${status.pid})`
        : "already running, not started by this app";
      daemonHint =
        `rigctld is listening on ${status.address} - ${owner}.` +
        (status.note ? ` ${status.note}` : "");
    } catch (err) {
      daemonHint = "";
      console.warn("Could not read the daemon status:", err);
    }
  }

  // Loads the persisted settings into the form and fills every dropdown.
  async function loadCurrent() {
    try {
      const current = await GetSettings();
      settings = { ...current };
      settings.locations = settings.locations || [];
      settings.receivers = settings.receivers || [];
      settings.antennas = settings.antennas || [];
      settings.extra1 = settings.extra1 || "";
      settings.extra2 = settings.extra2 || "";
      settings.extra3 = settings.extra3 || "";
      settings.extra4 = settings.extra4 || "";
      settings.report1 = settings.report1 || "";
      settings.report2 = settings.report2 || "";
      settings.report3 = settings.report3 || "";
      settings.report4 = settings.report4 || "";
      settings.report5 = settings.report5 || "";
      settings.report6 = settings.report6 || "";
      settings.credit1 = settings.credit1 || "";
      settings.credit2 = settings.credit2 || "";
      settings.credit3 = settings.credit3 || "";
      settings.credit4 = settings.credit4 || "";
      settings.credit5 = settings.credit5 || "";
      settings.credit6 = settings.credit6 || "";
      settings.formats = Array.isArray(settings.formats)
        ? settings.formats.map((fmt) => ({
            name: fmt?.name || "",
            format: normalizeFormatText(fmt?.format),
          }))
        : [];
      settings.logbookFormats = Array.isArray(settings.logbookFormats)
        ? settings.logbookFormats.map((fmt) => ({
            name: fmt?.name || "",
            format: normalizeFormatText(fmt?.format),
          }))
        : [];
      settings.format1 = settings.format1 || "";
      settings.format2 = settings.format2 || "";
      settings.format3 = settings.format3 || "";
      settings.format4 = settings.format4 || "";
      settings.format5 = settings.format5 || "";
      settings.format6 = settings.format6 || "";
      settings.timeZone1 = settings.timeZone1 || "";
      settings.timeZone2 = settings.timeZone2 || "";
      settings.timeZone3 = settings.timeZone3 || "";
      settings.timeZone4 = settings.timeZone4 || "";
      settings.timeZone5 = settings.timeZone5 || "";
      settings.timeZone6 = settings.timeZone6 || "";
      settings.loggingListMode = normalizeLoggingListMode(
        settings.loggingListMode
      );
      settings.referenceListMode = normalizeReferenceListMode(
        settings.referenceListMode
      );
      settings.logbookMode = normalizeLogbookMode(settings.logbookMode);
      savedDistanceUnit =
        settings.distanceUnit === DISTANCE_MILES
          ? DISTANCE_MILES
          : DISTANCE_KM;
      settings.distanceUnit = savedDistanceUnit;
      settings.qslAttachLocation = settings.qslAttachLocation || "";
      settings.audioLoadLocation = settings.audioLoadLocation || "";
      settings.importCsvLocation = settings.importCsvLocation || "";
      settings.exportCsvLocation = settings.exportCsvLocation || "";
      settings.reportsLocation = settings.reportsLocation || "";
      settings.saveWindowGeometry = Boolean(settings.saveWindowGeometry);
      settings.location = {
        ...settings.location,
        latitude: formatCoordinate(settings.location.latitude),
        longitude: formatCoordinate(settings.location.longitude),
      };
      if (!settings.remoteAddress) {
        settings.remoteAddress = DEFAULT_REMOTE_ADDRESS;
      }
      await loadRigModels();
      await loadSerialPorts();
      show("", false);
      refreshDaemonStatus();
      await loadHamlibVersion();
    } catch (err) {
      show(`Failed to load current settings: ${err.message || err}`, true);
    } finally {
      loading = false;
      fitWindowToContent();
    }
  }

  // Reads the editable fields, clearing the serial/network values that do not
  // apply to the chosen backend so they are not persisted stale.
  function collect() {
    const network = networkBackend;
    const noPort = noPortBackend;
    return {
      ...settings,
      serialPort: network || noPort ? "" : settings.serialPort,
      remoteAddress: network ? (settings.remoteAddress || "").trim() : "",
    };
  }

  let testTitle = $derived(
    testingConnection
      ? "Testing connection to the radio..."
      : testResult === "ok"
        ? "Connection successful"
        : testResult === "fail"
          ? (testError ? `Connection failed: ${testError}` : "Connection failed")
          : "Test the connection to the radio"
  );

  // Changing any CAT control makes an earlier test result stale. Bumping the
  // sequence also ignores a test that was still in flight when a field changed.
  let previousCatKey = "";
  $effect(() => {
    const key = JSON.stringify([
      settings.rigModel,
      settings.remoteAddress,
      settings.serialPort,
      settings.baudRate,
      settings.dataBits,
      settings.stopBits,
      settings.handshake,
      settings.dtr,
      settings.rts,
    ]);
    if (key === previousCatKey) return;
    const hadPrevious = previousCatKey !== "";
    previousCatKey = key;
    if (!hadPrevious || loading) return;
    testSequence += 1;
    testResult = "";
    testError = "";
    testingConnection = false;
  });

  // Tests the CAT settings currently shown in the Radio tab, without saving
  // them. The button turns green when that rig answers and red when it does
  // not. Any previous result message is cleared before the new test starts.
  async function testCatConnection() {
    if (testingConnection) return;
    const sequence = ++testSequence;
    show("", false);
    testResult = "";
    testError = "";
    testingConnection = true;
    try {
      const ok = await TestConnection(collect());
      if (sequence !== testSequence) return;
      if (ok) {
        testResult = "ok";
        show("CAT control test successful: connected to the radio.", false);
      } else {
        testResult = "fail";
        show("CAT control test failed: the radio did not respond.", true);
      }
    } catch (err) {
      if (sequence !== testSequence) return;
      testResult = "fail";
      const detail = (err && err.message) || String(err) || "connection failed";
      testError = detail;
      show(`CAT control test failed: ${detail}`, true);
    } finally {
      if (sequence === testSequence) testingConnection = false;
    }
  }

  // Preview the selected distance unit in the open logging windows as soon
  // as the radio button changes. Cancel reverts to the saved unit.
  function previewDistanceUnit(unit) {
    const value = unit === DISTANCE_MILES ? DISTANCE_MILES : DISTANCE_KM;
    PreviewDistanceUnit(value).catch((err) => {
      console.error("Could not preview distance unit:", err);
    });
  }

  function revertDistancePreview() {
    if (!loading && settings.distanceUnit !== savedDistanceUnit) {
      previewDistanceUnit(savedDistanceUnit);
    }
  }

  // SaveSettings restarts the daemon and reverts everything when it cannot
  // start, so hamlib's own explanation can be shown as-is.
  async function saveSettings() {
    if (saving) return;
    if (!settings.rigModel) {
      show("Choose your rig before saving.", true);
      return;
    }
    const locationFields = [
      ["qslAttachLocation", ValidateQSLLocation],
      ["audioLoadLocation", ValidateAudioLoadLocation],
      ["importCsvLocation", ValidateImportCSVLocation],
      ["exportCsvLocation", ValidateExportCSVLocation],
      ["reportsLocation", ValidateReportsLocation],
    ];
    for (const [field, validate] of locationFields) {
      const location = (settings[field] || "").trim();
      if (!location) continue;
      try {
        await validate(location);
      } catch (err) {
        showWarning(err?.message || String(err));
        return;
      }
    }
    saving = true;
    show("", false);
    try {
      const saved = collect();
      await SaveSettings(saved);
      savedSettings = true;
      closeWindow();
    } catch (err) {
      previewDistanceUnit(savedDistanceUnit);
      show(err.message || String(err), true);
      refreshDaemonStatus();
    } finally {
      saving = false;
    }
  }

  // When the rig changes, make sure the CAT control box swaps serial and
  // network controls immediately, and pre-fill the network address once.
  function onRigChange() {
    const network =
      rigPortTypes.get(Number(settings.rigModel)) === "Network link";
    const noPort = rigPortTypes.get(Number(settings.rigModel)) === "None";
    if (network) {
      settings.serialPort = "";
      if (!(settings.remoteAddress || "").trim()) {
        settings.remoteAddress = DEFAULT_REMOTE_ADDRESS;
      }
    } else if (noPort) {
      settings.serialPort = "";
      settings.remoteAddress = "";
    }
  }

  // Close the native window this component is running in
  function closeWindow() {
    Window.Close();
  }

  function cancelWindow() {
    revertDistancePreview();
    closeWindow();
  }

  // Size the window once to the Radio tab, the longest tab, so there is no
  // empty space above the buttons there and the window stays put as the user
  // switches tabs.
  async function fitWindowToContent() {
    await tick();
    if (!settingsWindow || loading || !layoutReady || windowSized) return;
    // If a saved window geometry exists, keep the size and position it was
    // opened with instead of sizing to the content.
    let hasSavedGeometry = false;
    try {
      hasSavedGeometry = await HasSavedWindowGeometry("settings");
    } catch (err) {
      console.warn("Could not read saved window geometry:", err);
    }
    if (hasSavedGeometry) {
      windowSized = true;
      settingsWindow.style.opacity = "1";
      return;
    }
    // Measure the Radio tab in its tallest form: serial port settings are
    // shown even when the saved rig is a network or port-less backend, so the
    // locked window can display them if the user picks a serial rig later.
    // The General tab is the default, so switch to Radio just for the
    // measurement and then restore the tab the user should see.
    const previousTab = activeTab;
    activeTab = "radio";
    measuringRadio = true;
    await tick();
    // Release the viewport-filling height briefly so the content's natural
    // height can be measured.
    settingsWindow.style.height = "auto";
    const height = Math.ceil(settingsWindow.getBoundingClientRect().height);
    settingsWindow.style.height = "";
    measuringRadio = false;
    activeTab = previousTab;
    await tick();
    if (!height) {
      // The webview may not have laid the content out yet; retry.
      if (fitAttempts++ < 20) {
        setTimeout(fitWindowToContent, 50);
      }
      return;
    }
    windowSized = true;
    try {
      // Wails/GTK sizes the window by its content area, so no window-frame
      // chrome needs to be added here.
      const targetHeight = height;
      await Window.SetSize(640, targetHeight);
      // Lock the width but let the height grow: dragging the window taller
      // shows a long tab without its scrollbar.
      await Window.SetMinSize(640, targetHeight);
      await Window.SetMaxSize(640, 0);
      // Keep the content invisible until the resize has actually been applied,
      // then reveal it.
      await new Promise((resolve) => setTimeout(resolve, 150));
      settingsWindow.style.opacity = "1";
    } catch (err) {
      console.warn("Could not resize the settings window:", err);
    }
  }

  // Handle Escape key to close the settings window
  function handleKeydown(event) {
    if (event.key === "Escape") {
      if (fieldSuggest) {
        event.preventDefault();
        fieldSuggest = null;
      } else if (warningMessage) {
        closeWarning();
      } else if (entryDialog) {
        closeEntryDialog();
      } else {
        cancelWindow();
      }
    }
  }

  // Function to change active tab
  function changeTab(tabName) {
    activeTab = tabName;
  }

  // The Go side nudges the window once to force the initial WebKit layout;
  // after that has settled, size the window to the visible tab.
  onMount(() => {
    setTimeout(() => {
      layoutReady = true;
      fitWindowToContent();
    }, 350);
    // Never leave the dialog invisible if sizing failed for any reason.
    setTimeout(() => {
      if (settingsWindow) {
        settingsWindow.style.opacity = "1";
      }
    }, 3000);
  });

  onDestroy(() => {
    if (!savedSettings) revertDistancePreview();
  });

  loadCurrent();
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="settings-window" bind:this={settingsWindow}>
  {#if loading}
    <div class="settings-loading">Loading settings...</div>
  {:else}
    <!-- Tab Navigation -->
    <div class="tab-navigation">
      <button
        class="tab-button {activeTab === 'general' ? 'active' : ''}"
        onclick={() => changeTab("general")}
      >
        General
      </button>
      <button
        class="tab-button {activeTab === 'radio' ? 'active' : ''}"
        onclick={() => changeTab("radio")}
      >
        Radio
      </button>
      <button
        class="tab-button {activeTab === 'custom' ? 'active' : ''}"
        onclick={() => changeTab("custom")}
      >
        Custom
      </button>
      <button
        class="tab-button {activeTab === 'reporting' ? 'active' : ''}"
        onclick={() => changeTab("reporting")}
      >
        Reporting
      </button>
      <button
        class="tab-button {activeTab === 'logbook' ? 'active' : ''}"
        onclick={() => changeTab("logbook")}
      >
        Logbook
      </button>
    </div>

    <form class="settings-form" onsubmit={(event) => { event.preventDefault(); saveSettings(event); }}>
      <div class="settings-body">
      <!-- Radio tab: the rig is described completely, and the app starts (or
           restarts) the rigctld daemon from these values when Save is
           pressed. -->
      {#if activeTab === "radio"}
        <div class="tab-content">
          <!-- Rig list and polling share one line: the rig needs room for
               long model names, polling only needs a few characters. -->
          <div class="rig-row">
            <div class="input-group rig-field">
              <label for="rig" class="input-label">Rig:</label>
              <select id="rig" class="input-field" bind:value={settings.rigModel}
                      onchange={onRigChange}>
                <option value={0}>Select a rig...</option>
                {#each rigGroups as group (group.mfg)}
                  <optgroup label={group.mfg}>
                    {#each group.models as model (model.id)}
                      <option value={Number(model.id)}>{model.model}</option>
                    {/each}
                  </optgroup>
                {/each}
              </select>
            </div>
            <div class="input-group poll-field">
              <label for="poll-interval" class="input-label">Polling:</label>
              <select id="poll-interval" class="input-field"
                      bind:value={settings.pollIntervalMs}>
                {#each pollChoices as choice (choice)}
                  <option value={choice}>{choice} ms</option>
                {/each}
                <option value={0}>Never</option>
              </select>
            </div>
          </div>

          <fieldset class="settings-group">
            <legend>CAT control</legend>

            {#if dummyBackend}
              <p class="hint">
                This is a virtual Hamlib rig. MW Log will not tune or poll the
                radio; selecting a frequency only updates the log form.
              </p>
            {/if}

            <!-- Serial rigs get a device list; a network backend (hamlib's
                 NET rigctl) gets the address of the daemon it controls.
                 Only one of the two is ever shown. -->
            {#if showSerialControls}
              <div class="input-group">
                <label for="serial-port" class="input-label">Serial Port:</label>
                <select id="serial-port" class="input-field"
                        bind:value={settings.serialPort}>
                  <option value="">None (network or virtual rig)</option>
                  {#each serialPorts as port (port.path)}
                    <option value={port.path}>{port.label || port.path}</option>
                  {/each}
                </select>
              </div>
            {/if}

            {#if showNetworkControls}
              <div class="input-group">
                <label for="network-address" class="input-label">Network Server:</label>
                <input
                  id="network-address"
                  class="input-field"
                  type="text"
                  placeholder="localhost:4532"
                  spellcheck="false"
                  bind:value={settings.remoteAddress}
                />
              </div>
              <p class="hint">host:port of the rigctld daemon to control</p>
            {/if}

            {#if showSerialControls}
              <fieldset class="settings-group">
                <legend>Serial Port Parameters</legend>

                <div class="input-group">
                  <label for="baud-rate" class="input-label">Baud Rate:</label>
                  <select id="baud-rate" class="input-field"
                          bind:value={settings.baudRate}>
                    {#each baudChoices as choice (choice)}
                      <option value={choice}>{choice}</option>
                    {/each}
                  </select>
                </div>

                <fieldset class="settings-group">
                  <legend>Data Bits</legend>
                  <div class="radio-row">
                    <label><input type="radio" name="data-bits" value="" bind:group={settings.dataBits} /><span>Default</span></label>
                    <label><input type="radio" name="data-bits" value="7" bind:group={settings.dataBits} /><span>Seven</span></label>
                    <label><input type="radio" name="data-bits" value="8" bind:group={settings.dataBits} /><span>Eight</span></label>
                  </div>
                </fieldset>

                <fieldset class="settings-group">
                  <legend>Stop Bits</legend>
                  <div class="radio-row">
                    <label><input type="radio" name="stop-bits" value="" bind:group={settings.stopBits} /><span>Default</span></label>
                    <label><input type="radio" name="stop-bits" value="1" bind:group={settings.stopBits} /><span>One</span></label>
                    <label><input type="radio" name="stop-bits" value="2" bind:group={settings.stopBits} /><span>Two</span></label>
                  </div>
                </fieldset>

                <fieldset class="settings-group">
                  <legend>Handshake</legend>
                  <div class="radio-row">
                    <label><input type="radio" name="handshake" value="" bind:group={settings.handshake} /><span>Default</span></label>
                    <label><input type="radio" name="handshake" value="None" bind:group={settings.handshake} /><span>None</span></label>
                    <label><input type="radio" name="handshake" value="XONXOFF" bind:group={settings.handshake} /><span>XON/XOFF</span></label>
                    <label><input type="radio" name="handshake" value="Hardware" bind:group={settings.handshake} /><span>Hardware</span></label>
                  </div>
                </fieldset>

                <fieldset class="settings-group">
                  <legend>Force Control Lines</legend>
                  <div class="control-lines-row">
                    <div class="input-group">
                      <label for="dtr" class="control-label">DTR:</label>
                      <select id="dtr" class="input-field" bind:value={settings.dtr}>
                        <option value=""></option>
                        <option value="High">High</option>
                        <option value="Low">Low</option>
                      </select>
                    </div>
                    <div class="input-group">
                      <label for="rts" class="control-label">RTS:</label>
                      <select id="rts" class="input-field" bind:value={settings.rts}>
                        <option value=""></option>
                        <option value="High">High</option>
                        <option value="Low">Low</option>
                      </select>
                    </div>
                  </div>
                </fieldset>
              </fieldset>
            {/if}

            <div class="cat-test-row">
              <button
                type="button"
                id="test-connection"
                class="cat-test-button"
                class:test-ok={testResult === "ok"}
                class:test-fail={testResult === "fail"}
                disabled={testingConnection}
                aria-busy={testingConnection ? "true" : "false"}
                title={testTitle}
                onclick={testCatConnection}
              >
                Test
              </button>
            </div>
          </fieldset>

          <p class="hint hamlib-version" title="Hamlib (rigctl) version">
            {hamlibVersion}
          </p>
        </div>
      {/if}

      <!-- General Tab: location and equipment details -->
      {#if activeTab === "general"}
        <div class="tab-content">
          <fieldset class="settings-group">
            <legend>Shack Details</legend>
            <div class="input-group">
              <label for="location" class="input-label">Location:</label>
              <select
                id="location"
                class="input-field"
                bind:value={settings.location.description}
                onchange={onLocationChange}
              >
                <option value="" disabled hidden></option>
                {#each locationOptions as loc (loc.name)}
                  <option value={loc.name}>{loc.name}</option>
                {/each}
              </select>
              <button
                type="button"
                class="add-button"
                title="Add location"
                aria-label="Add location"
                onclick={() => openEntryDialog("location")}
              >
                +
              </button>
            </div>
            <div class="coordinate-row">
              <div class="input-group">
                <label for="latitude" class="input-label">Latitude:</label>
                <input
                  id="latitude"
                  type="text"
                  class="input-field coordinate-field"
                  bind:value={settings.location.latitude}
                  placeholder="e.g., 45.421"
                  onblur={(event) =>
                    normalizeCoordinateField(
                      settings.location,
                      "latitude",
                      event
                    )}
                />
              </div>
              <div class="input-group">
                <label for="longitude" class="input-label">Longitude:</label>
                <input
                  id="longitude"
                  type="text"
                  class="input-field coordinate-field"
                  bind:value={settings.location.longitude}
                  placeholder="e.g., -75.697"
                  onblur={(event) =>
                    normalizeCoordinateField(
                      settings.location,
                      "longitude",
                      event
                    )}
                />
              </div>
            </div>
            <div class="input-group">
              <label for="receiver" class="input-label">Receiver:</label>
              <select id="receiver" class="input-field" bind:value={settings.equipment.receiver}>
                <option value="" disabled hidden></option>
                {#each receiverOptions as name (name)}
                  <option value={name}>{name}</option>
                {/each}
              </select>
              <button
                type="button"
                class="add-button"
                title="Add receiver"
                aria-label="Add receiver"
                onclick={() => openEntryDialog("receiver")}
              >
                +
              </button>
            </div>
            <div class="input-group">
              <label for="antenna" class="input-label">Antenna:</label>
              <select id="antenna" class="input-field" bind:value={settings.equipment.antenna}>
                <option value="" disabled hidden></option>
                {#each antennaOptions as name (name)}
                  <option value={name}>{name}</option>
                {/each}
              </select>
              <button
                type="button"
                class="add-button"
                title="Add antenna"
                aria-label="Add antenna"
                onclick={() => openEntryDialog("antenna")}
              >
                +
              </button>
            </div>
          </fieldset>

          <fieldset class="settings-group misc-group">
            <legend>Miscellaneous</legend>
            <div class="input-group">
              <span class="input-label">Frequencies:</span>
              <div class="radio-row">
                <label>
                  <input
                    type="checkbox"
                    bind:checked={settings.frequency10kHz}
                    onchange={ensureFrequencyChoice}
                  />
                  <span>10 kHz</span>
                </label>
                <label>
                  <input
                    type="checkbox"
                    bind:checked={settings.frequency9kHz}
                    onchange={ensureFrequencyChoice}
                  />
                  <span>9 kHz</span>
                </label>
              </div>
            </div>
            <div class="input-group">
              <span class="input-label">Distance:</span>
              <div class="radio-row">
                {#each DISTANCE_OPTIONS as option (option.value)}
                  <label>
                    <input
                      type="radio"
                      name="distance-unit"
                      value={option.value}
                      bind:group={settings.distanceUnit}
                      onchange={() => previewDistanceUnit(option.value)}
                    />
                    <span>{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>
            <div class="input-group">
              <span class="input-label">Date Format:</span>
              <div class="radio-row">
                {#each DATE_FORMAT_OPTIONS as option (option.value)}
                  <label>
                    <input
                      type="radio"
                      name="date-format"
                      value={option.value}
                      bind:group={settings.dateFormat}
                    />
                    <span>{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>
            <div class="input-group">
              <label for="timezone" class="input-label">Time Zone:</label>
              <select
                id="timezone"
                class="input-field"
                bind:value={settings.timeZone}
              >
                {#each withCurrentTimeZone(settings.timeZone) as option (option.value)}
                  <option value={option.value}>{option.label}</option>
                {/each}
              </select>
            </div>
          </fieldset>

          <fieldset class="settings-group appearance-group">
            <legend>Appearance</legend>
            <div class="input-group">
              <label for="theme" class="input-label">Theme:</label>
              <select id="theme" class="input-field" bind:value={settings.theme}>
                {#each THEME_OPTIONS as option (option.value)}
                  <option value={option.value}>{option.label}</option>
                {/each}
              </select>
            </div>
            <p class="hint appearance-hint">
              Applies to the main window when the settings are saved.
            </p>
            <div class="input-group">
              <span class="input-label">Logging List:</span>
              <div class="radio-row">
                {#each LOGGING_LIST_MODE_OPTIONS as option (option.value)}
                  <label>
                    <input
                      type="radio"
                      name="logging-list-mode"
                      value={option.value}
                      bind:group={settings.loggingListMode}
                    />
                    <span>{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>
            <div class="input-group">
              <span class="input-label">Reference List:</span>
              <div class="radio-row">
                {#each REFERENCE_LIST_MODE_OPTIONS as option (option.value)}
                  <label>
                    <input
                      type="radio"
                      name="reference-list-mode"
                      value={option.value}
                      bind:group={settings.referenceListMode}
                    />
                    <span>{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>
            <div class="input-group">
              <span class="input-label">Logbook:</span>
              <div class="radio-row">
                {#each LOGBOOK_MODE_OPTIONS as option (option.value)}
                  <label>
                    <input
                      type="radio"
                      name="logbook-mode"
                      value={option.value}
                      bind:group={settings.logbookMode}
                    />
                    <span>{option.label}</span>
                  </label>
                {/each}
              </div>
            </div>
            <div class="input-group geometry-row">
              <label class="checkbox-line geometry-checkbox">
                <input
                  type="checkbox"
                  bind:checked={settings.saveWindowGeometry}
                />
                <span>Save Window Size/Position on Exit</span>
              </label>
              <button
                type="button"
                class="save-now-button"
                onclick={saveWindowGeometryNow}
              >
                Save Now
              </button>
            </div>
          </fieldset>
        </div>
      {/if}

      <!-- Custom tab: labels for the four user-defined logging fields -->
      {#if activeTab === "custom"}
        <div class="tab-content">
          <label class="checkbox-line">
            <input type="checkbox" bind:checked={settings.showQslInfo} />
            <span>Show QSL Information</span>
          </label>

          <fieldset class="settings-group">
            <legend>Custom Logging Fields</legend>
            <div class="input-group">
              <label for="extra1" class="input-label">Extra 1:</label>
              <input
                id="extra1"
                type="text"
                class="input-field"
                bind:value={settings.extra1}
                maxlength="60"
              />
            </div>
            <div class="input-group">
              <label for="extra2" class="input-label">Extra 2:</label>
              <input
                id="extra2"
                type="text"
                class="input-field"
                bind:value={settings.extra2}
                maxlength="60"
              />
            </div>
            <div class="input-group">
              <label for="extra3" class="input-label">Extra 3:</label>
              <input
                id="extra3"
                type="text"
                class="input-field"
                bind:value={settings.extra3}
                maxlength="60"
              />
            </div>
            <div class="input-group">
              <label for="extra4" class="input-label">Extra 4:</label>
              <input
                id="extra4"
                type="text"
                class="input-field"
                bind:value={settings.extra4}
                maxlength="60"
              />
            </div>
            <p class="hint">
              Each label shows its field on the logging form when set.
            </p>
          </fieldset>

          <fieldset class="settings-group">
            <legend>File Locations</legend>
            <div class="input-group file-location-row">
              <label for="qsl-attach-location" class="input-label">
                QSL Attach:
              </label>
              <input
                id="qsl-attach-location"
                type="text"
                class="input-field"
                bind:value={settings.qslAttachLocation}
                spellcheck="false"
                placeholder="Home directory"
              />
              <button
                type="button"
                class="browse-button"
                onclick={() =>
                  browseFileLocation("qslAttachLocation", "QSL Attach Location")}
              >
                Browse…
              </button>
            </div>
            <div class="input-group file-location-row">
              <label for="audio-load-location" class="input-label">
                Audio Load:
              </label>
              <input
                id="audio-load-location"
                type="text"
                class="input-field"
                bind:value={settings.audioLoadLocation}
                spellcheck="false"
                placeholder="Home directory"
              />
              <button
                type="button"
                class="browse-button"
                onclick={() =>
                  browseFileLocation("audioLoadLocation", "Audio Load Location")}
              >
                Browse…
              </button>
            </div>
            <div class="input-group file-location-row">
              <label for="import-csv-location" class="input-label">
                Import CSV:
              </label>
              <input
                id="import-csv-location"
                type="text"
                class="input-field"
                bind:value={settings.importCsvLocation}
                spellcheck="false"
                placeholder="Home directory"
              />
              <button
                type="button"
                class="browse-button"
                onclick={() =>
                  browseFileLocation("importCsvLocation", "Import CSV Location")}
              >
                Browse…
              </button>
            </div>
            <div class="input-group file-location-row">
              <label for="export-csv-location" class="input-label">
                Export CSV:
              </label>
              <input
                id="export-csv-location"
                type="text"
                class="input-field"
                bind:value={settings.exportCsvLocation}
                spellcheck="false"
                placeholder="Home directory"
              />
              <button
                type="button"
                class="browse-button"
                onclick={() =>
                  browseFileLocation("exportCsvLocation", "Export CSV Location")}
              >
                Browse…
              </button>
            </div>
            <div class="input-group file-location-row">
              <label for="reports-location" class="input-label">
                Reports:
              </label>
              <input
                id="reports-location"
                type="text"
                class="input-field"
                bind:value={settings.reportsLocation}
                spellcheck="false"
                placeholder="Home directory"
              />
              <button
                type="button"
                class="browse-button"
                onclick={() =>
                  browseFileLocation("reportsLocation", "Reports Location")}
              >
                Browse…
              </button>
            </div>
          </fieldset>
        </div>
      {/if}

      <!-- Reporting tab: the organization rows with their credit and format,
           plus the named report formats those rows choose from. -->
      {#if activeTab === "reporting"}
        <div class="tab-content">
          <fieldset class="settings-group">
            <legend>Reporting</legend>
            <div class="report-grid">
              <div class="report-column">
                <div class="report-column-header report-column-header-labeled">
                  Organization
                </div>
                <div class="input-group">
                  <label for="report1" class="input-label">Report 1:</label>
                  <input
                    id="report1"
                    type="text"
                    class="input-field"
                    bind:value={settings.report1}
                    maxlength="60"
                  />
                </div>
                <div class="input-group">
                  <label for="report2" class="input-label">Report 2:</label>
                  <input
                    id="report2"
                    type="text"
                    class="input-field"
                    bind:value={settings.report2}
                    maxlength="60"
                  />
                </div>
                <div class="input-group">
                  <label for="report3" class="input-label">Report 3:</label>
                  <input
                    id="report3"
                    type="text"
                    class="input-field"
                    bind:value={settings.report3}
                    maxlength="60"
                  />
                </div>
                <div class="input-group">
                  <label for="report4" class="input-label">Report 4:</label>
                  <input
                    id="report4"
                    type="text"
                    class="input-field"
                    bind:value={settings.report4}
                    maxlength="60"
                  />
                </div>
                <div class="input-group">
                  <label for="report5" class="input-label">Report 5:</label>
                  <input
                    id="report5"
                    type="text"
                    class="input-field"
                    bind:value={settings.report5}
                    maxlength="60"
                  />
                </div>
                <div class="input-group">
                  <label for="report6" class="input-label">Report 6:</label>
                  <input
                    id="report6"
                    type="text"
                    class="input-field"
                    bind:value={settings.report6}
                    maxlength="60"
                  />
                </div>
              </div>
              <div class="report-column">
                <div class="report-column-header">Credit</div>
                <input
                  type="text"
                  class="input-field"
                  aria-label="Credit 1"
                  bind:value={settings.credit1}
                  maxlength="60"
                />
                <input
                  type="text"
                  class="input-field"
                  aria-label="Credit 2"
                  bind:value={settings.credit2}
                  maxlength="60"
                />
                <input
                  type="text"
                  class="input-field"
                  aria-label="Credit 3"
                  bind:value={settings.credit3}
                  maxlength="60"
                />
                <input
                  type="text"
                  class="input-field"
                  aria-label="Credit 4"
                  bind:value={settings.credit4}
                  maxlength="60"
                />
                <input
                  type="text"
                  class="input-field"
                  aria-label="Credit 5"
                  bind:value={settings.credit5}
                  maxlength="60"
                />
                <input
                  type="text"
                  class="input-field"
                  aria-label="Credit 6"
                  bind:value={settings.credit6}
                  maxlength="60"
                />
              </div>
              <div class="report-column">
                <div class="report-column-header">Format</div>
                <select
                  class="input-field"
                  aria-label="Format 1"
                  bind:value={settings.format1}
                >
                  <option value=""></option>
                  {#each formatNames as name (name)}
                    <option value={name}>{name}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="Format 2"
                  bind:value={settings.format2}
                >
                  <option value=""></option>
                  {#each formatNames as name (name)}
                    <option value={name}>{name}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="Format 3"
                  bind:value={settings.format3}
                >
                  <option value=""></option>
                  {#each formatNames as name (name)}
                    <option value={name}>{name}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="Format 4"
                  bind:value={settings.format4}
                >
                  <option value=""></option>
                  {#each formatNames as name (name)}
                    <option value={name}>{name}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="Format 5"
                  bind:value={settings.format5}
                >
                  <option value=""></option>
                  {#each formatNames as name (name)}
                    <option value={name}>{name}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="Format 6"
                  bind:value={settings.format6}
                >
                  <option value=""></option>
                  {#each formatNames as name (name)}
                    <option value={name}>{name}</option>
                  {/each}
                </select>
              </div>
              <div class="report-column">
                <div class="report-column-header">TimeZone</div>
                <select
                  class="input-field"
                  aria-label="TimeZone 1"
                  bind:value={settings.timeZone1}
                >
                  <option value=""></option>
                  {#each withCurrentTimeZone(settings.timeZone1) as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="TimeZone 2"
                  bind:value={settings.timeZone2}
                >
                  <option value=""></option>
                  {#each withCurrentTimeZone(settings.timeZone2) as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="TimeZone 3"
                  bind:value={settings.timeZone3}
                >
                  <option value=""></option>
                  {#each withCurrentTimeZone(settings.timeZone3) as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="TimeZone 4"
                  bind:value={settings.timeZone4}
                >
                  <option value=""></option>
                  {#each withCurrentTimeZone(settings.timeZone4) as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="TimeZone 5"
                  bind:value={settings.timeZone5}
                >
                  <option value=""></option>
                  {#each withCurrentTimeZone(settings.timeZone5) as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
                <select
                  class="input-field"
                  aria-label="TimeZone 6"
                  bind:value={settings.timeZone6}
                >
                  <option value=""></option>
                  {#each withCurrentTimeZone(settings.timeZone6) as option (option.value)}
                    <option value={option.value}>{option.label}</option>
                  {/each}
                </select>
              </div>
            </div>
          </fieldset>

          <fieldset class="settings-group">
            <legend>Formats</legend>
            {#if settings.formats.length === 0}
              <p class="formats-empty">No formats defined yet.</p>
            {/if}
            {#each settings.formats as fmt, index (index)}
              <div class="format-entry">
                <div class="format-row">
                  <div class="input-group format-name-group">
                    <label for={`format-name-${index}`} class="input-label">
                      Name:
                    </label>
                    <input
                      id={`format-name-${index}`}
                      type="text"
                      class="input-field"
                      bind:value={fmt.name}
                      maxlength="15"
                      spellcheck="false"
                    />
                  </div>
                  <button
                    type="button"
                    class="format-remove-button"
                    onclick={() => removeFormat("report", index)}
                  >
                    Remove
                  </button>
                </div>
                <div class="format-text-group">
                  <label for={`format-text-${index}`} class="input-label">
                    Format:
                  </label>
                  <textarea
                    id={`format-text-${index}`}
                    class="input-field format-textarea"
                    rows="2"
                    value={fmt.format}
                    onfocus={() => (activeFormatIndex = index)}
                    oninput={(event) => handleFormatInput(event, "report", index)}
                    onkeydown={(event) => handleFormatKeydown(event, "report", index)}
                    onblur={() => (fieldSuggest = null)}
                    maxlength="200"
                    spellcheck="false"
                    placeholder="&#123;call_sign&#125;|&#123;frequency&#125; kHz &#123;credit&#125;"
                  ></textarea>
                  {#if fieldSuggest && fieldSuggest.kind === "report" && fieldSuggest.index === index}
                    <div
                      class="field-suggestions"
                      role="listbox"
                      aria-label="Available fields"
                    >
                      {#each fieldSuggest.fields as field, fieldIndex (field)}
                        <button
                          type="button"
                          class="field-choice"
                          class:active={fieldSuggest.active === fieldIndex}
                          role="option"
                          aria-selected={fieldSuggest.active === fieldIndex}
                          onmouseenter={() =>
                            (fieldSuggest = {
                              ...fieldSuggest,
                              active: fieldIndex,
                            })}
                          onmousedown={(event) => event.preventDefault()}
                          onclick={() => chooseSuggestedField(field)}
                        >
                          {formatToken(field)}
                        </button>
                      {/each}
                    </div>
                  {/if}
                </div>
              </div>
            {/each}
            <div class="format-actions">
              <button type="button" class="format-add-button" onclick={() => addFormat("report")}>
                Add Format
              </button>
            </div>
          </fieldset>
        </div>
      {/if}

      {#if activeTab === "logbook"}
        <div class="tab-content">
          <fieldset class="settings-group">
            <legend>Formats</legend>
            {#if settings.logbookFormats.length === 0}
              <p class="formats-empty">No formats defined yet.</p>
            {/if}
            {#each settings.logbookFormats as fmt, index (index)}
              <div class="format-entry">
                <div class="format-row">
                  <div class="input-group format-name-group">
                    <label
                      for={`logbook-format-name-${index}`}
                      class="input-label"
                    >
                      Name:
                    </label>
                    <input
                      id={`logbook-format-name-${index}`}
                      type="text"
                      class="input-field"
                      bind:value={fmt.name}
                      maxlength="15"
                      spellcheck="false"
                    />
                  </div>
                  <button
                    type="button"
                    class="format-remove-button"
                    onclick={() => removeFormat("logbook", index)}
                  >
                    Remove
                  </button>
                </div>
                <div class="format-text-group">
                  <label
                    for={`logbook-format-text-${index}`}
                    class="input-label"
                  >
                    Format:
                  </label>
                  <textarea
                    id={`logbook-format-text-${index}`}
                    class="input-field format-textarea"
                    rows="2"
                    value={fmt.format}
                    onfocus={() => (activeFormatIndex = index)}
                    oninput={(event) =>
                      handleFormatInput(event, "logbook", index)}
                    onkeydown={(event) =>
                      handleFormatKeydown(event, "logbook", index)}
                    onblur={() => (fieldSuggest = null)}
                    maxlength="200"
                    spellcheck="false"
                    placeholder="&#123;Date&#125;|&#123;CallSign&#125;|&#123;Frequency&#125;"
                  ></textarea>
                  {#if fieldSuggest && fieldSuggest.kind === "logbook" && fieldSuggest.index === index}
                    <div
                      class="field-suggestions"
                      role="listbox"
                      aria-label="Available fields"
                    >
                      {#each fieldSuggest.fields as field, fieldIndex (field)}
                        <button
                          type="button"
                          class="field-choice"
                          class:active={fieldSuggest.active === fieldIndex}
                          role="option"
                          aria-selected={fieldSuggest.active === fieldIndex}
                          onmouseenter={() =>
                            (fieldSuggest = {
                              ...fieldSuggest,
                              active: fieldIndex,
                            })}
                          onmousedown={(event) => event.preventDefault()}
                          onclick={() => chooseSuggestedField(field)}
                        >
                          {formatToken(field)}
                        </button>
                      {/each}
                    </div>
                  {/if}
                </div>
              </div>
            {/each}
            <div class="format-actions">
              <button
                type="button"
                class="format-add-button"
                onclick={() => addFormat("logbook")}
              >
                Add Format
              </button>
            </div>
            <p class="hint formats-hint">
              Use | to start a new column. Any database field except ID can be
              used as a &#123;field&#125; placeholder.
            </p>
          </fieldset>
        </div>
      {/if}

      {#if message}
        <p class="message {messageIsError ? 'error' : ''}" role="alert">{message}</p>
      {/if}
      </div>

      <div class="button-group">
        <button type="button" onclick={cancelWindow} class="cancel-button">Cancel</button>
        <button type="submit" class="save-button" disabled={saving}
                title={daemonHint}>
          {saving ? "Saving..." : "Save Settings"}
        </button>
      </div>
    </form>

    {#if entryDialog}
      <div class="dialog-backdrop">
        <div
          class="dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="entry-dialog-title"
        >
          <h2 id="entry-dialog-title">{entryDialog.title}</h2>
          <div class="input-group">
            <label for="entry-name" class="input-label">Name:</label>
            <input
              id="entry-name"
              type="text"
              class="input-field"
              bind:value={entryDialog.name}
              spellcheck="false"
            />
          </div>
          {#if entryDialog.kind === "location"}
            <div class="input-group">
              <label for="entry-latitude" class="input-label">Latitude:</label>
              <input
                id="entry-latitude"
                type="text"
                class="input-field"
                bind:value={entryDialog.latitude}
                placeholder="e.g., 45.421"
                onblur={(event) =>
                  normalizeCoordinateField(entryDialog, "latitude", event)}
              />
            </div>
            <div class="input-group">
              <label for="entry-longitude" class="input-label">Longitude:</label>
              <input
                id="entry-longitude"
                type="text"
                class="input-field"
                bind:value={entryDialog.longitude}
                placeholder="e.g., -75.697"
                onblur={(event) =>
                  normalizeCoordinateField(entryDialog, "longitude", event)}
              />
            </div>
          {/if}
          {#if entryDialogError}
            <p class="message error" role="alert">{entryDialogError}</p>
          {/if}
          <div class="dialog-buttons">
            <button
              type="button"
              class="cancel-button"
              onclick={closeEntryDialog}
            >
              Cancel
            </button>
            <button type="button" class="save-button" onclick={addEntry}>
              Add
            </button>
          </div>
        </div>
      </div>
    {/if}

    {#if warningMessage}
      <div class="dialog-backdrop">
        <div
          class="dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="warning-dialog-title"
        >
          <h2 id="warning-dialog-title">Warning</h2>
          <p class="warning-message">{warningMessage}</p>
          <div class="dialog-buttons">
            <button
              type="button"
              class="save-button"
              bind:this={warningButton}
              onclick={closeWarning}
            >
              OK
            </button>
          </div>
        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  /* Full-window layout for the standalone settings window */
  :global(html),
  :global(body) {
    height: 100%;
    min-height: 100%;
    margin: 0;
  }

  :global(body) {
    display: block;
    min-width: 0;
  }

  :global(#app) {
    height: 100%;
  }

  .settings-window {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    padding: 14px 20px 10px;
    box-sizing: border-box;
    color: var(--fg);
    background-color: var(--bg);
    /* Hidden until the one-time content-based resize has completed. */
    opacity: 0;
  }

  .settings-loading {
    margin: auto;
    font-size: 14pt;
  }

  .tab-navigation {
    display: flex;
    border-bottom: 1px solid var(--border-strong);
    margin-bottom: 14px;
  }

  .tab-button {
    padding: 9px 14px;
    margin-right: 2px;
    border-radius: 4px 4px 0 0;
    font-size: 11pt;
  }

  .settings-form {
    display: flex;
    flex-direction: column;
    gap: 12px;
    flex: 1;
    min-height: 0;
  }

  .settings-body {
    flex: 1;
    overflow-y: auto;
    min-height: 0;
    /* Room for the focus ring of the first field, which would otherwise be
     * clipped by the scroll container. */
    padding: 4px 2px 2px;
  }

  .tab-content {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
  }

  .input-group {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .input-label {
    min-width: 110px;
    /* Match the logging form's labels. */
    font-size: 0.8rem;
    font-weight: 400;
  }

  .coordinate-row {
    display: flex;
    align-items: center;
    gap: 18px;
    /* The Location combobox ends before its "+" button; reserve the same
     * space so the longitude input's right edge matches the combobox. */
    padding-right: calc(2.2rem + 8px);
  }

  .coordinate-row .input-group {
    flex: 0 0 auto;
  }

  .coordinate-row .input-group:last-child {
    margin-left: auto;
  }

  .control-label {
    min-width: 32px;
  }

  .input-field {
    flex: 1;
    /* Same metrics as the logging form's fields. */
    height: 1.4rem;
    padding: 2px 7px;
    box-sizing: border-box;
    font-size: 11pt;
    font-weight: 400;
    color: var(--fg);
    background: var(--bg-header);
    border: 1px solid var(--border);
    border-radius: 4px;
    min-width: 0;
    transition: all 0.3s;
  }

  /* Match the main window's focus highlight. */
  .input-field:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(0, 217, 255, 0.2);
  }

  select.input-field {
    /* Compact combobox: the body line-height is 1.5, which is taller than the
     * fixed height, so use a smaller line-height and no vertical padding to
     * keep the text vertically centred without clipping it. Native select
     * chrome is replaced so the background and corners match the text fields. */
    height: 1.4rem;
    padding-top: 0;
    padding-bottom: 0;
    padding-right: 28px;
    line-height: 1.2;
    -webkit-appearance: none;
    appearance: none;
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: right 10px center;
  }

  /* "+" button beside a Shack Details combobox. */
  .add-button {
    flex: 0 0 auto;
    width: 1.4rem;
    height: 1.4rem;
    padding: 0;
    line-height: 1;
  }

  /* In-window add-entry dialog opened by the + buttons. */
  .dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 10;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(0, 0, 0, 0.55);
  }

  .dialog {
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: 320px;
    max-width: 90vw;
    padding: 16px;
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.45);
  }

  .dialog h2 {
    margin: 0;
    font-size: 13pt;
    color: var(--accent);
  }

  .dialog-buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

  #baud-rate {
    flex: 0 0 auto;
    width: auto;
  }

  /* Coordinates only need room for a sign, three digits and a fraction. */
  .input-field.coordinate-field {
    flex: 0 0 auto;
    width: 13ch;
  }

  .settings-group {
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 6px 12px 8px;
    margin: 3px 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
    box-sizing: border-box;
  }

  .settings-group legend {
    /* A fieldset with display:flex makes its legend a flex item; default
     * align-items:stretch would stretch it full-width and erase the top
     * border (the legend's width is gapped out of the border by spec). */
    font-weight: bold;
    color: var(--accent);
    font-size: 10pt;
    padding: 0 4px;
    display: inline-block;
    width: auto;
    align-self: flex-start;
  }

  /* Give Misc and Appearance rows the same control-height spacing as the
   * Shack Details fields, so their labels are separated by a matching vertical
   * distance. */
  .misc-group .input-group,
  .appearance-group .input-group {
    min-height: 1.4rem;
  }

  .rig-row {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .rig-row .rig-field {
    flex: 1 1 auto;
    min-width: 0;
  }

  .rig-row .rig-field .input-label {
    min-width: auto;
  }

  .rig-row .poll-field {
    flex: 0 0 auto;
  }

  .rig-row .poll-field .input-label {
    min-width: auto;
  }

  .rig-row .poll-field .input-field {
    flex: 0 0 auto;
    width: auto;
  }

  .radio-row {
    display: flex;
    gap: 16px;
    flex-wrap: wrap;
  }

  .radio-row label {
    display: flex;
    align-items: center;
    gap: 5px;
    cursor: pointer;
    /* Match the logging form's checkbox labels. */
    font-size: 0.8rem;
    font-weight: 400;
  }

  .checkbox-line {
    display: flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
    font-size: 0.8rem;
    font-weight: 400;
  }

  /* Checkboxes match the logging form's 15px boxes. */
  .radio-row input[type="checkbox"],
  .checkbox-line input[type="checkbox"] {
    width: 15px;
    height: 15px;
    min-width: 0;
    padding: 0;
    margin: 0;
    accent-color: var(--accent);
  }

  /* Two columns of report labels share the tab's width, so their labels
     shrink from the usual 110px to leave room for the inputs. */
  .report-grid {
    display: grid;
    grid-template-columns:
      minmax(0, 1.15fr)
      minmax(0, 1fr)
      minmax(0, 1fr)
      minmax(0, 1.05fr);
    align-items: start;
    gap: 8px;
    width: 100%;
    min-width: 0;
  }

  .report-column {
    display: flex;
    flex-direction: column;
    /* Same spacing as the extra fields, which sit in a settings-group with
       a 3px gap. */
    gap: 3px;
    min-width: 0;
    width: 100%;
  }

  .report-column .input-group {
    gap: 4px;
    min-width: 0;
    width: 100%;
  }

  .report-grid .input-label {
    flex: 0 0 52px;
    width: 52px;
    min-width: 52px;
    font-size: 0.72rem;
    white-space: nowrap;
  }

  .report-grid input.input-field {
    padding: 2px 4px;
    font-size: 0.78rem;
  }

  .report-grid select.input-field {
    padding: 0 16px 0 4px;
    font-size: 0.74rem;
    background-position: right 4px center;
  }

  /* The bare Credit inputs are column items, so flex:1 must not stretch them
     vertically; the column's stretch already gives them full width. */
  .report-column > .input-field,
  .report-column .input-group .input-field {
    flex: 1 1 auto;
    width: 100%;
    max-width: 100%;
    min-width: 0;
    box-sizing: border-box;
  }

  .report-column-header {
    font-size: 0.72rem;
    font-weight: 700;
    color: var(--accent);
    text-align: center;
  }

  /* Center "Organization" over the inputs rather than over their labels:
     skip the label column (52px) and its 4px gap. */
  .report-column-header-labeled {
    padding-left: 56px;
  }

  .format-entry {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding-bottom: 6px;
    border-bottom: 1px solid var(--border);
  }

  .format-row {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .format-row .input-group {
    min-width: 0;
  }

  .format-row .input-label,
  .format-text-group .input-label {
    min-width: 64px;
  }

  .format-row .format-name-group {
    flex: 1 1 auto;
  }

  .format-row .format-name-group .input-field {
    flex: 1 1 auto;
    min-width: 0;
  }

  .format-text-group {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
    position: relative;
  }

  .field-suggestions {
    position: absolute;
    top: calc(100% + 2px);
    left: 0;
    right: 0;
    z-index: 30;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px;
    max-height: 180px;
    overflow-y: auto;
    padding: 6px;
    box-sizing: border-box;
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    box-shadow: 0 8px 18px rgba(0, 0, 0, 0.35);
  }

  .format-textarea {
    width: 100%;
    flex: 0 0 auto;
    height: auto;
    min-height: 2.8rem;
    padding: 4px 7px;
    line-height: 1.3;
    font-family: inherit;
    resize: vertical;
  }

  .format-remove-button,
  .format-add-button {
    padding: 3px 10px;
    font-size: 0.8rem;
    white-space: nowrap;
  }

  .format-remove-button {
    flex: 0 0 auto;
  }

  .file-location-row .input-field {
    flex: 1 1 auto;
    min-width: 0;
  }

  .browse-button,
  .save-now-button {
    flex: 0 0 auto;
    padding: 3px 10px;
    font-size: 0.8rem;
    white-space: nowrap;
  }

  .geometry-row {
    gap: 12px;
    flex-wrap: wrap;
  }

  .warning-message {
    margin: 0;
    color: var(--fg);
    font-size: 0.9rem;
    overflow-wrap: anywhere;
  }

  .format-actions {
    display: flex;
    justify-content: flex-start;
    gap: 8px;
    margin-top: 2px;
  }

  .field-choice {
    padding: 4px 8px;
    font-size: 0.8rem;
    text-align: left;
    overflow-wrap: anywhere;
  }

  .field-choice.active {
    border-color: var(--accent);
    background: var(--bg-hover);
  }

  .formats-empty {
    margin: 0;
    font-size: 0.8rem;
    color: var(--fg-dim);
  }

  .formats-hint {
    margin: 2px 0 0 0;
  }


  .control-lines-row {
    display: flex;
    gap: 16px;
  }

  .control-lines-row .input-group {
    flex: 1;
  }

  .hint {
    font-size: 9pt;
    opacity: 0.75;
    margin: 2px 0 0 122px;
    overflow-wrap: anywhere;
  }

  .hamlib-version {
    margin: 2px 0 0 0;
  }

  /* Test button sits at the lower left of the CAT control box. Its green/red
   * result state is applied after the test finishes. */
  .cat-test-row {
    display: flex;
    justify-content: flex-start;
  }

  .cat-test-button {
    padding: 4px 14px;
    font-size: 0.8rem;
  }

  .cat-test-button:hover:not(:disabled) {
    transform: translateY(-1px);
  }

  .cat-test-button.test-ok,
  .cat-test-button.test-ok:hover:not(:disabled) {
    background: var(--success);
    border-color: var(--success);
    color: #fff;
  }

  .cat-test-button.test-fail,
  .cat-test-button.test-fail:hover:not(:disabled) {
    background: var(--danger);
    border-color: var(--danger);
    color: #fff;
  }

  .message {
    font-weight: bold;
    margin: 6px 0 0 0;
    min-height: 1.2em;
  }

  .message.error {
    color: var(--danger);
  }

  .button-group {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 0;
  }

  .save-button:disabled {
    cursor: wait;
  }
</style>
