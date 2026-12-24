<script>
  import { onMount, onDestroy, tick } from "svelte";
  import { Events } from "@wailsio/runtime";
  import {
    DeleteLogging,
    EditLoggingInMainWindow,
    GetAllLoggings,
    GenerateLogbookReport,
    GetLogbookLayout,
    GetSettings,
    PrintLogbook,
    SaveLogbookLayout,
  } from "../../bindings/mwlog/app.js";
  import { TabulatorFull as Tabulator } from "tabulator-tables";
  import {
    distanceUnit,
    formatDistance,
    formatCoordinate,
    formatBearing,
    setDistanceUnit,
  } from "../units.js";
  import { timeZone, toZone, nowInZone, setTimeZone } from "../timezone.js";
  import {
    dateFormat,
    datePlaceholder,
    formatDate,
    parseDateInput,
    setDateFormat,
  } from "../dateformat.js";
  import {
    normalizeSorters,
    captureSorters,
    sortersEqual,
    applyTableSorters,
  } from "../tablesort.js";
  import { applyTheme } from "../theme.js";
  import {
    CHECKED_FILTER,
    boolHeaderFilter,
    withHeaderFilters,
  } from "../logbookfilter.js";
  import {
    logbookMode,
    loadLogbookMode,
    setLogbookMode,
    normalizeLogbookMode,
    LOGBOOK_DYNAMIC,
    LOGBOOK_PERSISTENT,
  } from "../logbook.js";

  const MONTH_NAMES = [
    "January",
    "February",
    "March",
    "April",
    "May",
    "June",
    "July",
    "August",
    "September",
    "October",
    "November",
    "December",
  ];
  const WEEKDAY_NAMES = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];
  const DATE_FILTER_DEBOUNCE = 300;
  const FILTER_RELOAD_DEBOUNCE = 350;

  // Columns whose values are shown by default. Everything else from the
  // database is available in the column chooser but starts hidden.
  const DEFAULT_VISIBLE_FIELDS = new Set([
    "dateHeard",
    "timeHeard",
    "frequency",
    "callSign",
    "city",
    "state",
    "country",
    "power",
    "distance",
    "notes",
  ]);

  // The original logging-list columns keep their existing order and
  // definitions. Every column is filterable and sortable.
  const coreColumns = [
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
      maxWidth: 170,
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
    },
    {
      title: "Sunset",
      field: "sunset",
      width: 80,
      minWidth: 80,
      maxWidth: 80,
      headerHozAlign: "center",
      hozAlign: "center",
    },
    {
      title: "Notes",
      field: "notes",
      widthGrow: 1,
      minWidth: 110,
      headerHozAlign: "center",
      hozAlign: "left",
    },
  ];

  function boolFormatter(cell) {
    const checked = Number(cell.getValue()) ? " checked" : "";
    return `<input type="checkbox" class="logbook-boolean" disabled${checked} />`;
  }

  // Boolean columns (QSL Sent, Paper QSL, the attachment indicators and the
  // report checkboxes) are ticked or not, so a text filter makes no sense.
  // Their header filter is a single checkbox: ticked keeps only the rows whose
  // box is ticked, unticked shows everything. The rule itself (and the
  // CHECKED_FILTER value) lives in logbookfilter.js so it can be unit tested.
  // Builds the checkbox a boolean column shows in its header, styled like the
  // disabled boxes in the cells. Tabulator calls a header-filter function as
  // (cell, onRendered, success, cancel): the element is returned for it to
  // render, and calling success(value) applies the filter. success("") clears
  // it, so unticking the box brings every row back.
  function boolHeaderFilterElement(cell, onRendered, success) {
    const wrapper = document.createElement("span");
    wrapper.className = "logbook-bool-filter";
    const input = document.createElement("input");
    input.type = "checkbox";
    input.className = "logbook-boolean-filter";
    // Name the field this box filters, so the six identical boxes in the header
    // row are distinguishable when read aloud or hovered.
    const title = String(cell.getColumn?.()?.getDefinition?.()?.title ?? "").trim();
    const label = title
      ? `Show only rows with ${title} ticked`
      : "Show only rows with this box ticked";
    input.title = label;
    input.setAttribute("aria-label", label);
    // Reflect a filter that is already applied in this session: switching mode
    // or the column chooser tears the table down and runs this again with the
    // filter value Tabulator restored.
    input.checked = String(cell.getValue() ?? "") === CHECKED_FILTER;
    input.addEventListener("change", () => {
      success(input.checked ? CHECKED_FILTER : "");
    });
    // The header is also a sort target and, in Persistent mode, a column-move
    // handle. A click on the box is a filter change, not a sort or a drag.
    const stop = (event) => event.stopPropagation();
    input.addEventListener("click", stop);
    input.addEventListener("mousedown", stop);
    wrapper.appendChild(input);
    return wrapper;
  }

  function storedDateFormatter(cell) {
    const value = cell.getValue();
    return value ? formatDate(value, $dateFormat) : "";
  }

  function buildColumnCatalog(labels) {
    const columns = coreColumns.map((column) => ({ ...column }));

    // Every remaining column from the loggings database table is available in
    // the chooser, hidden by default.
    columns.push(
      {
        title: "QSL Info",
        field: "qslInfo",
        widthGrow: 1,
        minWidth: 120,
        headerHozAlign: "center",
        hozAlign: "left",
      },
      {
        title: "QSL Sent",
        field: "qslSent",
        width: 90,
        minWidth: 90,
        maxWidth: 110,
        sorter: "number",
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: boolFormatter,
        headerFilterFunc: boolHeaderFilter,
        tickBox: true,
      },
      {
        title: "QSL Sent Date",
        field: "qslSentDate",
        width: 115,
        minWidth: 110,
        maxWidth: 130,
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: storedDateFormatter,
      },
      {
        title: "Paper QSL",
        field: "qslPaper",
        width: 100,
        minWidth: 90,
        maxWidth: 120,
        sorter: "number",
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: boolFormatter,
        headerFilterFunc: boolHeaderFilter,
        tickBox: true,
      },
      {
        title: "Electronic QSL",
        field: "qslEmail",
        width: 115,
        minWidth: 105,
        maxWidth: 140,
        sorter: "number",
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: boolFormatter,
        headerFilterFunc: boolHeaderFilter,
        tickBox: true,
      },
      {
        title: "Date Received",
        field: "dateRcvd",
        width: 115,
        minWidth: 110,
        maxWidth: 130,
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: storedDateFormatter,
      },
      {
        title: "QSL Attachment",
        field: "hasQslAttach",
        width: 120,
        minWidth: 110,
        maxWidth: 140,
        sorter: "number",
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: boolFormatter,
        headerFilterFunc: boolHeaderFilter,
        tickBox: true,
      },
      {
        title: "Audio Attachment",
        field: "hasAudioAttach",
        width: 120,
        minWidth: 110,
        maxWidth: 140,
        sorter: "number",
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: boolFormatter,
        headerFilterFunc: boolHeaderFilter,
        tickBox: true,
      },
      {
        title: "Location",
        field: "location",
        widthGrow: 1,
        minWidth: 110,
        headerHozAlign: "center",
        hozAlign: "left",
      },
      {
        title: "Receiver",
        field: "receiver",
        widthGrow: 1,
        minWidth: 110,
        headerHozAlign: "center",
        hozAlign: "left",
      },
      {
        title: "Antenna",
        field: "antenna",
        widthGrow: 1,
        minWidth: 110,
        headerHozAlign: "center",
        hozAlign: "left",
      }
    );

    for (const field of ["extra1", "extra2", "extra3", "extra4"]) {
      const label = String(labels?.[field] ?? "").trim();
      if (!label) continue;
      columns.push({
        title: label,
        field,
        widthGrow: 1,
        minWidth: 100,
        headerHozAlign: "center",
        hozAlign: "left",
      });
    }

    for (const field of [
      "report1",
      "report2",
      "report3",
      "report4",
      "report5",
      "report6",
    ]) {
      const label = String(labels?.[field] ?? "").trim();
      if (!label) continue;
      columns.push({
        title: label,
        field,
        widthGrow: 1,
        minWidth: 90,
        sorter: "number",
        headerHozAlign: "center",
        hozAlign: "center",
        formatter: boolFormatter,
        headerFilterFunc: boolHeaderFilter,
        tickBox: true,
      });
    }

    // Every column gets a header filter. Tick-box columns (the ones marked
    // tickBox above) get a checkbox instead of a text field; the rest get the
    // usual text input. The wiring lives in logbookfilter.js so it can be tested.
    return withHeaderFilters(columns, boolHeaderFilterElement);
  }

  let customLabels = $state({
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
  });

  let activeColumns = $derived(buildColumnCatalog(customLabels));
  let activeColumnByField = $derived(
    new Map(activeColumns.map((column) => [column.field, column]))
  );
  let defaultFieldOrder = $derived(activeColumns.map((column) => column.field));
  let defaultHiddenFields = $derived(
    new Set(defaultFieldOrder.filter((field) => !DEFAULT_VISIBLE_FIELDS.has(field)))
  );

  let logbookTable = $state.raw();
  let tableInitialized = $state(false);
  let error = $state(null);
  let hiddenFields = $state({});
  let columnsOpen = $state(false);
  let columnsWrapper = $state();

  let logbookFormats = $state([]);
  let selectedFormatName = $state("");
  let printing = $state(false);
  let printError = $state("");
  let printItems = $state([]);
  let actionError = $state("");
  let pendingDelete = $state(null);
  let deleteError = $state("");
  let deleting = $state(false);
  let cancelDeleteButton = $state();
  let contextMenu = $state(null);
  let contextMenuEl = $state();
  let contextMenuRowElement = null;

  let startISO = $state("");
  let startText = $state("");
  let startEditing = $state(false);
  let endISO = $state("");
  let endText = $state("");
  let endEditing = $state(false);

  let calendarFor = $state(null); // "start" | "end" | null
  let calendarYear = $state(new Date().getFullYear());
  let calendarMonth = $state(new Date().getMonth());
  let todayISO = $derived(nowInZone($timeZone).date);
  let calendarLabel = $derived(`${MONTH_NAMES[calendarMonth]} ${calendarYear}`);
  let calendarDays = $derived.by(() => {
    const firstWeekday = new Date(calendarYear, calendarMonth, 1).getDay();
    const totalDays = new Date(calendarYear, calendarMonth + 1, 0).getDate();
    const cells = [];
    for (let i = 0; i < firstWeekday; i++) {
      cells.push({ key: `blank-${i}`, day: null, iso: "" });
    }
    for (let day = 1; day <= totalDays; day++) {
      const month = String(calendarMonth + 1).padStart(2, "0");
      const d = String(day).padStart(2, "0");
      cells.push({ key: `day-${day}`, day, iso: `${calendarYear}-${month}-${d}` });
    }
    return cells;
  });

  function isFieldHidden(field) {
    if (Object.prototype.hasOwnProperty.call(hiddenFields, field)) {
      return !!hiddenFields[field];
    }
    return defaultHiddenFields.has(field);
  }

  let visibleColumnCount = $derived(
    activeColumns.filter((column) => !isFieldHidden(column.field)).length
  );

  let logbookFormatOptions = $derived.by(() => {
    const names = [];
    for (const fmt of logbookFormats || []) {
      const name = String(fmt?.name ?? "").trim();
      if (name && !names.includes(name)) names.push(name);
    }
    return names;
  });

  let printColumnCount = $derived(
    printItems.length
      ? Math.max(1, printItems[0]?.columns?.length || 1)
      : 1
  );
  let printGridColumns = $derived(
    printColumnCount > 1
      ? `repeat(${printColumnCount - 1}, max-content) minmax(0, 1fr)`
      : "minmax(0, 1fr)"
  );

  // Persisted order, widths, visibility and sort order. The order and
  // visibility are used in both modes; widths are used in Persistent mode and
  // ignored while Dynamic fits the table. Sorters persist in both modes.
  let savedColumns = [];
  let savedSorters = [];
  let desiredMode = null;
  let appliedMode = null;
  let modeReady = false;
  let reconciling = null;
  let tableGeneration = 0;
  let destroyed = false;
  let allRows = [];
  let saveChain = Promise.resolve();
  let filterReloadTimer = null;
  let filterReloading = false;
  let filterReloadPending = false;

  let unsubscribeTheme = null;
  let unsubscribeDistanceUnit = null;
  let unsubscribeTimeZone = null;
  let unsubscribeDateFormat = null;
  let unsubscribeLogbookMode = null;
  let unsubscribeLoggingsImported = null;
  let unsubscribeLoggingsChanged = null;
  let unsubscribeCustomFields = null;
  let unsubscribeLogbookFormats = null;
  let columnsRebuilding = false;
  let columnsRebuildPending = false;

  // Keep the typed date in step with the stored ISO date and selected format
  // unless the user is editing it.
  $effect(() => {
    if (!startEditing) {
      startText = startISO ? formatDate(startISO, $dateFormat) : "";
    }
  });

  $effect(() => {
    if (!endEditing) {
      endText = endISO ? formatDate(endISO, $dateFormat) : "";
    }
  });

  // Re-render formatted cells when display preferences change.
  $effect(() => {
    if (tableInitialized && logbookTable && $distanceUnit && $timeZone && $dateFormat) {
      logbookTable.redraw(true);
    }
  });

  // Follow Settings changes to the logbook mode without a restart.
  $effect(() => {
    const next = normalizeLogbookMode($logbookMode);
    if (!modeReady || destroyed || next === desiredMode) return;
    desiredMode = next;
    requestReconcile();
  });

  function handleStartFocus() {
    startEditing = true;
  }

  function handleStartInput(event) {
    startText = event.target.value;
    startISO = parseDateInput(startText, $dateFormat) || "";
    scheduleFilterReload();
  }

  function handleStartBlur() {
    startEditing = false;
  }

  function handleEndFocus() {
    endEditing = true;
  }

  function handleEndInput(event) {
    endText = event.target.value;
    endISO = parseDateInput(endText, $dateFormat) || "";
    scheduleFilterReload();
  }

  function handleEndBlur() {
    endEditing = false;
  }

  function calendarValue(kind) {
    return kind === "start" ? startISO : endISO;
  }

  function toggleCalendar(kind) {
    if (calendarFor === kind) {
      calendarFor = null;
      return;
    }
    const iso = calendarValue(kind);
    const base = iso ? new Date(`${iso}T00:00:00`) : new Date();
    calendarYear = base.getFullYear();
    calendarMonth = base.getMonth();
    calendarFor = kind;
  }

  function stepCalendar(delta) {
    let month = calendarMonth + delta;
    let year = calendarYear;
    if (month < 0) {
      month = 11;
      year -= 1;
    } else if (month > 11) {
      month = 0;
      year += 1;
    }
    calendarMonth = month;
    calendarYear = year;
  }

  function pickCalendarDate(kind, iso) {
    if (kind === "start") {
      startISO = iso;
      startEditing = false;
    } else {
      endISO = iso;
      endEditing = false;
    }
    calendarFor = null;
    requestFilterReload();
  }

  function scheduleFilterReload() {
    if (filterReloadTimer) clearTimeout(filterReloadTimer);
    filterReloadTimer = setTimeout(() => {
      filterReloadTimer = null;
      reloadTableWithFilters();
    }, FILTER_RELOAD_DEBOUNCE);
  }

  function requestFilterReload() {
    if (filterReloadTimer) {
      clearTimeout(filterReloadTimer);
      filterReloadTimer = null;
    }
    reloadTableWithFilters();
  }

  // Reload the rows and re-apply every active filter rule (date range plus
  // Tabulator's header filters) whenever a filtering item changes.
  async function reloadTableWithFilters() {
    if (destroyed || !logbookTable || !tableInitialized) return;
    if (filterReloading) {
      filterReloadPending = true;
      return;
    }
    filterReloading = true;
    try {
      do {
        filterReloadPending = false;
        let rows;
        try {
          rows = await GetAllLoggings();
        } catch (err) {
          console.error("Could not reload loggings for logbook:", err);
          rows = allRows;
        }
        if (destroyed || !logbookTable || !tableInitialized) break;
        const tabulator = logbookTable;
        allRows = Array.isArray(rows) ? rows : [];
        tabulator.setFilter((data) => matchesDateRange(data));
        await tabulator.replaceData(allRows);
        if (destroyed || tabulator !== logbookTable || !tableInitialized) break;
        tabulator.setFilter((data) => matchesDateRange(data));
        tabulator.refreshFilter();
        tabulator.redraw(true);
      } while (filterReloadPending && !destroyed);
    } catch (err) {
      console.error("Could not reload logbook with filters:", err);
      error = "Error reloading logbook: " + (err?.message || err);
    } finally {
      filterReloading = false;
      if (filterReloadPending && !destroyed) {
        reloadTableWithFilters();
      }
    }
  }

  function matchesDateRange(row) {
    const date = String(row?.dateHeard ?? "");
    if (startISO && date < startISO) return false;
    if (endISO && date > endISO) return false;
    return true;
  }

  function applyDateFilter(tabulator = logbookTable) {
    if (!tabulator || !tableInitialized) return;
    try {
      tabulator.setFilter((data) => matchesDateRange(data));
    } catch (err) {
      console.error("Could not apply logbook date filter:", err);
    }
  }

  function toggleColumnsMenu() {
    columnsOpen = !columnsOpen;
    if (!columnsOpen) return;
    // Keep focus on the toggle so Tab moves straight to the next field and
    // closes the list, while clicking checkboxes keeps it open.
    tick().then(() => {
      if (columnsOpen) {
        columnsWrapper?.querySelector(".columns-toggle")?.focus();
      }
    });
  }

  function closeColumnsMenu(returnFocus = false) {
    columnsOpen = false;
    if (returnFocus) {
      tick().then(() => {
        columnsWrapper?.querySelector(".columns-toggle")?.focus();
      });
    }
  }

  function handleColumnsFocusOut(event) {
    if (!columnsOpen) return;
    const next = event.relatedTarget;
    if (!next || !columnsWrapper?.contains(next)) {
      columnsOpen = false;
    }
  }

  function setColumnVisible(field, visible) {
    if (!activeColumnByField.has(field)) return;
    hiddenFields = { ...hiddenFields, [field]: !visible };
    if (appliedMode === LOGBOOK_PERSISTENT) {
      scheduleColumnsRebuild();
    } else {
      persistVisibilityChange();
      scheduleColumnsRebuild();
    }
  }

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
    const persistent = mode === LOGBOOK_PERSISTENT;
    const savedWidths = new Map();
    for (const column of columns || []) {
      const field = String(column?.field || "").trim();
      const width = Number(column?.width) || 0;
      if (field && width > 0) savedWidths.set(field, Math.round(width));
    }

    return orderFields(columns).map((field) => {
      const base = activeColumnByField.get(field);
      const definition = {
        ...base,
        visible: !isFieldHidden(field),
        resizable: true,
      };
      delete definition.maxWidth;
      if (!persistent) return definition;

      delete definition.widthGrow;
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

  function savedWidthFor(field) {
    const saved = savedColumns.find(
      (column) => String(column?.field || "").trim() === field
    );
    return Math.max(0, Math.round(Number(saved?.width) || 0));
  }

  function captureWidths(tabulator) {
    const widths = {};
    if (!tabulator) return widths;
    for (const column of tabulator.getColumns()) {
      const field = column.getField();
      if (!activeColumnByField.has(field)) continue;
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
      if (!activeColumnByField.has(field)) continue;
      const actualWidth = Math.round(Number(column.getWidth()) || 0);
      const width = actualWidth > 0 ? actualWidth : savedWidthFor(field);
      columns.push({
        field,
        width: width > 0 ? width : 0,
        hidden: isFieldHidden(field),
      });
    }
    return { columns };
  }

  function queueSave(columns, sorters = savedSorters) {
    const snapshot = (columns || [])
      .filter((column) => activeColumnByField.has(String(column?.field || "").trim()))
      .map((column) => ({
        field: String(column.field).trim(),
        width: Math.max(0, Math.round(Number(column.width) || 0)),
        hidden: Boolean(column.hidden),
      }));
    const sorterSnapshot = normalizeSorters(sorters);
    savedColumns = snapshot;
    savedSorters = sorterSnapshot;
    saveChain = saveChain.then(async () => {
      try {
        await SaveLogbookLayout({
          columns: snapshot,
          sorters: sorterSnapshot,
        });
      } catch (err) {
        console.error("Could not save logbook layout:", err);
      }
    });
    return saveChain;
  }

  function persistSorters(sorters) {
    const snapshot = normalizeSorters(sorters);
    if (sortersEqual(savedSorters, snapshot)) return saveChain;
    return queueSave(savedColumns, snapshot);
  }

  function persistVisibilityChange() {
    const byField = new Map(
      savedColumns.map((column) => [String(column?.field || "").trim(), column])
    );
    const columns = orderFields(
      savedColumns.length
        ? savedColumns
        : defaultFieldOrder.map((field) => ({ field }))
    ).map((field) => {
      const existing = byField.get(field);
      return {
        field,
        width: Math.max(0, Math.round(Number(existing?.width) || 0)),
        hidden: isFieldHidden(field),
      };
    });
    queueSave(columns);
  }

  function captureHeaderFilters(tabulator) {
    if (!tabulator) return [];
    try {
      return tabulator
        .getHeaderFilters()
        .filter(
          (filter) =>
            filter?.field &&
            filter.value !== undefined &&
            filter.value !== null &&
            String(filter.value).trim() !== ""
        )
        .map((filter) => ({ field: filter.field, value: filter.value }));
    } catch (err) {
      return [];
    }
  }

  function restoreHeaderFilters(tabulator, headerFilters) {
    for (const filter of headerFilters || []) {
      try {
        tabulator.setHeaderFilterValue(filter.field, filter.value);
      } catch (err) {
        console.warn("Could not restore logbook column filter:", err);
      }
    }
  }

  function handlePersistentLayoutChange(tabulator) {
    if (
      destroyed ||
      logbookTable !== tabulator ||
      desiredMode !== LOGBOOK_PERSISTENT
    ) {
      return;
    }
    const layout = captureLayout(tabulator);
    queueSave(layout.columns);
  }

  function requestReconcile() {
    if (reconciling) return reconciling;
    let failed = false;
    reconciling = reconcileModes()
      .catch((err) => {
        failed = true;
        console.error("Could not switch logbook mode:", err);
        error = "Error switching logbook mode: " + (err?.message || err);
      })
      .finally(() => {
        reconciling = null;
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

      if (appliedMode === LOGBOOK_PERSISTENT && logbookTable) {
        // Leaving Persistent mode keeps the field order and records the
        // current Persistent widths for a later return to Persistent mode.
        const layout = captureLayout(logbookTable);
        queueSave(layout.columns);
      } else if (
        appliedMode === LOGBOOK_DYNAMIC &&
        next === LOGBOOK_PERSISTENT &&
        logbookTable
      ) {
        // Starting Persistent mode from Dynamic keeps the current widths as
        // the initial widths for columns without a saved Persistent width.
        fallbackWidths = captureWidths(logbookTable);
      }

      const built = await buildTable(next, fallbackWidths);
      if (!built) break;

      appliedMode = next;
      if (next === LOGBOOK_PERSISTENT) {
        // Ensure the initial Persistent layout (and any new columns) is
        // stored so it survives a restart.
        const layout = captureLayout(built);
        queueSave(layout.columns);
      }
    }
  }

  async function buildTable(mode, fallbackWidths) {
    const generation = ++tableGeneration;
    let restoringSort = true;
    let previousHeaderFilters = [];
    if (logbookTable) {
      previousHeaderFilters = captureHeaderFilters(logbookTable);
      try {
        logbookTable.destroy();
      } catch (err) {
        console.error("Error destroying previous logbook table:", err);
      }
      logbookTable = null;
    }
    tableInitialized = false;

    const tableElement = document.getElementById("logbook-table");
    if (!tableElement) {
      throw new Error("Table element #logbook-table not found in DOM");
    }

    const persistent = mode === LOGBOOK_PERSISTENT;
    const tabulator = new Tabulator("#logbook-table", {
      data: [],
      layout: "fitColumns",
      responsiveLayout: persistent ? false : "hide",
      movableColumns: persistent,
      rowHeight: 35,
      height: "100%",
      headerFilterLiveFilterDelay: DATE_FILTER_DEBOUNCE,
      filterMode: "local",
      columnDefaults: {
        resizable: false,
      },
      columns: buildColumns(mode, savedColumns, fallbackWidths),
    });

    tabulator.on("columnMoved", () => {
      handlePersistentLayoutChange(tabulator);
    });
    tabulator.on("columnResized", () => {
      handlePersistentLayoutChange(tabulator);
    });
    tabulator.on("dataSorted", () => {
      if (restoringSort || destroyed || logbookTable !== tabulator) return;
      persistSorters(captureSorters(tabulator));
    });
    tabulator.on("rowContext", (event, row) => {
      openContextMenu(event, row);
    });
    tabulator.on("rowDblClick", (event, row) => {
      const data = row.getData();
      if (data && data.id !== undefined && data.id !== null) {
        editLogbookRecord(data);
      }
    });

    await new Promise((resolve) => tabulator.on("tableBuilt", resolve));

    if (destroyed || generation !== tableGeneration) {
      try {
        tabulator.destroy();
      } catch (err) {
        console.error("Error discarding stale logbook table:", err);
      }
      return null;
    }

    logbookTable = tabulator;
    tableInitialized = true;

    applyTableSorters(tabulator, savedSorters);
    if (allRows !== null) {
      await applyTableData(tabulator, allRows);
    }
    restoreHeaderFilters(tabulator, previousHeaderFilters);
    applyDateFilter(tabulator);
    restoringSort = false;

    setTimeout(() => {
      if (!destroyed && logbookTable === tabulator) {
        tabulator.redraw(true);
      }
    }, 100);
    return tabulator;
  }

  async function applyTableData(tabulator, rows) {
    if (!tabulator || destroyed) return;
    try {
      await tabulator.setData(Array.isArray(rows) ? rows : []);
      if (!destroyed && logbookTable === tabulator) {
        tabulator.redraw(true);
      }
    } catch (err) {
      console.error("Error applying data to logbook table:", err);
      error = "Error loading logbook: " + (err?.message || err);
    }
  }

  function dateBounds(rows) {
    let earliest = "";
    let latest = "";
    for (const row of rows || []) {
      const date = String(row?.dateHeard ?? "").trim();
      if (!date) continue;
      if (!earliest || date < earliest) earliest = date;
      if (!latest || date > latest) latest = date;
    }
    return { earliest, latest };
  }

  function reloadRows() {
    requestFilterReload();
  }

  function handleWindowFocus() {
    reloadRows();
  }

  function handleWindowInput(event) {
    const target = event.target;
    if (!(target instanceof Element)) return;
    if (target.closest("#logbook-table .tabulator-header-filter")) {
      scheduleFilterReload();
    }
  }

  function handleWindowKeydown(event) {
    if (event.key === "Escape" && contextMenu) {
      event.preventDefault();
      clearContextMenu();
      return;
    }
    if (event.key === "Escape" && pendingDelete) {
      event.preventDefault();
      if (!deleting) cancelDelete();
      return;
    }
    if (event.key === "Tab" && columnsOpen) {
      if (!columnsWrapper || columnsWrapper.contains(event.target)) {
        // Let the browser move focus to the next field; close the list as
        // focus leaves it.
        columnsOpen = false;
      }
      return;
    }
    if (event.key !== "Escape") return;
    if (columnsOpen) {
      event.preventDefault();
      closeColumnsMenu(true);
      return;
    }
    if (calendarFor) {
      event.preventDefault();
      calendarFor = null;
    }
  }

  function labelsFromSettings(settings) {
    return {
      extra1: settings?.extra1 || "",
      extra2: settings?.extra2 || "",
      extra3: settings?.extra3 || "",
      extra4: settings?.extra4 || "",
      report1: settings?.report1 || "",
      report2: settings?.report2 || "",
      report3: settings?.report3 || "",
      report4: settings?.report4 || "",
      report5: settings?.report5 || "",
      report6: settings?.report6 || "",
    };
  }

  // Rebuild the Tabulator when the column definitions or visibility change so
  // newly shown columns get a proper header, filters and widths.
  function scheduleColumnsRebuild() {
    if (!modeReady || destroyed || !tableInitialized) return;
    if (columnsRebuilding) {
      columnsRebuildPending = true;
      return;
    }
    columnsRebuilding = true;
    (async () => {
      try {
        do {
          columnsRebuildPending = false;
          await tick();
          if (destroyed || !modeReady || !appliedMode) break;
          const mode = appliedMode;
          const built = await buildTable(mode, null);
          if (!built) break;
          if (mode === LOGBOOK_PERSISTENT) {
            queueSave(captureLayout(built).columns);
          }
        } while (columnsRebuildPending && !destroyed);
      } catch (err) {
        console.error("Could not refresh logbook columns:", err);
      } finally {
        columnsRebuilding = false;
        if (columnsRebuildPending && !destroyed) {
          scheduleColumnsRebuild();
        }
      }
    })();
  }

  function applyLogbookFormats(formats) {
    const next = (Array.isArray(formats) ? formats : [])
      .map((fmt) => ({
        name: String(fmt?.name ?? "").trim(),
        format: String(fmt?.format ?? ""),
      }))
      .filter((fmt) => fmt.name);
    logbookFormats = next;
    const names = [...new Set(next.map((fmt) => fmt.name))];
    if (!names.includes(selectedFormatName)) {
      selectedFormatName = names[0] || "";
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

  async function editLogbookRecord(data) {
    clearContextMenu();
    actionError = "";
    try {
      await EditLoggingInMainWindow(data);
    } catch (err) {
      console.error("Could not edit logging from Logbook:", err);
      actionError = `Could not edit logging: ${err?.message || err}`;
    }
  }

  function requestDeleteLogging(data) {
    const id = Number(data?.id);
    if (!Number.isFinite(id)) return;
    actionError = "";
    deleteError = "";
    pendingDelete = { id, detail: describeLogging(data) };
    tick().then(() => cancelDeleteButton?.focus());
  }

  function cancelDelete() {
    if (deleting) return;
    pendingDelete = null;
    deleteError = "";
  }

  async function confirmDelete() {
    if (!pendingDelete || deleting) return;
    const id = pendingDelete.id;
    deleting = true;
    deleteError = "";
    try {
      await DeleteLogging(id);
      pendingDelete = null;
      await reloadTableWithFilters();
    } catch (err) {
      console.error("Could not delete logging from Logbook:", err);
      deleteError = `Could not delete logging: ${err?.message || err}`;
    } finally {
      deleting = false;
    }
  }

  async function printLogbook() {
    if (printing || !logbookTable || !tableInitialized) return;
    if (!selectedFormatName) {
      printError = "Define a Logbook format in Settings → Logbook first.";
      return;
    }
    printing = true;
    printError = "";
    try {
      const ids = logbookTable
        .getRows("active")
        .map((row) => Number(row.getData()?.id))
        .filter((id) => Number.isFinite(id));
      if (ids.length === 0) {
        printItems = [];
        printError = "No loggings match the current filters.";
        return;
      }
      const report = await GenerateLogbookReport(selectedFormatName, ids);
      printItems = Array.isArray(report?.items) ? report.items : [];
      await tick();
      await PrintLogbook();
    } catch (err) {
      printError = `Could not print the logbook: ${err?.message || err}`;
    } finally {
      printing = false;
    }
  }

  onMount(async () => {
    window.addEventListener("focus", handleWindowFocus);
    window.addEventListener("input", handleWindowInput);
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });
    unsubscribeDistanceUnit = Events.On("distanceUnitChanged", (event) => {
      setDistanceUnit(event.data);
    });
    unsubscribeTimeZone = Events.On("timeZoneChanged", (event) => {
      setTimeZone(event.data);
    });
    unsubscribeDateFormat = Events.On("dateFormatChanged", (event) => {
      setDateFormat(event.data);
    });
    unsubscribeLogbookMode = Events.On("logbookModeChanged", (event) => {
      setLogbookMode(event.data);
    });
    unsubscribeLoggingsImported = Events.On("loggingsImported", () => {
      reloadRows();
    });
    unsubscribeLoggingsChanged = Events.On("loggingsChanged", () => {
      reloadRows();
    });
    unsubscribeCustomFields = Events.On("customFieldsChanged", (event) => {
      customLabels = labelsFromSettings(event.data);
      scheduleColumnsRebuild();
    });
    unsubscribeLogbookFormats = Events.On("logbookFormatsChanged", (event) => {
      applyLogbookFormats(event.data?.formats);
    });

    try {
      const [layout, mode, settings] = await Promise.all([
        GetLogbookLayout(),
        loadLogbookMode(),
        GetSettings().catch((err) => {
          console.warn("Could not read custom field labels:", err);
          return {};
        }),
      ]);
      if (destroyed) return;

      customLabels = labelsFromSettings(settings);
      applyLogbookFormats(settings?.logbookFormats);
      await tick();
      if (destroyed) return;

      const loaded = Array.isArray(layout?.columns)
        ? layout.columns.map((column) => ({
            field: String(column?.field || "").trim(),
            width: Math.max(0, Math.round(Number(column?.width) || 0)),
            hidden: Boolean(column?.hidden),
          }))
        : [];
      savedColumns = loaded;
      savedSorters = normalizeSorters(layout?.sorters);
      const savedByField = new Map(
        loaded.map((column) => [column.field, column])
      );
      hiddenFields = Object.fromEntries(
        defaultFieldOrder.map((field) => [
          field,
          savedByField.has(field)
            ? Boolean(savedByField.get(field).hidden)
            : defaultHiddenFields.has(field),
        ])
      );

      let rows = [];
      try {
        rows = await GetAllLoggings();
      } catch (err) {
        console.error("Could not load loggings for logbook:", err);
        error = "Error loading loggings: " + (err?.message || err);
      }
      if (destroyed) return;
      allRows = Array.isArray(rows) ? rows : [];
      const bounds = dateBounds(allRows);
      startISO = bounds.earliest;
      endISO = bounds.latest;
      startEditing = false;
      endEditing = false;

      desiredMode = normalizeLogbookMode(mode);
      modeReady = true;
      await requestReconcile();
      while (reconciling) await reconciling;
    } catch (err) {
      console.error("Error initializing logbook:", err);
      error = "Error initializing logbook: " + (err?.message || err);
    }
  });

  onDestroy(() => {
    destroyed = true;
    tableGeneration++;
    window.removeEventListener("focus", handleWindowFocus);
    window.removeEventListener("input", handleWindowInput);
    if (filterReloadTimer) {
      clearTimeout(filterReloadTimer);
      filterReloadTimer = null;
    }
    if (unsubscribeTheme) {
      unsubscribeTheme();
      unsubscribeTheme = null;
    }
    if (unsubscribeDistanceUnit) {
      unsubscribeDistanceUnit();
      unsubscribeDistanceUnit = null;
    }
    if (unsubscribeTimeZone) {
      unsubscribeTimeZone();
      unsubscribeTimeZone = null;
    }
    if (unsubscribeDateFormat) {
      unsubscribeDateFormat();
      unsubscribeDateFormat = null;
    }
    if (unsubscribeLogbookMode) {
      unsubscribeLogbookMode();
      unsubscribeLogbookMode = null;
    }
    if (unsubscribeLoggingsImported) {
      unsubscribeLoggingsImported();
      unsubscribeLoggingsImported = null;
    }
    if (unsubscribeLoggingsChanged) {
      unsubscribeLoggingsChanged();
      unsubscribeLoggingsChanged = null;
    }
    if (unsubscribeCustomFields) {
      unsubscribeCustomFields();
      unsubscribeCustomFields = null;
    }
    if (unsubscribeLogbookFormats) {
      unsubscribeLogbookFormats();
      unsubscribeLogbookFormats = null;
    }
    if (logbookTable) {
      try {
        logbookTable.destroy();
      } catch (err) {
        console.error("Error destroying logbook table:", err);
      }
      logbookTable = null;
    }
    tableInitialized = false;
  });
</script>

{#snippet calendarPopover(kind)}
  <div
    class="date-calendar"
    role="dialog"
    tabindex="-1"
    aria-label="Choose date"
    onmousedown={(event) => event.preventDefault()}
  >
    <div class="calendar-header">
      <button
        type="button"
        class="calendar-nav"
        aria-label="Previous month"
        onclick={() => stepCalendar(-1)}
      >
        ‹
      </button>
      <span class="calendar-month">{calendarLabel}</span>
      <button
        type="button"
        class="calendar-nav"
        aria-label="Next month"
        onclick={() => stepCalendar(1)}
      >
        ›
      </button>
    </div>
    <div class="calendar-grid">
      {#each WEEKDAY_NAMES as weekday}
        <span class="calendar-weekday">{weekday}</span>
      {/each}
      {#each calendarDays as cell (cell.key)}
        {#if cell.day}
          <button
            type="button"
            class="calendar-day"
            class:today={cell.iso === todayISO}
            class:selected={calendarValue(kind) === cell.iso}
            onclick={() => pickCalendarDate(kind, cell.iso)}
          >
            {cell.day}
          </button>
        {:else}
          <span></span>
        {/if}
      {/each}
    </div>
  </div>
{/snippet}

<svelte:window
  onkeydown={handleWindowKeydown}
  onfocusout={handleColumnsFocusOut}
  onpointerdown={handleContextMenuPointerDown}
/>

<div class="logbook-window">
  <div class="top-controls">
  <fieldset class="filter-group">
    <legend>Filter</legend>
    <div class="filter-row">
      <div class="date-field">
        <label for="logbook-start-date">Start Date</label>
        <div class="date-wrap">
          <input
            id="logbook-start-date"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
            maxlength="10"
            placeholder={datePlaceholder($dateFormat)}
            value={startText}
            onfocus={handleStartFocus}
            oninput={handleStartInput}
            onblur={handleStartBlur}
          />
          <button
            type="button"
            class="calendar-toggle"
            aria-label="Choose start date"
            title="Choose date"
            onclick={() => toggleCalendar("start")}
          >
            ▾
          </button>
          {#if calendarFor === "start"}
            {@render calendarPopover("start")}
          {/if}
        </div>
      </div>

      <div class="date-field">
        <label for="logbook-end-date">End Date</label>
        <div class="date-wrap">
          <input
            id="logbook-end-date"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
            maxlength="10"
            placeholder={datePlaceholder($dateFormat)}
            value={endText}
            onfocus={handleEndFocus}
            oninput={handleEndInput}
            onblur={handleEndBlur}
          />
          <button
            type="button"
            class="calendar-toggle"
            aria-label="Choose end date"
            title="Choose date"
            onclick={() => toggleCalendar("end")}
          >
            ▾
          </button>
          {#if calendarFor === "end"}
            {@render calendarPopover("end")}
          {/if}
        </div>
      </div>

      <div class="columns-field" bind:this={columnsWrapper}>
        <span class="field-label">Columns</span>
        <button
          type="button"
          class="columns-toggle"
          aria-haspopup="true"
          aria-expanded={columnsOpen}
          onclick={toggleColumnsMenu}
        >
          {visibleColumnCount} of {activeColumns.length} shown
        </button>
        {#if columnsOpen}
          <div
            class="columns-menu"
            role="group"
            aria-label="Show or hide columns"
          >
            {#each activeColumns as column (column.field)}
              <label class="columns-option">
                <input
                  type="checkbox"
                  tabindex="-1"
                  checked={!isFieldHidden(column.field)}
                  onchange={(event) =>
                    setColumnVisible(column.field, event.currentTarget.checked)}
                />
                <span>{column.title}</span>
              </label>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  </fieldset>

  <fieldset class="print-group">
    <legend>Print</legend>
    <div class="print-row">
      <div class="print-format-field">
        <label for="logbook-format" class="field-label">Logbook Format</label>
        <select
          id="logbook-format"
          class="print-select"
          bind:value={selectedFormatName}
          disabled={printing || logbookFormatOptions.length === 0}
        >
          {#if logbookFormatOptions.length === 0}
            <option value="">No formats defined</option>
          {/if}
          {#each logbookFormatOptions as name (name)}
            <option value={name}>{name}</option>
          {/each}
        </select>
      </div>
      <button
        type="button"
        class="print-button"
        onclick={printLogbook}
        disabled={printing || !selectedFormatName}
      >
        {printing ? "Printing…" : "Print"}
      </button>
    </div>
    {#if printError}
      <p class="print-message error" role="alert">{printError}</p>
    {/if}
  </fieldset>
  </div>

  {#if actionError}
    <p class="action-error" role="alert">{actionError}</p>
  {/if}

  <div id="logbook-table" class="logbook-table">
    {#if !tableInitialized}
      <div class="loading">
        <div>Loading logbook...</div>
        <div class="loading-details">
          {error || "Initializing logbook table"}
        </div>
      </div>
    {/if}
  </div>

  <div class="logbook-print">
    {#if printItems.length > 0}
      <div
        class="print-lines"
        style={`grid-template-columns: ${printGridColumns};`}
      >
        {#each printItems as row, rowIndex (rowIndex)}
          {#each row.columns || [] as cell, columnIndex (columnIndex)}
            <div class="print-cell">{cell}</div>
          {/each}
        {/each}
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
      onclick={() => contextMenuAction(editLogbookRecord)}
    >
      Edit
    </button>
    <button
      type="button"
      class="context-menu-item"
      role="menuitem"
      onclick={() => contextMenuAction(requestDeleteLogging)}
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
      aria-labelledby="logbook-delete-title"
      aria-describedby="logbook-delete-detail"
    >
      <h2 id="logbook-delete-title">Warning</h2>
      <p id="logbook-delete-detail" class="dialog-detail">
        This action is not reversible. The logging will be permanently deleted
        from the database.
      </p>
      {#if pendingDelete.detail}
        <p class="dialog-record">{pendingDelete.detail}</p>
      {/if}
      <p class="dialog-warning">Do you want to continue?</p>
      {#if deleteError}
        <p class="dialog-error" role="alert">{deleteError}</p>
      {/if}
      <div class="dialog-buttons">
        <button
          type="button"
          class="dialog-cancel"
          bind:this={cancelDeleteButton}
          onclick={cancelDelete}
          disabled={deleting}
        >
          Cancel
        </button>
        <button
          type="button"
          class="dialog-delete"
          onclick={confirmDelete}
          disabled={deleting}
        >
          {deleting ? "Deleting…" : "Delete"}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  :global(html),
  :global(body) {
    width: 100%;
    max-width: 100%;
    height: 100%;
    min-height: 100%;
    margin: 0;
    overflow: hidden;
  }

  :global(body) {
    display: block;
    min-width: 0;
  }

  :global(#app) {
    width: 100%;
    max-width: 100%;
    height: 100%;
    overflow: hidden;
  }

  .logbook-window {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 100%;
    max-width: 100%;
    min-width: 0;
    height: 100%;
    padding: 10px 14px;
    box-sizing: border-box;
    overflow: hidden;
    color: var(--fg);
    background: var(--bg);
  }

  .top-controls {
    display: flex;
    align-items: stretch;
    gap: 8px;
    flex-wrap: wrap;
    min-width: 0;
    max-width: 100%;
  }

  /* The Filter box is only as wide as its fields, and sits at the left. It may
     still shrink (never grow) when the window gets narrow, so the fields wrap
     instead of overflowing. */
  .filter-group {
    display: block;
    flex: 0 1 auto;
    min-width: 0;
    max-width: 100%;
    margin: 0;
    padding: 6px 12px 8px;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-sizing: border-box;
  }

  .filter-group legend,
  .print-group legend {
    padding: 0 4px;
    font-size: 10pt;
    font-weight: bold;
    color: var(--accent);
  }

  .print-group {
    display: flex;
    flex-direction: column;
    gap: 4px;
    flex: 0 0 auto;
    min-width: 0;
    max-width: 100%;
    margin: 0;
    padding: 6px 12px 8px;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-sizing: border-box;
  }

  .print-row {
    display: flex;
    align-items: flex-end;
    gap: 8px;
  }

  .print-format-field {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
  }

  .print-select {
    box-sizing: border-box;
    height: 1.4rem;
    min-width: 150px;
    padding: 0 28px 0 7px;
    font-size: 11pt;
    font-weight: 400;
    color: var(--fg);
    background-color: var(--bg-header);
    border: 1px solid var(--border);
    border-radius: 4px;
    line-height: 1.2;
    -webkit-appearance: none;
    appearance: none;
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: right 10px center;
  }

  .print-select:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(0, 217, 255, 0.2);
  }

  .print-button {
    height: 1.4rem;
    padding: 2px 13px;
    font-size: 0.8rem;
    line-height: 1;
  }

  .print-message {
    margin: 0;
    font-size: 0.8rem;
  }

  .print-message.error {
    color: var(--danger);
  }

  .logbook-print {
    display: none;
  }

  .filter-row {
    display: flex;
    align-items: flex-end;
    gap: 16px;
    flex-wrap: wrap;
  }

  .date-field,
  .columns-field {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
  }

  .date-field {
    width: 160px;
  }

  .date-field label,
  .field-label {
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
  }

  .date-wrap {
    position: relative;
    min-width: 0;
  }

  input {
    box-sizing: border-box;
    height: 1.4rem;
    padding: 2px 7px;
    font-size: 11pt;
    font-weight: 400;
    color: var(--fg);
    background: var(--bg-header);
    border: 1px solid var(--border);
    border-radius: 4px;
    min-width: 0;
    transition: all 0.3s;
  }

  .date-wrap input {
    width: 100%;
    padding-right: 20px;
  }

  input:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(0, 217, 255, 0.2);
  }

  .calendar-toggle {
    position: absolute;
    right: 1px;
    top: 1px;
    bottom: 1px;
    width: 19px;
    padding: 0;
    border: none;
    border-radius: 3px;
    background: transparent;
    color: var(--accent);
    cursor: pointer;
    font-size: 0.8rem;
    line-height: 1;
  }

  .calendar-toggle:hover:not(:disabled) {
    background: var(--bg-hover);
  }

  .date-calendar {
    position: absolute;
    right: 0;
    top: calc(100% + 4px);
    z-index: 60;
    width: 196px;
    padding: 6px;
    box-sizing: border-box;
    background: var(--bg-panel);
    color: var(--fg);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-shadow: 0 8px 18px rgba(0, 0, 0, 0.35);
  }

  .calendar-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 4px;
    margin-bottom: 4px;
  }

  .calendar-month {
    font-size: 0.8rem;
    font-weight: 600;
    color: var(--fg);
  }

  .calendar-nav {
    width: 22px;
    height: 20px;
    padding: 0;
    border: none;
    border-radius: 3px;
    background: transparent;
    color: var(--fg);
    font-size: 0.9rem;
    line-height: 1;
  }

  .calendar-grid {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: 2px;
  }

  .calendar-weekday {
    text-align: center;
    font-size: 0.65rem;
    font-weight: 600;
    color: var(--fg-dim);
    padding-bottom: 2px;
  }

  .calendar-day {
    height: 22px;
    padding: 0;
    border: none;
    border-radius: 3px;
    background: transparent;
    color: var(--fg);
    font-size: 0.72rem;
    font-weight: 400;
  }

  .calendar-day:hover:not(:disabled) {
    background: var(--bg-hover);
  }

  .calendar-day.today {
    box-shadow: inset 0 0 0 1px var(--accent);
    font-weight: 700;
  }

  .calendar-day.selected.today {
    box-shadow: inset 0 0 0 1px var(--fg);
  }

  .calendar-day.selected,
  .calendar-day.selected:hover:not(:disabled) {
    background: var(--accent);
    color: var(--bg);
    font-weight: 700;
  }

  .columns-field {
    position: relative;
  }

  .columns-toggle {
    box-sizing: border-box;
    height: 1.4rem;
    min-width: 150px;
    padding: 2px 28px 2px 7px;
    font-size: 0.8rem;
    font-weight: 400;
    text-align: left;
    color: var(--fg);
    background-color: var(--bg-header);
    border: 1px solid var(--border);
    border-radius: 4px;
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: right 10px center;
    white-space: nowrap;
  }

  .columns-toggle:hover:not(:disabled) {
    background-color: var(--bg-hover);
  }

  .columns-menu {
    position: absolute;
    left: 0;
    top: calc(100% + 4px);
    z-index: 70;
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 180px;
    max-height: 320px;
    overflow-y: auto;
    padding: 7px 9px;
    box-sizing: border-box;
    background: var(--bg-panel);
    color: var(--fg);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-shadow: 0 8px 18px rgba(0, 0, 0, 0.4);
  }

  .columns-option {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 0.8rem;
    font-weight: 400;
    white-space: nowrap;
    cursor: pointer;
  }

  .columns-option input[type="checkbox"] {
    width: 15px;
    height: 15px;
    min-width: 0;
    padding: 0;
    margin: 0;
    accent-color: var(--accent);
  }

  .logbook-table {
    flex: 1 1 0;
    width: 100%;
    max-width: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    box-sizing: border-box;
    background: var(--bg-alt);
    border: 2px solid var(--accent);
    border-radius: 10px;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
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
  :global(#logbook-table) {
    width: 100%;
    max-width: 100%;
    min-width: 0;
    box-sizing: border-box;
    background: transparent;
    border: none;
    border-radius: 6px;
    height: 100%;
  }

  :global(.tabulator) {
    max-width: 100%;
    box-sizing: border-box;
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

  :global(.tabulator-header-filter input) {
    box-sizing: border-box;
    height: 1.25rem;
    padding: 1px 5px;
    font-size: 0.75rem;
    font-weight: 400;
    color: var(--fg);
    background: var(--bg-panel);
    border: 1px solid var(--border);
    border-radius: 3px;
  }

  :global(.tabulator-header-filter input:focus) {
    outline: none;
    border-color: var(--accent);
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

  :global(.logbook-boolean) {
    width: 15px;
    height: 15px;
    margin: 0;
    padding: 0;
    accent-color: var(--accent);
    opacity: 1;
    cursor: default;
  }

  /* The header filter for a boolean column: one checkbox in place of a text
     field, centred in the header and sized like the boxes in the cells. */
  :global(.logbook-bool-filter) {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    min-height: 1.4rem;
  }

  :global(.logbook-boolean-filter) {
    width: 15px;
    height: 15px;
    margin: 0;
    padding: 0;
    accent-color: var(--accent);
    cursor: pointer;
  }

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

  .action-error {
    margin: 0;
    font-size: 0.85rem;
    color: var(--danger);
    overflow-wrap: anywhere;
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

  /* Delete confirmation dialog, matching the logging list styling. */
  .dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 10050;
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

  .dialog-error {
    color: var(--danger);
    font-size: 0.85rem;
    overflow-wrap: anywhere;
  }

  .dialog-buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

  @media print {
    :global(html),
    :global(body) {
      height: auto !important;
      min-height: 0 !important;
      background: #fff !important;
      color: #000 !important;
    }

    :global(#app) {
      height: auto !important;
    }

    .logbook-window {
      height: auto !important;
      padding: 0 !important;
      background: #fff !important;
      color: #000 !important;
    }

    .top-controls,
    .logbook-table,
    .action-error,
    .context-menu {
      display: none !important;
    }

    .logbook-print {
      display: block !important;
      background: #fff !important;
      color: #000 !important;
    }

    .print-lines {
      display: grid;
      column-gap: 2ch;
      row-gap: 1.2em;
      align-items: start;
    }

    .print-cell {
      white-space: pre-wrap;
      overflow-wrap: anywhere;
      font-size: 10pt !important;
      line-height: 1.4;
      color: #000 !important;
    }
  }
</style>
