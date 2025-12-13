<script>
  import { onMount, onDestroy } from "svelte";
  import { createEventDispatcher } from "svelte";

  import { LoadFCCList, GetFCCDataPath } from "../../wailsjs/go/main/App.js";
  import { TabulatorFull as Tabulator } from "tabulator-tables";

  export let selectedFrequency = null;
  export let fccList = [];

  let fccTable;
  let fccTableInitialized = false;
  let selectedStationData = null;
  let error = null;
  let frequencyUpdateTimeout = null;
  
  // Reactive statement to handle selectedFrequency changes
  $: if (selectedFrequency !== null && fccTableInitialized) {
    if (typeof window !== 'undefined' && window.location.hostname === 'localhost') {
      console.log(`🔍 FCCList.svelte: selectedFrequency changed to: ${selectedFrequency} kHz`);
    }
  
    if (frequencyUpdateTimeout) {
      clearTimeout(frequencyUpdateTimeout);
    }
    
    frequencyUpdateTimeout = setTimeout(() => {
      updateFCCListForFrequency(selectedFrequency);
    }, 100); // 100ms debounce delay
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
        fccTable.setData([
          {
            station: "",
            khz: String(frequency),
            city: "",
            state: "",
            country: "",
            dayPower: "",
            nightPower: "",
            distance: "",
            bearing: "",
            status: "",
          },
        ]);
        return;
      }

      // Ensure we have FCC data loaded
      if (!fccList || fccList.length === 0) {
        fccTable.setData([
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
            status: "t",
          },
        ]);
        return;
      }

      // Filter FCC stations by frequency with optimized comparison
      const targetFrequency = Number(frequency);
      const filteredFCC = fccList.filter((station) => {
        if (!station.khz) return false;
        
        // Parse the frequency string (remove leading spaces and convert to number)
        const stationFreq = parseFloat(station.khz.toString().trim());
        return !isNaN(stationFreq) && Math.abs(stationFreq - targetFrequency) < 0.001; // Account for floating point precision
      });

      if (typeof window !== 'undefined' && window.location.hostname === 'localhost') {
        console.log("Filtered FCC stations:", filteredFCC.length);
      }

      if (filteredFCC.length === 0) {
        fccTable.setData([
          {
            station: "No FCC stations found",
            khz: frequency.toString(),
            city: "",
            state: "",
            country: "",
            dayPower: "",
            nightPower: "",
            distance: "",
            bearing: "",
            status: "No stations on this frequency",
          },
        ]);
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

  async function loadFCCData(initialLoad = false) {
    try {
      fccList = await LoadFCCList();

      try {
        const fccDataPath = await GetFCCDataPath();
      } catch (pathErr) {
        console.error("Could not get FCC data path:", pathErr);
      }

      if (fccTable && fccTableInitialized) {
        if (fccList.length > 0) {
          if (selectedFrequency !== null) {
            updateFCCListForFrequency(selectedFrequency);
          } else {
            fccTable.setData([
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
                status: "",
              },
            ]);
          }
        } else {
          fccTable.setData([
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
              status: "",
            },
          ]);
        }
      }
    } catch (err) {
      console.error("Error loading FCC data:", err);
      error = "Failed to load FCC data: " + err.message;

      if (fccTable && fccTableInitialized) {
        fccTable.setData([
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
            status: "",
          },
        ]);
      }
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
            title: "Station",
            field: "station",
            width: 90,
            minWidth: 90,
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center",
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
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Country",
            field: "country",
            width: 120,
            minWidth: 120,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left",
          },
          {
            title: "Day Pwr",
            field: "dayPower",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Night Pwr",
            field: "nightPower",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Latitude",
            field: "latitude",
            widthGrow: 1,
            minWidth: 50,
            headerHozAlign: "center",
            hozAlign: "center",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && !isNaN(value)) {
                return value.toFixed(4);
              }
              return value;
            },
          },
          {
            title: "Longitude",
            field: "longitude",
            widthGrow: 1,
            minWidth: 50,
            headerHozAlign: "center",
            hozAlign: "center",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && !isNaN(value)) {
                return value.toFixed(4);
              }
              return value;
            },
          },
          {
            title: "Distance",
            field: "distance",
            width: 90,
            minWidth: 90,
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && value > 0) {
                return Math.round(value) + " km";
              }
              return value;
            },
          },
          {
            title: "Bearing",
            field: "bearing",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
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
          {
            title: "Actions",
            field: "actions",
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
            headerSort: false,
            formatter: function () {
              return '<button class="log-btn">Log</button>';
            },
            cellClick: function (e, cell) {
              const target = e.target;
              if (
                target instanceof HTMLElement &&
                target.classList.contains("log-btn")
              ) {
                const rowData = cell.getRow().getData();
                handleLogStation(rowData);
              }
            },
          },
        ],
      });

      fccTable.on("tableBuilt", function () {
        fccTableInitialized = true;
        // loadFCCDataAfterTableInit();
        loadFCCData(true);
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
    <div class="table-info">
      {#if !selectedFrequency}
        Click a frequency in the left panel to see FCC stations
      {/if}
    </div>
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
    background: #16213e;
    padding: 0px;
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid #00d9ff;
    flex: 1 1 auto;
    min-height: 200px;
  }

  .fcc-container .table-header {
    padding: 10px 15px;
    background: #0f3460;
    border-bottom: 1px solid #00d9ff;
  }

  .fcc-container .table-header h3 {
    color: #00d9ff;
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
  }

  .table-info {
    font-size: 0.8rem;
    color: #a0a0a0;
    margin-top: 2px;
  }

  .fcc-table {
    height: 100%;
  }

  .loading {
    padding: 40px;
    text-align: center;
    color: #00d9ff;
    font-size: 1.1rem;
  }

  .loading-details {
    font-size: 0.9rem;
    color: #a0a0a0;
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

  :global(.log-btn) {
    background: #4caf50 !important;
    color: white !important;
    border: none !important;
    border-radius: 3px !important;
    padding: 4px 8px !important;
    font-size: 11px !important;
    cursor: pointer !important;
    font-weight: 600 !important;
    transition: all 0.2s !important;
    line-height: 1 !important;
    height: 22px !important;
    width: 100% !important;
  }

  :global(.log-btn:hover) {
    background: #45a049 !important;
    transform: translateY(-1px) !important;
  }
</style>
