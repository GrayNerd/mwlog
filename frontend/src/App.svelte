<script>
  import { onMount, onDestroy } from "svelte";
  import SunCalc from "suncalc";
  import {
    GetAllLoggings,
    AddLogging,
    UpdateLogging,
    DeleteLogging,
    GetCurrentDateTime,
    LoadFCCList,
    ImportFCCData,
  } from "../bindings/mwlog/app.js";
  import { Events } from "@wailsio/runtime";
  import { applyTheme } from "./theme.js";
  import { setDistanceUnit } from "./units.js";
  import { timeZone, toUtc, toZone, nowInZone, setTimeZone, msToZone } from "./timezone.js";
  import FCCList from "./components/FCCList.svelte";
  import FreqList from "./components/FreqList.svelte";
  import LoggingList from "./components/LoggingList.svelte";
  import LoggingForm from "./components/LoggingForm.svelte"; // Add this import

  let loading = false;
  let error = null;
  let table;
  let tableInitialized = false;
  let autoUpdateEnabled = true;
  let savedDateTime = null;
  let updateInterval;
  let fccTable;
  let fccList = [];
  let fccTableInitialized = false;
  let selectedFrequency = null;
  let loggingListRef = null;
  let unsubscribeTheme = null;
  let unsubscribeDistanceUnit = null;
  let unsubscribeTimeZone = null;

  let formData = {
    id: null,
    callSign: "",
    frequency: "",
    city: "",
    state: "",
    country: "",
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
  };

  let stateValid = true;
  let sunriseTime = "N/A";
  let sunsetTime = "N/A";
  let selectedStationData = null;

  // Computed property for time validation (moved to LoggingForm)
  $: isTimeValid = (() => {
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
  })();

  // Update the table when filteredLoggings changes
  $: {
    if (formData.callSign && formData.callSign.trim() !== "") {
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        GetAllLoggings().then((allLoggings) => {
          loggingListRef.refreshTable(allLoggings);
        });
      }
    } else if (selectedFrequency !== null && selectedFrequency !== undefined) {
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        GetAllLoggings().then((allLoggings) => {
          loggingListRef.refreshTable(allLoggings);
        });
      }
    } else if (formData.frequency && formData.frequency.trim() !== "") {
      const freq = parseFloat(formData.frequency);
      if (!isNaN(freq)) {
        if (
          loggingListRef &&
          typeof loggingListRef.refreshTable === "function"
        ) {
          GetAllLoggings().then((allLoggings) => {
            loggingListRef.refreshTable(allLoggings);
          });
        }
      }
    } else {
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        GetAllLoggings().then((allLoggings) => {
          loggingListRef.refreshTable(allLoggings);
        });
      }
    }
  }

  // Debug reactive statement to track selectedFrequency changes
  $: console.log(
    "🔍 app.svelte: selectedFrequency changed to:",
    selectedFrequency,
    "stack:",
    new Error().stack
  );

  function updateFrequencyDisplay() {
    console.log(
      "App: updateFrequencyDisplay called with selectedFrequency:",
      selectedFrequency
    );
  }

  function toggleAutoUpdate() {
    autoUpdateEnabled = !autoUpdateEnabled;

    if (autoUpdateEnabled) {
      updateInterval = setInterval(async () => {
        await loadCurrentDateTime();
      }, 60000);
      loadCurrentDateTime();
    } else {
      if (updateInterval) {
        clearInterval(updateInterval);
        updateInterval = null;
      }
    }
  }

  function handleStateInput(event) {
    const value = event.target.value.toUpperCase();
    formData.state = value;
    stateValid = validateState();

    if (stateValid && stateToCountry[value]) {
      formData.country = stateToCountry[value];
    }
  }

  function handleStateSelect(event) {
    const select = event.target;
    const value = select.value;
    // The dropdown is only a picker; clear it so it never keeps/echoes the
    // chosen state next to the text input that already shows it.
    select.value = "";

    formData.state = value;
    stateValid = true;

    if (value && stateToCountry[value]) {
      formData.country = stateToCountry[value];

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
  // found in the FCC list: the operator may still be logging that station.
  function clearStationData() {
    formData.city = "";
    formData.state = "";
    formData.country = "";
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

    const wasAutoUpdateEnabled = autoUpdateEnabled;
    const shouldRestoreDateTime = !wasAutoUpdateEnabled && savedDateTime;

    autoUpdateEnabled = false;

    formData = {
      id: null,
      callSign: "",
      frequency: "",
      city: "",
      state: "",
      country: "",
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
    };

    stateValid = true;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";
    error = null;
    selectedFrequency = null;

    autoUpdateEnabled = wasAutoUpdateEnabled;
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    } else {
      if (shouldRestoreDateTime) {
        formData.date = savedDateTime.date;
        formData.time = savedDateTime.time;
        updateDateTimeFields();
      } else {
        formData.date = getFormattedDate();
        formData.time = getFormattedTime();
        updateDateTimeFields();
      }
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

    const wasAutoUpdateEnabled = autoUpdateEnabled;
    const shouldRestoreDateTime = !wasAutoUpdateEnabled && savedDateTime;

    autoUpdateEnabled = false;

    formData = {
      id: null,
      callSign: "",
      frequency: "",
      city: "",
      state: "",
      country: "",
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
    };

    stateValid = true;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";
    error = null;

    autoUpdateEnabled = wasAutoUpdateEnabled;
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    } else {
      if (shouldRestoreDateTime) {
        formData.date = savedDateTime.date;
        formData.time = savedDateTime.time;
        updateDateTimeFields();
      } else {
        const now = nowInZone($timeZone);
        formData.date = now.date;
        formData.time = now.time;
        updateDateTimeFields();
      }
    }

    console.log("✅ Form reset to add mode (frequency selections preserved)");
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
    });

    const backendConnected = await testBackendConnection();

    if (!backendConnected) {
      error =
        "Backend connection failed. Please make sure the application is properly running.";
      return;
    }

    console.log("🚀 Starting application initialization...");

    try {
      fccList = await LoadFCCList();
      console.log(`✅ Loaded ${fccList.length} FCC stations`);

      if (fccList.length === 0) {
        console.log(
          "⚠️ No FCC stations found, attempting to import FCC data..."
        );
        await ImportFCCData();
        fccList = await LoadFCCList();
        console.log(`✅ Reloaded FCC data, now has ${fccList.length} stations`);
      }
    } catch (err) {
      console.error("❌ Error loading FCC data:", err);
      error = "Error loading FCC data: " + err.message;
    }

    setTimeout(async () => {
      if (autoUpdateEnabled) {
        await loadCurrentDateTime();
      }
      updateFrequencyDisplay();
    }, 500);
  });

  onDestroy(() => {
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
  });

  async function loadCurrentDateTime() {
    if (autoUpdateEnabled) {
      formData.date = getFormattedDate();
      formData.time = getFormattedTime();
      updateDateTimeFields();
    }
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
        return;
      }
    }
    formData.dateHeard = "";
    formData.timeHeard = "";
  }

  function validateForm() {
    const callSign = formData.callSign.trim();
    if (!callSign) {
      throw new Error("Call sign is required");
    }

    if (!shouldUppercaseCallsign(callSign)) {
      throw new Error(
        "Call sign must be 6 characters or less, contain only letters and numbers, and no spaces"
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
        "State/Province must be a valid US state or Canadian province code"
      );
    }

    updateDateTimeFields();
  }

  function validateState() {
    if (!formData.state) return false;
    const stateUpper = formData.state.toUpperCase().trim();
    const statesAndProvinces = Object.keys(stateToCountry);
    return statesAndProvinces.includes(stateUpper);
  }

  function shouldUppercaseCallsign(callsign) {
    if (!callsign || callsign.trim() === "") return false;

    const trimmed = callsign.trim();

    if (trimmed.includes(" ")) return false;

    if (trimmed.length > 6) return false;

    const validPattern = /^[A-Za-z]+[0-9]*$/;
    if (!validPattern.test(trimmed)) return false;

    return true;
  }

  // coordinateForSave accepts the values typed into the editable latitude and
  // longitude fields and stores a normalised decimal, or blanks an invalid
  // entry instead of persisting "NaN".
  function coordinateForSave(value) {
    const trimmed = String(value ?? "").trim();
    if (trimmed === "") return "";
    const number = Number(trimmed);
    return Number.isFinite(number) ? number.toFixed(4) : "";
  }

  async function handleSubmit(e) {
    e.preventDefault();
    loading = true;
    error = null;

    try {
      validateForm();

      const upperCallSign = formData.callSign.toUpperCase().trim();
      const upperState = formData.state.toUpperCase().trim();

      const submissionData = {
        callSign: upperCallSign,
        frequency: String(formData.frequency || ""),
        city: String(formData.city || "").trim(),
        state: upperState,
        country: String(formData.country || "").trim(),
        dateHeard: formData.dateHeard,
        timeHeard: formData.timeHeard,
        notes: String(formData.notes || "").trim(),
        latitude: coordinateForSave(formData.latitude),
        longitude: coordinateForSave(formData.longitude),
        distance: String(formData.distance || "").trim(),
        bearing: String(formData.bearing || "").trim(),
        sunrise: String(formData.sunrise || "").trim(),
        sunset: String(formData.sunset || "").trim(),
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
          submissionData.dateHeard,
          submissionData.timeHeard,
          submissionData.notes,
          submissionData.latitude,
          submissionData.longitude,
          submissionData.distance,
          submissionData.bearing,
          submissionData.sunrise,
          submissionData.sunset
        );
      } else {
        result = await AddLogging(
          submissionData.callSign,
          submissionData.frequency,
          submissionData.city,
          submissionData.state,
          submissionData.country,
          submissionData.dateHeard,
          submissionData.timeHeard,
          submissionData.notes,
          submissionData.latitude,
          submissionData.longitude,
          submissionData.distance,
          submissionData.bearing,
          submissionData.sunrise,
          submissionData.sunset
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

    const wasAutoUpdateEnabled = autoUpdateEnabled;
    const shouldRestoreDateTime = !wasAutoUpdateEnabled && savedDateTime;

    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    } else {
      console.log("Auto-update disabled - preserving current date/time values");
    }

    formData.id = null;
    formData.callSign = "";
    formData.frequency = "";
    formData.city = "";
    formData.state = "";
    formData.country = "";
    formData.notes = "";
    formData.latitude = "";
    formData.longitude = "";
    formData.distance = "";
    formData.bearing = "";
    formData.sunrise = "";
    formData.sunset = "";
    stateValid = true;
    error = null;
    selectedFrequency = null;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";

    autoUpdateEnabled = wasAutoUpdateEnabled;

    if (!autoUpdateEnabled && shouldRestoreDateTime) {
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

    formData.id = data.id;
    formData.callSign = data.callSign || "";
    formData.frequency = data.frequency || "";
    formData.city = data.city || "";
    formData.state = data.state || "";
    formData.country = data.country || "";
    formData.notes = data.notes || "";
    formData.latitude = data.latitude
      ? parseFloat(data.latitude).toFixed(4)
      : "";
    formData.longitude = data.longitude
      ? parseFloat(data.longitude).toFixed(4)
      : "";
    formData.distance = data.distance || "";
    formData.bearing = data.bearing || "";
    formData.sunrise = data.sunrise || "";
    formData.sunset = data.sunset || "";
    stateValid = validateState();

    selectedFrequency = data.frequency;

    // Recompute sunrise/sunset from the stored coordinates so they are shown
    // in the currently selected zone (the reactive statement does the work).
    selectedStationData = data;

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
    formData.latitude = stationData.latitude
      ? parseFloat(stationData.latitude).toFixed(4)
      : "";
    formData.longitude = stationData.longitude
      ? parseFloat(stationData.longitude).toFixed(4)
      : "";
    formData.distance = stationData.distance
      ? String(stationData.distance)
      : "";
    formData.bearing = stationData.bearing ? String(stationData.bearing) : "";

    selectedStationData = stationData;

    updateSunTimes();

    if (fccTable && fccTableInitialized) {
      console.log("Updating FCC table with frequency:", selectedFrequency);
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

  function calculateSunrise() {
    console.log("=== SUNRISE CALCULATION with SunCalc ===");

    if (!selectedStationData) {
      console.log("❌ No selectedStationData");
      return "N/A";
    }
    if (!formData.date) {
      console.log("❌ No date");
      return "N/A";
    }
    if (!selectedStationData.latitude || !selectedStationData.longitude) {
      console.log("❌ Missing lat/lon");
      return "N/A";
    }

    try {
      const lat = parseFloat(selectedStationData.latitude);
      const lon = parseFloat(selectedStationData.longitude);

      console.log("✅ Calculating sunrise with SunCalc:", {
        date: formData.date,
        lat,
        lon,
      });

      const date = new Date(formData.date + "T00:00:00Z");

      const times = SunCalc.getTimes(date, lat, lon);
      const sunrise = times.sunrise;

      // SunCalc returns an instant; show it as wall-clock time in the
      // selected zone rather than the host's local zone.
      const sunriseFormatted = msToZone(sunrise.getTime(), $timeZone).time;

      console.log("✅ Calculated sunrise:", sunriseFormatted);
      return sunriseFormatted;
    } catch (error) {
      console.error("Error in calculateSunrise with SunCalc:", error);
      return "N/A";
    }
  }

  function calculateSunset() {
    console.log("=== SUNSET CALCULATION with SunCalc ===");

    if (!selectedStationData) {
      console.log("❌ No selectedStationData");
      return "N/A";
    }
    if (!formData.date) {
      console.log("❌ No date");
      return "N/A";
    }
    if (!selectedStationData.latitude || !selectedStationData.longitude) {
      console.log("❌ Missing lat/lon");
      return "N/A";
    }

    try {
      const lat = parseFloat(selectedStationData.latitude);
      const lon = parseFloat(selectedStationData.longitude);

      console.log("✅ Calculating sunset with SunCalc:", {
        date: formData.date,
        lat,
        lon,
      });

      const date = new Date(formData.date + "T00:00:00Z");

      const times = SunCalc.getTimes(date, lat, lon);
      const sunset = times.sunset;

      // SunCalc returns an instant; show it as wall-clock time in the
      // selected zone rather than the host's local zone.
      const sunsetFormatted = msToZone(sunset.getTime(), $timeZone).time;

      console.log("✅ Calculated sunset:", sunsetFormatted);
      return sunsetFormatted;
    } catch (error) {
      console.error("Error in calculateSunset with SunCalc:", error);
      return "N/A";
    }
  }

  function updateSunTimes() {
    if (!selectedStationData || !formData.date) {
      sunriseTime = "N/A";
      sunsetTime = "N/A";
      formData.sunrise = "";
      formData.sunset = "";
      return;
    }

    try {
      const sunrise = calculateSunrise();
      const sunset = calculateSunset();

      formData.sunrise = sunrise;
      formData.sunset = sunset;

      sunriseTime = sunrise !== "N/A" ? sunrise : "N/A";
      sunsetTime = sunset !== "N/A" ? sunset : "N/A";

      console.log("✅ Updated sun times:", sunriseTime, sunsetTime);
    } catch (error) {
      console.error("Error updating sun times:", error);
      sunriseTime = "N/A";
      sunsetTime = "N/A";
      formData.sunrise = "";
      formData.sunset = "";
    }
  }

  // Reactive statement to update sun times when station data, date, or zone changes
  $: if (selectedStationData && formData.date && $timeZone) {
    updateSunTimes();
  }

  // stationDataCallSign returns the callsign a set of station details belongs
  // to. FCC list entries call it "station"; saved loggings call it "callSign".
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
    console.log(`fcclist length is ${fccList.length}`);

    const match = fccList.find(
      (station) => station.station.toUpperCase() === callsignUpper
    );

    if (match) {
      console.log("Found station match:", match);
      formData.frequency = match.khz ? match.khz.trim() : "";
      formData.city = match.city || "";
      formData.state = match.state || "";
      formData.country = match.country || "";
      formData.latitude = match.latitude ? String(match.latitude) : "";
      formData.longitude = match.longitude ? String(match.longitude) : "";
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

      console.log(`Found FCC station: ${match.station} on ${match.khz} kHz`);
    } else {
      // Not in the FCC list: keep the callsign the operator entered. Only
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

      // A new frequency invalidates station data pulled from the FCC list,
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
      on:click={clearError}
      aria-label="Dismiss error message"
    >
      {error}
      <span class="close-btn">×</span>
    </button>
  {/if}

  <div class="main-container">
    <FreqList
      {selectedFrequency}
      on:frequencySelected={(e) => {
        selectedFrequency = e.detail.frequency;
        formData.frequency = e.detail.frequency.toString();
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
        on:tableInitialized={(e) => {
          tableInitialized = e.detail.tableInitialized;
        }}
        on:tableRef={(e) => {
          table = e.detail.tableRef;
        }}
        on:editLogging={(e) => handleEdit(e.detail)}
        on:deleteLogging={(e) => handleDelete(e.detail.id)}
      />

      <!-- Use the LoggingForm component -->
      <LoggingForm
        bind:formData
        bind:stateValid
        bind:autoUpdateEnabled
        bind:loading
        bind:selectedFrequency
        bind:selectedStationData
        bind:sunriseTime
        bind:sunsetTime
        {toggleAutoUpdate}
        {handleStateInput}
        {handleStateKeydown}
        {handleStateSelect}
        {handleCallsignInput}
        {handleFrequencyInput}
        {resetForm}
        {handleClearForm}
        {handleSubmit}
        {loadCurrentDateTime}
        {updateDateTimeFields}
        {clearCallsignData}
      />

      <!-- FCC LIST CONTAINER - Below the form -->
      <FCCList
        {selectedFrequency}
        {fccList}
        on:logStation={(e) => handleLogStation(e.detail)}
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
  }

  .error-message:hover {
    background: var(--danger-dark);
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
    height: 100%;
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