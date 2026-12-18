<script>
  import { onMount } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import {
    CloseLoggingImportWindows,
    GetLoggingImportSelection,
    ImportLoggingCSV,
    ReloadLoggingImportSelection,
  } from "../../bindings/mwlog/app.js";
  import { applyTheme } from "../theme.js";

  const fields = [
    { key: "date", label: "Date" },
    { key: "time", label: "Time" },
    { key: "frequency", label: "Frequency" },
    { key: "callSign", label: "Call Sign" },
    { key: "city", label: "City" },
    { key: "state", label: "State/Province" },
    { key: "country", label: "Country" },
    { key: "power", label: "Power" },
    { key: "latitude", label: "Latitude" },
    { key: "longitude", label: "Longitude" },
    { key: "distance", label: "Distance" },
    { key: "bearing", label: "Bearing" },
    { key: "sunrise", label: "Sunrise" },
    { key: "sunset", label: "Sunset" },
    { key: "qslInfo", label: "QSL Info" },
    { key: "qslSent", label: "QSL Sent" },
    { key: "qslSentDate", label: "Date Sent" },
    { key: "qslPaper", label: "Paper QSL" },
    { key: "qslEmail", label: "Electronic QSL" },
    { key: "dateRcvd", label: "Date Rcvd" },
    { key: "extra1", label: "Extra 1" },
    { key: "extra2", label: "Extra 2" },
    { key: "extra3", label: "Extra 3" },
    { key: "extra4", label: "Extra 4" },
    { key: "report1", label: "Report 1" },
    { key: "report2", label: "Report 2" },
    { key: "report3", label: "Report 3" },
    { key: "report4", label: "Report 4" },
    { key: "location", label: "Location" },
    { key: "receiver", label: "Receiver" },
    { key: "antenna", label: "Antenna" },
  ];

  let selection = $state(null);
  let headers = $state([]);
  let mapping = $state({
    date: "-1",
    time: "-1",
    frequency: "-1",
    callSign: "-1",
    city: "-1",
    state: "-1",
    country: "-1",
    power: "-1",
    latitude: "-1",
    longitude: "-1",
    distance: "-1",
    bearing: "-1",
    sunrise: "-1",
    sunset: "-1",
    qslInfo: "-1",
    qslSent: "-1",
    qslSentDate: "-1",
    qslPaper: "-1",
    qslEmail: "-1",
    dateRcvd: "-1",
    extra1: "-1",
    extra2: "-1",
    extra3: "-1",
    extra4: "-1",
    report1: "-1",
    report2: "-1",
    report3: "-1",
    report4: "-1",
    location: "-1",
    receiver: "-1",
    antenna: "-1",
    notes: ["-1", "-1", "-1", "-1"],
  });
  let importing = $state(false);
  let resultMessage = $state("");
  let resultError = $state(false);
  let showResultDialog = $state(false);
  let unsubscribeTheme = null;
  let unsubscribeSelection = null;
  let delimiter = $state(",");
  let loadingSelection = $state(false);
  let importMode = $state("append");

  function normalize(name) {
    return String(name || "")
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "");
  }

  function autoMap(headersList) {
    const byName = new Map();
    headersList.forEach((h, i) => {
      const n = normalize(h);
      if (n && !byName.has(n)) byName.set(n, String(i));
    });

    const find = (...names) => {
      for (const name of names) {
        const idx = byName.get(normalize(name));
        if (idx !== undefined) return idx;
      }
      return "-1";
    };

    mapping.date = find("date", "dateheard", "date_heard");
    mapping.time = find("time", "timeheard", "time_heard");
    mapping.frequency = find("frequency", "freq", "khz");
    mapping.callSign = find("callsign", "call_sign", "call", "station");
    mapping.city = find("city");
    mapping.state = find("state", "stateprov", "province");
    mapping.country = find("country");
    mapping.power = find("power", "daypower", "nightpower");
    mapping.latitude = find("latitude", "lat");
    mapping.longitude = find("longitude", "lon", "long");
    mapping.distance = find("distance");
    mapping.bearing = find("bearing");
    mapping.sunrise = find("sunrise");
    mapping.sunset = find("sunset");
    mapping.qslInfo = find("qsl_info", "qslinfo", "qsl_info_notes");
    mapping.qslSent = find("qsl_sent", "qslsent");
    mapping.qslSentDate = find("qsl_sent_date", "qslsentdate", "date_sent", "datesent");
    mapping.qslPaper = find("qsl_paper", "qslpaper");
    mapping.qslEmail = find("qsl_email", "qslemail", "electronic_qsl");
    mapping.dateRcvd = find("date_rcvd", "datercvd", "datereceived");
    mapping.extra1 = find("extra1", "extra_1");
    mapping.extra2 = find("extra2", "extra_2");
    mapping.extra3 = find("extra3", "extra_3");
    mapping.extra4 = find("extra4", "extra_4");
    mapping.report1 = find("report1", "report_1");
    mapping.report2 = find("report2", "report_2");
    mapping.report3 = find("report3", "report_3");
    mapping.report4 = find("report4", "report_4");
    mapping.location = find("location");
    mapping.receiver = find("receiver");
    mapping.antenna = find("antenna");

    const noteIdx = find("notes", "note");
    mapping.notes = [noteIdx, "-1", "-1", "-1"];
  }

  let loadError = $state("");

  async function loadSelection() {
    try {
      selection = await GetLoggingImportSelection();
      headers = Array.isArray(selection?.headers) ? selection.headers : [];
      loadError = headers.length === 0 ? "No CSV columns were found in the selected file." : "";
      importMode = selection?.mode || importMode || "append";
      autoMap(headers);
      mapping = { ...mapping, notes: [...mapping.notes] };
    } catch (err) {
      // Retry once in case the window mounted before the selection was stored.
      try {
        await new Promise((r) => setTimeout(r, 150));
        selection = await GetLoggingImportSelection();
        headers = Array.isArray(selection?.headers) ? selection.headers : [];
        loadError = headers.length === 0 ? "No CSV columns were found in the selected file." : "";
        importMode = selection?.mode || importMode || "append";
        autoMap(headers);
        mapping = { ...mapping, notes: [...mapping.notes] };
        return;
      } catch (err2) {
        loadError = String(err2 || err);
      }
      resultError = true;
      resultMessage = loadError;
      showResultDialog = true;
    }
  }

  async function reloadSelection() {
    if (loadingSelection) return;
    loadingSelection = true;
    loadError = "";
    try {
      selection = await ReloadLoggingImportSelection(delimiter);
      headers = Array.isArray(selection?.headers) ? selection.headers : [];
      if (headers.length === 0) {
        loadError = "No CSV columns were found in the selected file.";
      }
      importMode = selection?.mode || importMode || "append";
      autoMap(headers);
      mapping = { ...mapping, notes: [...mapping.notes] };
    } catch (err) {
      loadError = String(err);
    } finally {
      loadingSelection = false;
    }
  }

  async function doImport() {
    if (importing || !selection) return;
    importing = true;
    try {
      const count = await ImportLoggingCSV({
        path: selection.path,
        mode: importMode || "append",
        date: Number(mapping.date),
        time: Number(mapping.time),
        frequency: Number(mapping.frequency),
        callSign: Number(mapping.callSign),
        city: Number(mapping.city),
        state: Number(mapping.state),
        country: Number(mapping.country),
        power: Number(mapping.power),
        latitude: Number(mapping.latitude),
        longitude: Number(mapping.longitude),
        distance: Number(mapping.distance),
        bearing: Number(mapping.bearing),
        sunrise: Number(mapping.sunrise),
        sunset: Number(mapping.sunset),
        qslInfo: Number(mapping.qslInfo),
        qslSent: Number(mapping.qslSent),
        qslSentDate: Number(mapping.qslSentDate),
        qslPaper: Number(mapping.qslPaper),
        qslEmail: Number(mapping.qslEmail),
        dateRcvd: Number(mapping.dateRcvd),
        extra1: Number(mapping.extra1),
        extra2: Number(mapping.extra2),
        extra3: Number(mapping.extra3),
        extra4: Number(mapping.extra4),
        report1: Number(mapping.report1),
        report2: Number(mapping.report2),
        report3: Number(mapping.report3),
        report4: Number(mapping.report4),
        location: Number(mapping.location),
        receiver: Number(mapping.receiver),
        antenna: Number(mapping.antenna),
        notes: mapping.notes.map((v) => Number(v)),
      });
      resultError = false;
      resultMessage = `${count} Records Imported`;
      showResultDialog = true;
    } catch (err) {
      resultError = true;
      resultMessage = `Import failed: ${err}`;
      showResultDialog = true;
    } finally {
      importing = false;
    }
  }

  function closeWindow() {
    Window.Close();
  }

  async function closeResultDialog() {
    if (!resultError) {
      try {
        await CloseLoggingImportWindows();
        return;
      } catch (err) {
        console.warn("Could not close import windows:", err);
      }
    }
    showResultDialog = false;
  }

  function handleKeydown(event) {
    if (event.key === "Escape") {
      if (showResultDialog) closeResultDialog();
      else closeWindow();
    }
  }

  onMount(() => {
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });
    unsubscribeSelection = Events.On("loggingImportSelectionChanged", () => {
      loadSelection();
    });
    loadSelection();
    return () => {
      if (unsubscribeTheme) unsubscribeTheme();
      if (unsubscribeSelection) unsubscribeSelection();
    };
  });
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="mapping-window">
  <div class="delimiter-row">
    <label class="label" for="csv-delimiter">Delimiter</label>
    <input
      id="csv-delimiter"
      class="delimiter-input"
      type="text"
      bind:value={delimiter}
      maxlength="3"
      spellcheck="false"
    />
    <button type="button" class="reload-button" onclick={reloadSelection} disabled={loadingSelection || !selection}>
      {loadingSelection ? "Loading…" : "Reload"}
    </button>
    <span class="delimiter-hint">Use <code>,</code> <code>;</code> <code>tab</code> or <code>|</code></span>
  </div>

  <div class="file-info">
    <div><span class="label">CSV file:</span> {selection?.path || ""}</div>
    <div><span class="label">Rows:</span> {selection?.totalRows ?? 0} &nbsp; <span class="label">Columns:</span> {headers.length}</div>
    {#if loadError}
      <div class="load-error">{loadError}</div>
    {/if}
  </div>

  <div class="mode-row">
    <span class="label">Import mode:</span>
    <label class="mode-option">
      <input type="radio" name="import-mode" value="overwrite" bind:group={importMode} disabled={importing} />
      Over Write
    </label>
    <label class="mode-option">
      <input type="radio" name="import-mode" value="append" bind:group={importMode} disabled={importing} />
      Append
    </label>
  </div>

  <div class="mapping-table">
    <div class="mapping-header">
      <div>Logging field</div>
      <div>CSV column</div>
    </div>

    {#each fields as field}
      <div class="mapping-row">
        <label class="field-label" for={`map-${field.key}`}>{field.label}</label>
        <select id={`map-${field.key}`} bind:value={mapping[field.key]} disabled={importing}>
          <option value="-1">(not mapped)</option>
          {#each headers as header, i}
            <option value={String(i)}>{header}</option>
          {/each}
        </select>
      </div>
    {/each}

    <div class="mapping-row notes-row">
      <div class="field-label">Notes</div>
      <div class="notes-selects">
        {#each [0, 1, 2, 3] as noteIndex}
          <select bind:value={mapping.notes[noteIndex]} disabled={importing} aria-label={`Notes column ${noteIndex + 1}`}>
            <option value="-1">(not mapped)</option>
            {#each headers as header, i}
              <option value={String(i)}>{header}</option>
            {/each}
          </select>
        {/each}
      </div>
    </div>
  </div>

  <div class="footer">
    <button type="button" class="secondary-button" onclick={closeWindow} disabled={importing}>Close</button>
    <button type="button" class="import-button" onclick={doImport} disabled={importing || !selection}>
      {importing ? "Importing…" : "Import"}
    </button>
  </div>
</div>

{#if showResultDialog}
  <div class="dialog-backdrop" role="presentation">
    <div class="dialog" role="dialog" aria-modal="true" aria-label="Import result">
      <p class="dialog-message {resultError ? 'error' : ''}">{resultMessage}</p>
      <div class="dialog-buttons">
        <button type="button" class="ok-button" onclick={closeResultDialog}>OK</button>
      </div>
    </div>
  </div>
{/if}

<style>
  :global(html), :global(body) { height: 100%; min-height: 100%; margin: 0; }
  :global(body) { display: block; min-width: 0; }
  :global(#app) { height: 100%; }

  .mapping-window {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 14px 20px 12px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
    font-size: 9pt;
  }

  .delimiter-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 10px;
    flex-wrap: wrap;
  }
  .delimiter-input {
    width: 56px;
    padding: 4px 6px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background: var(--bg-panel);
    color: var(--fg);
    font: inherit;
  }
  .delimiter-hint {
    color: var(--fg-dim);
    font-size: 8pt;
  }
  .reload-button {
    background: var(--bg-panel);
    color: var(--fg);
    padding: 5px 10px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    cursor: pointer;
    font: inherit;
  }
  .reload-button:disabled { opacity: 0.6; cursor: not-allowed; }

  .file-info {
    margin-bottom: 10px;
    color: var(--fg-dim);
    line-height: 1.5;
    word-break: break-all;
  }
  .file-info .label { color: var(--fg); font-weight: 600; }
  .load-error { color: var(--danger); margin-top: 4px; }

  .mode-row {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-bottom: 10px;
    font-size: 9pt;
    color: var(--fg);
  }
  .mode-option {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
  }
  .mode-option input { margin: 0; }

  .mapping-table {
    flex: 1;
    min-height: 0;
    overflow: auto;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 8px 12px;
    background: var(--bg-panel);
  }

  .mapping-header, .mapping-row {
    display: grid;
    grid-template-columns: 140px minmax(0, 1fr);
    gap: 10px;
    align-items: center;
    padding: 4px 0;
  }

  .mapping-header {
    font-weight: 600;
    color: var(--fg-dim);
    border-bottom: 1px solid var(--border-strong);
    margin-bottom: 4px;
    padding-bottom: 6px;
  }

  .field-label { color: var(--fg); }

  select {
    width: 100%;
    min-width: 0;
    padding: 4px 6px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg);
    font: inherit;
    box-sizing: border-box;
  }

  .notes-row {
    align-items: start;
    margin-top: 4px;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }

  .notes-selects {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px;
  }

  .footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 10px;
    gap: 10px;
  }

  .import-button, .ok-button {
    background: var(--success);
    color: white;
    padding: 8px 16px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
    min-width: 90px;
  }

  .import-button:disabled, .ok-button:disabled {
    background: var(--success-dark);
    cursor: not-allowed;
  }

  .secondary-button {
    background: var(--bg-panel);
    color: var(--fg);
    padding: 8px 16px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
    min-width: 90px;
  }

  .secondary-button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .dialog-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.35);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    box-sizing: border-box;
  }

  .dialog {
    min-width: 280px;
    max-width: min(480px, 100%);
    background: var(--bg-panel);
    color: var(--fg);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    padding: 16px 18px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.25);
  }

  .dialog-message {
    margin: 0;
    font-size: 10pt;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
  .dialog-message.error { color: var(--danger); }

  .dialog-buttons {
    display: flex;
    justify-content: flex-end;
    margin-top: 14px;
  }
</style>
