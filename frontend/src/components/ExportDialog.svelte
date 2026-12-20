<script>
  import { onMount } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import { ChooseExportFile, ExportLoggings } from "../../bindings/mwlog/app.js";
  import {
    dateFormat,
    datePlaceholder,
    formatDate,
    parseDateInput,
    setDateFormat,
  } from "../dateformat.js";
  import { timeZone, nowInZone } from "../timezone.js";
  import { applyTheme } from "../theme.js";

  const MONTH_NAMES = [
    "January", "February", "March", "April", "May", "June",
    "July", "August", "September", "October", "November", "December",
  ];
  const WEEKDAY_NAMES = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];

  const SEPARATORS = [
    { value: ",", label: "Comma (,)" },
    { value: ";", label: "Semicolon (;)" },
    { value: "\t", label: "Tab" },
    { value: "|", label: "Pipe (|)" },
  ];

  let fromISO = $state("");
  let fromText = $state("");
  let fromEditing = $state(false);
  let toISO = $state("");
  let toText = $state("");
  let toEditing = $state(false);

  let filePath = $state("");
  let separator = $state(",");
  let choosingFile = $state(false);
  let exporting = $state(false);
  let message = $state("");
  let messageIsError = $state(false);

  let unsubscribeTheme = null;
  let unsubscribeDateFormat = null;

  // Keep the typed text in step with the stored ISO date (and the selected
  // date format) unless the user is editing it.
  $effect(() => {
    if (!fromEditing) {
      fromText = fromISO ? formatDate(fromISO, $dateFormat) : "";
    }
  });

  $effect(() => {
    if (!toEditing) {
      toText = toISO ? formatDate(toISO, $dateFormat) : "";
    }
  });

  function handleFromFocus() {
    fromEditing = true;
  }

  function handleFromInput(event) {
    fromText = event.target.value;
    fromISO = parseDateInput(fromText, $dateFormat) || "";
  }

  function handleFromBlur() {
    fromEditing = false;
  }

  function handleToFocus() {
    toEditing = true;
  }

  function handleToInput(event) {
    toText = event.target.value;
    toISO = parseDateInput(toText, $dateFormat) || "";
  }

  function handleToBlur() {
    toEditing = false;
  }

  // The calendar popup is the logging form's: month grid with today outlined
  // and the chosen day filled.
  let calendarFor = $state(null); // "from" | "to" | null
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

  function calendarValue(kind) {
    return kind === "from" ? fromISO : toISO;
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
    if (kind === "from") {
      fromISO = iso;
      fromEditing = false;
    } else {
      toISO = iso;
      toEditing = false;
    }
    calendarFor = null;
  }

  async function chooseFile() {
    if (choosingFile || exporting) return;
    choosingFile = true;
    message = "";
    messageIsError = false;
    try {
      const path = await ChooseExportFile();
      if (path) {
        filePath = path;
      }
    } catch (err) {
      message = `Could not choose a file: ${err}`;
      messageIsError = true;
    } finally {
      choosingFile = false;
    }
  }

  async function exportLoggings() {
    if (exporting) return;
    if (!filePath) {
      message = "Choose a file to export to.";
      messageIsError = true;
      return;
    }
    exporting = true;
    message = "";
    messageIsError = false;
    try {
      const count = await ExportLoggings(fromISO, toISO, filePath, separator);
      message = `${count} logging${count === 1 ? "" : "s"} exported to ${filePath}`;
    } catch (err) {
      message = `Export failed: ${err}`;
      messageIsError = true;
    } finally {
      exporting = false;
    }
  }

  function closeWindow() {
    if (exporting) return;
    Window.Close();
  }

  function handleKeydown(event) {
    if (event.key !== "Escape") return;
    if (calendarFor) {
      event.preventDefault();
      calendarFor = null;
      return;
    }
    closeWindow();
  }

  onMount(() => {
    unsubscribeDateFormat = Events.On("dateFormatChanged", (event) => {
      setDateFormat(event.data);
    });
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });

    return () => {
      if (unsubscribeDateFormat) {
        unsubscribeDateFormat();
        unsubscribeDateFormat = null;
      }
      if (unsubscribeTheme) {
        unsubscribeTheme();
        unsubscribeTheme = null;
      }
    };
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

<svelte:window onkeydown={handleKeydown} />

<div class="export-window">
  <fieldset class="export-group">
    <legend>Date Range</legend>
    <div class="range-row">
      <div class="date-field">
        <label for="export-from">From</label>
        <div class="date-wrap">
          <input
            id="export-from"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
            maxlength="10"
            placeholder={datePlaceholder($dateFormat)}
            value={fromText}
            onfocus={handleFromFocus}
            oninput={handleFromInput}
            onblur={handleFromBlur}
          />
          <button
            type="button"
            class="calendar-toggle"
            aria-label="Choose start date"
            title="Choose date"
            onclick={() => toggleCalendar("from")}
          >
            ▾
          </button>
          {#if calendarFor === "from"}
            {@render calendarPopover("from")}
          {/if}
        </div>
      </div>

      <div class="date-field">
        <label for="export-to">To</label>
        <div class="date-wrap">
          <input
            id="export-to"
            type="text"
            inputmode="numeric"
            autocomplete="off"
            spellcheck="false"
            maxlength="10"
            placeholder={datePlaceholder($dateFormat)}
            value={toText}
            onfocus={handleToFocus}
            oninput={handleToInput}
            onblur={handleToBlur}
          />
          <button
            type="button"
            class="calendar-toggle"
            aria-label="Choose end date"
            title="Choose date"
            onclick={() => toggleCalendar("to")}
          >
            ▾
          </button>
          {#if calendarFor === "to"}
            {@render calendarPopover("to")}
          {/if}
        </div>
      </div>
    </div>
    <p class="hint">Leave a date empty to include everything on that side.</p>
  </fieldset>

  <fieldset class="export-group">
    <legend>File</legend>
    <div class="file-row">
      <button
        type="button"
        class="choose-button"
        onclick={chooseFile}
        disabled={choosingFile || exporting}
      >
        {choosingFile ? "Choosing…" : "Choose File…"}
      </button>
      <span class="file-path" title={filePath}>
        {filePath || "No file selected"}
      </span>
    </div>
    <div class="separator-row">
      <label for="export-separator">CSV Separator</label>
      <select id="export-separator" bind:value={separator} disabled={exporting}>
        {#each SEPARATORS as option (option.value)}
          <option value={option.value}>{option.label}</option>
        {/each}
      </select>
    </div>
  </fieldset>

  <p class="message {messageIsError ? 'error' : ''}" role="status">{message}</p>

  <div class="button-group">
    <button
      type="button"
      class="export-button"
      onclick={exportLoggings}
      disabled={exporting}
    >
      {exporting ? "Exporting…" : "Export"}
    </button>
    <button
      type="button"
      class="close-button"
      onclick={closeWindow}
      disabled={exporting}
    >
      Close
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

  .export-window {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 100%;
    height: 100%;
    padding: 10px 14px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
  }

  .export-group {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 0;
    padding: 6px 12px 8px;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
  }

  .export-group legend {
    padding: 0 4px;
    font-size: 10pt;
    font-weight: bold;
    color: var(--accent);
    /* A fieldset with display:flex makes its legend a flex item; the default
       align-items:stretch would stretch it full-width and erase the top
       border (the legend's width is gapped out of the border by spec). */
    align-self: flex-start;
    width: auto;
  }

  .range-row {
    display: flex;
    gap: 16px;
  }

  .date-field {
    display: flex;
    flex-direction: column;
    gap: 3px;
    flex: 1 1 0;
    min-width: 0;
  }

  .date-field label {
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
  }

  .date-wrap {
    position: relative;
    min-width: 0;
  }

  input,
  select {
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

  input:focus,
  select:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(0, 217, 255, 0.2);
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

  .hint {
    margin: 0;
    font-size: 9pt;
    opacity: 0.75;
  }

  .file-row {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .choose-button,
  .export-button,
  .close-button {
    padding: 5px 13px;
    border-radius: 4px;
    font-weight: bold;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.3s;
    white-space: nowrap;
  }

  .choose-button {
    flex: 0 0 auto;
  }

  .file-path {
    flex: 1 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 0.8rem;
    color: var(--fg-muted);
  }

  .separator-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .separator-row label {
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
    min-width: 100px;
  }

  .separator-row select {
    flex: 1 1 auto;
  }

  .message {
    margin: 0;
    min-height: 1.2em;
    font-size: 0.8rem;
    overflow-wrap: anywhere;
  }

  .message.error {
    color: var(--danger);
  }

  .button-group {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: auto;
  }

  button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  /* While writing the file the button is busy, not unavailable. */
  .export-button:disabled {
    cursor: wait;
  }
</style>
