<script>
  import { onMount, onDestroy } from "svelte";
  import {
    GetCurrentFrequency,
    FindClosestMWFrequency,
    GetRigStatus,
    GetRigAddress,
    SetRigAddress,
    TestRigConnection,
    AttemptReconnection,
    GetMode,
    SetFrequency,
  } from "../../wailsjs/go/main/App";
  import { TabulatorFull as Tabulator } from "tabulator-tables";

  // Props
  export let selectedFrequency = null;

  // Events
  import * as runtime from "../../wailsjs/runtime/runtime.js";
  import { createEventDispatcher } from "svelte";
  const dispatch = createEventDispatcher();

  // State variables
  let freqTable;
  let currentRadioFrequency = 0;
  let closestMWFrequency = 0;
  let isRigConnected = false;
  let rigStatusMessage = "Disconnected";
  let rigAddress = "localhost:4532";
  let radioMode = "";
  let frequencyPollInterval;
  let reconnectionAttempts = 0;
  let maxReconnectionAttempts = 5;
  let pollingInterval = 2000;
  let reconnectionInterval = 5000;
  let connectionEnabled = false;

  // MW frequencies array
  const mwFrequencies = Array.from({ length: 118 }, (_, i) => 530 + i * 10);

  // Reactive statement for selectedFrequency changes
  $: {
    if (freqTable && selectedFrequency) {
      updateFrequencySelection(selectedFrequency);
    }
    console.log(
      "🔍 FreqList.svelte: selectedFrequency changed to:",
      selectedFrequency,
      "stack:",
      new Error().stack
    );
  }

  async function handleFrequencySelect(freq, row) {
    console.log("Frequency selected:", freq);

    selectedFrequency = freq;
    updateFrequencySelection(freq);

    if (isRigConnected && connectionEnabled) {
      await setRadioFrequency(freq);
    } else if (!connectionEnabled) {
      console.log(
        "Frequency selected but radio connection is manually disabled"
      );
    } else {
      handleRadioDisconnection(
        new Error("Radio is disconnected - cannot set frequency")
      );
    }

    dispatch("frequencySelected", { frequency: freq });
  }

  function updateFrequencySelection(freq) {
    console.log("Updating frequency selection:", freq);

    if (freqTable) {
      const rows = freqTable.getRows();
      rows.forEach((row) => {
        row.getElement().classList.remove("frequency-selected");
      });

      const targetRow = rows.find((row) => row.getData().frequency === freq);
      if (targetRow) {
        targetRow.getElement().classList.add("frequency-selected");
        console.log("Found and highlighted frequency row");
      } else {
        console.log("Frequency row not found for:", freq);
      }
    }
  }

  function clearFrequencySelection() {
    if (freqTable) {
      const rows = freqTable.getRows();
      rows.forEach((row) => {
        row.getElement().classList.remove("frequency-selected");
      });
    }
    selectedFrequency = null;
  }

  async function readRadioFrequency() {
    if (!connectionEnabled) return;

    try {
      const freq = await GetCurrentFrequency();
      currentRadioFrequency = Math.round(freq);
      await findClosestFrequency();

      try {
        radioMode = await GetMode();
      } catch (modeErr) {
        radioMode = "Unknown";
      }

      if (!isRigConnected) {
        console.log("✅ Radio reconnected successfully");
        reconnectionAttempts = 0;
      }
      isRigConnected = true;
      rigStatusMessage = `Connected ${currentRadioFrequency} kHz`;
    } catch (error) {
      console.error("Failed to read radio frequency:", error);
      handleRadioDisconnection(error);
    }
  }

  async function findClosestFrequency() {
    try {
      const freq = await FindClosestMWFrequency();
      closestMWFrequency = freq;

      if (freqTable) {
        const rows = freqTable.getRows();
        rows.forEach((row) => {
          const rowFreq = row.getData().frequency;
          if (rowFreq === closestMWFrequency) {
            row.getElement().classList.add("frequency-selected");
            selectedFrequency = rowFreq;
          } else {
            row.getElement().classList.remove("frequency-selected");
          }
        });
      }
    } catch (error) {
      console.error("Failed to find closest frequency:", error);
    }
  }

  async function setRadioFrequency(freq) {
    try {
      await SetFrequency(freq);
      await readRadioFrequency();
    } catch (error) {
      console.error("Failed to set frequency:", error);
      handleRadioDisconnection(error);
    }
  }

  function handleRadioDisconnection(error) {
    if (isRigConnected) {
      console.log("📻 Radio disconnected:", error.message);
      isRigConnected = false;
      rigStatusMessage = `Disconnected - ${error.message}`;
      radioMode = "";

      attemptReconnection();
    } else {
      rigStatusMessage = `Disconnected - ${error.message}`;
    }
  }

  async function attemptReconnection() {
    if (reconnectionAttempts >= maxReconnectionAttempts) {
      console.log("Max reconnection attempts reached, giving up");
      rigStatusMessage = "Disconnected - Max reconnection attempts reached";
      return;
    }

    reconnectionAttempts++;
    console.log(
      `Attempting reconnection (${reconnectionAttempts}/${maxReconnectionAttempts})...`
    );

    try {
      const reconnected = await AttemptReconnection();
      if (reconnected) {
        console.log("✅ Successfully reconnected to radio");
        isRigConnected = true;
        reconnectionAttempts = 0;
        await readRadioFrequency();
      } else {
        console.log(`❌ Reconnection attempt ${reconnectionAttempts} failed`);
        const backoffTime = Math.min(
          1000 * Math.pow(2, reconnectionAttempts),
          30000
        );
        setTimeout(attemptReconnection, backoffTime);
      }
    } catch (err) {
      console.log(
        `❌ Reconnection attempt ${reconnectionAttempts} failed:`,
        err
      );
      const backoffTime = Math.min(
        1000 * Math.pow(2, reconnectionAttempts),
        30000
      );
      setTimeout(attemptReconnection, backoffTime);
    }
  }

  async function toggleRigConnection() {
    connectionEnabled = !connectionEnabled;

    if (!connectionEnabled) {
      isRigConnected = false;
      rigStatusMessage = "Not Connected";

      if (frequencyPollInterval) {
        clearInterval(frequencyPollInterval);
        frequencyPollInterval = null;
      }

      reconnectionAttempts = 0;

      console.log("📻 Manual disconnect - connection disabled");
    } else {
      reconnectionAttempts = 0;
      rigStatusMessage = "Connecting...";

      try {
        const connected = await TestRigConnection();
        if (connected) {
          await checkRigStatus();
        } else {
          startFrequencyPolling();
          attemptReconnection();
        }
      } catch (err) {
        console.error("Initial connection test failed:", err);
        startFrequencyPolling();
        attemptReconnection();
      }

      console.log("📻 Manual connect - connection enabled");
    }
  }

  async function checkRigStatus() {
    if (!connectionEnabled) {
      isRigConnected = false;
      rigStatusMessage = "Not Connected";
      return;
    }

    try {
      const status = await GetRigStatus();
      const address = await GetRigAddress();
      rigAddress = address;

      if (status) {
        isRigConnected = true;
        reconnectionAttempts = 0;
        await readRadioFrequency();
      } else {
        isRigConnected = false;
        rigStatusMessage = "Disconnected - rigctld not available";
        attemptReconnection();
      }
    } catch (error) {
      console.error("Failed to check rig status:", error);
      isRigConnected = false;
      rigStatusMessage = "Disconnected - rigctld not available";
      attemptReconnection();
    }
  }

  async function updateRigAddress() {
    try {
      await SetRigAddress(rigAddress);
      reconnectionAttempts = 0;
      await checkRigStatus();
    } catch (err) {
      console.error("Failed to update rig address:", err);
      handleRadioDisconnection(err);
    }
  }

  async function testRigConnection() {
    try {
      const connected = await TestRigConnection();
      if (connected) {
        reconnectionAttempts = 0;
        await checkRigStatus();
      } else {
        handleRadioDisconnection(new Error("Test connection failed"));
      }
    } catch (err) {
      handleRadioDisconnection(err);
    }
  }

  async function manualReconnect() {
    console.log("Manual reconnection requested");
    reconnectionAttempts = 0;
    await attemptReconnection();
  }

  function startFrequencyPolling() {
    if (frequencyPollInterval) {
      clearInterval(frequencyPollInterval);
    }

    frequencyPollInterval = setInterval(async () => {
      if (isRigConnected && connectionEnabled) {
        await readRadioFrequency();
      } else if (connectionEnabled && reconnectionAttempts === 0) {
        attemptReconnection();
      }
    }, pollingInterval);
  }

  async function initFrequencyTable() {
    try {
      const freqElement = document.getElementById("frequency-list");
      if (!freqElement) {
        throw new Error(
          "Frequency list element #frequency-list not found in DOM"
        );
      }

      console.log("Initializing frequency table...");

      const freqData = mwFrequencies.map((freq) => ({
        frequency: freq,
        display: `${freq}`,
      }));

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
        console.log("Frequency table row clicked:", row.getData());
        const freq = row.getData().frequency;
        handleFrequencySelect(freq, row);
      });

      console.log("Frequency table initialized successfully");
    } catch (err) {
      console.error("Error initializing frequency table:", err);
    }
  }

  onMount(async () => {
    await initFrequencyTable();
    await checkRigStatus();
  });

  onDestroy(() => {
    if (frequencyPollInterval) {
      clearInterval(frequencyPollInterval);
    }
  });
</script>

<div class="frequency-panel">
  <div class="rig-controls">
    <div
      class="rig-status {isRigConnected && connectionEnabled
        ? 'connected'
        : 'disconnected'}
      {connectionEnabled ? 'enabled' : 'disabled'}"
      on:click={toggleRigConnection}
      on:keydown={(e) =>
        (e.key === "Enter" || e.key === " ") && toggleRigConnection()}
      style="cursor: pointer;"
      title={connectionEnabled ? "Click to disconnect" : "Click to connect"}
    >
      {#if connectionEnabled}
        {isRigConnected ? "📻 " : "❌ "}{rigStatusMessage}
        {#if !isRigConnected && reconnectionAttempts > 0}
          <div class="reconnection-info">
            Reconnecting... ({reconnectionAttempts}/{maxReconnectionAttempts})
          </div>
        {/if}
      {:else}
        ⚫ Not Connected
      {/if}
    </div>

    <div class="rig-address-control">
      {#if !isRigConnected && connectionEnabled && reconnectionAttempts === 0}
        <button on:click={manualReconnect} class="small-btn reconnect-btn"
          >Reconnect</button
        >
      {/if}
    </div>
  </div>
  <!-- Close rig-controls div -->
  <div id="frequency-list" class="frequency-list"></div>
</div>

<!-- Close frequency-panel div -->

<style>
  .frequency-panel {
    width: 90px;
    min-width: 80px;
    background: #16213e;
    border-radius: 10px;
    border: 2px solid #00d9ff;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .rig-controls {
    padding: 8px;
    background: #0f3460;
    border-bottom: 1px solid #00d9ff;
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
    color: #a5d6a7;
    border: 1px solid #4caf50;
  }

  .rig-status.disconnected {
    background: #b71c1c;
    color: #ffcdd2;
    border: 1px solid #f44336;
  }

  .reconnection-info {
    font-size: 0.4rem;
    margin-top: 2px;
    opacity: 0.8;
    font-weight: normal;
  }

  .rig-address-control {
    display: flex;
    gap: 4px;
    align-items: center;
  }

  .rig-status.connected.enabled {
    background: #4caf50 !important;
    font-size: 0.67rem;
    color: #000 !important;
    border: 1px solid #81c784 !important;
  }

  .rig-status.connected.enabled:hover {
    background: #45a049 !important;
    border: 1px solid #66bb6a !important;
  }

  .rig-status.disconnected.enabled {
    background: #f44336 !important;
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
    border: 1px solid #4caf50 !important;
  }

  .rig-status.disabled:hover {
    background: #9e8a0c !important;
    border: 1px solid #388e3c !important;
  }

  .small-btn {
    padding: 3px 6px;
    font-size: 0.6rem;
    height: 22px;
    white-space: nowrap;
  }

  .reconnect-btn {
    background: #ff9800;
    color: #1a2e;
  }

  .reconnect-btn:hover {
    background: #f57c00;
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
    background: #16213e;
    color: #eee;
    border-bottom: 1px solid #0f3460;
    cursor: pointer;
    height: 24px !important;
    min-height: 24px !important;
    margin: 0 !important;
    padding: 0 !important;
  }

  :global(#frequency-list .tabulator-row:hover) {
    background: #1f2d4a !important;
  }

  :global(#frequency-list .tabulator-row.tabulator-row-even) {
    background: #1a2540;
  }

  :global(#frequency-list .tabulator-row.frequency-selected) {
    background: #0f3460 !important;
    color: #00d9ff !important;
    font-weight: bold;
    border: 1px solid #00d9ff !important;
    box-shadow: 0 0 5px rgba(0, 217, 255, 0.5);
  }

  :global(#frequency-list .frequency-cell.frequency-selected) {
    background: #0f3460 !important;
    color: #00d9ff !important;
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
