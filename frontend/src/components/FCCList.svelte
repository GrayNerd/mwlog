<script>
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";

  import { TabulatorFull as Tabulator } from "tabulator-tables";
  import {
    GetFCCListSource,
    SetFCCListSource,
  } from "../../bindings/mwlog/app.js";
  import { distanceUnit, formatDistance, formatCoordinate } from "../units.js";

  export let selectedFrequency = null;
  export let fccList = [];
  export let isedList = [];

  let fccTable;
  let fccTableInitialized = false;
  let selectedStationData = null;
  let frequencyUpdateTimeout = null;

  // The table can show the FCC list, the ISED list, or a hybrid that uses the
  // ISED data for Canadian stations and FCC data for everything else.
  let dataSource = "fcc";

  function isCanadian(station) {
    return String(station?.country ?? "").trim().toLowerCase() === "canada";
  }

  function sourceStations() {
    if (dataSource === "ised") {
      return isedList;
    }
    if (dataSource === "hybrid") {
      return [
        ...isedList.filter(isCanadian),
        ...fccList.filter((station) => !isCanadian(station)),
      ];
    }
    return fccList;
  }
  
  // Reactive statement to handle selectedFrequency changes
  $: if (selectedFrequency !== null && fccTableInitialized) {
      console.log(`🔍 FCCList.svelte: selectedFrequency changed to: ${selectedFrequency} kHz`);
  
    if (frequencyUpdateTimeout) {
      clearTimeout(frequencyUpdateTimeout);
    }
    
    frequencyUpdateTimeout = setTimeout(() => {
      updateFCCListForFrequency(selectedFrequency);
    }, 100); // 100ms debounce delay
  }

  // Re-render distance and coordinate cells when the display unit changes.
  $: if (fccTableInitialized && fccTable && $distanceUnit) {
    fccTable.redraw();
  }

  // The lists arrive from the parent. Refresh the visible rows when the data
  // source or either list changes after the table is built.
  let lastFccList = null;
  let lastIsedList = null;
  let lastSource = null;
  $: if (
    fccTableInitialized &&
    (fccList !== lastFccList ||
      isedList !== lastIsedList ||
      dataSource !== lastSource)
  ) {
    lastFccList = fccList;
    lastIsedList = isedList;
    lastSource = dataSource;
    if (selectedFrequency !== null) {
      updateFCCListForFrequency(selectedFrequency);
    }
  }

  // Remember the chosen list so the table reopens with it next time.
  let savedSource = null;
  $: if (fccTableInitialized && dataSource !== savedSource) {
    savedSource = dataSource;
    SetFCCListSource(dataSource).catch((err) => {
      console.warn("Could not save the station list selection:", err);
    });
  }

  // update FCC list for a given frequency
  export function updateFCCListForFrequency(frequency) {
    try {
      if (!fccTable || !fccTableInitialized) {
        if (typeof window !== 'undefined' && window.location.hostname === 'localhost') {
          console.log("FCC table not ready yet, skipping update for frequency:", frequency);
        }
        return;
      }

      if (typeof window !== 'undefined' && window.location.hostname === 'localhost') {
        console.log("Updating FCC list for frequency:", frequency);
      }

      // Validate frequency input
      if (frequency === undefined || frequency === null || isNaN(Number(frequency))) {
        console.warn('Invalid frequency provided:', frequency);
        fccTable.setData([]);
        return;
      }

      const stations = sourceStations();

      // Ensure the selected source has data loaded
      if (!stations || stations.length === 0) {
        fccTable.setData([]);
        return;
      }

      // Filter stations by frequency with optimized comparison
      const targetFrequency = Number(frequency);
      const filteredFCC = stations.filter((station) => {
        if (!station.khz) return false;
        
        // Parse the frequency string (remove leading spaces and convert to number)
        const stationFreq = parseFloat(station.khz.toString().trim());
        return !isNaN(stationFreq) && Math.abs(stationFreq - targetFrequency) < 0.001; // Account for floating point precision
      });

      if (typeof window !== 'undefined' && window.location.hostname === 'localhost') {
        console.log("Filtered FCC stations:", filteredFCC.length);
      }

      if (filteredFCC.length === 0) {
        // Leave the table empty rather than showing a placeholder row.
        fccTable.setData([]);
      } else {
        fccTable.setData(filteredFCC);
      }

      // Update the frequency display in the FCC table header
      updateFrequencyDisplay();
    } catch (error) {
      console.error('Error updating FCC list for frequency:', frequency, error);
      
      // Show error in table
      fccTable.setData([
        {
          station: "Error processing data",
          khz: String(frequency),
          city: "",
          state: "",
          country: "",
          dayPower: "",
          nightPower: "",
          distance: "",
          bearing: "",
          status: "An error occurred while filtering stations",
        },
      ]);
    }
  }

  // update the frequency display
  export function updateFrequencyDisplay() {
    try {
      const frequencyDisplayElement = document.querySelector(
        ".fcc-container .frequency-display"
      );
      const tableInfoElement = document.querySelector(
        ".fcc-container .table-info"
      );

      // Log in development mode only
      if (typeof window !== 'undefined' && window.location.hostname === 'localhost') {
        console.log("Updating frequency display with:", selectedFrequency);
      }

      if (frequencyDisplayElement) {
        frequencyDisplayElement.textContent = selectedFrequency
          ? selectedFrequency + " kHz"
          : "Select a frequency";
      }

      if (tableInfoElement) {
        if (selectedFrequency) {
          tableInfoElement.textContent = "";
        } else {
          tableInfoElement.textContent =
            "Click a frequency in the left panel to see FCC stations";
        }
      }
    } catch (error) {
      console.error('Error updating frequency display:', error);
    }
  }

  async function initFCCTable() {
    try {
      const fccElement = document.getElementById("fcc-table");
      if (!fccElement) {
        throw new Error("FCC table element #fcc-table not found in DOM");
      }

      const initialData = [
        {
          station: "",
          khz: "",
          city: "",
          state: "",
          country: "",
          dayPower: "",
          nightPower: "",
          distance: "",
          bearing: "",
          latitude: 0,
          longitude: 0,
          status: "",
        },
      ];

      fccTable = new Tabulator("#fcc-table", {
        data: initialData,
        layout: "fitColumns",
        responsiveLayout: "hide",
        rowHeight: 35,
        height: "100%",
        columnDefaults: {
          resizable: false,
        },
        columns: [
          {
            title: "Callsign",
            field: "station",
            widthGrow: 1,
            minWidth: 90,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left",
          },
          {
            title: "City",
            field: "city",
            widthGrow: 2,
            minWidth: 140,
            headerHozAlign: "center",
            hozAlign: "left",
          },
          {
            title: "State",
            field: "state",
            widthGrow: 1,
            minWidth: 70,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Country",
            field: "country",
            widthGrow: 2,
            minWidth: 120,
            // maxWidth: 240,
            headerHozAlign: "center",
            hozAlign: "left",
          },
          {
            title: "Day Pwr",
            field: "dayPower",
            widthGrow: 1,
            minWidth: 80,
            maxWidth: 130,
            headerHozAlign: "center",
            hozAlign: "right",
          },
          {
            title: "Night Pwr",
            field: "nightPower",
            widthGrow: 1,
            minWidth: 80,
            maxWidth: 130,
            headerHozAlign: "center",
            hozAlign: "right",
          },
          {
            title: "Latitude",
            field: "latitude",
            widthGrow: 1,
            minWidth: 70,
            maxWidth: 115,
            headerHozAlign: "center",
            hozAlign: "right",
            formatter: function (cell) {
              return formatCoordinate(cell.getValue());
            },
          },
          {
            title: "Longitude",
            field: "longitude",
            widthGrow: 1,
            minWidth: 80,
            maxWidth: 115,
            headerHozAlign: "center",
            hozAlign: "right",
            formatter: function (cell) {
              return formatCoordinate(cell.getValue());
            },
          },
          {
            title: "Distance",
            field: "distance",
            widthGrow: 1,
            minWidth: 90,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "right",
            formatter: function (cell) {
              return formatDistance(cell.getValue(), $distanceUnit);
            },
          },
          {
            title: "Bearing",
            field: "bearing",
            widthGrow: 1,
            minWidth: 80,
            maxWidth: 100,
            headerHozAlign: "center",
            hozAlign: "right",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && value > 0) {
                return Math.round(value) + "°";
              }
              return value;
            },
          },
          {
            title: "Status",
            field: "status",
            width: 100,
            minWidth: 100,
            maxWidth: 100,
            headerHozAlign: "center",
            hozAlign: "center",
          },
        ],
      });

      fccTable.on("rowDblClick", function (e, row) {
        const rowData = row.getData();
        if (rowData && rowData.station) {
          handleLogStation(rowData);
        }
      });

      fccTable.on("tableBuilt", function () {
        fccTableInitialized = true;
        // The parent (App.svelte) owns the FCC list and passes it in as the
        // fccList prop, so the table must not fetch the list a second time.
        updateFrequencyDisplay();
      });
    } catch (err) {
      console.error("Error initializing FCC table:", err);
      fccTableInitialized = false;
    }
  }

  const dispatch = createEventDispatcher();
  
  function handleLogStation(stationData) {
    console.log("Logging station:", stationData);
    selectedStationData = stationData;
    
    // Dispatch event to parent component
    dispatch("logStation", stationData);
  }

  onMount(async () => {
    try {
      const saved = await GetFCCListSource();
      if (saved === "fcc" || saved === "ised" || saved === "hybrid") {
        dataSource = saved;
      }
    } catch (err) {
      console.warn("Could not restore the station list selection:", err);
    }

    await initFCCTable();
  });

  onDestroy(() => {
    // Clear any pending timeouts
    if (frequencyUpdateTimeout) {
      clearTimeout(frequencyUpdateTimeout);
      frequencyUpdateTimeout = null;
    }
    
    if (fccTable) {
      fccTable.destroy();
    }
  });
</script>

<div class="fcc-container">
  <div class="table-header">
    <h3>
      Stations on: <span class="frequency-display"
        >{selectedFrequency
          ? selectedFrequency + " kHz"
          : "Select a frequency"}</span
      >
    </h3>
    <div
      class="source-options"
      role="radiogroup"
      aria-label="Station data source"
    >
      <label>
        <input type="radio" bind:group={dataSource} value="fcc" />
        FCC Data
      </label>
      <label>
        <input type="radio" bind:group={dataSource} value="ised" />
        ISED Data
      </label>
      <label>
        <input type="radio" bind:group={dataSource} value="hybrid" />
        Hybrid List
      </label>
    </div>
  </div>
  <div class="table-info">
    {#if !selectedFrequency}
      Click a frequency in the left panel to see stations
    {/if}
  </div>
  <div id="fcc-table" class="fcc-table">
    {#if !fccTableInitialized}
      <div class="loading">
        <div>Loading FCC data...</div>
        <div class="loading-details">Initializing FCC table</div>
      </div>
    {/if}
  </div>
</div>

<style>
  .fcc-container {
    background: var(--bg-alt);
    padding: 0px;
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid var(--accent);
    flex: 1 1 auto;
    min-height: 200px;
  }

  .fcc-container .table-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 6px 14px;
    padding: 10px 15px;
    background: var(--bg-header);
    border-bottom: 1px solid var(--accent);
  }

  .source-options {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 9pt;
    color: var(--fg);
  }

  .source-options label {
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
    user-select: none;
  }

  .source-options input {
    cursor: pointer;
    accent-color: var(--accent);
  }

  .fcc-container .table-header h3 {
    color: var(--fg);
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
  }

  :global(html.theme-dark) .fcc-container .table-header h3 {
    color: #fff;
    font-weight: 700;
  }

  .frequency-display {
    color: var(--success);
    font-weight: bold;
  }

  .table-info {
    font-size: 0.8rem;
    color: var(--fg-dim);
    margin-top: 2px;
    padding: 0 15px;
  }

  .table-info:empty {
    display: none;
  }

  .fcc-table {
    height: 100%;
  }

  .loading {
    padding: 40px;
    text-align: center;
    color: var(--accent);
    font-size: 1.1rem;
  }

  .loading-details {
    font-size: 0.9rem;
    color: var(--fg-dim);
    margin-top: 5px;
  }

  :global(#fcc-table) {
    background: transparent;
    border: none;
    border-radius: 6px;
    height: 100%;
  }

  :global(#fcc-table .tabulator) {
    background: transparent;
    border: none;
    font-size: 14px;
  }
</style>
