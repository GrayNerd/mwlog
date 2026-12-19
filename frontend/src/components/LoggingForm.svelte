<script>
  import { onMount, tick } from "svelte";
  import {
    PickQSLAttachment,
    PickAudioAttachment,
    ViewQSLAttachment,
    DeleteQSLAttachment,
    DeleteAudioAttachment,
    ShowAudioPlayerWindow,
  } from "../../bindings/mwlog/app.js";
  import { distanceUnit, formatDistance, formatBearing } from "../units.js";
  import { canonicalCountry, countriesMatching } from "../countries.js";
  import { timeZone, nowInZone } from "../timezone.js";
  import {
    dateFormat,
    datePlaceholder,
    formatDate,
    parseDateInput,
  } from "../dateformat.js";

  let {
    formData = $bindable(),
    customLabels = {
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
    },
    stateValid = true,
    autoUpdateEnabled = true,
    loading = false,
    toggleAutoUpdate,
    markFormEdited,
    showQSLInfo = false,
    handleStateInput,
    handleStateKeydown,
    handleStateSelect,
    handleCallsignInput,
    handleCityBlur,
    handleCountryInput,
    handleFrequencyInput,
    handleCoordinateInput,
    handleCoordinateBlur,
    resetForm,
    handleClearForm,
    handleSubmit,
    updateDateTimeFields,
    locationOptions = [],
    receiverOptions = [],
    antennaOptions = [],
  } = $props();

  // Country mapping for states/provinces
  const stateToCountry = {
    // US States -> United States
    AL: "United States",
    AK: "United States",
    AZ: "United States",
    AR: "United States",
    CA: "United States",
    CO: "United States",
    CT: "United States",
    DE: "United States",
    FL: "United States",
    GA: "United States",
    HI: "United States",
    ID: "United States",
    IL: "United States",
    IN: "United States",
    IA: "United States",
    KS: "United States",
    KY: "United States",
    LA: "United States",
    ME: "United States",
    MD: "United States",
    MA: "United States",
    MI: "United States",
    MN: "United States",
    MS: "United States",
    MO: "United States",
    MT: "United States",
    NE: "United States",
    NV: "United States",
    NH: "United States",
    NJ: "United States",
    NM: "United States",
    NY: "United States",
    NC: "United States",
    ND: "United States",
    OH: "United States",
    OK: "United States",
    OR: "United States",
    PA: "United States",
    RI: "United States",
    SC: "United States",
    SD: "United States",
    TN: "United States",
    TX: "United States",
    UT: "United States",
    VT: "United States",
    VA: "United States",
    WA: "United States",
    WV: "United States",
    WI: "United States",
    WY: "United States",
    // Canadian Provinces -> Canada
    AB: "Canada",
    BC: "Canada",
    MB: "Canada",
    NB: "Canada",
    NL: "Canada",
    NS: "Canada",
    NT: "Canada",
    NU: "Canada",
    ON: "Canada",
    PE: "Canada",
    QC: "Canada",
    SK: "Canada",
    YT: "Canada",
  };

  const statesAndProvinces = Object.keys(stateToCountry);

  // The country field is an autocomplete over the reference list in
  // countries.js. Typed text only filters the list; the value saved with the
  // logging is always a name from that list (aliases such as "United States"
  // are mapped to their reference-list spelling).
  let countryText = $state("");
  let countryOpen = $state(false);
  let countryFocused = $state(false);
  let countryInvalid = $state(false);
  let countryActive = $state(-1);
  let lastValidCountry = "";
  let countryMatches = $derived(countriesMatching(countryText));

  // Keep the field in sync when another part of the form fills in the country
  // (an FCC lookup or the state/province picker).
  $effect(() => {
    if (!countryFocused && formData.country !== countryText) {
      const canonical = canonicalCountry(formData.country);
      countryText = canonical || formData.country || "";
      lastValidCountry = canonical || "";
      countryInvalid = !canonical && String(formData.country ?? "").trim() !== "";
      if (canonical && formData.country !== canonical) {
        // The parent owns formData; commit through its callback instead of
        // mutating the bound prop from an effect.
        handleCountryInput(canonical);
      }
    }
  });

  function handleCountryFocus() {
    countryFocused = true;
    countryOpen = true;
    countryActive = -1;
  }

  /**
   * @param {Event} event
   */
  function handleCountryInputEvent(event) {
    countryText = inputValue(event);
    countryOpen = true;
    countryActive = -1;
    countryInvalid = false;
    handleCountryInput(event);
  }

  function commitCountry(name) {
    markFormEdited?.();
    countryText = name;
    formData.country = name;
    lastValidCountry = name;
    countryInvalid = false;
    countryOpen = false;
    countryActive = -1;
    handleCountryInput(name);
  }

  function handleCountryBlur() {
    countryFocused = false;
    countryOpen = false;

    const canonical = canonicalCountry(countryText);
    if (canonical) {
      if (canonical !== formData.country) {
        formData.country = canonical;
        handleCountryInput(canonical);
      }
      countryText = canonical;
      lastValidCountry = canonical;
      countryInvalid = false;
    } else if (countriesMatching(countryText).length === 1) {
      // Tabbing out with a single suggestion left accepts it, just like
      // choosing it from the dropdown.
      commitCountry(countriesMatching(countryText)[0]);
    } else {
      // Keep the text visible and mark it invalid; submitting is blocked until
      // it matches a country from the list.
      countryInvalid = countryText.trim() !== "";
    }
  }

  function handleCountryKeydown(event) {
    const count = countryMatches.length;

    if (event.key === "ArrowDown") {
      event.preventDefault();
      countryOpen = true;
      if (count) {
        countryActive = countryActive < 0 ? 0 : (countryActive + 1) % count;
        scrollCountryOptionIntoView();
      }
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      countryOpen = true;
      if (count) {
        countryActive = countryActive <= 0 ? count - 1 : countryActive - 1;
        scrollCountryOptionIntoView();
      }
    } else if (event.key === "Enter") {
      if (countryOpen && countryActive >= 0 && countryActive < count) {
        event.preventDefault();
        commitCountry(countryMatches[countryActive]);
      } else if (countryOpen) {
        const canonical = canonicalCountry(countryText);
        if (canonical) {
          event.preventDefault();
          commitCountry(canonical);
        }
      }
    } else if (event.key === "Escape") {
      if (countryOpen) {
        event.preventDefault();
        countryOpen = false;
        countryActive = -1;
        countryText = lastValidCountry;
        formData.country = lastValidCountry;
        countryInvalid = false;
        handleCountryInput(lastValidCountry);
      }
    } else if (event.key === "Tab") {
      if (
        countryOpen &&
        countryActive >= 0 &&
        countryActive < countryMatches.length
      ) {
        // Accept the highlighted row, then let Tab move to the next field.
        commitCountry(countryMatches[countryActive]);
      } else {
        countryOpen = false;
      }
    }
  }

  function selectCountry(name) {
    commitCountry(name);
  }

  function scrollCountryOptionIntoView() {
    tick().then(() => {
      document
        .getElementById(`country-option-${countryActive}`)
        ?.scrollIntoView({ block: "nearest" });
    });
  }

  // Days is calculated from the stored ISO dates: date_rcvd - date_sent.
  function daysBetween(startDate, endDate) {
    if (!startDate || !endDate) return "";
    const start = Date.parse(`${startDate}T00:00:00Z`);
    const end = Date.parse(`${endDate}T00:00:00Z`);
    if (!Number.isFinite(start) || !Number.isFinite(end)) return "";
    return String(Math.round((end - start) / 86400000));
  }

  // The QSL dates use text fields shown in the Settings date format plus a
  // small built-in calendar popup. WebKitGTK's native type="date" picker does
  // not reliably commit the picked day inside this form.
  let dateText = $state("");
  let dateEditing = $state(false);
  let dateSentText = $state("");
  let dateSentEditing = $state(false);
  let dateRcvdText = $state("");
  let dateRcvdEditing = $state(false);

  $effect(() => {
    if (!dateEditing) {
      dateText = formData.date ? formatDate(formData.date, $dateFormat) : "";
    }
  });

  $effect(() => {
    if (!dateSentEditing) {
      dateSentText = formData.qslSentDate
        ? formatDate(formData.qslSentDate, $dateFormat)
        : "";
    }
  });

  $effect(() => {
    if (!dateRcvdEditing) {
      dateRcvdText = formData.dateRcvd
        ? formatDate(formData.dateRcvd, $dateFormat)
        : "";
    }
  });

  function handleDateFocus() {
    dateEditing = true;
  }

  function handleDateInput(event) {
    const text = event.target.value;
    dateText = text;
    formData.date = parseDateInput(text, $dateFormat) || "";
    updateDateTimeFields();
  }

  function handleDateBlur() {
    dateEditing = false;
    updateDateTimeFields();
  }

  function handleDateSentFocus() {
    dateSentEditing = true;
  }

  function handleDateSentInput(event) {
    const text = event.target.value;
    dateSentText = text;
    formData.qslSentDate = parseDateInput(text, $dateFormat) || "";
  }

  function handleDateSentBlur() {
    dateSentEditing = false;
  }

  function handleDateRcvdFocus() {
    dateRcvdEditing = true;
  }

  function handleDateRcvdInput(event) {
    const text = event.target.value;
    dateRcvdText = text;
    formData.dateRcvd = parseDateInput(text, $dateFormat) || "";
  }

  function handleDateRcvdBlur() {
    dateRcvdEditing = false;
  }

  const MONTH_NAMES = [
    "January", "February", "March", "April", "May", "June",
    "July", "August", "September", "October", "November", "December",
  ];
  const WEEKDAY_NAMES = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"];

  let calendarFor = $state(null); // "sent" | "rcvd" | null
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
    if (kind === "date") return formData.date;
    if (kind === "sent") return formData.qslSentDate;
    return formData.dateRcvd;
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
    markFormEdited?.();
    if (kind === "date") {
      formData.date = iso;
      dateEditing = false;
      updateDateTimeFields();
    } else if (kind === "sent") {
      formData.qslSentDate = iso;
      dateSentEditing = false;
    } else {
      formData.dateRcvd = iso;
      dateRcvdEditing = false;
    }
    calendarFor = null;
  }

  let qslDays = $derived(daysBetween(formData.qslSentDate, formData.dateRcvd));
  let hasReportLabels = $derived(
    Boolean(
      customLabels?.report1 ||
        customLabels?.report2 ||
        customLabels?.report3 ||
        customLabels?.report4 ||
        customLabels?.report5 ||
        customLabels?.report6
    )
  );

  // Computed property for time validation
  let isTimeValid = $derived.by(() => {
    if (!formData.time) return false;
    if (!/^\d{4}$/.test(formData.time)) return false;

    const hours = parseInt(formData.time.substring(0, 2));
    const minutes = parseInt(formData.time.substring(2, 4));

    return (
      !isNaN(hours) &&
      !isNaN(minutes) &&
      hours >= 0 &&
      hours <= 23 &&
      minutes >= 0 &&
      minutes <= 59
    );
  });

  function validateFrequency() {
    if (!formData.frequency) return false;
    const freq = parseFloat(formData.frequency);
    return !isNaN(freq) && freq >= 530 && freq <= 1700;
  }

  function shouldUppercaseCallsign(callsign) {
    if (!callsign || callsign.trim() === "") return false;

    const trimmed = callsign.trim();

    // Check if it's a single word (no spaces)
    if (trimmed.includes(" ")) return false;

    // Check length (6 or less characters)
    if (trimmed.length > 6) return false;

    // Check pattern: letters only, possibly followed by numbers
    // Pattern: ^[A-Za-z]+[0-9]*$ - starts with letters, ends with optional numbers
    const validPattern = /^[A-Za-z]+[0-9]*$/;
    if (!validPattern.test(trimmed)) return false;

    return true;
  }

  // Format functions
  function getFormattedDate() {
    return nowInZone($timeZone).date;
  }

  function getFormattedTime() {
    return nowInZone($timeZone).time;
  }

  /** @param {Event} event */
  function inputValue(event) {
    return /** @type {HTMLInputElement} */ (event.target).value;
  }

  async function handleQSLAttachmentClick() {
    try {
      if (formData.hasQslAttach) {
        await ViewQSLAttachment(Number(formData.id) || 0);
        return;
      }
      const picked = await PickQSLAttachment(Number(formData.id) || 0);
      if (picked) {
        formData.hasQslAttach = true;
      }
    } catch (err) {
      console.error("Could not open QSL attachment:", err);
    }
  }

  // QSL deletion is confirmed in an in-app dialog: the image is removed from
  // the database record permanently, so the user must agree before we act.
  let showQSLDeleteDialog = $state(false);
  let qslDeleteBusy = $state(false);
  let qslDeleteError = $state("");
  let qslCancelButton = $state();

  async function requestQSLDelete() {
    qslDeleteError = "";
    showQSLDeleteDialog = true;
    await tick();
    qslCancelButton?.focus();
  }

  function cancelQSLDelete() {
    if (qslDeleteBusy) return;
    showQSLDeleteDialog = false;
  }

  async function confirmQSLDelete() {
    if (qslDeleteBusy) return;
    qslDeleteBusy = true;
    qslDeleteError = "";
    try {
      await DeleteQSLAttachment(Number(formData.id) || 0);
      formData.hasQslAttach = false;
      showQSLDeleteDialog = false;
    } catch (err) {
      qslDeleteError = `Could not delete the QSL attachment: ${err}`;
    } finally {
      qslDeleteBusy = false;
    }
  }

  function handleDeleteDialogKeydown(event) {
    if (event.key !== "Escape") return;
    if (showQSLDeleteDialog) {
      event.preventDefault();
      cancelQSLDelete();
    } else if (showAudioDeleteDialog) {
      event.preventDefault();
      cancelAudioDelete();
    }
  }

  // Audio deletion gets the same confirmation as the QSL: the clip is removed
  // from the database record permanently, so the user must agree first.
  let showAudioDeleteDialog = $state(false);
  let audioDeleteBusy = $state(false);
  let audioDeleteError = $state("");
  let audioCancelButton = $state();

  async function requestAudioDelete() {
    audioDeleteError = "";
    showAudioDeleteDialog = true;
    await tick();
    audioCancelButton?.focus();
  }

  function cancelAudioDelete() {
    if (audioDeleteBusy) return;
    showAudioDeleteDialog = false;
  }

  async function confirmAudioDelete() {
    if (audioDeleteBusy) return;
    audioDeleteBusy = true;
    audioDeleteError = "";
    try {
      await DeleteAudioAttachment(Number(formData.id) || 0);
      formData.hasAudioAttach = false;
      showAudioDeleteDialog = false;
    } catch (err) {
      audioDeleteError = `Could not delete the audio attachment: ${err}`;
    } finally {
      audioDeleteBusy = false;
    }
  }

  async function handleAudioClick() {
    try {
      const loggingID = Number(formData.id) || 0;
      if (!formData.hasAudioAttach) {
        const picked = await PickAudioAttachment(loggingID);
        if (picked) {
          formData.hasAudioAttach = true;
        }
        return;
      }
      // Playback happens in its own window, so nothing is drawn on the form.
      await ShowAudioPlayerWindow(loggingID);
    } catch (err) {
      console.error("Could not open the audio attachment:", err);
    }
  }

  onMount(() => {
    // Initialize form with current date/time if not already set
    if (!formData.date) {
      formData.date = getFormattedDate();
    }
    if (!formData.time) {
      formData.time = getFormattedTime();
    }
    updateDateTimeFields();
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

<div class="form-container" class:country-open={countryOpen} class:calendar-open={calendarFor !== null}>
  <form
    onsubmit={handleSubmit}
    oninput={markFormEdited}
    onchange={markFormEdited}
  >
    <!-- First Line: All fields except Notes -->
    <div class="form-section">
      <div class="form-row compact-line">
        <div class="input-group compact date-time-group">
          <div class="clock-container">
            <button
              type="button"
              class="clock-button {autoUpdateEnabled
                ? 'clock-enabled'
                : 'clock-disabled'}"
              onclick={toggleAutoUpdate}
              title={autoUpdateEnabled
                ? "Auto-update enabled - Click to disable"
                : "Auto-update disabled - Click to enable"}
            >
              <svg
                class="clock-face"
                width="24"
                height="24"
                viewBox="0 0 24 24"
                fill="none"
              >
                <circle
                  cx="12"
                  cy="12"
                  r="11"
                  stroke="var(--accent)"
                  stroke-width="2"
                  fill="var(--bg-alt)"
                />
                <circle cx="12" cy="12" r="1.5" fill="var(--accent)" />
                <line
                  x1="12"
                  y1="12"
                  x2="12"
                  y2="5"
                  stroke="var(--accent)"
                  stroke-width="2.5"
                  stroke-linecap="round"
                />
                <line
                  x1="12"
                  y1="12"
                  x2="16.5"
                  y2="12"
                  stroke="var(--accent)"
                  stroke-width="2"
                  stroke-linecap="round"
                />
              </svg>

              {#if !autoUpdateEnabled}
                <svg
                  class="not-symbol"
                  width="24"
                  height="24"
                  viewBox="0 0 24 24"
                  fill="none"
                >
                  <line
                    x1="6"
                    y1="6"
                    x2="18"
                    y2="18"
                    stroke="#ff4444"
                    stroke-width="3"
                    stroke-linecap="round"
                    opacity="0.7"
                  />
                  <line
                    x1="18"
                    y1="6"
                    x2="6"
                    y2="18"
                    stroke="#ff4444"
                    stroke-width="3"
                    stroke-linecap="round"
                    opacity="0.7"
                  />
                </svg>
              {/if}
            </button>
          </div>
          <label for="date">Date</label>
          <div class="qsl-date-wrap main-date-wrap">
            <input
              id="date"
              class="qsl-sent-date"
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
              required
              class:field-valid={formData.date}
              class:field-empty={!formData.date}
            />
            <button
              type="button"
              class="calendar-toggle"
              aria-label="Choose logging date"
              title="Choose date"
              onclick={() => toggleCalendar("date")}
            >
              ▾
            </button>
            {#if calendarFor === "date"}
              {@render calendarPopover("date")}
            {/if}
          </div>
        </div>

        <div class="input-group compact time-group">
          <label for="time">Time</label>
          <input
            id="time"
            type="text"
            bind:value={formData.time}
            oninput={updateDateTimeFields}
            required
            pattern="([01][0-9]|2[0-3])[0-5][0-9]"
            maxlength="4"
            title="Enter time as HHMM (00-23 hours, 00-59 minutes)"
            class:field-valid={isTimeValid && formData.time}
            class:field-invalid={formData.time && !isTimeValid}
            class:field-empty={!formData.time}
          />
        </div>

        <div class="input-group compact freq-group">
          <label for="frequency">Freq</label>
          <input
            onwheel={(e) => e.preventDefault()}
            oninput={(e) => (formData.frequency = inputValue(e))}
            onchange={handleFrequencyInput}
            onblur={handleFrequencyInput}
            id="frequency"
            type="number"
            step="1"
            value={formData.frequency}
            required
            min="530"
            max="1700"
            class:field-valid={validateFrequency() && formData.frequency}
            class:field-invalid={formData.frequency &&
              !validateFrequency()}
            class:field-empty={!formData.frequency}
          />
        </div>

        <div class="input-group compact callsign-group">
          <label for="callSign">Callsign</label>
          <input
            id="callSign"
            type="text"
            bind:value={formData.callSign}
            onblur={handleCallsignInput}
            required
            class:field-valid={formData.callSign}
            class:field-empty={!formData.callSign}
          />
        </div>

        <div class="input-group compact city-group">
          <label for="city">City</label>
          <input
            id="city"
            type="text"
            bind:value={formData.city}
            maxlength="50"
            class:field-valid={formData.city}
            class:field-empty={!formData.city}
            onblur={handleCityBlur}
          />
        </div>

        <div class="input-group compact state-group">
          <label for="state">State/Prov</label>
          <div class="state-input-container">
            <input
              id="state"
              type="text"
              bind:value={formData.state}
              oninput={handleStateInput}
              onkeydown={handleStateKeydown}
              maxlength="2"
              style="text-transform: uppercase;"
              class:field-valid={stateValid && formData.state}
              class:field-invalid={formData.state && !stateValid}
              class:field-empty={!formData.state}
            />
            <select
              onchange={handleStateSelect}
              class="state-dropdown"
              tabindex="-1"
            >
              <option value="">Select...</option>
              {#each statesAndProvinces as state}
                <option value={state}>{state}</option>
              {/each}
            </select>
          </div>
        </div>

        <div class="input-group compact country-group">
          <label for="country">Country</label>
          <div class="country-input-container">
            <input
              id="country"
              type="text"
              bind:value={countryText}
              onfocus={handleCountryFocus}
              oninput={handleCountryInputEvent}
              onkeydown={handleCountryKeydown}
              onblur={handleCountryBlur}
              autocomplete="off"
              spellcheck="false"
              maxlength="80"
              placeholder="Type to search..."
              role="combobox"
              aria-autocomplete="list"
              aria-expanded={countryOpen}
              aria-controls="country-options"
              aria-activedescendant={countryActive >= 0
                ? `country-option-${countryActive}`
                : undefined}
              aria-invalid={countryInvalid}
              class:field-valid={formData.country && !countryInvalid}
              class:field-invalid={countryInvalid}
              class:field-empty={!formData.country}
            />
            {#if countryOpen}
              <ul
                id="country-options"
                class="country-dropdown"
                role="listbox"
                aria-label="Countries"
                onmousedown={(event) => event.preventDefault()}
              >
                {#if countryMatches.length}
                  {#each countryMatches as country, index (country)}
                    <li
                      id={`country-option-${index}`}
                      role="option"
                      aria-selected={index === countryActive}
                      class:active={index === countryActive}
                      onmouseenter={() => (countryActive = index)}
                      onmousedown={(event) => {
                        event.preventDefault();
                        selectCountry(country);
                      }}
                    >
                      {country}
                    </li>
                  {/each}
                {:else}
                  <li class="country-no-results">No matching countries</li>
                {/if}
              </ul>
            {/if}
          </div>
        </div>

        <div class="input-group compact power-group">
          <label for="power">Power</label>
          <input
            id="power"
            type="text"
            bind:value={formData.power}
            maxlength="20"
            tabindex="-1"
            title="Day or night power from the FCC list; click to edit"
            class:field-valid={formData.power}
            class:field-empty={!formData.power}
          />
        </div>

        <!-- Add location information display here -->
        <div class="location-info">
          <div class="location-row">
            <div class="location-pair coordinate-pair">
              <label class="location-label" for="latitude">Latitude:</label>
              <input
                id="latitude"
                class="location-input location-number"
                type="text"
                inputmode="decimal"
                autocomplete="off"
                spellcheck="false"
                maxlength="12"
                placeholder="0.000"
                title="Decimal degrees (3 decimal places)"
                bind:value={formData.latitude}
                oninput={(event) =>
                  handleCoordinateInput("latitude", inputValue(event))}
                onblur={() => handleCoordinateBlur("latitude")}
              />
            </div>
            <div class="location-pair coordinate-pair">
              <label class="location-label" for="longitude">Longitude:</label>
              <input
                id="longitude"
                class="location-input location-number"
                type="text"
                inputmode="decimal"
                autocomplete="off"
                spellcheck="false"
                maxlength="12"
                placeholder="0.000"
                title="Decimal degrees (3 decimal places)"
                bind:value={formData.longitude}
                oninput={(event) =>
                  handleCoordinateInput("longitude", inputValue(event))}
                onblur={() => handleCoordinateBlur("longitude")}
              />
            </div>
          </div>
          <div class="location-row">
            <div class="location-pair">
              <span class="location-label">Distance: </span>
              <span class="location-value location-number"
                >{formatDistance(formData.distance, $distanceUnit)}</span
              >
            </div>
            <div class="location-pair">
              <span class="location-label">Bearing: </span>
              <span class="location-value location-number"
                >{formatBearing(formData.bearing)}</span
              >
            </div>
          </div>
          <div class="location-row">
            <div class="location-pair">
              <span class="location-label">Sunrise: </span>
              <span class="location-value location-number"
                >{formData.sunrise}</span
              >
            </div>
            <div class="location-pair">
              <span class="location-label">Sunset: </span>
              <span class="location-value location-number"
                >{formData.sunset}</span
              >
            </div>
          </div>
        </div>

        <div class="input-group notes-full-width">
          <label for="notes">Notes</label>
          <textarea
            id="notes"
            bind:value={formData.notes}
            rows="2"
            maxlength="500"
            class:field-valid={formData.notes}
            class:field-empty={!formData.notes}
          ></textarea>
          <div class="char-count">{formData.notes.length}/500</div>
        </div>

        {#if customLabels?.extra1 || customLabels?.extra2 || customLabels?.extra3 || customLabels?.extra4}
          <div class="extra-divider"></div>
          <div class="extra-fields">
            {#if customLabels?.extra1}
              <div class="input-group compact">
                <label for="extra1">{customLabels.extra1}</label>
                <input id="extra1" type="text" bind:value={formData.extra1} />
              </div>
            {/if}
            {#if customLabels?.extra2}
              <div class="input-group compact">
                <label for="extra2">{customLabels.extra2}</label>
                <input id="extra2" type="text" bind:value={formData.extra2} />
              </div>
            {/if}
            {#if customLabels?.extra3}
              <div class="input-group compact">
                <label for="extra3">{customLabels.extra3}</label>
                <input id="extra3" type="text" bind:value={formData.extra3} />
              </div>
            {/if}
            {#if customLabels?.extra4}
              <div class="input-group compact">
                <label for="extra4">{customLabels.extra4}</label>
                <input id="extra4" type="text" bind:value={formData.extra4} />
              </div>
            {/if}
          </div>
        {/if}

        {#if showQSLInfo || hasReportLabels}
          <div class="form-divider"></div>
        {/if}

        <div
          class="qsl-section"
          class:has-report={hasReportLabels}
          class:qsl-hidden={!showQSLInfo}
        >
        {#if showQSLInfo}
        <div class="qsl-row">
          <div class="input-group compact qsl-info-group">
            <label for="qslInfo">QSL Info</label>
            <input
              id="qslInfo"
              type="text"
              bind:value={formData.qslInfo}
              maxlength="500"
            />
          </div>

          <div class="qsl-sent-group">
            <label class="qsl-checkbox" for="qslSent">
              <input id="qslSent" type="checkbox" bind:checked={formData.qslSent} />
              QSL Sent
            </label>
            {#if formData.qslSent}
              <div class="qsl-sent-date-group">
                <div class="qsl-date-wrap">
                  <input
                    id="qslSentDate"
                    class="qsl-sent-date"
                    aria-label="Date Sent"
                    type="text"
                    inputmode="numeric"
                    autocomplete="off"
                    spellcheck="false"
                    maxlength="10"
                    placeholder={datePlaceholder($dateFormat)}
                    value={dateSentText}
                    onfocus={handleDateSentFocus}
                    oninput={handleDateSentInput}
                    onblur={handleDateSentBlur}
                  />
                  <button
                    type="button"
                    class="calendar-toggle"
                    aria-label="Choose Date Sent"
                    title="Choose date"
                    onclick={() => toggleCalendar("sent")}
                  >
                    ▾
                  </button>
                  {#if calendarFor === "sent"}
                    {@render calendarPopover("sent")}
                  {/if}
                </div>
              </div>
            {/if}
          </div>
        </div>

        <div class="qsl-actions-row">
          <label class="qsl-checkbox">
            <input type="checkbox" bind:checked={formData.qslPaper} />
            Paper QSL
          </label>
          <label class="qsl-checkbox">
            <input type="checkbox" bind:checked={formData.qslEmail} />
            Electronic QSL
          </label>
          {#if formData.qslPaper || formData.qslEmail}
            <div class="date-rcvd-group">
              <label class="date-rcvd-label" for="dateRcvd">Received</label>
              <div class="qsl-date-wrap">
                <input
                  id="dateRcvd"
                  class="qsl-sent-date"
                  type="text"
                  inputmode="numeric"
                  autocomplete="off"
                  spellcheck="false"
                  maxlength="10"
                  placeholder={datePlaceholder($dateFormat)}
                  value={dateRcvdText}
                  onfocus={handleDateRcvdFocus}
                  oninput={handleDateRcvdInput}
                  onblur={handleDateRcvdBlur}
                />
                <button
                  type="button"
                  class="calendar-toggle"
                  aria-label="Choose Received date"
                  title="Choose date"
                  onclick={() => toggleCalendar("rcvd")}
                >
                  ▾
                </button>
                {#if calendarFor === "rcvd"}
                  {@render calendarPopover("rcvd")}
                {/if}
              </div>
            </div>
          {/if}
          {#if formData.dateRcvd && formData.qslSentDate}
            <div class="date-rcvd-group">
              <label class="date-rcvd-label" for="qslDays">Days</label>
              <input
                id="qslDays"
                class="qsl-sent-date days-value"
                type="text"
                readonly
                tabindex="-1"
                value={qslDays}
              />
            </div>
          {/if}
          <button
            type="button"
            class="attach-button"
            onclick={handleQSLAttachmentClick}
          >
            {formData.hasQslAttach ? "View" : "Attach"}
          </button>
          {#if formData.hasQslAttach}
            <button
              type="button"
              class="qsl-delete-button"
              onclick={requestQSLDelete}
              title="Delete the attached QSL image"
            >
              Delete
            </button>
          {/if}
          <span class="audio-label">Audio</span>
          <button
            type="button"
            class="audio-button"
            onclick={handleAudioClick}
          >
            {formData.hasAudioAttach ? "Play" : "Load"}
          </button>
          {#if formData.hasAudioAttach}
            <button
              type="button"
              class="audio-delete-button"
              onclick={requestAudioDelete}
              title="Delete the attached audio clip"
            >
              Delete
            </button>
          {/if}
        </div>
        {/if}

        {#if hasReportLabels}
          <fieldset class="report-box">
            <legend>Reports</legend>
            <div class="report-columns">
              <div class="report-column">
                {#if customLabels?.report1}
                  <label class="report-checkbox">
                    <input type="checkbox" bind:checked={formData.report1} />
                    {customLabels.report1}
                  </label>
                {/if}
                {#if customLabels?.report2}
                  <label class="report-checkbox">
                    <input type="checkbox" bind:checked={formData.report2} />
                    {customLabels.report2}
                  </label>
                {/if}
                {#if customLabels?.report3}
                  <label class="report-checkbox">
                    <input type="checkbox" bind:checked={formData.report3} />
                    {customLabels.report3}
                  </label>
                {/if}
              </div>
              <div class="report-column">
                {#if customLabels?.report4}
                  <label class="report-checkbox">
                    <input type="checkbox" bind:checked={formData.report4} />
                    {customLabels.report4}
                  </label>
                {/if}
                {#if customLabels?.report5}
                  <label class="report-checkbox">
                    <input type="checkbox" bind:checked={formData.report5} />
                    {customLabels.report5}
                  </label>
                {/if}
                {#if customLabels?.report6}
                  <label class="report-checkbox">
                    <input type="checkbox" bind:checked={formData.report6} />
                    {customLabels.report6}
                  </label>
                {/if}
              </div>
            </div>
          </fieldset>
        {/if}
        </div>
      </div>
    </div>

    <div class="button-group">
      <div class="shack-fields">
        <div class="shack-field">
          <label for="logging-location">Location</label>
          <select id="logging-location" bind:value={formData.location}>
            <option value="">(none)</option>
            {#each locationOptions as name (name)}
              <option value={name}>{name}</option>
            {/each}
            {#if formData.location && !locationOptions.includes(formData.location)}
              <option value={formData.location}>{formData.location}</option>
            {/if}
          </select>
        </div>
        <div class="shack-field">
          <label for="logging-receiver">Receiver</label>
          <select id="logging-receiver" bind:value={formData.receiver}>
            <option value="">(none)</option>
            {#each receiverOptions as name (name)}
              <option value={name}>{name}</option>
            {/each}
            {#if formData.receiver && !receiverOptions.includes(formData.receiver)}
              <option value={formData.receiver}>{formData.receiver}</option>
            {/if}
          </select>
        </div>
        <div class="shack-field">
          <label for="logging-antenna">Antenna</label>
          <select id="logging-antenna" bind:value={formData.antenna}>
            <option value="">(none)</option>
            {#each antennaOptions as name (name)}
              <option value={name}>{name}</option>
            {/each}
            {#if formData.antenna && !antennaOptions.includes(formData.antenna)}
              <option value={formData.antenna}>{formData.antenna}</option>
            {/if}
          </select>
        </div>
      </div>

      <div class="form-buttons">
      {#if formData.id}
        <button type="submit" class="update-btn" disabled={loading}>
          {#if loading}Updating...{:else}Update Logging{/if}
        </button>
        <button
          type="button"
          onclick={resetForm}
          class="cancel-btn"
          disabled={loading}
        >
          Clear
        </button>
      {:else}
        <button
          type="button"
          onclick={handleClearForm}
          class="clear-btn"
          disabled={loading}
        >
          Clear
        </button>
        <button type="submit" disabled={loading}>
          {#if loading}Adding...{:else}Add Logging{/if}
        </button>
      {/if}
      </div>
    </div>
  </form>
</div>

<svelte:window onkeydown={handleDeleteDialogKeydown} />

{#if showQSLDeleteDialog}
  <div class="qsl-dialog-backdrop">
    <div
      class="qsl-dialog"
      role="dialog"
      aria-modal="true"
      aria-labelledby="qsl-delete-title"
      aria-describedby="qsl-delete-detail"
    >
      <h2 id="qsl-delete-title">Warning</h2>
      <p id="qsl-delete-detail" class="qsl-dialog-detail">
        This action is not reversible. The attached image will be permanently
        deleted from this logging's database record.
      </p>
      <p class="qsl-dialog-question">Do you want to continue?</p>
      {#if qslDeleteError}
        <p class="qsl-dialog-error" role="alert">{qslDeleteError}</p>
      {/if}
      <div class="qsl-dialog-buttons">
        <button
          type="button"
          class="qsl-dialog-cancel"
          bind:this={qslCancelButton}
          onclick={cancelQSLDelete}
          disabled={qslDeleteBusy}
        >
          No
        </button>
        <button
          type="button"
          class="qsl-dialog-confirm"
          onclick={confirmQSLDelete}
          disabled={qslDeleteBusy}
        >
          {qslDeleteBusy ? "Deleting…" : "Yes"}
        </button>
      </div>
    </div>
  </div>
{/if}

{#if showAudioDeleteDialog}
  <div class="qsl-dialog-backdrop">
    <div
      class="qsl-dialog"
      role="dialog"
      aria-modal="true"
      aria-labelledby="audio-delete-title"
      aria-describedby="audio-delete-detail"
    >
      <h2 id="audio-delete-title">Warning</h2>
      <p id="audio-delete-detail" class="qsl-dialog-detail">
        This action is not reversible. The attached audio clip will be
        permanently deleted from this logging's database record.
      </p>
      <p class="qsl-dialog-question">Do you want to continue?</p>
      {#if audioDeleteError}
        <p class="qsl-dialog-error" role="alert">{audioDeleteError}</p>
      {/if}
      <div class="qsl-dialog-buttons">
        <button
          type="button"
          class="qsl-dialog-cancel"
          bind:this={audioCancelButton}
          onclick={cancelAudioDelete}
          disabled={audioDeleteBusy}
        >
          No
        </button>
        <button
          type="button"
          class="qsl-dialog-confirm"
          onclick={confirmAudioDelete}
          disabled={audioDeleteBusy}
        >
          {audioDeleteBusy ? "Deleting…" : "Yes"}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .form-container {
    position: relative;
    background: var(--bg-alt);
    padding: 4px;
    padding-top: 8px;
    padding-bottom: 0px;
    border-radius: 10px;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid var(--accent);
    flex: 0 0 auto;
    min-width: 0;
    height: auto;
    overflow: hidden;
  }

  /* The country list opens below the field, extending past the form's fixed
   * height, so the form has to let it escape instead of clipping it. */
  .form-container.country-open,
  .form-container.calendar-open {
    z-index: 30;
    overflow: visible;
  }

  .form-section {
    margin-bottom: 8px;
  }

  .form-section:last-child {
    margin-bottom: 0;
  }

  .input-group {
    display: flex;
    flex-direction: column;
  }

  .input-group.compact {
    margin-bottom: 0;
  }

  .input-group.compact label {
    font-size: 0.8rem;
    margin-bottom: 3px;
  }

  /* Native date inputs render taller than text inputs, so pin every compact
   * field to the same height as the selects and keep the row aligned. */
  .input-group.compact input {
    height: 1.4rem;
  }

  /* Field sizing and looks come from the shared rule below so the main
   * window matches the Settings window's .input-field styling. */

  .input-group.notes-full-width {
    /* Sits directly below the fields, spanning through the Power column so
     * its right edge lines up with Power and it clears the location box. */
    grid-column: 1 / 9;
    grid-row: 2;
    width: 100%;
    min-width: 0;
    flex: 0 0 auto;
  }

  .input-group.notes-full-width > label {
    font-size: 0.8rem;
  }

  .input-group.notes-full-width textarea {
    height: 50px;
    resize: vertical;
    min-height: 50px;
    max-height: 50px;
  }

  .qsl-section {
    grid-column: 1 / 10;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    column-gap: 10px;
    row-gap: 4px;
    align-items: stretch;
  }

  .qsl-section.has-report {
    grid-template-columns: minmax(0, 1fr) 220px;
  }

  /* With the QSL block hidden the report box shrinks to just its entries and
     sits at the left edge, with the entries justified right on one row. */
  .qsl-section.qsl-hidden.has-report {
    grid-template-columns: minmax(0, 1fr);
  }

  .qsl-section.qsl-hidden .report-box {
    grid-column: 1 / -1;
    grid-row: 1;
    justify-self: start;
    width: fit-content;
    max-width: 100%;
    flex-direction: row;
    align-items: center;
    justify-content: flex-end;
    gap: 14px;
    margin-bottom: 0;
    padding: 4px 8px 6px;
  }

  /* The hidden layout is a single row, so the columns dissolve into it. */
  .qsl-section.qsl-hidden .report-columns,
  .qsl-section.qsl-hidden .report-column {
    display: contents;
  }

  .qsl-row {
    grid-column: 1;
    grid-row: 1;
    display: flex;
    align-items: stretch;
    gap: 10px;
    min-width: 0;
  }

  /* QSL Info matches one extra-field column: the extra fields span the form
   * width minus 8px right margin with a 20px column gap, so each column is
   * (100% - 28px) / 2. With the 220px report box present the row is 230px
   * narrower, hence the adjusted offset. */
  .qsl-info-group {
    flex: 0 0 calc(50% - 14px);
    width: calc(50% - 14px);
  }

  .qsl-section.has-report .qsl-info-group {
    flex-basis: calc(50% + 101px);
    width: calc(50% + 101px);
  }

  .qsl-sent-group {
    flex: 0 0 auto;
    display: flex;
    align-items: stretch;
    gap: 8px;
    margin: 0;
    white-space: nowrap;
  }

  /* Offset past the QSL Info label so the checkbox centres on the QSL Info
   * input field rather than the whole label+input row. */
  .qsl-sent-group .qsl-checkbox {
    align-self: stretch;
    box-sizing: border-box;
    padding-top: calc(0.8rem + 3px);
  }

  .qsl-sent-date-group {
    display: flex;
    flex-direction: column;
    min-width: 0;
    /* Keep the input aligned with the QSL Info input when its label is
     * omitted. */
    padding-top: calc(0.8rem + 3px);
  }

  .date-rcvd-group {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
  }

  .date-rcvd-label {
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
    white-space: nowrap;
  }

  .qsl-sent-date {
    width: 125px;
    min-width: 0;
    height: 1.4rem;
    padding: 0 4px;
    font-size: 0.8rem;
    font-weight: 400;
  }

  .qsl-sent-date.days-value {
    width: 55px;
    text-align: center;
  }

  .qsl-date-wrap {
    position: relative;
    width: 125px;
    min-width: 0;
  }

  .qsl-date-wrap.main-date-wrap {
    width: 100%;
  }

  .qsl-date-wrap .qsl-sent-date {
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

  .qsl-actions-row {
    grid-column: 1;
    grid-row: 2;
    display: flex;
    align-items: center;
    gap: 14px;
    flex-wrap: wrap;
    min-width: 0;
  }

  .report-box {
    grid-column: 2;
    grid-row: 1 / span 2;
    box-sizing: border-box;
    align-self: stretch;
    min-width: 0;
    /* Leave 8px of breathing room below the top separator (4px row gap + 4px)
     * and above the button-row separator (10px collapsed margin - 2px), with
     * the box spanning the space between them like the lat/long box. */
    margin: 4px 8px -2px 0;
    padding: 8px;
    background: var(--bg-header);
    border: 1px solid var(--accent);
    border-radius: 4px;
    font-size: 0.8rem;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 2px;
  }

  .report-box legend {
    /* Match the Settings window's fieldset legends, in the same weight as
       the form's input labels. */
    padding: 0 4px;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
    width: auto;
    align-self: flex-start;
  }

  .report-columns {
    display: flex;
    gap: 10px;
    min-width: 0;
    flex: 1 1 auto;
  }

  .report-column {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 2px;
    flex: 1 1 0;
    min-width: 0;
  }

  .report-checkbox {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
    cursor: pointer;
    line-height: 1.15;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  .report-checkbox input[type="checkbox"] {
    width: 15px;
    height: 15px;
    min-width: 15px;
    padding: 0;
    margin: 1px 0 0;
    accent-color: var(--accent);
  }

  .form-divider,
  .extra-divider {
    grid-column: 1 / 10;
    border-top: 1px solid var(--border-strong);
    height: 0;
  }

  /* Match the button-group separator's inset (the compact row's generic
   * child rule would otherwise reset margin-left to 0). */
  .form-row.compact-line > .form-divider,
  .form-row.compact-line > .extra-divider {
    margin-left: -32px;
    margin-right: 8px;
  }

  .qsl-checkbox {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
    cursor: pointer;
    white-space: nowrap;
  }

  .qsl-checkbox input[type="checkbox"] {
    width: 15px;
    height: 15px;
    min-width: 0;
    padding: 0;
    margin: 0;
    accent-color: var(--accent);
  }

  .audio-label {
    margin-left: 8px;
    font-size: 0.8rem;
    font-weight: 400;
    color: var(--accent);
  }

  /* Attach/View and Load/Play sit on the QSL actions row beside the date
     fields, so they use the same metrics as those inputs: 1.4rem tall with
     0.8rem text. They only have a class for this rule; colours stay with the
     shared button styling in theme.css. */
  .attach-button,
  .audio-button,
  .qsl-delete-button,
  .audio-delete-button {
    box-sizing: border-box;
    height: 1.4rem;
    padding: 0 7px;
    font-size: 0.8rem;
    font-weight: 400;
    line-height: 1.2;
    border-radius: 4px;
    cursor: pointer;
    white-space: nowrap;
  }

  /* QSL delete confirmation, matching the log list's delete dialog. */
  .qsl-dialog-backdrop {
    position: fixed;
    inset: 0;
    z-index: 100;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(0, 0, 0, 0.55);
  }

  .qsl-dialog {
    display: flex;
    flex-direction: column;
    gap: 8px;
    width: 360px;
    max-width: 90vw;
    padding: 16px;
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.45);
  }

  .qsl-dialog h2 {
    margin: 0;
    font-size: 13pt;
    color: var(--accent);
  }

  .qsl-dialog p {
    margin: 0;
  }

  .qsl-dialog-detail {
    color: var(--fg-muted);
    font-size: 0.9rem;
    overflow-wrap: anywhere;
  }

  .qsl-dialog-question {
    color: var(--danger);
    font-size: 0.85rem;
  }

  .qsl-dialog-error {
    color: var(--danger);
    font-size: 0.85rem;
    overflow-wrap: anywhere;
  }

  .qsl-dialog-buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 4px;
  }

  .qsl-dialog-buttons button {
    padding: 8px 16px;
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
  }

  .extra-fields {
    grid-column: 1 / 10;
    margin-right: 8px;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px 20px;
  }

  /* Clock button styles */
  .date-time-group {
    position: relative;
    margin-left: 40px;
  }

  .clock-container {
    position: absolute;
    left: -40px;
    top: 14px;
  }

  .clock-button {
    width: 34px;
    height: 34px;
    border: 2px solid var(--accent);
    border-radius: 50%;
    background: var(--bg-alt);
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s;
    padding: 0;
    position: relative;
  }

  .clock-button:hover {
    background: var(--bg-hover);
    transform: scale(1.1);
  }

  .clock-enabled {
    border-color: var(--accent);
    background: var(--bg-header);
  }

  .clock-disabled {
    border-color: var(--danger);
  }

  .clock-face {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
  }

  /* The SVG geometry uses presentation attributes for the dark palette; these
   * rules let the shared theme colours win instead. */
  .clock-face circle:first-child {
    stroke: var(--accent);
    fill: var(--bg-alt);
  }

  .clock-face circle:nth-child(2),
  .clock-face line {
    stroke: var(--accent);
    fill: var(--accent);
  }

  .not-symbol line {
    stroke: var(--danger);
  }

  .not-symbol {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
  }

  /* Tighter input field widths */
  .time-group {
    margin-left: 40px;
  }

  .freq-group {
    margin-left: 40px;
  }

  .callsign-group {
    margin-left: 40px;
  }

  .city-group {
    margin-left: 40px;
  }

  .state-group {
    margin-left: 40px;
    width: 70px;
  }

  .country-group {
    margin-left: 40px;
  }

  .country-input-container {
    position: relative;
  }

  .country-input-container input {
    width: 100%;
  }

  .country-dropdown {
    position: absolute;
    left: 0;
    right: 0;
    top: calc(100% + 3px);
    z-index: 1000;
    margin: 0;
    padding: 2px 0;
    list-style: none;
    max-height: 220px;
    overflow-y: auto;
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    box-shadow: 0 8px 20px rgba(0, 0, 0, 0.45);
  }

  .country-dropdown li {
    padding: 4px 8px;
    font-size: 0.8rem;
    color: var(--fg);
    cursor: pointer;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .country-dropdown li.active,
  .country-dropdown li:hover {
    background: var(--bg-header);
  }

  .country-dropdown .country-no-results {
    color: var(--fg-dim);
    cursor: default;
    font-style: italic;
  }

  .state-input-container {
    position: relative;
    display: flex;
  }

  .state-input-container input {
    flex: 1;
    padding-right: 30px;
  }

  .state-dropdown {
    position: absolute;
    right: 2px;
    top: 2px;
    bottom: 2px;
    width: 26px;
    height: auto;
    background-color: var(--bg-header);
    /* The dropdown is a picker, not a value display: show only a caret. The
     * chosen state is shown once in the text input beside it. */
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: center;
    border: none;
    border-left: 1px solid var(--border);
    color: transparent;
    cursor: pointer;
    font-size: 0.8rem;
    padding: 0;
    max-height: 30px;
    overflow: hidden;
  }

  .state-dropdown:hover {
    background-color: var(--bg-hover);
  }

  /* Keep the popup options readable; only the closed control's text is
   * hidden so it does not repeat the value. */
  .state-dropdown option {
    color: var(--fg);
  }

  label {
    margin-bottom: 4px;
    font-weight: 400;
    color: var(--accent);
    font-size: 0.8rem;
  }

  .form-row {
    display: grid;
    gap: 8px;
    margin-bottom: 8px;
  }

  .form-row.compact-line {
    grid-template-columns:
      110px 50px 50px
      minmax(80px, 0.75fr)
      minmax(0, 1fr)
      70px
      minmax(0, 1fr)
      60px
      345px;
    column-gap: 10px;
    row-gap: 4px;
    margin-bottom: 10px;
    padding-left: 40px;
    align-items: start;
  }

  /* The 40px offset keeps the clock button inside the form. Apply it to the
   * row rather than each field so the grid tracks can describe the visible
   * field widths and let callsign, city, and country absorb extra space. */
  .form-row.compact-line > * {
    margin-left: 0;
  }

  /* Field look matches the Settings window's .input-field so both windows
   * render text inputs, selects, and textareas identically. */
  input,
  select,
  textarea {
    box-sizing: border-box;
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

  /* Replace the native select chrome so its background and corners match the
   * text fields in every theme, and draw the dropdown arrow ourselves. */
  select {
    height: 1.4rem;
    padding-top: 0;
    padding-bottom: 0;
    padding-right: 28px;
    line-height: 1.2;
    -webkit-appearance: none;
    appearance: none;
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: right 10px center;
  }

  /* Remove spinner buttons from number input */
  input[type="number"]::-webkit-outer-spin-button,
  input[type="number"]::-webkit-inner-spin-button {
    -webkit-appearance: none;
    margin: 0;
  }

  input[type="number"] {
    appearance: textfield;
    -moz-appearance: textfield;
  }

  /* Field borders stay subtle like the Settings window; focus is the only
   * state that changes the border colour. The field-empty/field-valid/
   * field-invalid classes remain in the markup for validation but no longer
   * recolour the border. */

  input:focus,
  select:focus,
  textarea:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(0, 217, 255, 0.2);
  }

  textarea {
    width: 100%;
    resize: vertical;
    font-family: inherit;
  }

  .char-count {
    text-align: right;
    font-size: 0.7rem;
    font-weight: 500;
    color: var(--fg-dim);
    margin-top: 2px;
  }

  .button-group {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 6px 14px;
    flex-wrap: wrap;
    margin: 8px 8px 6px;
    padding-top: 6px;
    border-top: 1px solid var(--border-strong);
  }

  .shack-fields {
    display: flex;
    align-items: flex-end;
    gap: 10px;
    flex-wrap: wrap;
    min-width: 0;
  }

  .shack-field {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .shack-field label {
    font-size: 0.8rem;
    margin-bottom: 3px;
  }

  .shack-field select {
    height: 1.4rem;
    padding-top: 0;
    padding-bottom: 0;
    line-height: 1.2;
    min-width: 110px;
    max-width: 170px;
    font-weight: 350;
    font-size: 0.8rem;
  }

  .form-buttons {
    display: flex;
    gap: 6px;
    margin-left: auto;
  }

  button {
    padding: 5px 13px;
    border-radius: 4px;
    font-weight: bold;
    cursor: pointer;
    transition: all 0.3s;
    font-size: 14px;
  }

  button:hover:not(:disabled) {
    transform: translateY(-1px);
  }

  button:disabled {
    transform: none;
  }

  #state {
    width: 100%;
  }

  /* Location information styles */
  .location-info {
    grid-column: 9;
    grid-row: 1 / span 2;
    /* Line up with the top of the Power input, below its label, and stretch
     * down to the bottom of the Notes field. */
    margin-top: calc(0.8rem + 3px);
    margin-left: 40px;
    margin-right: 8px;
    align-self: stretch;
    padding: 8px;
    background: var(--bg-header);
    border-radius: 4px;
    border: 1px solid var(--accent);
    font-size: 0.8rem;
    min-width: 300px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 0;
  }

  .location-row {
    display: flex;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 1px;
    line-height: 1.2;
  }

  .location-row:last-child {
    margin-bottom: 0;
  }

  .location-pair {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex: 1;
    min-width: 0;
  }

  .coordinate-pair {
    gap: 4px;
  }

  /* Latitude and longitude are editable, so they keep the compact input look
   * while matching the size of the other values in the location box. */
  .location-input {
    width: 78px;
    min-width: 78px;
    height: 1.45rem;
    padding: 0 4px;
    font-family: inherit;
    font-size: 0.8rem;
    line-height: 1.2;
    text-align: right;
    background: var(--bg-alt);
    border: 1px solid var(--border-strong);
    border-radius: 3px;
  }

  .location-label {
    color: var(--accent);
    font-weight: 400;
    font-size: 0.8rem;
    white-space: nowrap;
    text-align: left;
    min-width: 60px;
    margin-bottom: 0;
  }

  .location-value {
    color: var(--fg);
    font-weight: 500;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .location-number {
    text-align: right;
    min-width: 70px;
  }

  /* Responsive adjustments */
  @media (max-width: 768px) {
    .form-row.compact-line {
      grid-template-columns: 1fr;
      gap: 10px;
      padding-left: 0;
    }

    .date-time-group {
      margin-left: 0;
    }

    .clock-container {
      position: static;
      margin-bottom: 5px;
      transform: none;
    }

    .button-group {
      flex-direction: column;
    }

    button {
      width: 100%;
    }

    #date,
    #time,
    #frequency,
    #callSign,
    #city,
    #state,
    #country,
    #power {
      width: 100%;
    }
  }
</style>