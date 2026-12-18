<script>
  import { onMount } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import {
    GetFCCImportTime,
    GetISEDImportTime,
    GetLoggingImportTime,
    ImportFCCFromWeb,
    ImportISEDFromWeb,
    SelectLoggingCSVFile,
  } from "../../bindings/mwlog/app.js";
  import { dateFormat, formatDate, setDateFormat } from "../dateformat.js";
  import { timeZone, msToZone } from "../timezone.js";
  import { applyTheme } from "../theme.js";

  let importingFCC = $state(false);
  let importingISED = $state(false);
  let pickingLog = $state(false);
  let message = $state("");
  let messageIsError = $state(false);
  let lastFCCRaw = $state("");
  let lastISEDRaw = $state("");
  let lastLoggingRaw = $state("");
  let unsubscribeDateFormat = null;
  let unsubscribeTheme = null;
  let unsubscribeLoggingImported = null;

  let busy = $derived(importingFCC || importingISED || pickingLog);

  // formatImportTime renders the stored RFC 3339 timestamp in the selected
  // display zone and date format.
  function formatImportTime(value, format, zone) {
    const ms = Date.parse(value);
    if (!Number.isFinite(ms)) return "";

    const { date, time } = msToZone(ms, zone);
    return `${formatDate(date, format)} ${time.slice(0, 2)}:${time.slice(2)}`;
  }

  // The formatted lines follow the Settings date format and zone stores, so
  // a changed format is reflected without reopening the dialog.
  let lastFCC = $derived(formatImportTime(lastFCCRaw, $dateFormat, $timeZone));
  let lastISED = $derived(formatImportTime(lastISEDRaw, $dateFormat, $timeZone));
  let lastLogging = $derived(formatImportTime(lastLoggingRaw, $dateFormat, $timeZone));

  async function loadImportTimes() {
    try {
      lastFCCRaw = await GetFCCImportTime();
    } catch (err) {
      console.warn("Could not read the last FCC import time:", err);
    }
    try {
      lastISEDRaw = await GetISEDImportTime();
    } catch (err) {
      console.warn("Could not read the last ISED import time:", err);
    }
    try {
      lastLoggingRaw = await GetLoggingImportTime();
    } catch (err) {
      console.warn("Could not read the last logging import time:", err);
    }
  }

  function closeWindow() {
    if (busy) return;
    Window.Close();
  }

  async function startImport(kind) {
    if (busy) return;

    if (kind === "fcc") {
      importingFCC = true;
    } else {
      importingISED = true;
    }
    message = `Downloading ${kind === "fcc" ? "FCC" : "ISED"} data…`;
    messageIsError = false;

    try {
      const count =
        kind === "fcc" ? await ImportFCCFromWeb() : await ImportISEDFromWeb();
      message = `Imported ${count} ${kind === "fcc" ? "FCC" : "ISED"} stations.`;
      await loadImportTimes();
    } catch (err) {
      message = `Import failed: ${err}`;
      messageIsError = true;
    } finally {
      importingFCC = false;
      importingISED = false;
    }
  }

  async function startLoggingImport() {
    if (busy) return;
    pickingLog = true;
    message = "Select a CSV file to import…";
    messageIsError = false;
    try {
      const selection = await SelectLoggingCSVFile();
      message = "";
      if (!selection) {
        message = "";
      }
    } catch (err) {
      message = `Import failed: ${err}`;
      messageIsError = true;
    } finally {
      pickingLog = false;
    }
  }

  function handleKeydown(event) {
    if (event.key === "Escape") {
      closeWindow();
    }
  }

  onMount(() => {
    unsubscribeDateFormat = Events.On("dateFormatChanged", (event) => {
      setDateFormat(event.data);
    });

    // The Settings window broadcasts theme changes; follow them while the
    // dialog is open.
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });

    unsubscribeLoggingImported = Events.On("loggingsImported", () => {
      loadImportTimes();
    });

    loadImportTimes();

    return () => {
      if (unsubscribeDateFormat) {
        unsubscribeDateFormat();
        unsubscribeDateFormat = null;
      }
      if (unsubscribeTheme) {
        unsubscribeTheme();
        unsubscribeTheme = null;
      }
      if (unsubscribeLoggingImported) {
        unsubscribeLoggingImported();
        unsubscribeLoggingImported = null;
      }
    };
  });
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="import-window">
  <fieldset class="reference-group">
    <legend>Reference Data</legend>

    <div class="import-row">
      <button
        type="button"
        class="import-button"
        onclick={() => startImport("fcc")}
        disabled={busy}
      >
        {importingFCC ? "Importing…" : "Import FCC"}
      </button>
      <span class="last-import">Last import: {lastFCC || "never"}</span>
    </div>

    <div class="import-row">
      <button
        type="button"
        class="import-button"
        onclick={() => startImport("ised")}
        disabled={busy}
      >
        {importingISED ? "Importing…" : "Import ISED"}
      </button>
      <span class="last-import">Last import: {lastISED || "never"}</span>
    </div>
  </fieldset>

  <fieldset class="reference-group logging-group">
    <legend>Logging Import</legend>

    <div class="import-row">
      <button
        type="button"
        class="import-button"
        onclick={startLoggingImport}
        disabled={busy}
      >
        {pickingLog ? "Selecting…" : "Select CSV"}
      </button>
      <span class="last-import">Last import: {lastLogging || "never"}</span>
    </div>
  </fieldset>

  <p class="message {messageIsError ? 'error' : ''}" role="status">
    {message}
  </p>

  <div class="button-group">
    <button
      type="button"
      class="ok-button"
      onclick={closeWindow}
      disabled={busy}
    >
      OK
    </button>
  </div>
</div>

<style>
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

  .import-window {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    padding: 14px 20px 12px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
  }

  .reference-group {
    margin: 0;
    padding: 8px 12px 12px;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    min-width: 0;
  }

  .reference-group legend {
    padding: 0 6px;
    font-size: 9pt;
    font-weight: 600;
    color: var(--fg-dim);
  }

  .logging-group {
    margin-top: 10px;
  }

  .import-row {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    gap: 12px;
  }

  .import-row + .import-row {
    margin-top: 8px;
  }

  .last-import {
    font-size: 9pt;
    color: var(--fg-dim);
    text-align: left;
  }

  .message {
    margin: 10px 0 0;
    min-height: 1.3em;
    font-size: 10pt;
    line-height: 1.3;
    color: var(--fg);
    overflow: auto;
    overflow-wrap: anywhere;
  }

  .message.error {
    color: var(--danger);
  }

  .button-group {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    margin-top: 8px;
  }

  .import-button {
    flex: 0 0 130px;
    width: 130px;
    min-width: 130px;
    box-sizing: border-box;
    background: var(--success);
    color: white;
    padding: 8px 12px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
    text-align: center;
  }

  .import-button:disabled {
    background: var(--success-dark);
    cursor: wait;
  }

  .ok-button {
    background: var(--bg-panel);
    color: var(--fg);
    padding: 8px 20px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
  }

  .ok-button:hover:not(:disabled) {
    background: var(--bg-hover);
  }

  .ok-button:disabled {
    opacity: 0.6;
    cursor: wait;
  }
</style>
