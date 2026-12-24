<script>
  import { onMount, onDestroy, tick } from "svelte";
  import {
    GetAllLoggings,
    GetLoggingListLayout,
    SaveLoggingListLayout,
  } from "../../bindings/mwlog/app.js";
  import { TabulatorFull as Tabulator } from "tabulator-tables";
  import { distanceUnit, formatDistance, formatCoordinate, formatBearing } from "../units.js";
  import { timeZone, toZone } from "../timezone.js";
  import { dateFormat, formatDate } from "../dateformat.js";
  import {
    normalizeSorters,
    captureSorters,
    sortersEqual,
    applyTableSorters,
  } from "../tablesort.js";
  import {
    loggingListMode,
    loadLoggingListMode,
    normalizeLoggingListMode,
    LOGGING_LIST_DYNAMIC,
    LOGGING_LIST_PERSISTENT,
  } from "../logginglist.js";

  // Props
  let {
    formData,
    selectedFrequency,
    onTableInitialized,
    onTableRef,
    onEditLogging,
    onDeleteLogging,
  } = $props();
  let localTableInitialized = $state(false);

  // Expose the table instance so parent component can access it
  let table = $state.raw();
  let error = $state(null);
  let pendingDelete = $state(null);
  let cancelDeleteButton = $state();
  let contextMenu = $state(null);
  let contextMenuEl = $state();
  let contextMenuRowElement = null;

  // The column definitions used in Dynamic mode. Persistent mode clones these
  // and replaces the flexible widths with explicit, resizable widths.
  const baseColumns = [
    {
      title: "Date",
      field: "dateHeard",
      width: 100,
      minWidth: 100,
      maxWidth: 100,
      headerHozAlign: "center",
      hozAlign: "center",
      formatter: function (cell) {
        const row = cell.getRow().getData();
        return formatDate(
          toZone(row.dateHeard, row.timeHeard, $timeZone).date,
          $dateFormat
        );
      },
    },
    {
      title: "Time",
      field: "timeHeard",
      width: 80,
      minWidth: 80,
      maxWidth: 80,
      headerHozAlign: "center",
      hozAlign: "center",
      formatter: function (cell) {
        const row = cell.getRow().getData();
        return toZone(row.dateHeard, row.timeHeard, $timeZone).time;
      },
    },
    {
      title: "Freq",
      field: "frequency",
      width: 80,
      minWidth: 80,
      maxWidth: 80,
      headerHozAlign: "center",
      hozAlign: "right",
    },
    {
      title: "Callsign",
      field: "callSign",
      widthGrow: 1,
      minWidth: 90,
      maxWidth: 120,
      headerHozAlign: "center",
      hozAlign: "left",
    },
    {
      title: "City",
      field: "city",
      widthGrow: 1,
      minWidth: 120,
      maxWidth: 200,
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
      widthGrow: 1,
      minWidth: 120,
      maxWidth: 150,
      headerHozAlign: "center",
      hozAlign: "left",
    },
    {
      title: "Power",
      field: "power",
      widthGrow: 1,
      minWidth: 70,
      maxWidth: 100,
      headerHozAlign: "center",
      hozAlign: "right",
    },
    {
      title: "Latitude",
      field: "latitude",
      width: 100,
      minWidth: 100,
      maxWidth: 100,
      headerHozAlign: "center",
      hozAlign: "center",
      visible: false,
      formatter: function (cell) {
        return formatCoordinate(cell.getValue());
      },
    },
    {
      title: "Longitude",
      field: "longitude",
      width: 100,
      minWidth: 100,
      maxWidth: 100,
      headerHozAlign: "center",
      hozAlign: "center",
      visible: false,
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
      width: 80,
      minWidth: 80,
      maxWidth: 80,
      headerHozAlign: "center",
      hozAlign: "center",
      visible: false,
      formatter: function (cell) {
        return formatBearing(cell.getValue());
      },
    },
    {
      title: "Sunrise",
      field: "sunrise",
      width: 80,
      minWidth: 80,
      maxWidth: 80,
      headerHozAlign: "center",
      hozAlign: "center",
      visible: false,
    },
    {
      title: "Sunset",
      field: "sunset",
      width: 80,
      minWidth: 80,
      maxWidth: 80,
      headerHozAlign: "center",
      hozAlign: "center",
      visible: false,
    },
    {
      title: "Notes",
      field: "notes",
      widthGrow: 1,
      minWidth: 100,
      headerHozAlign: "center",
      hozAlign: "left",
      headerSort: false,
    },
  ];
  const baseColumnByField = new Map(baseColumns.map((column) => [column.field, column]));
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
  let currentData = null;
  let saveChain = Promise.resolve();

  // Re-render formatted cells when the display unit, time zone, or date
  // format changes.
  $effect(() => {
    if (
      localTableInitialized &&
      table &&
      $distanceUnit &&
      $timeZone &&
      $dateFormat
    ) {
      table.redraw(true);
    }
  });

  // Follow Settings changes to the logging list mode without a restart.
  $effect(() => {
    const next = normalizeLoggingListMode($loggingListMode);
    if (!modeReady || destroyed || next === desiredMode) return;
    desiredMode = next;
    requestReconcile();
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
    const persistent = mode === LOGGING_LIST_PERSISTENT;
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
      definition.resizable = true;
      // A saved Persistent width should not be capped by Dynamic's maxWidth.
      delete definition.maxWidth;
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
        await SaveLoggingListLayout({
          columns: snapshot,
          sorters: sorterSnapshot,
        });
      } catch (err) {
        console.error("Could not save logging list layout:", err);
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
      table !== tabulator ||
      desiredMode !== LOGGING_LIST_PERSISTENT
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
        console.error("Could not switch logging list mode:", err);
        error = "Error switching logging list mode: " + (err?.message || err);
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
    while (!destroyed && modeReady && desiredMode && appliedMode !== desiredMode) {
      const next = desiredMode;
      let fallbackWidths = null;

      if (appliedMode === LOGGING_LIST_PERSISTENT && table) {
        // Leaving Persistent mode keeps the field order and records the
        // current Persistent widths for a later return to Persistent mode.
        const layout = captureLayout(table);
        persistColumns(layout.columns);
      } else if (
        appliedMode === LOGGING_LIST_DYNAMIC &&
        next === LOGGING_LIST_PERSISTENT &&
        table
      ) {
        // Starting Persistent mode from Dynamic keeps the current widths as
        // the initial widths for columns without a saved Persistent width.
        fallbackWidths = captureWidths(table);
      }

      const built = await buildTable(next, fallbackWidths);
      if (!built) break;

      appliedMode = next;
      if (next === LOGGING_LIST_PERSISTENT) {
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
    if (table) {
      try {
        table.destroy();
      } catch (err) {
        console.error("Error destroying previous logging table:", err);
      }
      table = null;
    }
    localTableInitialized = false;

    const tableElement = document.getElementById("logging-table");
    if (!tableElement) {
      throw new Error("Table element #logging-table not found in DOM");
    }

    const persistent = mode === LOGGING_LIST_PERSISTENT;
    const tabulator = new Tabulator("#logging-table", {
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
    tabulator.on("dataSorted", () => {
      if (restoringSort || destroyed || table !== tabulator) return;
      persistSorters(captureSorters(tabulator));
    });
    tabulator.on("rowContext", (event, row) => {
      openContextMenu(event, row);
    });
    tabulator.on("rowDblClick", (event, row) => {
      const data = row.getData();
      if (data && data.id !== undefined && data.id !== null) {
        onEditLogging?.(data);
      }
    });

    await new Promise((resolve) => tabulator.on("tableBuilt", resolve));

    if (destroyed || generation !== tableGeneration) {
      try {
        tabulator.destroy();
      } catch (err) {
        console.error("Error discarding stale logging table:", err);
      }
      return null;
    }

    table = tabulator;
    localTableInitialized = true;
    onTableInitialized?.({ tableInitialized: true });
    onTableRef?.({ tableRef: tabulator });

    applyTableSorters(tabulator, savedSorters);
    if (currentData !== null) {
      await applyTableData(tabulator, currentData);
    }
    restoringSort = false;

    setTimeout(() => {
      if (!destroyed && table === tabulator) {
        tabulator.redraw(true);
      }
    }, 100);
    return tabulator;
  }

  async function applyTableData(tabulator, rows) {
    if (!tabulator || destroyed) return;
    try {
      await tabulator.setData(rows);
      if (!destroyed && table === tabulator) {
        tabulator.redraw(true);
      }
    } catch (err) {
      console.error("Error applying data to logging table:", err);
      error = "Error loading loggings: " + (err?.message || err);
    }
  }

  // Apply the current form filters and sort newest first.
  function prepareRows(allLoggings) {
    let filteredData = [...(allLoggings || [])];

    if (formData?.callSign && formData.callSign.trim() !== "") {
      const callSignUpper = formData.callSign.toUpperCase().trim();
      filteredData = filteredData.filter(
        (log) => log.callSign.toUpperCase() === callSignUpper
      );
      console.log(
        `🔍 Filtered to ${filteredData.length} loggings for callsign: ${callSignUpper}`
      );
    } else if (
      selectedFrequency !== null &&
      selectedFrequency !== undefined
    ) {
      const freq = selectedFrequency;
      if (freq) {
        filteredData = filteredData.filter(
          (log) => parseFloat(log.frequency) === parseFloat(freq)
        );
        console.log(
          `🔍 Filtered to ${filteredData.length} loggings for frequency: ${freq} kHz`
        );
      }
    } else if (formData?.frequency && formData.frequency.trim() !== "") {
      const freq = parseFloat(formData.frequency);
      if (!isNaN(freq)) {
        filteredData = filteredData.filter(
          (log) => parseFloat(log.frequency) === freq
        );
        console.log(
          `🔍 Filtered to ${filteredData.length} loggings for frequency: ${freq} kHz`
        );
      }
    } else {
      console.log("📋 Showing all loggings (no filters applied)");
    }

    return filteredData.sort((a, b) => {
      const dateCompare = b.dateHeard.localeCompare(a.dateHeard);
      if (dateCompare !== 0) return dateCompare;
      return b.timeHeard.localeCompare(a.timeHeard);
    });
  }

  // Function to load and display all loggings
  async function loadLoggings() {
    try {
      if (!table || !localTableInitialized) {
        console.warn("⚠️ Table not initialized yet, skipping data load");
        return;
      }

      console.log("📡 Fetching all loggings from backend...");
      const loggings = await GetAllLoggings();
      console.log(`📦 Received ${loggings.length} loggings from backend`);
      currentData = prepareRows(loggings);
      await applyTableData(table, currentData);
    } catch (err) {
      console.error("❌ Error loading loggings:", err);
      error = "Error loading loggings: " + (err.message || "Unknown error");
      currentData = [
        {
          callSign: "Error loading data",
          frequency: "",
          city: "",
          state: "",
          country: "",
          dateHeard: "",
          timeHeard: "",
          notes: err.message || "Unknown error occurred",
        },
      ];
      if (table && localTableInitialized) {
        await applyTableData(table, currentData);
      }
    }
  }

  // Function to refresh the table data - to be called by parent
  async function refreshTable(allLoggings) {
    try {
      console.log("🔄 Refreshing table data...");
      const rows = prepareRows(allLoggings);
      currentData = rows;
      if (!table || !localTableInitialized) {
        console.warn("⚠️ Table not ready, refresh will apply once built");
        return;
      }
      await applyTableData(table, rows);
      console.log(`✅ Table refreshed with ${rows.length} records`);
    } catch (err) {
      console.error("❌ Error refreshing table:", err);
      error = "Error refreshing table: " + (err.message || "Unknown error");
    }
  }

  // Expose the refreshTable function to parent component
  export { refreshTable };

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
    const height = 78;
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

  function contextMenuAction(action) {
    if (!contextMenu) return;
    const data = contextMenu.data;
    clearContextMenu();
    action(data);
  }

  function describeLogging(data) {
    const parts = [];
    if (data?.callSign) parts.push(String(data.callSign).toUpperCase());
    if (data?.frequency) parts.push(`${data.frequency} kHz`);
    if (data?.dateHeard) parts.push(data.dateHeard);
    if (data?.timeHeard) parts.push(data.timeHeard);
    return parts.join(" · ");
  }

  async function requestDelete(id, data) {
    if (id === null || id === undefined || Number.isNaN(id)) return;
    pendingDelete = { id, detail: describeLogging(data) };
    await tick();
    cancelDeleteButton?.focus();
  }

  function cancelDelete() {
    pendingDelete = null;
  }

  function confirmDelete() {
    if (!pendingDelete) return;
    onDeleteLogging?.(pendingDelete.id);
    pendingDelete = null;
  }

  function handleDeleteKeydown(event) {
    if (event.key === "Escape" && contextMenu) {
      event.preventDefault();
      clearContextMenu();
      return;
    }
    if (pendingDelete && event.key === "Escape") {
      event.preventDefault();
      cancelDelete();
    }
  }

  onMount(async () => {
    try {
      const [layout, mode] = await Promise.all([
        GetLoggingListLayout(),
        loadLoggingListMode(),
      ]);
      if (destroyed) return;

      savedColumns = Array.isArray(layout?.columns)
        ? layout.columns.map((column) => ({
            field: String(column?.field || "").trim(),
            width: Math.max(0, Math.round(Number(column?.width) || 0)),
          }))
        : [];
      savedSorters = normalizeSorters(layout?.sorters);
      desiredMode = normalizeLoggingListMode(mode);
      modeReady = true;
      await requestReconcile();
      while (reconciling) await reconciling;
      if (destroyed) return;
      if (currentData === null) {
        await loadLoggings();
      }
    } catch (err) {
      console.error("❌ Error initializing logging list:", err);
      error = "Error initializing table: " + (err.message || "Unknown error");
    }
  });

  onDestroy(() => {
    destroyed = true;
    tableGeneration++;
    clearContextMenu();
    if (table) {
      try {
        table.destroy();
      } catch (err) {
        console.error("Error destroying logging table:", err);
      }
      table = null;
    }
    localTableInitialized = false;
  });
</script>

<svelte:window
  onkeydown={handleDeleteKeydown}
  onpointerdown={handleContextMenuPointerDown}
/>

<div class="logging-list">
  <div class="table-header">
    <h3>
      {#if formData.callSign && formData.callSign.trim() !== ""}
        Loggings for: <span class="callsign-filter"
          >{formData.callSign.toUpperCase()}</span
        >
      {:else if formData.frequency && formData.frequency.trim() !== ""}
        Loggings for: <span class="frequency-display"
          >{formData.frequency} kHz</span
        >
      {:else}
        All Loggings
      {/if}
    </h3>
  </div>
  <div id="logging-table" class="logging-table">
    {#if !localTableInitialized}
      <div class="loading">
        <div>Loading logging data...</div>
        <div class="loading-details">{error || "Initializing table"}</div>
      </div>
    {/if}
  </div>
</div>

{#if contextMenu}
  <div
    class="context-menu"
    bind:this={contextMenuEl}
    role="menu"
    aria-label="Logging actions"
    style={`left: ${contextMenu.x}px; top: ${contextMenu.y}px;`}
  >
    <button
      type="button"
      class="context-menu-item"
      role="menuitem"
      onclick={() =>
        contextMenuAction((data) => {
          onEditLogging?.(data);
        })}
    >
      Edit
    </button>
    <button
      type="button"
      class="context-menu-item"
      role="menuitem"
      onclick={() =>
        contextMenuAction((data) => {
          requestDelete(data.id, data);
        })}
    >
      Delete
    </button>
  </div>
{/if}

{#if pendingDelete}
  <div class="dialog-backdrop">
    <div
      class="dialog"
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-dialog-title"
      aria-describedby="delete-dialog-detail"
    >
      <h2 id="delete-dialog-title">Warning</h2>
      <p id="delete-dialog-detail" class="dialog-detail">
        This action is not reversible. The logging will be permanently deleted
        from the database.
      </p>
      {#if pendingDelete.detail}
        <p class="dialog-record">{pendingDelete.detail}</p>
      {/if}
      <p class="dialog-warning">Do you want to continue?</p>
      <div class="dialog-buttons">
        <button
          type="button"
          class="dialog-cancel"
          bind:this={cancelDeleteButton}
          onclick={cancelDelete}
        >
          No
        </button>
        <button type="button" class="dialog-delete" onclick={confirmDelete}>
          Yes
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .logging-list {
    background: var(--bg-alt);
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid var(--accent);
    /* Shares the window's spare height equally with the reference list. */
    flex: 1 1 0;
    min-height: 120px;
    display: flex;
    flex-direction: column;
  }

  .table-header {
    padding: 10px 15px;
    background: var(--bg-header);
    border-bottom: 1px solid var(--accent);
  }

  .table-header h3 {
    color: var(--fg);
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
  }

  :global(html.theme-dark) .table-header h3 {
    color: #fff;
    font-weight: 700;
  }

  .callsign-filter {
    color: var(--success);
    font-weight: bold;
  }

  .frequency-display {
    color: var(--success);
    font-weight: bold;
  }

  .logging-table {
    padding: 0;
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

  /* Tabulator styling */
  :global(#logging-table) {
    background: transparent;
    border: none;
    border-radius: 6px;
    height: 100%;
  }

  :global(.tabulator) {
    background: transparent;
    border: none;
    font-size: 0.8rem;
  }

  :global(.tabulator .tabulator-tableholder) {
    padding: 0 !important;
  }

  :global(.tabulator-header) {
    background: var(--bg-header) !important;
    color: var(--fg);
    border: none;
    font-weight: 600;
    padding: 0 !important;
  }

  :global(.tabulator-col) {
    border-right: 1px solid var(--border);
    background: var(--bg-header) !important;
    padding: 0 !important;
  }

  :global(.tabulator-row) {
    background: var(--bg-alt);
    color: var(--fg);
    border-bottom: 1px solid var(--border);
    padding: 0 !important;
    height: 25px !important;
  }

  :global(.tabulator-row:hover) {
    background: var(--bg-panel) !important;
  }

  :global(.tabulator-row.tabulator-row-even) {
    background: var(--bg-hover);
  }

  :global(.tabulator-cell) {
    border-right: 1px solid var(--border);
    padding: 2px 8px !important;
    line-height: 1.2 !important;
    vertical-align: middle !important;
  }

  /* Ensure first column has no left padding and last column has no right padding */
  :global(.tabulator-col:first-child),
  :global(.tabulator-cell:first-child) {
    border-left: none !important;
    padding-left: 8px !important;
  }

  :global(.tabulator-col:last-child),
  :global(.tabulator-cell:last-child) {
    border-right: none !important;
    padding-right: 8px !important;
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

  /* In-app delete confirmation, matching the Settings dialog styling. */
  .dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 100;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(0, 0, 0, 0.55);
  }

  .dialog {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 340px;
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

  .dialog p {
    margin: 0;
  }

  .dialog-detail {
    color: var(--fg-muted);
    font-size: 0.9rem;
    overflow-wrap: anywhere;
  }

  .dialog-record {
    color: var(--fg);
    font-size: 0.85rem;
    font-weight: bold;
    overflow-wrap: anywhere;
  }

  .dialog-warning {
    color: var(--danger);
    font-size: 0.85rem;
  }

  .dialog-buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

</style>
