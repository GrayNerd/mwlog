<script>
  import { onMount, onDestroy } from "svelte";

  import { TabulatorFull as Tabulator } from "tabulator-tables";
  import {
    GetReferenceListLayout,
    SaveReferenceListLayout,
  } from "../../bindings/mwlog/app.js";
  import {
    stationSource,
    stationsForSource,
    saveStationSource,
    loadStationSource,
  } from "../stationSource.js";
  import { distanceUnit, formatDistance, formatCoordinate } from "../units.js";
  import {
    normalizeSorters,
    captureSorters,
    sortersEqual,
    applyTableSorters,
  } from "../tablesort.js";
  import {
    referenceListMode,
    loadReferenceListMode,
    normalizeReferenceListMode,
    REFERENCE_LIST_DYNAMIC,
    REFERENCE_LIST_PERSISTENT,
  } from "../referencelist.js";

  let {
    selectedFrequency = null,
    referenceList = [],
    isedList = [],
    onLogStation,
  } = $props();

  let referenceTable = $state.raw();
  let referenceTableInitialized = $state(false);
  let selectedStationData = null;
  let frequencyUpdateTimeout = null;
  let error = $state(null);
  let contextMenu = $state(null);
  let contextMenuEl = $state();
  let contextMenuRowElement = null;

  // The column definitions used in Dynamic mode. Persistent mode clones these
  // and replaces the flexible widths with explicit, resizable widths.
  const baseColumns = [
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
      sorter: "number",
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
  ];
  const baseColumnByField = new Map(
    baseColumns.map((column) => [column.field, column])
  );
  const defaultFieldOrder = baseColumns.map((column) => column.field);

  // Persisted order, widths and sort order. The order is used in both modes;
  // widths are used in Persistent mode and ignored while Dynamic fits the
  // table. Sorters persist in both modes.
  let savedColumns = [];
  let savedSorters = [];

  let desiredMode = null;
  let appliedMode = null;
  let modeReady = false;
  let reconciling = null;
  let tableGeneration = 0;
  let destroyed = false;
  let currentRows = null;
  let saveChain = Promise.resolve();

  // The table can show FCC data, ISED data, or a hybrid that uses the ISED
  // data for Canadian stations and FCC data for everything else. The selected
  // source is shared with the main window's callsign lookup.
  function sourceStations() {
    return stationsForSource($stationSource, referenceList, isedList);
  }

  // React when selectedFrequency changes (debounced).
  $effect(() => {
    if (selectedFrequency !== null && referenceTableInitialized) {
      console.log(
        `🔍 ReferenceList.svelte: selectedFrequency changed to: ${selectedFrequency} kHz`
      );
      if (frequencyUpdateTimeout) {
        clearTimeout(frequencyUpdateTimeout);
      }
      frequencyUpdateTimeout = setTimeout(() => {
        updateReferenceListForFrequency(selectedFrequency);
      }, 100);
    }
  });

  // Re-render distance and coordinate cells when the display unit changes.
  $effect(() => {
    if (referenceTableInitialized && referenceTable && $distanceUnit) {
      referenceTable.redraw(true);
    }
  });

  // Follow Settings changes to the reference list mode without a restart.
  $effect(() => {
    const next = normalizeReferenceListMode($referenceListMode);
    if (!modeReady || destroyed || next === desiredMode) return;
    desiredMode = next;
    requestReconcile();
  });

  // The lists arrive from the parent. Refresh the visible rows when the data
  // source or either list changes after the table is built.
  let lastReferenceList = null;
  let lastIsedList = null;
  let lastSource = null;
  $effect(() => {
    if (
      referenceTableInitialized &&
      (referenceList !== lastReferenceList ||
        isedList !== lastIsedList ||
        $stationSource !== lastSource)
    ) {
      lastReferenceList = referenceList;
      lastIsedList = isedList;
      lastSource = $stationSource;
      if (selectedFrequency !== null) {
        updateReferenceListForFrequency(selectedFrequency);
      }
    }
  });

  // Remember the chosen list so the table reopens with it next time.
  let savedSource = null;
  $effect(() => {
    if (referenceTableInitialized && $stationSource !== savedSource) {
      savedSource = $stationSource;
      saveStationSource($stationSource).catch((err) => {
        console.warn("Could not save the station list selection:", err);
      });
    }
  });

  function orderFields(columns) {
    const known = new Set(defaultFieldOrder);
    const seen = new Set();
    const order = [];
    for (const column of columns || []) {
      const field = String(column?.field || "").trim();
      if (!field || !known.has(field) || seen.has(field)) continue;
      seen.add(field);
      order.push(field);
    }
    for (const field of defaultFieldOrder) {
      if (!seen.has(field)) order.push(field);
    }
    return order;
  }

  function buildColumns(mode, columns, fallbackWidths) {
    const persistent = mode === REFERENCE_LIST_PERSISTENT;
    const savedWidths = new Map();
    for (const column of columns || []) {
      const field = String(column?.field || "").trim();
      const width = Number(column?.width) || 0;
      if (field && width > 0) savedWidths.set(field, Math.round(width));
    }

    return orderFields(columns).map((field) => {
      const base = baseColumnByField.get(field);
      const definition = { ...base };
      if (!persistent) return definition;

      delete definition.widthGrow;
      // A saved Persistent width should not be capped by Dynamic's maxWidth.
      delete definition.maxWidth;
      definition.resizable = true;
      const fallback = Math.round(Number(fallbackWidths?.[field]) || 0);
      const width =
        savedWidths.get(field) ||
        fallback ||
        base.width ||
        base.minWidth ||
        80;
      definition.width = Math.max(definition.minWidth || 40, width);
      return definition;
    });
  }

  function captureWidths(tabulator) {
    const widths = {};
    if (!tabulator) return widths;
    for (const column of tabulator.getColumns()) {
      const field = column.getField();
      if (!baseColumnByField.has(field)) continue;
      const width = Math.round(Number(column.getWidth()) || 0);
      if (width > 0) widths[field] = width;
    }
    return widths;
  }

  function captureLayout(tabulator) {
    if (!tabulator) return { columns: [] };
    const columns = [];
    for (const column of tabulator.getColumns()) {
      const field = column.getField();
      if (!baseColumnByField.has(field)) continue;
      const width = Math.round(Number(column.getWidth()) || 0);
      columns.push({ field, width: width > 0 ? width : 0 });
    }
    return { columns };
  }

  function persistColumns(columns, sorters = savedSorters) {
    const snapshot = (columns || [])
      .filter((column) => baseColumnByField.has(column.field))
      .map((column) => ({
        field: column.field,
        width: Math.max(0, Math.round(Number(column.width) || 0)),
      }));
    const sorterSnapshot = normalizeSorters(sorters);
    savedColumns = snapshot;
    savedSorters = sorterSnapshot;
    saveChain = saveChain.then(async () => {
      try {
        await SaveReferenceListLayout({
          columns: snapshot,
          sorters: sorterSnapshot,
        });
      } catch (err) {
        console.error("Could not save reference list layout:", err);
      }
    });
    return saveChain;
  }

  function persistSorters(sorters) {
    const snapshot = normalizeSorters(sorters);
    if (sortersEqual(savedSorters, snapshot)) return saveChain;
    return persistColumns(savedColumns, snapshot);
  }

  function handlePersistentLayoutChange(tabulator) {
    if (
      destroyed ||
      referenceTable !== tabulator ||
      desiredMode !== REFERENCE_LIST_PERSISTENT
    ) {
      return;
    }
    const layout = captureLayout(tabulator);
    persistColumns(layout.columns);
  }

  function requestReconcile() {
    if (reconciling) return reconciling;
    let failed = false;
    reconciling = reconcileModes()
      .catch((err) => {
        failed = true;
        console.error("Could not switch reference list mode:", err);
        error = "Error switching reference list mode: " + (err?.message || err);
      })
      .finally(() => {
        reconciling = null;
        // If the mode changed while the previous reconciliation was
        // finishing, the effect may have joined that run. Start another so
        // the table always ends up in the latest mode.
        if (
          !failed &&
          !destroyed &&
          modeReady &&
          desiredMode &&
          appliedMode !== desiredMode
        ) {
          requestReconcile();
        }
      });
    return reconciling;
  }

  async function reconcileModes() {
    while (
      !destroyed &&
      modeReady &&
      desiredMode &&
      appliedMode !== desiredMode
    ) {
      const next = desiredMode;
      let fallbackWidths = null;

      if (
        appliedMode === REFERENCE_LIST_PERSISTENT &&
        referenceTable
      ) {
        // Leaving Persistent mode keeps the field order and records the
        // current Persistent widths for a later return to Persistent mode.
        const layout = captureLayout(referenceTable);
        persistColumns(layout.columns);
      } else if (
        appliedMode === REFERENCE_LIST_DYNAMIC &&
        next === REFERENCE_LIST_PERSISTENT &&
        referenceTable
      ) {
        // Starting Persistent mode from Dynamic keeps the current widths as
        // the initial widths for columns without a saved Persistent width.
        fallbackWidths = captureWidths(referenceTable);
      }

      const built = await buildTable(next, fallbackWidths);
      if (!built) break;

      appliedMode = next;
      if (next === REFERENCE_LIST_PERSISTENT) {
        // Ensure the initial Persistent layout (and any newly added columns)
        // is stored so it survives a restart.
        const layout = captureLayout(built);
        persistColumns(layout.columns);
      }
    }
  }

  async function buildTable(mode, fallbackWidths) {
    const generation = ++tableGeneration;
    let restoringSort = true;
    clearContextMenu();
    if (referenceTable) {
      try {
        referenceTable.destroy();
      } catch (err) {
        console.error("Error destroying previous reference table:", err);
      }
      referenceTable = null;
    }
    referenceTableInitialized = false;

    const tableElement = document.getElementById("reference-table");
    if (!tableElement) {
      throw new Error("Table element #reference-table not found in DOM");
    }

    const persistent = mode === REFERENCE_LIST_PERSISTENT;
    const tabulator = new Tabulator("#reference-table", {
      data: [],
      layout: "fitColumns",
      responsiveLayout: persistent ? false : "hide",
      movableColumns: persistent,
      rowHeight: 35,
      height: "100%",
      columnDefaults: {
        resizable: false,
      },
      filterMode: "local",
      columns: buildColumns(mode, savedColumns, fallbackWidths),
    });

    tabulator.on("columnMoved", () => {
      handlePersistentLayoutChange(tabulator);
    });
    tabulator.on("columnResized", () => {
      handlePersistentLayoutChange(tabulator);
    });
    tabulator.on("dataSorted", function () {
      if (restoringSort || destroyed || referenceTable !== tabulator) return;
      persistSorters(captureSorters(tabulator));
    });
    tabulator.on("rowContext", function (event, row) {
      openContextMenu(event, row);
    });
    tabulator.on("rowDblClick", function (e, row) {
      const rowData = row.getData();
      if (rowData && rowData.station) {
        handleLogStation(rowData);
      }
    });

    await new Promise((resolve) => tabulator.on("tableBuilt", resolve));

    if (destroyed || generation !== tableGeneration) {
      try {
        tabulator.destroy();
      } catch (err) {
        console.error("Error discarding stale reference table:", err);
      }
      return null;
    }

    referenceTable = tabulator;
    referenceTableInitialized = true;

    applyTableSorters(tabulator, savedSorters);
    if (currentRows !== null) {
      await applyTableData(tabulator, currentRows);
    }
    restoringSort = false;
    updateFrequencyDisplay();

    setTimeout(() => {
      if (!destroyed && referenceTable === tabulator) {
        tabulator.redraw();
      }
    }, 100);
    return tabulator;
  }

  async function applyTableData(tabulator, rows) {
    if (!tabulator || destroyed) return;
    clearContextMenu();
    try {
      await tabulator.setData(rows);
      if (!destroyed && referenceTable === tabulator) {
        tabulator.redraw();
      }
    } catch (err) {
      console.error("Error applying data to reference table:", err);
      error = "Error loading reference data: " + (err?.message || err);
    }
  }

  // update reference list for a given frequency
  export async function updateReferenceListForFrequency(frequency) {
    try {
      if (!referenceTable || !referenceTableInitialized) {
        if (
          typeof window !== "undefined" &&
          window.location.hostname === "localhost"
        ) {
          console.log(
            "Reference table not ready yet, skipping update for frequency:",
            frequency
          );
        }
        return;
      }

      if (
        typeof window !== "undefined" &&
        window.location.hostname === "localhost"
      ) {
        console.log("Updating reference list for frequency:", frequency);
      }

      // Validate frequency input
      if (
        frequency === undefined ||
        frequency === null ||
        isNaN(Number(frequency))
      ) {
        console.warn("Invalid frequency provided:", frequency);
        currentRows = [];
        await applyTableData(referenceTable, currentRows);
        updateFrequencyDisplay();
        return;
      }

      const stations = sourceStations();

      // Ensure the selected source has data loaded
      if (!stations || stations.length === 0) {
        currentRows = [];
        await applyTableData(referenceTable, currentRows);
        updateFrequencyDisplay();
        return;
      }

      // Filter stations by frequency with optimized comparison
      const targetFrequency = Number(frequency);
      const filteredStations = stations.filter((station) => {
        if (!station.khz) return false;

        // Parse the frequency string (remove leading spaces and convert to number)
        const stationFreq = parseFloat(station.khz.toString().trim());
        return (
          !isNaN(stationFreq) &&
          Math.abs(stationFreq - targetFrequency) < 0.001
        ); // Account for floating point precision
      });

      if (
        typeof window !== "undefined" &&
        window.location.hostname === "localhost"
      ) {
        console.log("Filtered reference stations:", filteredStations.length);
      }

      currentRows = filteredStations;
      await applyTableData(referenceTable, currentRows);

      // Update the frequency display in the reference table header
      updateFrequencyDisplay();
    } catch (err) {
      console.error("Error updating reference list for frequency:", frequency, err);

      // Show error in table
      currentRows = [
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
      ];
      await applyTableData(referenceTable, currentRows);
    }
  }

  // update the frequency display
  export function updateFrequencyDisplay() {
    try {
      const frequencyDisplayElement = document.querySelector(
        ".reference-container .frequency-display"
      );

      // Log in development mode only
      if (
        typeof window !== "undefined" &&
        window.location.hostname === "localhost"
      ) {
        console.log("Updating frequency display with:", selectedFrequency);
      }

      if (frequencyDisplayElement) {
        frequencyDisplayElement.textContent = selectedFrequency
          ? selectedFrequency + " kHz"
          : "Select a frequency";
      }
    } catch (err) {
      console.error("Error updating frequency display:", err);
    }
  }

  function handleLogStation(stationData) {
    console.log("Logging station:", stationData);
    selectedStationData = stationData;
    onLogStation?.(stationData);
  }

  function logStationFromContextMenu(data) {
    if (data && data.station) {
      handleLogStation(data);
    }
  }

  function clearContextMenu() {
    contextMenu = null;
    if (contextMenuRowElement) {
      contextMenuRowElement.classList.remove("context-menu-row");
      contextMenuRowElement = null;
    }
  }

  function openContextMenu(event, row) {
    event.preventDefault();
    if (!row) return;
    if (contextMenuRowElement) {
      contextMenuRowElement.classList.remove("context-menu-row");
    }
    contextMenuRowElement = row.getElement?.() || null;
    contextMenuRowElement?.classList.add("context-menu-row");
    const width = 140;
    const height = 46;
    const x = Math.min(
      Math.max(4, event.clientX),
      Math.max(4, window.innerWidth - width - 4)
    );
    const y = Math.min(
      Math.max(4, event.clientY),
      Math.max(4, window.innerHeight - height - 4)
    );
    contextMenu = { x, y, data: row.getData() };
  }

  function handleContextMenuPointerDown(event) {
    if (!contextMenu) return;
    if (contextMenuEl && contextMenuEl.contains(event.target)) return;
    clearContextMenu();
  }

  function handleContextMenuKeydown(event) {
    if (event.key === "Escape" && contextMenu) {
      event.preventDefault();
      clearContextMenu();
    }
  }

  function contextMenuAction(action) {
    if (!contextMenu) return;
    const data = contextMenu.data;
    clearContextMenu();
    action(data);
  }

  onMount(async () => {
    try {
      await loadStationSource();
      const [layout, mode] = await Promise.all([
        GetReferenceListLayout(),
        loadReferenceListMode(),
      ]);
      if (destroyed) return;

      savedColumns = Array.isArray(layout?.columns)
        ? layout.columns.map((column) => ({
            field: String(column?.field || "").trim(),
            width: Math.max(0, Math.round(Number(column?.width) || 0)),
          }))
        : [];
      savedSorters = normalizeSorters(layout?.sorters);
      desiredMode = normalizeReferenceListMode(mode);
      modeReady = true;
      await requestReconcile();
      while (reconciling) await reconciling;
      if (destroyed) return;
      if (selectedFrequency !== null) {
        await updateReferenceListForFrequency(selectedFrequency);
      } else {
        updateFrequencyDisplay();
      }
    } catch (err) {
      console.error("Error initializing reference table:", err);
      error = "Error initializing reference table: " + (err?.message || err);
      referenceTableInitialized = false;
    }
  });

  onDestroy(() => {
    destroyed = true;
    tableGeneration++;
    clearContextMenu();
    // Clear any pending timeouts
    if (frequencyUpdateTimeout) {
      clearTimeout(frequencyUpdateTimeout);
      frequencyUpdateTimeout = null;
    }

    if (referenceTable) {
      try {
        referenceTable.destroy();
      } catch (err) {
        console.error("Error destroying reference table:", err);
      }
      referenceTable = null;
    }
    referenceTableInitialized = false;
  });
</script>

<svelte:window
  onkeydown={handleContextMenuKeydown}
  onpointerdown={handleContextMenuPointerDown}
/>

<div class="reference-container">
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
        <input type="radio" bind:group={$stationSource} value="fcc" />
        FCC Data
      </label>
      <label>
        <input type="radio" bind:group={$stationSource} value="ised" />
        ISED Data
      </label>
      <label>
        <input type="radio" bind:group={$stationSource} value="hybrid" />
        Hybrid List
      </label>
    </div>
  </div>
  <div id="reference-table" class="reference-table">
    {#if !referenceTableInitialized}
      <div class="loading">
        <div>Loading reference data...</div>
        <div class="loading-details">{error || "Initializing reference table"}</div>
      </div>
    {/if}
  </div>
</div>

{#if contextMenu}
  <div
    class="context-menu"
    bind:this={contextMenuEl}
    role="menu"
    aria-label="Station actions"
    style={`left: ${contextMenu.x}px; top: ${contextMenu.y}px;`}
  >
    <button
      type="button"
      class="context-menu-item"
      role="menuitem"
      onclick={() => contextMenuAction(logStationFromContextMenu)}
    >
      Log Station
    </button>
  </div>
{/if}

<style>
  .reference-container {
    background: var(--bg-alt);
    padding: 0px;
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid var(--accent);
    flex: 1 1 0;
    display: flex;
    flex-direction: column;
    /* Shares the window's spare height equally with the logging list. */
    min-height: 120px;
  }

  .reference-container .table-header {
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

  .reference-container .table-header h3 {
    color: var(--fg);
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
  }

  :global(html.theme-dark) .reference-container .table-header h3 {
    color: #fff;
    font-weight: 700;
  }

  .frequency-display {
    color: var(--success);
    font-weight: bold;
  }

  .reference-table {
    flex: 1 1 0;
    min-height: 0;
    overflow: hidden;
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

  :global(#reference-table) {
    background: transparent;
    border: none;
    border-radius: 6px;
    height: 100%;
  }

  :global(#reference-table .tabulator) {
    background: transparent;
    border: none;
    font-size: 0.8rem;
  }

  :global(.tabulator-row.context-menu-row) {
    outline: 1px solid var(--accent) !important;
    outline-offset: -1px;
  }

  .context-menu {
    position: fixed;
    z-index: 10060;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 120px;
    padding: 4px;
    box-sizing: border-box;
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-shadow: 0 8px 18px rgba(0, 0, 0, 0.45);
  }

  .context-menu-item {
    padding: 6px 10px !important;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--fg);
    font-size: 0.85rem;
    font-weight: 400;
    text-align: left;
    line-height: 1.2;
  }

  .context-menu-item:hover:not(:disabled) {
    background: var(--bg-hover);
  }
</style>
