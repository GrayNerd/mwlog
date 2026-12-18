<script>
  import { onMount, onDestroy } from "svelte";
  import { SetFrequency, GetRadioStatus, GetSettings } from "../../bindings/mwlog/app.js";
  import { Events } from "@wailsio/runtime";
  import { TabulatorFull as Tabulator } from "tabulator-tables";

  // Props
  let { selectedFrequency = $bindable(null), onFrequencySelected } = $props();

  // State variables. The backend owns the polling loop: it reads the rig at
  // the configured interval and emits frequencyUpdate / connectionStatus /
  // modeUpdate events, the way the Frequency Browser app does. This window
  // only listens - there is no JavaScript polling or reconnection backoff
  // here any more.
  let freqTable = $state.raw();
  let currentRadioFrequency = $state(0);
  let isRigConnected = $state(false);
  let radioMode = $state("");
  let tuneError = $state("");
  // connectionEnabled gates whether selecting a row tunes the radio.
  let connectionEnabled = $state(true);

  let unsubscribers = [];

  // MW channel plans. The Americas use 10 kHz spacing (530-1700); most of
  // the rest of the world uses 9 kHz spacing (531-1602). When both are
  // enabled the list interleaves them and de-duplicates shared channels.
  const MW_10KHZ = Array.from({ length: 118 }, (_, i) => 530 + i * 10);
  const MW_9KHZ = Array.from({ length: 120 }, (_, i) => 531 + i * 9);

  let show10kHz = true;
  let show9kHz = false;
  let mwFrequencies = MW_10KHZ;

  function frequenciesFor(ten, nine) {
    const frequencies = [];
    if (ten) frequencies.push(...MW_10KHZ);
    if (nine) frequencies.push(...MW_9KHZ);
    return [...new Set(frequencies)].sort((a, b) => a - b);
  }

  function frequencyTableData() {
    return mwFrequencies.map((freq) => ({
      frequency: freq,
      display: `${freq}`,
    }));
  }

  function applyFrequencySteps(ten, nine) {
    show10kHz = Boolean(ten);
    show9kHz = Boolean(nine);
    if (!show10kHz && !show9kHz) {
      show10kHz = true;
    }
    mwFrequencies = frequenciesFor(show10kHz, show9kHz);

    if (freqTable) {
      freqTable.setData(frequencyTableData());
      if (selectedFrequency !== null) {
        setTimeout(() => updateFrequencySelection(selectedFrequency), 0);
      }
    }
  }

  async function loadFrequencySteps() {
    try {
      const settings = await GetSettings();
      applyFrequencySteps(
        settings?.frequency10kHz ?? true,
        settings?.frequency9kHz ?? false
      );
    } catch (err) {
      console.warn("Could not load frequency-step settings:", err);
    }
  }

  function onFrequencyStepsChanged(ev) {
    applyFrequencySteps(
      ev.data?.frequency10kHz ?? true,
      ev.data?.frequency9kHz ?? false
    );
  }

  // Status message built from the backend-driven state
  let rigStatusMessage = $derived(
    !connectionEnabled
      ? "Not Connected"
      : isRigConnected
        ? `Connected ${currentRadioFrequency ? currentRadioFrequency + " kHz" : ""}${radioMode ? " " + radioMode : ""}`.trim()
        : tuneError
          ? `Disconnected - ${tuneError}`
          : "Disconnected"
  );

  // Update the selected row when selectedFrequency changes
  $effect(() => {
    if (freqTable && selectedFrequency) {
      updateFrequencySelection(selectedFrequency);
    }
  });

  // nearestMW returns the MW channel nearest to the reported (possibly
  // off-channel) rig frequency
  function nearestMWFrequency(freq) {
    let closest = mwFrequencies[0];
    let best = Math.abs(freq - closest);
    for (const f of mwFrequencies) {
      const diff = Math.abs(freq - f);
      if (diff < best) {
        best = diff;
        closest = f;
      }
    }
    return closest;
  }

  async function handleFrequencySelect(freq) {
    selectedFrequency = freq;
    updateFrequencySelection(freq);

    if (connectionEnabled && isRigConnected) {
      try {
        await SetFrequency(freq);
        tuneError = "";
        // The backend poll loop reports the new frequency shortly; nothing
        // else to do here.
      } catch (error) {
        console.error("Failed to set frequency:", error);
        tuneError = error.message || String(error);
      }
    }

    onFrequencySelected?.({ frequency: freq });
  }

  function updateFrequencySelection(freq) {
    if (freqTable) {
      const rows = freqTable.getRows();
      rows.forEach((row) => {
        row.getElement().classList.remove("frequency-selected");
      });

      const targetRow = rows.find((row) => row.getData().frequency === freq);
      if (targetRow) {
        targetRow.getElement().classList.add("frequency-selected");
      }
    }
  }

  // The rig reported a new frequency: track it and highlight the nearest
  // MW channel, so the row selection follows the radio's VFO.
  function onFrequencyUpdate(ev) {
    const frequency = ev.data;
    if (typeof frequency !== "number") return;
    currentRadioFrequency = Math.round(frequency);

    const closest = nearestMWFrequency(frequency);
    if (closest !== selectedFrequency) {
      selectedFrequency = closest;
      updateFrequencySelection(closest);
    }
  }

  function onConnectionStatus(ev) {
    isRigConnected = Boolean(ev.data);
    if (isRigConnected) {
      tuneError = "";
    } else {
      radioMode = "";
    }
  }

  function onModeUpdate(ev) {
    radioMode = ev.data || "";
  }

  // The daemon was restarted with new Radio settings: re-read the rig
  // state at once instead of waiting for the next poll.
  async function onRadioRestarted() {
    try {
      const status = await GetRadioStatus();
      isRigConnected = Boolean(status.connected);
      if (typeof status.frequency === "number") {
        currentRadioFrequency = Math.round(status.frequency);
      }
      if (status.mode) {
        radioMode = String(status.mode);
      }
    } catch (err) {
      console.warn("Could not read radio status after restart:", err);
    }
  }

  // Toggles whether clicking a frequency row tunes the rig. The backend
  // keeps polling either way, so the status line stays live.
  function toggleRigConnection() {
    connectionEnabled = !connectionEnabled;
  }

  async function initFrequencyTable() {
    try {
      const freqElement = document.getElementById("frequency-list");
      if (!freqElement) {
        throw new Error(
          "Frequency list element #frequency-list not found in DOM"
        );
      }

      const freqData = frequencyTableData();

      freqTable = new Tabulator("#frequency-list", {
        data: freqData,
        layout: "fitColumns",
        responsiveLayout: "hide",
        rowHeight: 24,
        height: "100%",
        headerVisible: false,
        columns: [
          {
            title: "",
            field: "display",
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
            vertAlign: "middle",
            headerSort: false,
            formatter: function (cell) {
              const freq = cell.getData().frequency;
              const isSelected = selectedFrequency === freq;
              return `<div class="frequency-cell ${isSelected ? "frequency-selected" : ""}" 
              style="display: flex; align-items: center; justify-content: center; width: 100%; height: 100%;">${cell.getValue()}</div>`;
            },
          },
        ],
      });

      freqTable.on("rowClick", function (e, row) {
        const freq = row.getData().frequency;
        handleFrequencySelect(freq);
      });

      console.log("Frequency table initialized successfully");
    } catch (err) {
      console.error("Error initializing frequency table:", err);
    }
  }

  onMount(async () => {
    await loadFrequencySteps();
    await initFrequencyTable();

    // The backend polls the rig and emits the events; this window only
    // listens, the same way the Frequency Browser main window does.
    unsubscribers.push(Events.On("frequencyUpdate", onFrequencyUpdate));
    unsubscribers.push(Events.On("connectionStatus", onConnectionStatus));
    unsubscribers.push(Events.On("modeUpdate", onModeUpdate));
    unsubscribers.push(Events.On("radioRestarted", onRadioRestarted));
    unsubscribers.push(
      Events.On("frequencyStepsChanged", onFrequencyStepsChanged)
    );

    // One direct read at startup so the widget shows real state without
    // waiting for the first poll event.
    try {
      const status = await GetRadioStatus();
      isRigConnected = Boolean(status.connected);
      if (typeof status.frequency === "number") {
        onFrequencyUpdate({ data: status.frequency });
      }
      if (status.mode) {
        onModeUpdate({ data: status.mode });
      }
    } catch (err) {
      console.warn("Could not read initial radio status:", err);
    }
  });

  onDestroy(() => {
    for (const off of unsubscribers) {
      if (typeof off === "function") {
        off();
      }
    }
    unsubscribers = [];
  });
</script>

<div class="frequency-panel">
  <div class="rig-controls">
    <div
      class="rig-status {isRigConnected && connectionEnabled
        ? 'connected'
        : 'disconnected'}
        {connectionEnabled ? 'enabled' : 'disabled'}"
      role="button"
      tabindex="0"
      onclick={toggleRigConnection}
      onkeydown={(e) =>
        (e.key === "Enter" || e.key === " ") && toggleRigConnection()}
      style="cursor: pointer;"
      title={connectionEnabled ? "Click to stop tuning the radio" : "Click to enable tuning the radio"}
    >
      {#if connectionEnabled}
        {isRigConnected ? "📻 " : "❌ "}{rigStatusMessage}
      {:else}
        ⚫ Not Connected
      {/if}
    </div>

    {#if isRigConnected && !connectionEnabled}
      <div class="unmuted-status">📻 {currentRadioFrequency} kHz {radioMode}</div>
    {/if}
  </div>
  <!-- Close rig-controls div -->
  <div id="frequency-list" class="frequency-list"></div>
</div>

<!-- Close frequency-panel div -->
<style>
  .frequency-panel {
    width: 90px;
    min-width: 80px;
    background: var(--bg-alt);
    border-radius: 10px;
    border: 2px solid var(--accent);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .rig-controls {
    padding: 8px;
    background: var(--bg-header);
    border-bottom: 1px solid var(--accent);
  }

  .rig-status {
    padding: 6px;
    font-size: 0.5rem;
    text-align: center;
    border-radius: 4px;
    margin-bottom: 6px;
    font-weight: bold;
  }

  .rig-status.connected {
    background: #1b5e20;
    color: var(--success-fg);
    border: 1px solid var(--success);
  }

  .rig-status.disconnected {
    background: #b71c1c;
    color: #ffcdd2;
    border: 1px solid var(--danger);
  }

  .unmuted-status {
    padding: 4px;
    font-size: 0.5rem;
    text-align: center;
    color: var(--success-fg);
    opacity: 0.85;
    word-break: break-word;
  }

  .rig-status.connected.enabled {
    background: var(--success) !important;
    font-size: 0.67rem;
    color: #000 !important;
    border: 1px solid #81c784 !important;
  }

  .rig-status.connected.enabled:hover {
    background: var(--success-dark) !important;
    border: 1px solid #66bb6a !important;
  }

  .rig-status.disconnected.enabled {
    background: var(--danger) !important;
    color: #ffebee !important;
    border: 1px solid #ef9a9a !important;
  }

  .rig-status.disconnected.enabled:hover {
    background: #e53935 !important;
    border: 1px solid #e57373 !important;
  }

  .rig-status.disabled {
    background: #d4bb1b !important;
    color: #0c0d0c !important;
    border: 1px solid var(--success) !important;
  }

  .rig-status.disabled:hover {
    background: #9e8a0c !important;
    border: 1px solid #388e3c !important;
  }

  .frequency-list {
    flex: 1;
    overflow: hidden;
  }

  /* Frequency Tabulator Styling */
  :global(#frequency-list) {
    background: transparent;
    border: none;
  }

  :global(#frequency-list .tabulator) {
    background: transparent;
    border: none;
    font-size: 11px;
  }

  :global(#frequency-list .tabulator-header) {
    display: none !important;
  }

  :global(#frequency-list .tabulator-table) {
    width: 100% !important;
  }

  :global(#frequency-list .tabulator-col) {
    border-right: none;
    background: transparent !important;
    padding: 0 !important;
    width: 70px !important;
    min-width: 70px !important;
    max-width: 70px !important;
  }

  :global(#frequency-list .tabulator-row) {
    background: var(--bg-alt);
    color: var(--fg);
    border-bottom: 1px solid var(--border);
    cursor: pointer;
    height: 24px !important;
    min-height: 24px !important;
    margin: 0 !important;
    padding: 0 !important;
  }

  :global(#frequency-list .tabulator-row:hover) {
    background: var(--bg-panel) !important;
  }

  :global(#frequency-list .tabulator-row.tabulator-row-even) {
    background: var(--bg-hover);
  }

  :global(#frequency-list .tabulator-row.frequency-selected) {
    background: var(--bg-header) !important;
    color: var(--accent) !important;
    font-weight: bold;
    border: 1px solid var(--accent) !important;
    box-shadow: 0 0 5px rgba(0, 217, 255, 0.5);
  }

  :global(#frequency-list .frequency-cell.frequency-selected) {
    background: var(--bg-header) !important;
    color: var(--accent) !important;
    font-weight: bold;
  }

  :global(#frequency-list .tabulator-cell) {
    border-right: none;
    padding: 0 !important;
    text-align: center;
    line-height: 24px !important;
    height: 24px !important;
    display: block !important;
    width: 70px !important;
  }

  :global(#frequency-list .frequency-cell) {
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    height: 24px !important;
    width: 70px !important;
    border-radius: 3px;
    transition: all 0.2s ease;
  }
</style>
