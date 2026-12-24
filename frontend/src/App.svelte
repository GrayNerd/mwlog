<script>
  import { onMount, onDestroy } from "svelte";

  import {
    GetAllLoggings,
    AddLogging,
    UpdateLogging,
    DeleteLogging,
    GetCurrentDateTime,
    GetSettings,
    LoadReferenceList,
    LoadISEDList,
    ShowFCCImportDialog,
    CalculateSunTimes,
    ClearPendingAttachments,
    LookupCityCoordinates,
  } from "../bindings/mwlog/app.js";
  import { Events } from "@wailsio/runtime";
  import { applyTheme } from "./theme.js";
  import { setDistanceUnit } from "./units.js";
  import { loadDateFormat, setDateFormat } from "./dateformat.js";
  import { setLoggingListMode } from "./logginglist.js";
  import { setReferenceListMode } from "./referencelist.js";
  import { formatCityName } from "./city.js";
  import { canonicalCountry } from "./countries.js";
  import {
    stationSource,
    stationsForSource,
  } from "./stationSource.js";
  import { timeZone, toUtc, toZone, nowInZone, setTimeZone, msToZone } from "./timezone.js";
  import ReferenceList from "./components/ReferenceList.svelte";
  import FreqList from "./components/FreqList.svelte";
  import LoggingList from "./components/LoggingList.svelte";
  import LoggingForm from "./components/LoggingForm.svelte";

  let loading = $state(false);
  let error = $state(null);
  let table;
  let tableInitialized = $state(false);
  let autoUpdateEnabled = $state(true);
  // autoUpdateStoppedByUser remembers an explicit click on the clock button.
  // Editing the logging or clearing the form only re-enables the clock when
  // the user never turned it off themselves.
  let autoUpdateStoppedByUser = false;
  let savedDateTime = null;
  let updateInterval;
  let referenceTable;
  let referenceList = $state([]);
  let isedList = $state([]);
  let referenceTableInitialized = false;
  let selectedFrequency = $state(null);
  let loggingListRef = $state.raw(null);
  let unsubscribeTheme = null;
  let unsubscribeDistanceUnit = null;
  let unsubscribeTimeZone = null;
  let unsubscribeLocation = null;
  let unsubscribeDateFormat = null;
  let unsubscribeLoggingListMode = null;
  let unsubscribeReferenceListMode = null;
  let unsubscribeEditLogging = null;
  let unsubscribeLoggingsChanged = null;
  let unsubscribeFCCImported = null;
  let unsubscribeISEDImported = null;
  let unsubscribeLoggingsImported = null;
  let unsubscribeCustomFields = null;
  let unsubscribeShackChoices = null;
  let unsubscribeAudioAttachment = null;
  let unsubscribeQSLAttachment = null;

  // The shack coordinates come from Settings and are the reference point for
  // distance and bearing when the station coordinates are edited by hand.
  let homeLocation = $state({ latitude: "", longitude: "" });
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

  // Whether the logging form shows its QSL information block. Hidden by
  // default; toggled on the Settings window's Custom tab.
  let showQSLInfo = $state(false);

  // Shack details offered in the logging form's Location/Receiver/Antenna
  // comboboxes, defaulting to the selections saved in Settings.
  let shackChoices = $state({
    locations: [],
    receivers: [],
    antennas: [],
    location: "",
    receiver: "",
    antenna: "",
  });

  let formData = $state({
    id: null,
    callSign: "",
    frequency: "",
    city: "",
    state: "",
    country: "",
    power: "",
    dateHeard: "",
    timeHeard: "",
    date: "",
    time: "",
    notes: "",
    latitude: "",
    longitude: "",
    distance: "",
    bearing: "",
    sunrise: "",
    sunset: "",
    qslInfo: "",
    qslSent: false,
    qslSentDate: "",
    qslPaper: false,
    qslEmail: false,
    dateRcvd: "",
    extra1: "",
    extra2: "",
    extra3: "",
    extra4: "",
    hasQslAttach: false,
    hasAudioAttach: false,
    report1: false,
    report2: false,
    report3: false,
    report4: false,
    report5: false,
    report6: false,
    location: "",
    receiver: "",
    antenna: "",
  });

  let stateValid = $state(true);
  let sunriseTime = $state("N/A");
  let sunsetTime = $state("N/A");
  let selectedStationData = $state(null);

  // Computed property for time validation (moved to LoggingForm)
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

  // Refresh the logging table when its filter inputs change. The refresh
  // hits the database, so it is debounced: typing a call sign or frequency
  // only queries once the input settles.
  $effect(() => {
    // Track the filter inputs (and the table reference) this refresh uses.
    formData.callSign;
    formData.frequency;
    selectedFrequency;
    if (!loggingListRef || typeof loggingListRef.refreshTable !== "function") {
      return;
    }

    const timer = setTimeout(async () => {
      try {
        const allLoggings = await GetAllLoggings();
        await loggingListRef.refreshTable(allLoggings);
      } catch (err) {
        console.error("Could not refresh loggings:", err);
      }
    }, 250);
    return () => clearTimeout(timer);
  });

  function updateFrequencyDisplay() {
    console.log(
      "App: updateFrequencyDisplay called with selectedFrequency:",
      selectedFrequency
    );
  }

  function stopAutoUpdate() {
    if (updateInterval) {
      clearInterval(updateInterval);
      updateInterval = null;
    }
  }

  function startAutoUpdate() {
    stopAutoUpdate();
    updateInterval = setInterval(() => {
      loadCurrentDateTime();
    }, 60000);
    loadCurrentDateTime();
  }

  function toggleAutoUpdate() {
    autoUpdateEnabled = !autoUpdateEnabled;
    // Only an explicit click is remembered; markFormEdited below stops the
    // clock too, but that stop is undone by a save or clear.
    autoUpdateStoppedByUser = !autoUpdateEnabled;

    if (autoUpdateEnabled) {
      startAutoUpdate();
    } else {
      stopAutoUpdate();
    }
  }

  // markFormEdited stops the clock as soon as the user changes the logging,
  // so the next minute tick cannot overwrite the date and time being entered.
  // Saving or clearing turns it back on unless the user stopped it.
  function markFormEdited() {
    if (!autoUpdateEnabled) return;
    autoUpdateEnabled = false;
    stopAutoUpdate();
  }

  // restoreAutoUpdate re-enables the clock after a save or clear. A clock the
  // user stopped stays stopped until they start it again.
  function restoreAutoUpdate() {
    if (autoUpdateStoppedByUser) return;
    autoUpdateEnabled = true;
    startAutoUpdate();
  }

  // Legacy Canadian abbreviations still present in older FCC data and saved
  // loggings. They are treated as the current code for validation and are
  // written as the current code when a logging is saved.
  const CA_PROVINCE_ALIASES = {
    NF: "NL",
    PQ: "QC",
    YK: "YT",
    PEI: "PE",
  };

  function normalizeStateCode(value) {
    const upper = String(value ?? "").trim().toUpperCase();
    return CA_PROVINCE_ALIASES[upper] || upper;
  }

  function handleStateInput(event) {
    const value = event.target.value.toUpperCase();
    const stateCountry = stateToCountry[normalizeStateCode(value)];
    formData.state = value;
    stateValid = validateState();

    if (
      stateValid &&
      stateCountry &&
      (!formData.country.trim() || fccCountryForStateValidation(formData.country))
    ) {
      formData.country = stateCountry;
    }

    if (stateValid && stateCountry) {
      void fillCoordinatesFromCity();
    }
  }

  function handleCountryInput(value) {
    formData.country =
      typeof value === "string" ? value : String(value?.target?.value ?? "");
    stateValid = validateState();
  }

  function handleStateSelect(event) {
    const select = event.target;
    const value = normalizeStateCode(select.value);
    // The dropdown is only a picker; clear it so it never keeps/echoes the
    // chosen state next to the text input that already shows it.
    select.value = "";

    formData.state = value;
    stateValid = true;

    if (value && stateToCountry[value]) {
      formData.country = stateToCountry[value];
      void fillCoordinatesFromCity();

      setTimeout(() => {
        document.getElementById("notes").focus();
      }, 10);
    } else {
      setTimeout(() => {
        document.getElementById("country").focus();
      }, 10);
    }
  }

  function handleStateKeydown(event) {
    if (event.key === "Tab") {
      event.preventDefault();

      if (!formData.state || formData.state.trim() === "") {
        document.getElementById("country").focus();
      } else {
        document.getElementById("notes").focus();
      }
    }
  }

  function clearCallsignData() {
    console.log("Clearing callsign data");

    formData.callSign = "";
    formData.notes = "";

    clearStationData();

    console.log("✅ Callsign and related data cleared");
  }

  // clearStationData drops the details copied from an FCC lookup but keeps the
  // callsign (and any notes the user has typed). Used when a callsign is not
  // found in the reference list: the operator may still be logging that station.
  function clearStationData() {
    formData.city = "";
    formData.state = "";
    formData.country = "";
    formData.power = "";
    formData.latitude = "";
    formData.longitude = "";
    formData.distance = "";
    formData.bearing = "";
    formData.sunrise = "";
    formData.sunset = "";

    selectedStationData = null;
    stateValid = true;

    sunriseTime = "N/A";
    sunsetTime = "N/A";
  }

  async function handleClearForm() {
    console.log("🔄 Clearing entry form only...");

    const shouldRestoreDateTime = autoUpdateStoppedByUser && savedDateTime;

    // Stop the clock while the form is rebuilt; it is restored below.
    stopAutoUpdate();

    formData = {
      id: null,
      callSign: "",
      frequency: "",
      city: "",
      state: "",
      country: "",
      power: "",
      dateHeard: "",
      timeHeard: "",
      date: "",
      time: "",
      notes: "",
      latitude: "",
      longitude: "",
      distance: "",
      bearing: "",
      sunrise: "",
      sunset: "",
      qslInfo: "",
      qslSent: false,
      qslSentDate: "",
      qslPaper: false,
      qslEmail: false,
      dateRcvd: "",
      extra1: "",
      extra2: "",
      extra3: "",
      extra4: "",
      hasQslAttach: false,
      hasAudioAttach: false,
      report1: false,
      report2: false,
      report3: false,
      report4: false,
      report5: false,
      report6: false,
      location: shackChoices.location,
      receiver: shackChoices.receiver,
      antenna: shackChoices.antenna,
    };

    stateValid = true;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";
    error = null;
    selectedFrequency = null;

    try {
      await ClearPendingAttachments();
    } catch (err) {
      console.warn("Could not clear pending attachments:", err);
    }

    if (!autoUpdateStoppedByUser) {
      restoreAutoUpdate();
    } else if (shouldRestoreDateTime) {
      formData.date = savedDateTime.date;
      formData.time = savedDateTime.time;
      updateDateTimeFields();
    } else {
      formData.date = getFormattedDate();
      formData.time = getFormattedTime();
      updateDateTimeFields();
    }

    if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
      const allLoggings = await GetAllLoggings();
      await loggingListRef.refreshTable(allLoggings);
    }

    console.log("✅ Entry form cleared - showing ALL loggings");
  }

  function getFormattedDate() {
    return nowInZone($timeZone).date;
  }

  function getFormattedTime() {
    return nowInZone($timeZone).time;
  }

  async function resetForm() {
    console.log("🔄 Resetting form (cancel edit)...");

    const shouldRestoreDateTime = autoUpdateStoppedByUser && savedDateTime;

    // Stop the clock while the form is rebuilt; it is restored below.
    stopAutoUpdate();

    formData = {
      id: null,
      callSign: "",
      frequency: "",
      city: "",
      state: "",
      country: "",
      power: "",
      dateHeard: "",
      timeHeard: "",
      date: "",
      time: "",
      notes: "",
      latitude: "",
      longitude: "",
      distance: "",
      bearing: "",
      sunrise: "",
      sunset: "",
      qslInfo: "",
      qslSent: false,
      qslSentDate: "",
      qslPaper: false,
      qslEmail: false,
      dateRcvd: "",
      extra1: "",
      extra2: "",
      extra3: "",
      extra4: "",
      hasQslAttach: false,
      hasAudioAttach: false,
      report1: false,
      report2: false,
      report3: false,
      report4: false,
      report5: false,
      report6: false,
      location: shackChoices.location,
      receiver: shackChoices.receiver,
      antenna: shackChoices.antenna,
    };

    stateValid = true;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";
    error = null;
    selectedFrequency = null;

    try {
      await ClearPendingAttachments();
    } catch (err) {
      console.warn("Could not clear pending attachments:", err);
    }

    if (!autoUpdateStoppedByUser) {
      restoreAutoUpdate();
    } else if (shouldRestoreDateTime) {
      formData.date = savedDateTime.date;
      formData.time = savedDateTime.time;
      updateDateTimeFields();
    } else {
      const now = nowInZone($timeZone);
      formData.date = now.date;
      formData.time = now.time;
      updateDateTimeFields();
    }

    if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
      const allLoggings = await GetAllLoggings();
      await loggingListRef.refreshTable(allLoggings);
    }

    console.log("✅ Form reset to add mode - showing ALL loggings");
  }

  async function testBackendConnection() {
    try {
      console.log("Testing backend connection...");
      const currentTime = await GetCurrentDateTime();
      console.log("Current time from backend:", currentTime);

      if (currentTime) {
        console.log("✅ Backend connection successful");
        return true;
      } else {
        console.log("❌ Backend returned empty response");
        return false;
      }
    } catch (err) {
      console.error("❌ Backend connection failed:", err);
      return false;
    }
  }

  onMount(async () => {
    window.addEventListener("focus", refreshDateFormat);

    // main.js applies the saved theme before first paint; follow later
    // changes when the Settings window saves a different one.
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });

    unsubscribeDistanceUnit = Events.On("distanceUnitChanged", (event) => {
      setDistanceUnit(event.data);
    });

    unsubscribeTimeZone = Events.On("timeZoneChanged", (event) => {
      setTimeZone(event.data);
      if (autoUpdateEnabled) {
        loadCurrentDateTime();
      }
      updateSunTimes();
    });

    unsubscribeLocation = Events.On("locationChanged", (event) => {
      homeLocation = {
        latitude: event.data?.latitude ?? "",
        longitude: event.data?.longitude ?? "",
      };
    });

    unsubscribeDateFormat = Events.On("dateFormatChanged", (event) => {
      setDateFormat(event.data);
    });

    unsubscribeLoggingListMode = Events.On(
      "loggingListModeChanged",
      (event) => {
        setLoggingListMode(event.data);
      }
    );

    unsubscribeReferenceListMode = Events.On(
      "referenceListModeChanged",
      (event) => {
        setReferenceListMode(event.data);
      }
    );

    unsubscribeEditLogging = Events.On("editLogging", (event) => {
      handleEdit(event.data);
    });

    unsubscribeLoggingsChanged = Events.On("loggingsChanged", async () => {
      try {
        if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
          const allLoggings = await GetAllLoggings();
          await loggingListRef.refreshTable(allLoggings);
        }
      } catch (err) {
        console.error("Could not refresh loggings after a change:", err);
      }
    });

    // The FCC import dialog tells the main window when it replaced the stored
    // FCC data, so the station list refreshes without a restart.
    unsubscribeFCCImported = Events.On("fccDataImported", async () => {
      try {
        referenceList = await LoadReferenceList();
      } catch (err) {
        console.error("Could not reload FCC data after import:", err);
      }
    });

    unsubscribeISEDImported = Events.On("isedDataImported", async () => {
      try {
        isedList = await LoadISEDList();
      } catch (err) {
        console.error("Could not reload ISED data after import:", err);
      }
    });

    // The logging import mapping window emits this after inserting rows.
    unsubscribeCustomFields = Events.On("customFieldsChanged", (event) => {
      customLabels = {
        extra1: event.data?.extra1 || "",
        extra2: event.data?.extra2 || "",
        extra3: event.data?.extra3 || "",
        extra4: event.data?.extra4 || "",
        report1: event.data?.report1 || "",
        report2: event.data?.report2 || "",
        report3: event.data?.report3 || "",
        report4: event.data?.report4 || "",
        report5: event.data?.report5 || "",
        report6: event.data?.report6 || "",
      };
      showQSLInfo = Boolean(event.data?.showQslInfo);
    });

    // The Settings window saved new Location/Receiver/Antenna entries: refresh
    // the logging form's comboboxes without a restart.
    unsubscribeShackChoices = Events.On("shackChoicesChanged", (event) => {
      shackChoices = {
        locations: event.data?.locations || [],
        receivers: event.data?.receivers || [],
        antennas: event.data?.antennas || [],
        location: event.data?.location || "",
        receiver: event.data?.receiver || "",
        antenna: event.data?.antenna || "",
      };
      if (!formData.id) {
        formData.location = shackChoices.location;
        formData.receiver = shackChoices.receiver;
        formData.antenna = shackChoices.antenna;
      }
    });

    // The audio player window deletes an attachment from the database; the
    // form's button reverts to Load when the shown logging is the affected one.
    unsubscribeAudioAttachment = Events.On("audioAttachmentChanged", (event) => {
      const changedID = Number(event.data?.loggingId) || 0;
      const currentID = Number(formData.id) || 0;
      if (changedID === currentID) {
        formData.hasAudioAttach = Boolean(event.data?.hasAudio);
      }
    });

    // Deleting a QSL attachment from the form emits this too, so the View
    // button reverts to Attach if the shown logging is the affected one.
    unsubscribeQSLAttachment = Events.On("qslAttachmentChanged", (event) => {
      const changedID = Number(event.data?.loggingId) || 0;
      const currentID = Number(formData.id) || 0;
      if (changedID === currentID) {
        formData.hasQslAttach = Boolean(event.data?.hasQSL);
      }
    });

    unsubscribeLoggingsImported = Events.On("loggingsImported", async () => {
      try {
        if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
          const allLoggings = await GetAllLoggings();
          await loggingListRef.refreshTable(allLoggings);
        }
      } catch (err) {
        console.error("Could not reload loggings after import:", err);
      }
    });

    const backendConnected = await testBackendConnection();

    if (!backendConnected) {
      error =
        "Backend connection failed. Please make sure the application is properly running.";
      return;
    }

    await loadHomeLocation();

    console.log("🚀 Starting application initialization...");

    try {
      referenceList = await LoadReferenceList();
      console.log(`✅ Loaded ${referenceList.length} FCC stations`);

      if (referenceList.length === 0) {
        console.log(
          "⚠️ No FCC stations found, opening the FCC import dialog..."
        );
        await ShowFCCImportDialog();
      }
    } catch (err) {
      console.error("❌ Error loading FCC data:", err);
      error = "Error loading FCC data: " + err.message;
    }

    try {
      isedList = await LoadISEDList();
      console.log(`✅ Loaded ${isedList.length} ISED stations`);
    } catch (err) {
      console.error("❌ Error loading ISED data:", err);
    }

    setTimeout(async () => {
      if (autoUpdateEnabled) {
        // Start the minute tick too: the clock is on by default.
        startAutoUpdate();
      }
      updateFrequencyDisplay();
    }, 500);
  });

  onDestroy(() => {
    stopAutoUpdate();
    window.removeEventListener("focus", refreshDateFormat);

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
    if (unsubscribeLocation) {
      unsubscribeLocation();
      unsubscribeLocation = null;
    }
    if (unsubscribeDateFormat) {
      unsubscribeDateFormat();
      unsubscribeDateFormat = null;
    }
    if (unsubscribeLoggingListMode) {
      unsubscribeLoggingListMode();
      unsubscribeLoggingListMode = null;
    }
    if (unsubscribeReferenceListMode) {
      unsubscribeReferenceListMode();
      unsubscribeReferenceListMode = null;
    }
    if (unsubscribeEditLogging) {
      unsubscribeEditLogging();
      unsubscribeEditLogging = null;
    }
    if (unsubscribeLoggingsChanged) {
      unsubscribeLoggingsChanged();
      unsubscribeLoggingsChanged = null;
    }
    if (unsubscribeFCCImported) {
      unsubscribeFCCImported();
      unsubscribeFCCImported = null;
    }
    if (unsubscribeISEDImported) {
      unsubscribeISEDImported();
      unsubscribeISEDImported = null;
    }
    if (unsubscribeLoggingsImported) {
      unsubscribeLoggingsImported();
      unsubscribeLoggingsImported = null;
    }
    if (unsubscribeCustomFields) {
      unsubscribeCustomFields();
      unsubscribeCustomFields = null;
    }
    if (unsubscribeShackChoices) {
      unsubscribeShackChoices();
      unsubscribeShackChoices = null;
    }
    if (unsubscribeAudioAttachment) {
      unsubscribeAudioAttachment();
      unsubscribeAudioAttachment = null;
    }
    if (unsubscribeQSLAttachment) {
      unsubscribeQSLAttachment();
      unsubscribeQSLAttachment = null;
    }
  });

  async function loadCurrentDateTime() {
    if (autoUpdateEnabled) {
      formData.date = getFormattedDate();
      formData.time = getFormattedTime();
      updateDateTimeFields();
    }
  }

  // Reload the date format when the main window regains focus after the
  // Settings dialog closes. This also covers an event that arrives late.
  async function refreshDateFormat() {
    await loadDateFormat();
  }

  // clockMinutes turns an HHMM wall-clock string into minutes since midnight.
  function clockMinutes(value) {
    const text = String(value ?? "").trim();
    if (!/^\d{4}$/.test(text)) return null;
    const hours = Number(text.slice(0, 2));
    const minutes = Number(text.slice(2, 4));
    if (hours > 23 || minutes > 59) return null;
    return hours * 60 + minutes;
  }

  // updatePower fills the Power field from the selected FCC station: day
  // power between sunrise and sunset, night power otherwise. A saved logging
  // has no day/night pair, so opening it for editing keeps its stored value.
  function updatePower() {
    const station = selectedStationData;
    if (!station) {
      return;
    }
    if (!("dayPower" in station) && !("nightPower" in station)) {
      return;
    }

    const time = clockMinutes(formData.time);
    const sunrise = clockMinutes(formData.sunrise);
    const sunset = clockMinutes(formData.sunset);
    const daytime =
      time !== null &&
      sunrise !== null &&
      sunset !== null &&
      time >= sunrise &&
      time <= sunset;

    formData.power = String(
      (daytime ? station.dayPower : station.nightPower) ?? ""
    ).trim();
  }

  function updateDateTimeFields() {
    if (formData.date && formData.time && /^\d{4}$/.test(formData.time)) {
      const hours = parseInt(formData.time.substring(0, 2));
      const minutes = parseInt(formData.time.substring(2, 4));

      if (hours >= 0 && hours <= 23 && minutes >= 0 && minutes <= 59) {
        // The form shows wall-clock time in the selected zone; the database
        // always stores UTC.
        const utc = toUtc(formData.date, formData.time, $timeZone);
        formData.dateHeard = utc.date;
        formData.timeHeard = utc.time;
        updatePower();
        return;
      }
    }
    formData.dateHeard = "";
    formData.timeHeard = "";
    updatePower();
  }

  function validateForm() {
    const callSign = formData.callSign.trim();
    if (!callSign) {
      throw new Error("Call sign is required");
    }

    if (!shouldUppercaseCallsign(callSign)) {
      throw new Error(
        "Call sign must be 12 characters or less, contain only letters, numbers, and hyphens, and include at least one letter"
      );
    }

    if (!formData.frequency) {
      throw new Error("Frequency is required");
    }

    const freq = parseFloat(formData.frequency);
    if (isNaN(freq) || freq < 530 || freq > 1700) {
      throw new Error("Frequency must be between 530 and 1700 kHz");
    }

    if (!formData.date) {
      throw new Error("Date is required");
    }

    if (!formData.time) {
      throw new Error("Time is required");
    }

    if (!/^\d{4}$/.test(formData.time)) {
      throw new Error(
        "Time must be exactly 4 digits in HHMM format (e.g., 1430)"
      );
    }

    const hours = parseInt(formData.time.substring(0, 2));
    const minutes = parseInt(formData.time.substring(2, 4));

    if (isNaN(hours) || isNaN(minutes)) {
      throw new Error("Time must contain only numbers");
    }

    if (hours < 0 || hours > 23) {
      throw new Error("Hours must be between 00 and 23");
    }
    if (minutes < 0 || minutes > 59) {
      throw new Error("Minutes must be between 00 and 59");
    }

    if (formData.state && !validateState()) {
      throw new Error(
        "State/Province must be a valid US state or Canadian province code for US or Canadian stations"
      );
    }

    const country = String(formData.country || "").trim();
    if (country && !canonicalCountry(country)) {
      throw new Error("Country must be selected from the list");
    }

    updateDateTimeFields();
  }

  // fccCountryForStateValidation returns the country whose FCC state/province
  // list applies, or null when the state field should not be validated.
  function fccCountryForStateValidation(country) {
    const normalized = String(country ?? "")
      .toLowerCase()
      .replace(/[^a-z]/g, "");

    if (
      ["unitedstates", "unitedstatesofamerica", "usa", "us"].includes(
        normalized
      )
    ) {
      return "United States";
    }
    if (["canada", "ca"].includes(normalized)) {
      return "Canada";
    }
    return null;
  }

  function validateState() {
    if (!formData.state) return false;

    const expectedCountry = fccCountryForStateValidation(formData.country);
    if (!expectedCountry) return true;

    const stateUpper = normalizeStateCode(formData.state);
    return stateToCountry[stateUpper] === expectedCountry;
  }

  function shouldUppercaseCallsign(callsign) {
    if (!callsign || callsign.trim() === "") return false;

    const trimmed = callsign.trim();

    if (trimmed.includes(" ")) return false;

    // International callsigns may mix letters, numbers, and hyphens.
    if (trimmed.length > 12) return false;

    const validPattern = /^(?=.*[A-Za-z])[A-Za-z0-9-]+$/;
    if (!validPattern.test(trimmed)) return false;

    return true;
  }

  // coordinateForForm renders a latitude or longitude with the three decimal
  // places the logging form uses. Empty or invalid values become blank.
  function coordinateForForm(value) {
    const trimmed = String(value ?? "").trim();
    if (trimmed === "") return "";
    const number = Number(trimmed);
    return Number.isFinite(number) ? number.toFixed(3) : "";
  }

  // coordinateForSave accepts the values typed into the editable latitude and
  // longitude fields and stores a normalised decimal, or blanks an invalid
  // entry instead of persisting "NaN".
  function coordinateForSave(value) {
    return coordinateForForm(value);
  }

  async function handleSubmit(e) {
    e.preventDefault();
    loading = true;
    error = null;

    try {
      validateForm();

      const upperCallSign = formData.callSign.toUpperCase().trim();
      const upperState = normalizeStateCode(formData.state);

      formData.city = formatCityName(formData.city);
      formData.country = canonicalCountry(formData.country) || "";

      const submissionData = {
        callSign: upperCallSign,
        frequency: String(formData.frequency || ""),
        city: formData.city,
        state: upperState,
        country: String(formData.country || "").trim(),
        power: String(formData.power || "").trim(),
        dateHeard: formData.dateHeard,
        timeHeard: formData.timeHeard,
        notes: String(formData.notes || "").trim(),
        latitude: coordinateForSave(formData.latitude),
        longitude: coordinateForSave(formData.longitude),
        distance: String(formData.distance || "").trim(),
        bearing: String(formData.bearing || "").trim(),
        sunrise: String(formData.sunrise || "").trim(),
        sunset: String(formData.sunset || "").trim(),
        qslInfo: String(formData.qslInfo || "").trim(),
        qslSent: formData.qslSent ? 1 : 0,
        qslSentDate: String(formData.qslSentDate || "").trim(),
        qslPaper: formData.qslPaper ? 1 : 0,
        qslEmail: formData.qslEmail ? 1 : 0,
        dateRcvd: String(formData.dateRcvd || "").trim(),
        extra1: String(formData.extra1 || "").trim(),
        extra2: String(formData.extra2 || "").trim(),
        extra3: String(formData.extra3 || "").trim(),
        extra4: String(formData.extra4 || "").trim(),
        report1: formData.report1 ? 1 : 0,
        report2: formData.report2 ? 1 : 0,
        report3: formData.report3 ? 1 : 0,
        report4: formData.report4 ? 1 : 0,
        report5: formData.report5 ? 1 : 0,
        report6: formData.report6 ? 1 : 0,
        location: String(formData.location || "").trim(),
        receiver: String(formData.receiver || "").trim(),
        antenna: String(formData.antenna || "").trim(),
      };

      console.log("Submitting data:", submissionData);

      let result;
      if (formData.id) {
        result = await UpdateLogging(
          formData.id,
          submissionData.callSign,
          submissionData.frequency,
          submissionData.city,
          submissionData.state,
          submissionData.country,
          submissionData.power,
          submissionData.dateHeard,
          submissionData.timeHeard,
          submissionData.notes,
          submissionData.latitude,
          submissionData.longitude,
          submissionData.distance,
          submissionData.bearing,
          submissionData.sunrise,
          submissionData.sunset,
          submissionData.qslInfo,
          submissionData.qslSent,
          submissionData.qslSentDate,
          submissionData.qslPaper,
          submissionData.qslEmail,
          submissionData.dateRcvd,
          submissionData.extra1,
          submissionData.extra2,
          submissionData.extra3,
          submissionData.extra4,
          submissionData.report1,
          submissionData.report2,
          submissionData.report3,
          submissionData.report4,
          submissionData.report5,
          submissionData.report6,
          submissionData.location,
          submissionData.receiver,
          submissionData.antenna
        );
      } else {
        result = await AddLogging(
          submissionData.callSign,
          submissionData.frequency,
          submissionData.city,
          submissionData.state,
          submissionData.country,
          submissionData.power,
          submissionData.dateHeard,
          submissionData.timeHeard,
          submissionData.notes,
          submissionData.latitude,
          submissionData.longitude,
          submissionData.distance,
          submissionData.bearing,
          submissionData.sunrise,
          submissionData.sunset,
          submissionData.qslInfo,
          submissionData.qslSent,
          submissionData.qslSentDate,
          submissionData.qslPaper,
          submissionData.qslEmail,
          submissionData.dateRcvd,
          submissionData.extra1,
          submissionData.extra2,
          submissionData.extra3,
          submissionData.extra4,
          submissionData.report1,
          submissionData.report2,
          submissionData.report3,
          submissionData.report4,
          submissionData.report5,
          submissionData.report6,
          submissionData.location,
          submissionData.receiver,
          submissionData.antenna
        );
      }

      console.log("Save result:", result);

      await resetFormAfterSubmit();

      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        const allLoggings = await GetAllLoggings();
        await loggingListRef.refreshTable(allLoggings);
      }

      console.log("✅ Successfully saved logging and refreshed table");
    } catch (err) {
      console.error("❌ Error saving logging:", err);
      error = "Error saving logging: " + err.message;
    } finally {
      loading = false;
    }
  }

  async function resetFormAfterSubmit() {
    console.log("🔄 Resetting form after submit...");

    const shouldRestoreDateTime = autoUpdateStoppedByUser && savedDateTime;

    // Stop the clock while the form is rebuilt; it is restored below.
    stopAutoUpdate();

    formData.id = null;
    formData.callSign = "";
    formData.frequency = "";
    formData.city = "";
    formData.state = "";
    formData.country = "";
    formData.power = "";
    formData.notes = "";
    formData.latitude = "";
    formData.longitude = "";
    formData.distance = "";
    formData.bearing = "";
    formData.sunrise = "";
    formData.sunset = "";
    formData.qslInfo = "";
    formData.qslSent = false;
    formData.qslSentDate = "";
    formData.qslPaper = false;
    formData.qslEmail = false;
    formData.dateRcvd = "";
    formData.extra1 = "";
    formData.extra2 = "";
    formData.extra3 = "";
    formData.extra4 = "";
    formData.hasQslAttach = false;
    formData.hasAudioAttach = false;
    formData.report1 = false;
    formData.report2 = false;
    formData.report3 = false;
    formData.report4 = false;
    formData.report5 = false;
    formData.report6 = false;
    stateValid = true;
    error = null;
    selectedFrequency = null;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";

    if (!autoUpdateStoppedByUser) {
      restoreAutoUpdate();
    } else if (shouldRestoreDateTime) {
      formData.date = savedDateTime.date;
      formData.time = savedDateTime.time;
      updateDateTimeFields();
    }

    console.log(
      "✅ Form reset after submit" +
        (autoUpdateEnabled ? " with current" : " (date/time preserved)")
    );
  }

  function handleEdit(data) {
    console.log("Editing data:", data);

    if (!autoUpdateEnabled) {
      savedDateTime = {
        date: formData.date,
        time: formData.time,
      };
    }

    if (data.dateHeard && data.timeHeard) {
      // Stored times are UTC; show them as wall-clock time in the selected
      // zone when the entry is opened for editing.
      const local = toZone(data.dateHeard, data.timeHeard, $timeZone);
      formData.date = local.date;
      formData.time = local.time;
      updateDateTimeFields();
    }

    // Editing a record stops the clock so a tick cannot overwrite its time;
    // Update or Clear turns it back on (unless the user stopped it).
    markFormEdited();

    formData.id = data.id;
    formData.callSign = data.callSign || "";
    formData.frequency = data.frequency || "";
    formData.city = data.city || "";
    formData.state = data.state || "";
    formData.country = data.country || "";
    formData.power = data.power || "";
    formData.notes = data.notes || "";
    formData.latitude = coordinateForForm(data.latitude);
    formData.longitude = coordinateForForm(data.longitude);
    formData.distance = data.distance || "";
    formData.bearing = data.bearing || "";
    formData.sunrise = data.sunrise || "";
    formData.sunset = data.sunset || "";
    formData.qslInfo = data.qslInfo || "";
    formData.qslSent = Number(data.qslSent) === 1;
    formData.qslSentDate = data.qslSentDate || "";
    formData.qslPaper = Number(data.qslPaper) === 1;
    formData.qslEmail = Number(data.qslEmail) === 1;
    formData.dateRcvd = data.dateRcvd || "";
    formData.extra1 = data.extra1 || "";
    formData.extra2 = data.extra2 || "";
    formData.extra3 = data.extra3 || "";
    formData.extra4 = data.extra4 || "";
    formData.hasQslAttach = Boolean(data.hasQslAttach);
    formData.hasAudioAttach = Boolean(data.hasAudioAttach);
    formData.report1 = Number(data.report1) === 1;
    formData.report2 = Number(data.report2) === 1;
    formData.report3 = Number(data.report3) === 1;
    formData.report4 = Number(data.report4) === 1;
    formData.report5 = Number(data.report5) === 1;
    formData.report6 = Number(data.report6) === 1;
    formData.location = data.location || shackChoices.location;
    formData.receiver = data.receiver || shackChoices.receiver;
    formData.antenna = data.antenna || shackChoices.antenna;
    ClearPendingAttachments().catch(() => {});
    stateValid = validateState();

    selectedFrequency = data.frequency;

    // Recompute sunrise/sunset from the stored coordinates so they are shown
    // in the currently selected zone.
    selectedStationData = data;
    updateSunTimes();

    document
      .querySelector(".form-container")
      ?.scrollIntoView({ behavior: "smooth" });
  }

  async function handleDelete(id) {
    try {
      await DeleteLogging(id);
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        const allLoggings = await GetAllLoggings();
        await loggingListRef.refreshTable(allLoggings);
      }
    } catch (err) {
      error = "Error deleting logging: " + err.message;
    }
  }

  function clearError() {
    error = null;
  }

  function handleLogStation(stationData) {
    console.log("Logging station:", stationData);

    // Picking a station fills the form, which counts as editing: stop the
    // clock so it cannot overwrite the entered time.
    markFormEdited();

    const currentFrequency = selectedFrequency;
    console.log("Current frequency before logging:", currentFrequency);

    resetFormToAddMode(true);

    selectedFrequency = currentFrequency;
    console.log("Frequency restored after reset:", selectedFrequency);

    formData.callSign = stationData.station || "";
    formData.frequency = stationData.khz ? stationData.khz.trim() : "";
    formData.city = stationData.city || "";
    formData.state = stationData.state || "";
    formData.country = stationData.country || "";
    stateValid = validateState();
    formData.latitude = stationData.latitude
      ? coordinateForForm(stationData.latitude)
      : "";
    formData.longitude = stationData.longitude
      ? coordinateForForm(stationData.longitude)
      : "";
    formData.distance = stationData.distance
      ? String(stationData.distance)
      : "";
    formData.bearing = stationData.bearing ? String(stationData.bearing) : "";

    selectedStationData = stationData;

    updateSunTimes();

    if (referenceTable && referenceTableInitialized) {
      console.log("Updating reference table with frequency:", selectedFrequency);
      updateFrequencyDisplay();
    }

    document
      .querySelector(".form-container")
      ?.scrollIntoView({ behavior: "smooth" });

    setTimeout(() => {
      document.getElementById("notes")?.focus();
    }, 100);

    console.log("✅ Form populated - final frequency:", selectedFrequency);
  }

  function resetFormToAddMode(preserveStationData = false) {
    console.log("🔄 Resetting form to add mode...");

    formData.id = null;

    formData.callSign = "";
    formData.frequency = "";
    formData.city = "";
    formData.state = "";
    formData.country = "";
    formData.power = "";
    formData.notes = "";
    formData.latitude = "";
    formData.longitude = "";
    formData.distance = "";
    formData.bearing = "";
    formData.sunrise = "";
    formData.sunset = "";

    stateValid = true;

    if (!preserveStationData) {
      selectedStationData = null;
    }

    sunriseTime = "N/A";
    sunsetTime = "N/A";

    console.log("✅ Form reset to add mode");
  }

  // parseCoordinate accepts a decimal degree string from an input and returns
  // null unless it is a finite number within the axis limit. Empty fields are
  // treated as "not set" rather than as zero.
  function parseCoordinate(value, limit) {
    const trimmed = String(value ?? "").trim();
    if (trimmed === "") return null;
    const number = Number(trimmed);
    if (!Number.isFinite(number) || Math.abs(number) > limit) return null;
    return number;
  }

  function stationCoordinates() {
    const lat = parseCoordinate(formData.latitude, 90);
    const lon = parseCoordinate(formData.longitude, 180);
    return lat === null || lon === null ? null : { lat, lon };
  }

  // The distance and bearing maths mirror importFCC.go so a coordinate edited
  // in the form matches the values produced when FCC data is imported.
  function calculateDistanceKm(lat1, lon1, lat2, lon2) {
    const radius = 6371;
    const toRad = (degrees) => (degrees * Math.PI) / 180;

    const lat1Rad = toRad(lat1);
    const lon1Rad = toRad(lon1);
    const lat2Rad = toRad(lat2);
    const lon2Rad = toRad(lon2);

    const dLat = lat2Rad - lat1Rad;
    const dLon = lon2Rad - lon1Rad;
    const a =
      Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(lat1Rad) *
        Math.cos(lat2Rad) *
        Math.sin(dLon / 2) *
        Math.sin(dLon / 2);

    return radius * (2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a)));
  }

  function calculateBearingDeg(lat1, lon1, lat2, lon2) {
    const toRad = (degrees) => (degrees * Math.PI) / 180;
    const lat1Rad = toRad(lat1);
    const lon1Rad = toRad(lon1);
    const lat2Rad = toRad(lat2);
    const lon2Rad = toRad(lon2);

    const y = Math.sin(lon2Rad - lon1Rad) * Math.cos(lat2Rad);
    const x =
      Math.cos(lat1Rad) * Math.sin(lat2Rad) -
      Math.sin(lat1Rad) * Math.cos(lat2Rad) * Math.cos(lon2Rad - lon1Rad);

    const bearing = (Math.atan2(y, x) * 180) / Math.PI;
    return (bearing + 360) % 360;
  }

  function roundTo(value, precision) {
    const ratio = 10 ** precision;
    return Math.round(value * ratio) / ratio;
  }

  // updateStationGeometry recalculates the distance and bearing from the
  // shack coordinates and refreshes sunrise/sunset. It runs only when the
  // operator edits the coordinates, so opening an existing logging keeps its
  // stored distance and bearing until they are actually changed.
  function updateStationGeometry() {
    const coordinates = stationCoordinates();
    const homeLat = parseCoordinate(homeLocation.latitude, 90);
    const homeLon = parseCoordinate(homeLocation.longitude, 180);

    if (!coordinates || homeLat === null || homeLon === null) {
      formData.distance = "";
      formData.bearing = "";
    } else {
      formData.distance = String(
        roundTo(
          calculateDistanceKm(homeLat, homeLon, coordinates.lat, coordinates.lon),
          2
        )
      );
      formData.bearing = String(
        roundTo(
          calculateBearingDeg(homeLat, homeLon, coordinates.lat, coordinates.lon),
          1
        )
      );
    }

    updateSunTimes();
  }

  function handleCoordinateInput(field, value) {
    if (field === "latitude" || field === "longitude") {
      formData[field] = value;
    }
    updateStationGeometry();
  }

  // handleCoordinateBlur rounds a hand-typed coordinate to the form's three
  // decimal places once the operator leaves the field. Invalid text is left
  // alone so it can be corrected.
  function handleCoordinateBlur(field) {
    if (field !== "latitude" && field !== "longitude") return;

    const limit = field === "latitude" ? 90 : 180;
    const number = parseCoordinate(formData[field], limit);
    if (number === null) return;

    formData[field] = number.toFixed(3);
    updateStationGeometry();
  }

  async function loadHomeLocation() {
    try {
      const settings = await GetSettings();
      homeLocation = {
        latitude: settings?.location?.latitude ?? "",
        longitude: settings?.location?.longitude ?? "",
      };
      customLabels = {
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
      showQSLInfo = Boolean(settings?.showQslInfo);
      shackChoices = {
        locations: (settings?.locations || []).map((entry) => entry.name),
        receivers: settings?.receivers || [],
        antennas: settings?.antennas || [],
        location: settings?.location?.description || "",
        receiver: settings?.equipment?.receiver || "",
        antenna: settings?.equipment?.antenna || "",
      };
      // Fill the combobox defaults without clobbering a logging being edited.
      if (!formData.id) {
        if (!formData.location) formData.location = shackChoices.location;
        if (!formData.receiver) formData.receiver = shackChoices.receiver;
        if (!formData.antenna) formData.antenna = shackChoices.antenna;
      }
    } catch (err) {
      console.error("Could not load the shack location:", err);
    }
  }

  let sunTimesRequest = 0;

  async function updateSunTimes() {
    const coordinates = stationCoordinates();
    if (!coordinates || !formData.date) {
      sunriseTime = "N/A";
      sunsetTime = "N/A";
      formData.sunrise = "";
      formData.sunset = "";
      updatePower();
      return;
    }

    const request = ++sunTimesRequest;
    try {
      const result = await CalculateSunTimes(
        formData.date,
        String(coordinates.lat),
        String(coordinates.lon)
      );
      if (request !== sunTimesRequest) return;

      const sunrise = result?.sunrise || "N/A";
      const sunset = result?.sunset || "N/A";

      formData.sunrise = sunrise === "N/A" ? "" : sunrise;
      formData.sunset = sunset === "N/A" ? "" : sunset;
      sunriseTime = sunrise;
      sunsetTime = sunset;
      console.log("✅ Updated sun times:", sunriseTime, sunsetTime);
    } catch (error) {
      if (request !== sunTimesRequest) return;
      console.error("Error updating sun times:", error);
      sunriseTime = "N/A";
      sunsetTime = "N/A";
      formData.sunrise = "";
      formData.sunset = "";
    }

    updatePower();
  }

  // Sun times follow the station coordinates, date, and display zone. The
  // distance/bearing fields are recalculated separately on a coordinate edit
  // so an unchanged logging keeps its stored values. Guard on the date/zone so
  // editing unrelated fields (including Power) does not recalculate them.
  let lastSunDate = null;
  let lastSunZone = null;
  $effect(() => {
    if (
      formData.date &&
      $timeZone &&
      (formData.date !== lastSunDate || $timeZone !== lastSunZone)
    ) {
      lastSunDate = formData.date;
      lastSunZone = $timeZone;
      updateSunTimes();
    }
  });

  // stationDataCallSign returns the callsign a set of station details belongs
  // to. Reference list entries call it "station"; saved loggings call it "callSign".
  function stationDataCallSign(data) {
    return String(data?.station || data?.callSign || "")
      .trim()
      .toUpperCase();
  }

  function handleCallsignSearch() {
    console.log("handlecallsignsearch");
    if (!formData.callSign || formData.callSign.trim() === "") {
      return;
    }

    const callsignInput = formData.callSign.trim();
    const callsignUpper = callsignInput.toUpperCase();
    const stations = stationsForSource($stationSource, referenceList, isedList);
    console.log(
      `${$stationSource} station list length is ${stations.length}`
    );

    const match = stations.find(
      (station) => stationDataCallSign(station) === callsignUpper
    );

    if (match) {
      console.log("Found station match:", match);
      formData.frequency = match.khz ? match.khz.trim() : "";
      formData.city = match.city || "";
      formData.state = match.state || "";
      formData.country = match.country || "";
      stateValid = validateState();
      formData.latitude = match.latitude
        ? coordinateForForm(match.latitude)
        : "";
      formData.longitude = match.longitude
        ? coordinateForForm(match.longitude)
        : "";
      formData.distance = match.distance ? String(match.distance) : "";
      formData.bearing = match.bearing ? String(match.bearing) : "";

      selectedStationData = match;

      updateSunTimes();

      if (match.khz) {
        const freq = parseFloat(match.khz.trim());
        if (!isNaN(freq)) {
          updateFrequencySelection(freq);
        }
      }

      console.log(
        `Found station (${$stationSource}): ${match.station} on ${match.khz} kHz`
      );
    } else {
      // Not in the reference list: keep the callsign the operator entered. Only
      // drop the station fields when they belong to a different callsign
      // (for example after changing a matched call to an unlisted one).
      if (
        selectedStationData &&
        stationDataCallSign(selectedStationData) !== callsignUpper
      ) {
        clearStationData();
      }
    }
  }

  function updateFrequencySelection(freq) {
    console.log("Updating frequency selection to:", freq);
    selectedFrequency = freq;
  }

  let searchTimeout;

  // handleCityBlur applies the same title-casing rules as the FCC import once
  // the operator leaves the city field.
  async function handleCityBlur() {
    formData.city = formatCityName(formData.city);
    await fillCoordinatesFromCity();
  }

  // fillCoordinatesFromCity fills missing lat/long from the cached ISED city
  // table when the city and state/province are known. Distance, bearing and
  // sun times are recalculated from the filled coordinates.
  async function fillCoordinatesFromCity() {
    const city = String(formData.city || "").trim();
    const state = String(formData.state || "").trim();
    const lat = String(formData.latitude || "").trim();
    const lon = String(formData.longitude || "").trim();
    if (!city || !state || lat || lon) return;

    try {
      const result = await LookupCityCoordinates(state, city);
      if (!result) return;
      if (
        String(formData.latitude || "").trim() ||
        String(formData.longitude || "").trim()
      ) {
        return;
      }
      const latitude = Number(result.latitude);
      const longitude = Number(result.longitude);
      if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) return;
      if (Math.abs(latitude) > 90 || Math.abs(longitude) > 180) return;
      formData.latitude = latitude.toFixed(3);
      formData.longitude = longitude.toFixed(3);
      updateStationGeometry();
    } catch (err) {
      console.warn("Could not look up city coordinates:", err);
    }
  }

  function handleCallsignInput(event) {
    const value = event.target.value;
    formData.callSign = value;

    if (shouldUppercaseCallsign(value)) {
      formData.callSign = value.toUpperCase();
    }

    if (searchTimeout) {
      clearTimeout(searchTimeout);
    }

    searchTimeout = setTimeout(() => {
      if (!formData.callSign || formData.callSign.trim() === "") {
        clearCallsignData();
      } else {
        handleCallsignSearch();
      }
    }, 500);
  }

  function handleFrequencyInput(event) {
    const value =
      event && event.target && event.target.value !== undefined
        ? String(event.target.value)
        : String(formData.frequency ?? "");

    // Keep the form model in sync whether the user tabs out or clicks away.
    if (formData.frequency !== value) {
      formData.frequency = value;
    }

    const newFreq = value.trim() !== "" ? parseFloat(value) : null;
    const nextSelectedFrequency = Number.isFinite(newFreq) ? newFreq : null;

    // Both `change` (Tab/mouse commit) and `blur` call this handler, so only
    // act when the displayed frequency selection actually changes.
    if (selectedFrequency !== nextSelectedFrequency) {
      selectedFrequency = nextSelectedFrequency;
      updateFrequencyDisplay();

      // A new frequency invalidates station data pulled from the reference list,
      // but leave an open record's other fields alone.
      if (formData.callSign && formData.id == null) {
        clearCallsignData();
      }
    }
  }

  // Add stateToCountry back to app.svelte since it's used in handleStateInput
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
</script>

<div class="app">
  {#if error}
    <button
      class="error-message"
      onclick={clearError}
      aria-label="Dismiss error message"
    >
      {error}
      <span class="close-btn">×</span>
    </button>
  {/if}

  <div class="main-container">
    <FreqList
      bind:selectedFrequency
      onFrequencySelected={({ frequency }) => {
        markFormEdited();
        selectedFrequency = frequency;
        formData.frequency = frequency.toString();
        formData.id = updateFrequencyDisplay();
        clearCallsignData();
      }}
    />

    <!-- Main Content Area - Right Side -->
    <div class="content-area">
      <LoggingList
        {formData}
        {selectedFrequency}
        bind:this={loggingListRef}
        onTableInitialized={({ tableInitialized: value }) => {
          tableInitialized = value;
        }}
        onTableRef={({ tableRef }) => {
          table = tableRef;
        }}
        onEditLogging={handleEdit}
        onDeleteLogging={handleDelete}
      />

      <!-- Use the LoggingForm component -->
      <LoggingForm
        bind:formData
        {customLabels}
        {stateValid}
        {autoUpdateEnabled}
        {loading}
        {toggleAutoUpdate}
        {markFormEdited}
        {showQSLInfo}
        {handleStateInput}
        {handleStateKeydown}
        {handleStateSelect}
        {handleCallsignInput}
        {handleCityBlur}
        {handleCountryInput}
        {handleFrequencyInput}
        {handleCoordinateInput}
        {handleCoordinateBlur}
        {resetForm}
        {handleClearForm}
        {handleSubmit}
        {updateDateTimeFields}
        locationOptions={shackChoices.locations}
        receiverOptions={shackChoices.receivers}
        antennaOptions={shackChoices.antennas}
      />

      <!-- REFERENCE LIST CONTAINER - Below the form -->
      <ReferenceList
        {selectedFrequency}
        {referenceList}
        {isedList}
        onLogStation={handleLogStation}
      />
    </div>
  </div>
</div>

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  :global(body) {
    background: var(--bg);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Roboto",
      sans-serif;
    line-height: 1;
    color: var(--fg);
    min-width: 1120px;
    overflow-x: auto;
  }

  .app {
    padding: 10px;
    min-height: 100vh;
    margin: 0 auto;
    min-width: 1120px;
  }

  .main-container {
    display: flex;
    gap: 10px;
    height: calc(100vh - 20px);
  }

  /* Content Area */
  .content-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
    height: 100%;
    overflow-y: auto;
  }

  .close-btn {
    font-size: 1.2rem;
    font-weight: bold;
  }

  /* Tabulator styling */
  :global(#logging-table) {
    background: transparent;
    border: none;
    border-radius: 6px;
  }

  :global(#reference-table) {
    background: transparent;
    border: none;
    border-radius: 6px;
  }

  :global(#reference-table .tabulator) {
    background: transparent;
    border: none;
    font-size: 0.8rem;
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

  /* Remove extra padding from action column cells */
  :global(.tabulator-cell[title="Actions"]) {
    padding: 2px 4px !important;
  }

  /* Responsive adjustments */
  @media (max-width: 1200px) {
    :global(body) {
      min-width: 1120px;
    }

    .app {
      min-width: 1120px;
    }
  }

  @media (max-width: 768px) {
    :global(body) {
      min-width: 1120px;
    }

    .app {
      min-width: 1120px;
      padding: 10px;
    }
  }
</style>