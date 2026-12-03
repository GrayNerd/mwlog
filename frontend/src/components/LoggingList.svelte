<script>
  import { onMount, tick } from "svelte";
  import { GetAllLoggings } from "../../bindings/mwlog/app.js";
  import { TabulatorFull as Tabulator } from "tabulator-tables";
  import { distanceUnit, formatDistance, formatCoordinate, formatBearing } from "../units.js";
  import { timeZone, toZone } from "../timezone.js";
  import { dateFormat, formatDate } from "../dateformat.js";

  // Props
  export let formData;
  let localTableInitialized = false;
  let tableInitialized = false;
  export let selectedFrequency;

  // Expose the table instance so parent component can access it
  let table;
  let loading = false;
  let error = null;
  let pendingDelete = null;
  let cancelDeleteButton;

  // Re-render formatted cells when the display unit, time zone, or date
  // format changes.
  $: if (
    localTableInitialized &&
    table &&
    $distanceUnit &&
    $timeZone &&
    $dateFormat
  ) {
    table.redraw(true);
  }

  // Function to refresh the table - to be called by parent

  // Function to refresh the table - to be called by parent

  function showEmptyTableState() {
    if (!table || !localTableInitialized) {
      console.warn("⚠️ Cannot show empty table state - table not initialized");
      return;
    }

    try {
      console.log("Showing empty table state");

      let notesMessage = "Add your first logging using the form below!";

      if (formData.callSign && formData.callSign.trim() !== "") {
        notesMessage = `No previous loggings for callsign: ${formData.callSign.toUpperCase()}`;
      } else if (formData.frequency && formData.frequency.trim() !== "") {
        notesMessage = `No previous loggings for frequency: ${formData.frequency} kHz`;
      }

      const emptyData = [
        {
          callSign: "No loggings found",
          frequency: "",
          city: "",
          state: "",
          country: "",
          dateHeard: "",
          timeHeard: "",
          latitude: "",
          longitude: "",
          distance: "",
          bearing: "",
          sunrise: "",
          sunset: "",
          notes: notesMessage,
        },
      ];

      table.setData(emptyData);

      console.log("✅ Empty table state shown");
    } catch (err) {
      console.error("❌ Error showing empty table state:", err);
    }
  }

  function enableActionsColumn() {
    if (!table || !localTableInitialized) return;

    try {
      console.log("🔧 Enabling Actions column...");

      const actionsColumn = table.getColumn("actions");
      if (actionsColumn) {
        actionsColumn.updateDefinition({
          formatter: function (cell, formatterParams, onRendered) {
            const data = cell.getRow().getData();
            if (
              data.callSign === "No loggings found" ||
              data.callSign === "No loggings yet"
            ) {
              return '<div style="color: var(--fg-dim); font-style: italic;">N/A</div>';
            }
            return '<button class="edit-btn">Edit</button><button class="delete-btn">Delete</button>';
          },
          cellClick: function (e, cell) {
            const row = cell.getRow();
            const data = row.getData();

            if (
              data.callSign === "No loggings found" ||
              data.callSign === "No loggings yet"
            ) {
              return;
            }

            if (e.target.classList?.contains("delete-btn")) {
              requestDelete(data.id, data);
            } else if (e.target.classList?.contains("edit-btn")) {
              dispatch("editLogging", data);
            }
          },
        });

        console.log("✅ Actions column enabled");
      }
    } catch (err) {
      console.error("❌ Error enabling Actions column:", err);
    }
  }

  // Function to initialize the table
  async function initTable() {
    try {
      console.log("Initializing logging list table...");

      const tableElement = document.getElementById("logging-table");
      if (!tableElement) {
        console.error("Table element #logging-table not found in DOM");
        throw new Error("Table element #logging-table not found in DOM");
      }

      console.log("Table element found, initializing Tabulator...");

      table = new Tabulator("#logging-table", {
        data: [],
        layout: "fitColumns",
        responsiveLayout: "hide",
        rowHeight: 35,
        height: "100%",
        columnDefaults: {
          resizable: false,
        },
        columns: [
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
          {
            title: "Actions",
            field: "actions",
            width: 120,
            minWidth: 120,
            maxWidth: 120,
            resizable: false,
            headerHozAlign: "center",
            hozAlign: "center",
            headerSort: false,
            formatter: function (cell, formatterParams, onRendered) {
              const data = cell.getRow().getData();
              if (
                data.callSign === "No loggings found" ||
                data.callSign === "No loggings yet"
              ) {
                return '<div style="color: var(--fg-dim); font-style: italic;">N/A</div>';
              }
              return (
                '<button class="edit-btn" data-id="' +
                data.id +
                '">Edit</button><button class="delete-btn" data-id="' +
                data.id +
                '">Delete</button>'
              );
            },
            cellClick: (e, cell) => {
              e.stopPropagation();

              const row = cell.getRow();
              const data = row.getData();

              if (
                data.callSign === "No loggings found" ||
                data.callSign === "No loggings yet"
              ) {
                return;
              }
              if (
                e.target instanceof HTMLElement &&
                e.target.classList.contains("delete-btn")
              ) {
                e.stopImmediatePropagation();
                const id = parseInt(e.target.getAttribute("data-id"));
                requestDelete(id, data);
              } else if (
                e.target instanceof HTMLElement &&
                e.target.classList.contains("edit-btn")
              ) {
                e.stopImmediatePropagation();
                dispatch("editLogging", data);
              }
            },
          },
        ],
      });

      table.on("tableBuilt", function () {
        console.log("✅ Table built successfully");
        localTableInitialized = true;
        tableInitialized = true;

        // Dispatch event to parent that table is ready
        dispatch("tableInitialized", { tableInitialized: true });
        dispatch("tableRef", { tableRef: table });

        setTimeout(() => {
          table.redraw(true);
        }, 100);
      });
    } catch (err) {
      console.error("❌ Error initializing table:", err);
      error = "Error initializing table: " + (err.message || "Unknown error");
    }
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

      // Apply any current filters
      let filteredData = [...loggings];
      if (formData.callSign && formData.callSign.trim() !== "") {
        const callSignUpper = formData.callSign.toUpperCase().trim();
        filteredData = loggings.filter(
          (log) => log.callSign.toUpperCase() === callSignUpper
        );
        console.log(
          `🔍 Filtered to ${filteredData.length} loggings for callsign: ${callSignUpper}`
        );
      } else if (
        selectedFrequency ||
        (formData.frequency && formData.frequency.trim() !== "")
      ) {
        // Use selectedFrequency if available, otherwise use formData.frequency
        const freq =
          selectedFrequency !== null && selectedFrequency !== undefined
            ? selectedFrequency
            : parseFloat(formData.frequency);
        if (freq) {
          filteredData = loggings.filter(
            (log) => parseFloat(log.frequency) === parseFloat(freq)
          );
          console.log(
            `🔍 Filtered to ${filteredData.length} loggings for frequency: ${freq} kHz`
          );
        }
      }

      // Sort the data by date (newest first) then by time (newest first)
      filteredData = filteredData.sort((a, b) => {
        const dateCompare = b.dateHeard.localeCompare(a.dateHeard);
        if (dateCompare !== 0) return dateCompare;
        return b.timeHeard.localeCompare(a.timeHeard);
      });

      console.log("📊 Setting data to table...");
      table.setData(filteredData);

      if (filteredData.length === 0) {
        console.log("lö No data found, showing empty state");
        showEmptyTableState();
      } else {
        console.log(`✅ Table updated with ${filteredData.length} records`);
        enableActionsColumn();
      }

      setTimeout(() => {
        table.redraw(true);
      }, 50);
    } catch (err) {
      console.error("❌ Error loading loggings:", err);
      error = "Error loading loggings: " + (err.message || "Unknown error");

      // Show error in table if possible
      if (table && localTableInitialized) {
        table.setData([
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
        ]);
        enableActionsColumn();
      }
    }
  }

  // Function to refresh the table data - to be called by parent
  async function refreshTable(allLoggings) {
    try {
      if (!table || !localTableInitialized) {
        console.warn("⚠️ Table not ready, skipping refresh");
        return;
      }

      console.log("🔄 Refreshing table data...");

      // Apply filtering based on current form data
      let filteredData = [...allLoggings];

      // IMPORTANT: Check if formData exists and has callsign/frequency
      if (formData && formData.callSign && formData.callSign.trim() !== "") {
        const callSignUpper = formData.callSign.toUpperCase().trim();
        filteredData = allLoggings.filter(
          (log) => log.callSign.toUpperCase() === callSignUpper
        );
        console.log(
          `🔍 Filtered to ${filteredData.length} loggings for callsign: ${callSignUpper}`
        );
      } else if (
        selectedFrequency !== null &&
        selectedFrequency !== undefined
      ) {
        // Use selectedFrequency if it's explicitly set
        const freq = selectedFrequency;
        if (freq) {
          filteredData = allLoggings.filter(
            (log) => parseFloat(log.frequency) === parseFloat(freq)
          );
          console.log(
            `🔍 Filtered to ${filteredData.length} loggings for frequency: ${freq} kHz`
          );
        }
      } else if (
        formData &&
        formData.frequency &&
        formData.frequency.trim() !== ""
      ) {
        // Fallback to formData.frequency if selectedFrequency is not set
        const freq = parseFloat(formData.frequency);
        if (!isNaN(freq)) {
          filteredData = allLoggings.filter(
            (log) => parseFloat(log.frequency) === freq
          );
          console.log(
            `🔍 Filtered to ${filteredData.length} loggings for frequency: ${freq} kHz`
          );
        }
      } else {
        // No filters - show all loggings
        console.log("📋 Showing all loggings (no filters applied)");
      }

      // Sort the data by date (newest first) then by time (newest first)
      filteredData = filteredData.sort((a, b) => {
        const dateCompare = b.dateHeard.localeCompare(a.dateHeard);
        if (dateCompare !== 0) return dateCompare;
        return b.timeHeard.localeCompare(a.timeHeard);
      });

      table.clearData();
      table.setData(filteredData);

      if (filteredData.length === 0) {
        console.log("No data after filtering, showing empty state");
        showEmptyTableState();
      } else {
        console.log(`✅ Table refreshed with ${filteredData.length} records`);
        enableActionsColumn();
      }

      setTimeout(() => {
        table.redraw(true);
      }, 50);
    } catch (err) {
      console.error("❌ Error refreshing table:", err);
      error = "Error refreshing table: " + (err.message || "Unknown error");
    }
  }

  // Expose the refreshTable function to parent component
  export { refreshTable };

  // Dispatch custom events to parent
  import { createEventDispatcher } from "svelte";
  const dispatch = createEventDispatcher();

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
    dispatch("deleteLogging", { id: pendingDelete.id });
    pendingDelete = null;
  }

  function handleDeleteKeydown(event) {
    if (pendingDelete && event.key === "Escape") {
      event.preventDefault();
      cancelDelete();
    }
  }

  onMount(async () => {
    initTable();

    // Load the loggings data after a short delay to ensure table is ready
    setTimeout(async () => {
      await loadLoggings();
    }, 200);
  });
</script>

<svelte:window on:keydown={handleDeleteKeydown} />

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
        <div class="loading-details">Initializing table</div>
      </div>
    {/if}
  </div>
</div>

{#if pendingDelete}
  <div class="dialog-backdrop">
    <div
      class="dialog"
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-dialog-title"
      aria-describedby="delete-dialog-detail"
    >
      <h2 id="delete-dialog-title">Delete logging?</h2>
      <p id="delete-dialog-detail" class="dialog-detail">
        {pendingDelete.detail || "This logging will be removed."}
      </p>
      <p class="dialog-warning">This cannot be undone.</p>
      <div class="dialog-buttons">
        <button
          type="button"
          class="dialog-cancel"
          bind:this={cancelDeleteButton}
          on:click={cancelDelete}
        >
          Cancel
        </button>
        <button type="button" class="dialog-delete" on:click={confirmDelete}>
          Delete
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
    flex: 1 1 auto;
    min-height: 200px;
    height: 200px;
  }

  .table-header {
    padding: 10px 15px;
    background: var(--bg-header);
    border-bottom: 1px solid var(--accent);
  }

  .table-header h3 {
    color: var(--accent);
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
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
    font-size: 14px;
  }

  :global(.tabulator .tabulator-tableholder) {
    padding: 0 !important;
  }

  :global(.tabulator-header) {
    background: var(--bg-header) !important;
    color: var(--accent);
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

  /* Action buttons styling */
  :global(.edit-btn),
  :global(.delete-btn) {
    padding: 4px 8px !important;
    margin: 0 2px !important;
    font-size: 11px !important;
    border-radius: 3px !important;
    border: none;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    line-height: 1 !important;
    height: 22px !important;
  }

  :global(.edit-btn) {
    background: #2196f3;
    color: white;
  }

  :global(.edit-btn:hover) {
    background: #1976d2;
  }

  :global(.edit-btn:disabled),
  :global(.delete-btn:disabled) {
    background: #666 !important;
    cursor: not-allowed;
    opacity: 0.5;
  }

  :global(.delete-btn) {
    background: var(--danger);
    color: white;
  }

  :global(.delete-btn:hover) {
    background: var(--danger-dark);
  }

  /* Remove extra padding from action column cells */
  :global(.tabulator-cell[title="Actions"]) {
    padding: 2px 4px !important;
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

  .dialog-buttons button {
    padding: 8px 16px;
    border: 1px solid transparent;
    border-radius: 4px;
    cursor: pointer;
    color: var(--fg);
    font-weight: bold;
  }

  .dialog-cancel {
    background: var(--bg-hover);
    border-color: var(--border-strong) !important;
  }

  .dialog-cancel:hover {
    background: var(--bg-header);
  }

  .dialog-delete {
    background: var(--danger);
    color: white;
  }

  .dialog-delete:hover {
    background: var(--danger-dark);
  }
</style>
