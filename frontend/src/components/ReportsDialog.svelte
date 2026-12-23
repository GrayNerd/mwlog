<script>
  import { onMount } from "svelte";
  import { Clipboard, Events, Window } from "@wailsio/runtime";
  import {
    ChooseReportFile,
    GenerateReport,
    GetLastReportDate,
    GetSettings,
    MarkReportRun,
    PrintReports,
    SaveReportFile,
  } from "../../bindings/mwlog/app.js";
  import {
    dateFormat,
    datePlaceholder,
    formatDate,
    parseDateInput,
    setDateFormat,
  } from "../dateformat.js";
  import {
    normalizeTimeZone,
    nowInZone,
    setTimeZone,
    timeZone,
  } from "../timezone.js";
  import { applyTheme } from "../theme.js";

  const MONTH_NAMES = [
    "January", "February", "March", "April", "May", "June",
    "July", "August", "September", "October", "November", "December",
  ];
  const WEEKDAY_NAMES = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];
  const REPORT_KEYS = ["report1", "report2", "report3", "report4", "report5", "report6"];

  let organizations = $state([]);
  let selectedOrg = $state(0);
  let dateISO = $state("");
  let dateText = $state("");
  let dateEditing = $state(false);
  let report = $state(null);
  let previewError = $state("");
  let loading = $state(true);
  let printing = $state(false);
  let saving = $state(false);
  let copying = $state(false);
  let actionMessage = $state("");
  let actionIsError = $state(false);
  let copyError = $state("");
  let unsubscribeTheme = null;
  let unsubscribeDateFormat = null;
  let unsubscribeTimeZone = null;
  let previewRequest = 0;

  // All rows of a report have the same column count (from the format's \t
  // separators). Non-last columns size to their content; the last column takes
  // the remaining width and wraps, keeping wrapped lines under that column.
  let reportColumnCount = $derived(
    report?.items?.length ? report.items[0].columns.length : 1
  );
  let reportGridColumns = $derived(
    reportColumnCount > 1
      ? `repeat(${reportColumnCount - 1}, max-content) minmax(0, 1fr)`
      : "minmax(0, 1fr)"
  );

  $effect(() => {
    if (!dateEditing) {
      dateText = dateISO ? formatDate(dateISO, $dateFormat) : "";
    }
  });

  // The date selector is the logging form's: a text field in the Settings
  // date format with a small built-in calendar popup.
  let calendarOpen = $state(false);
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

  function toggleCalendar() {
    if (calendarOpen) {
      calendarOpen = false;
      return;
    }
    const base = dateISO ? new Date(`${dateISO}T00:00:00`) : new Date();
    calendarYear = base.getFullYear();
    calendarMonth = base.getMonth();
    calendarOpen = true;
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

  function clearReport() {
    report = null;
    previewError = "";
    actionMessage = "";
    actionIsError = false;
    previewRequest++;
  }

  function pickCalendarDate(iso) {
    dateISO = iso;
    dateEditing = false;
    calendarOpen = false;
    clearReport();
  }

  function handleDateFocus() {
    dateEditing = true;
  }

  function handleDateInput(event) {
    dateText = event.target.value;
    dateISO = parseDateInput(dateText, $dateFormat) || "";
    clearReport();
  }

  function handleDateBlur() {
    dateEditing = false;
  }

  async function updatePreview() {
    const request = ++previewRequest;
    report = null;
    if (selectedOrg < 1) {
      previewError = "";
      return;
    }
    if (!dateISO) {
      previewError = dateText.trim()
        ? "The date is not valid."
        : "Select a date to run the report.";
      return;
    }
    // Logging dates and times are stored in UTC; the backend converts each
    // logging to wall-clock in the selected time zone (the same rules as the
    // logging form) and compares that local date against the selected date.
    try {
      const generated = await GenerateReport(selectedOrg, dateISO, "");
      if (request !== previewRequest) return;
      report = generated;
      previewError = "";
    } catch (err) {
      if (request !== previewRequest) return;
      previewError = String(err);
    }
  }

  function generateReport() {
    updatePreview();
  }

  async function loadLastReportDate(org) {
    try {
      const last = await GetLastReportDate(org);
      if (selectedOrg !== org) return;
      dateISO = last || "";
      dateEditing = false;
      dateText = dateISO ? formatDate(dateISO, $dateFormat) : "";
    } catch (err) {
      previewError = String(err);
    }
  }

  function onOrganizationChange(event) {
    selectedOrg = Number(event.target.value) || 0;
    calendarOpen = false;
    dateEditing = false;
    clearReport();
    dateISO = "";
    dateText = "";
    if (selectedOrg >= 1) {
      loadLastReportDate(selectedOrg);
    }
  }

  // The preview's rows as plain text: columns separated by tabs and a blank
  // line between loggings, matching the report box.
  function reportPlainText() {
    if (!report || !Array.isArray(report.items)) return "";
    return report.items
      .map((row) => (row.columns || []).join("\t"))
      .join("\n\n");
  }

  async function copyReport() {
    if (copying || saving || printing || !report) return;
    copying = true;
    copyError = "";
    actionMessage = "";
    actionIsError = false;
    try {
      const text = reportPlainText();
      try {
        await Clipboard.SetText(text);
      } catch (err) {
        if (!navigator.clipboard?.writeText) throw err;
        await navigator.clipboard.writeText(text);
      }
    } catch (err) {
      copyError = `Could not copy the report: ${err}`;
    } finally {
      copying = false;
    }
  }

  async function saveReport() {
    if (saving || copying || printing || !report) return;
    saving = true;
    actionMessage = "";
    actionIsError = false;
    try {
      const path = await ChooseReportFile();
      if (!path) return;
      const text = reportPlainText();
      await SaveReportFile(path, text ? `${text}\n` : "");
      actionMessage = `Report saved to ${path}.`;
    } catch (err) {
      actionMessage = `Could not save the report: ${err}`;
      actionIsError = true;
    } finally {
      saving = false;
    }
  }

  async function printReport() {
    if (printing || saving || copying || !report) return;
    printing = true;
    try {
      const org = organizations.find((item) => item.index === selectedOrg);
      const today = nowInZone(org?.timeZone || $timeZone).date;
      await MarkReportRun(selectedOrg, today);
      await PrintReports();
      // Today becomes the organization's last report date; clear the report
      // so the next one is generated explicitly with Generate.
      dateISO = today;
      dateEditing = false;
      clearReport();
    } catch (err) {
      previewError = `Could not print the report: ${err}`;
    } finally {
      printing = false;
    }
  }

  function closeWindow() {
    if (printing || saving) return;
    Window.Close();
  }

  function handleKeydown(event) {
    if (event.key !== "Escape") return;
    if (copyError) {
      event.preventDefault();
      copyError = "";
      return;
    }
    if (calendarOpen) {
      event.preventDefault();
      calendarOpen = false;
      return;
    }
    closeWindow();
  }

  onMount(async () => {
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });
    unsubscribeDateFormat = Events.On("dateFormatChanged", (event) => {
      setDateFormat(event.data);
    });
    unsubscribeTimeZone = Events.On("timeZoneChanged", (event) => {
      setTimeZone(event.data);
      if (report) updatePreview();
    });

    try {
      const settings = await GetSettings();
      organizations = REPORT_KEYS.map((key, i) => ({
        index: i + 1,
        label: String(settings?.[key] ?? "").trim(),
        timeZone: normalizeTimeZone(
          settings?.[`timeZone${i + 1}`] || settings?.timeZone
        ),
      })).filter((org) => org.label !== "");
      // The form always opens blank: no organization or date selected and an
      // empty report.
      selectedOrg = 0;
      dateISO = "";
      dateText = "";
      dateEditing = false;
      report = null;
      previewError =
        organizations.length > 0
          ? ""
          : "No organizations are defined in Settings → Reporting.";
    } catch (err) {
      previewError = `Could not load settings: ${err}`;
    } finally {
      loading = false;
    }

    return () => {
      if (unsubscribeTheme) unsubscribeTheme();
      if (unsubscribeDateFormat) unsubscribeDateFormat();
      if (unsubscribeTimeZone) unsubscribeTimeZone();
    };
  });
</script>

{#snippet calendarPopover()}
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
            class:selected={dateISO === cell.iso}
            onclick={() => pickCalendarDate(cell.iso)}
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

<svelte:window onkeydown={handleKeydown} />

<div class="reports-window">
  <div class="controls">
    <div class="control-row">
      <div class="control-group org-group">
        <label for="report-organization">Organization:</label>
        <select
          id="report-organization"
          bind:value={selectedOrg}
          onchange={onOrganizationChange}
          disabled={loading || printing || organizations.length === 0}
        >
          <option value={0} disabled></option>
          {#each organizations as org (org.index)}
            <option value={org.index}>{org.label}</option>
          {/each}
        </select>
      </div>

      <div class="control-group date-group">
        <label for="report-date">From Date:</label>
        <div class="date-wrap">
          <input
            id="report-date"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
            maxlength="10"
            placeholder={datePlaceholder($dateFormat)}
            value={dateText}
            onfocus={handleDateFocus}
            oninput={handleDateInput}
            onblur={handleDateBlur}
            disabled={loading || printing || selectedOrg < 1}
          />
          <button
            type="button"
            class="calendar-toggle"
            aria-label="Choose report date"
            title="Choose date"
            onclick={toggleCalendar}
            disabled={loading || printing || selectedOrg < 1}
          >
            ▾
          </button>
          {#if calendarOpen}
            {@render calendarPopover()}
          {/if}
        </div>
        <button
          type="button"
          class="generate-button"
          onclick={generateReport}
          disabled={loading || printing || selectedOrg < 1}
        >
          Generate
        </button>
      </div>
    </div>

    {#if previewError}
      <p class="message error" role="alert">{previewError}</p>
    {/if}
    {#if actionMessage}
      <p class="message" class:error={actionIsError} role="status">
        {actionMessage}
      </p>
    {/if}
  </div>

  <div class="report-paper">
    {#if loading}
      <p class="empty">Loading…</p>
    {:else if report}
      {#if report.items.length === 0}
        <p class="empty">No loggings match this report in the date range.</p>
      {:else}
        <div
          class="report-lines"
          style={`grid-template-columns: ${reportGridColumns};`}
        >
          {#each report.items as row, index (index)}
            {#each row.columns as cell, columnIndex (columnIndex)}
              <div class="report-cell">{cell}</div>
            {/each}
          {/each}
        </div>
      {/if}
    {/if}
  </div>

  <div class="button-group">
    <button
      type="button"
      class="action-button"
      onclick={copyReport}
      disabled={printing || saving || copying || !report}
    >
      {copying ? "Copying…" : "Copy"}
    </button>
    <button
      type="button"
      class="action-button"
      onclick={saveReport}
      disabled={printing || saving || copying || !report}
    >
      {saving ? "Saving…" : "Save As"}
    </button>
    <button
      type="button"
      class="print-button"
      onclick={printReport}
      disabled={printing || saving || copying || !report}
    >
      {printing ? "Printing…" : "Print"}
    </button>
    <button
      type="button"
      class="ok-button"
      onclick={closeWindow}
      disabled={printing || saving || copying}
    >
      OK
    </button>
  </div>
</div>

{#if copyError}
  <div class="dialog-backdrop">
    <div
      class="dialog"
      role="dialog"
      aria-modal="true"
      aria-labelledby="copy-error-title"
    >
      <h2 id="copy-error-title">Warning</h2>
      <p class="dialog-message">{copyError}</p>
      <div class="dialog-buttons">
        <button type="button" onclick={() => (copyError = "")}>OK</button>
      </div>
    </div>
  </div>
{/if}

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

  .reports-window {
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: 100%;
    height: 100%;
    padding: 12px 16px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
  }

  .controls {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .control-row {
    display: flex;
    align-items: center;
    gap: 18px;
    flex-wrap: wrap;
  }

  .control-group {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .control-group label {
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
    white-space: nowrap;
  }

  .org-group select {
    width: 200px;
  }

  select,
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

  select {
    padding-right: 28px;
    line-height: 1.2;
    -webkit-appearance: none;
    appearance: none;
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: right 10px center;
  }

  input:focus,
  select:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(0, 217, 255, 0.2);
  }

  .date-group {
    max-width: none;
  }

  .date-wrap {
    position: relative;
    width: 150px;
    min-width: 0;
  }

  .date-wrap input {
    width: 100%;
    padding-right: 20px;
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
    left: 0;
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

  .message {
    margin: 0;
    font-size: 0.8rem;
  }

  .message.error {
    color: var(--danger);
  }

  .report-paper {
    flex: 1 1 auto;
    min-height: 0;
    overflow: auto;
    padding: 12px 14px;
    background: var(--bg-alt);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
  }

  .report-lines {
    display: grid;
    /* Column template is set inline from the report's column count. */
    column-gap: 2ch;
    /* One blank line between loggings. */
    row-gap: 1.2em;
    align-items: start;
  }

  .report-cell {
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: 0.9rem;
    line-height: 1.4;
  }

  .empty {
    margin: 0;
    font-size: 0.85rem;
    color: var(--fg-dim);
  }

  .button-group {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
  }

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
    gap: 10px;
    width: 320px;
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

  .dialog-message {
    margin: 0;
    font-size: 0.9rem;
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

    .reports-window {
      height: auto !important;
      padding: 0 !important;
      background: #fff !important;
      color: #000 !important;
    }

    .controls,
    .button-group {
      display: none !important;
    }

    .report-paper {
      overflow: visible !important;
      min-height: 0 !important;
      padding: 0 !important;
      background: #fff !important;
      color: #000 !important;
      border: none !important;
      border-radius: 0 !important;
    }

    .report-cell {
      color: #000 !important;
    }
  }
</style>
