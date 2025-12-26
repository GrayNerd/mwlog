<script>
  import { onMount, onDestroy } from "svelte";
  import {
    GetAllLoggings,
    AddLogging,
    UpdateLogging,
    DeleteLogging,
    GetCurrentDateTime,
    LoadFCCList,
    ImportFCCData,
  } from "../wailsjs/go/main/App";
import * as SunCalc from 'suncalc';

  import SettingsDialog from "./components/SettingsDialog.svelte";
  import FCCList from "./components/FCCList.svelte";
  import FreqList from "./components/FreqList.svelte";
  import LoggingList from "./components/LoggingList.svelte";

  import * as runtime from "../wailsjs/runtime/runtime.js";

  let loading = false;
  let error = null;
  let table;
  let tableInitialized = false;
  let autoUpdateEnabled = true;
  let updateInterval;
  let fccTable;
  let fccList = [];
  let fccTableInitialized = false;
  let selectedFrequency = null;

  // Reference to LoggingList component instance
  let loggingListRef = null;

  // Settings dialog state
  let showSettings = false;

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
  const mwFrequencies = Array.from({ length: 118 }, (_, i) => 530 + i * 10);

  let formData = {
    id: null,
    callSign: "",
    frequency: "",
    city: "",
    state: "",
    country: "",
    dateHeard: "",
    timeHeard: "",
    dateUTC: "",
    timeUTC: "",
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

  // Computed property for time validation
  $: isTimeValid = (() => {
    if (!formData.timeUTC) return false;
    if (!/^\d{4}$/.test(formData.timeUTC)) return false;

    const hours = parseInt(formData.timeUTC.substring(0, 2));
    const minutes = parseInt(formData.timeUTC.substring(2, 4));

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
      // Refresh the logging list with all loggings, allowing it to filter by callsign
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        GetAllLoggings().then((allLoggings) => {
          loggingListRef.refreshTable(allLoggings);
        });
      }
    } else if (
      selectedFrequency ||
      (formData.frequency && formData.frequency.trim() !== "")
    ) {
      // Refresh the logging list with all loggings, allowing it to filter by frequency
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        GetAllLoggings().then((allLoggings) => {
          loggingListRef.refreshTable(allLoggings);
        });
      }
    } else {
      // Refresh the logging list with all loggings, showing all data
      if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
        GetAllLoggings().then((allLoggings) => {
          loggingListRef.refreshTable(allLoggings);
        });
      }
    }
  }

  let selectedStationData = null;

  // Debug reactive statement to track selectedFrequency changes
  $: console.log(
    "🔍 app.svelte: selectedFrequency changed to:",
    selectedFrequency,
    "stack:",
    new Error().stack
  );

  function updateFrequencyDisplay() {
    // This function updates the FCC list display by triggering the reactive statement
    // in the FCCList component when selectedFrequency changes
    console.log(
      "App: updateFrequencyDisplay called with selectedFrequency:",
      selectedFrequency
    );
    // The FCCList component will automatically update when selectedFrequency prop changes
  }

  function validateFrequency() {
    if (!formData.frequency) return false;
    const freq = parseFloat(formData.frequency);
    return !isNaN(freq) && freq >= 530 && freq <= 1700;
  }

  function validateState() {
    if (!formData.state) return false;
    const stateUpper = formData.state.toUpperCase().trim();
    return statesAndProvinces.includes(stateUpper);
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
    const value = event.target.value;
    formData.state = value;
    stateValid = true;

    if (value && stateToCountry[value]) {
      formData.country = stateToCountry[value];

      // If state is selected and country is auto-filled, focus on notes
      setTimeout(() => {
        document.getElementById("notes").focus();
      }, 10);
    } else {
      // If state is selected but no country auto-fill, focus on country field
      setTimeout(() => {
        document.getElementById("country").focus();
      }, 10);
    }
  }

  function handleStateKeydown(event) {
    if (event.key === "Tab") {
      event.preventDefault();

      // If state field is empty, tab to country field
      if (!formData.state || formData.state.trim() === "") {
        document.getElementById("country").focus();
      } else {
        // If state has been entered, tab to notes field as before
        document.getElementById("notes").focus();
      }
    }
  }

  function clearCallsignData() {
    console.log("Clearing callsign data");

    formData.callSign = "";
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

    selectedStationData = null;
    stateValid = true;

    sunriseTime = "N/A";
    sunsetTime = "N/A";

    console.log(
      "✅ Callsign and related data cleared"
    );
  }

  async function handleClearForm() {
    console.log("🔄 Clearing entry form only...");

    // Store auto-update state
    const wasAutoUpdateEnabled = autoUpdateEnabled;

    // Temporarily disable reactive updates
    autoUpdateEnabled = false;

    // Completely reset all form data
    formData = {
      id: null,
      callSign: "",
      frequency: "",
      city: "",
      state: "",
      country: "",
      dateHeard: "",
      timeHeard: "",
      dateUTC: "",
      timeUTC: "",
      notes: "",
      latitude: "",
      longitude: "",
      distance: "",
      bearing: "",
      sunrise: "",
      sunset: "",
    };

    // Reset form-specific states
    stateValid = true;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";
    error = null;

    // DO NOT clear frequency selection - keep frequency list and FCC list as they are
    // DO NOT clear selectedFrequency - keep the current frequency selection
    // DO NOT reset FCC table - keep the current FCC stations display
    // DO NOT reset main table - keep the current loggings display

    // Restore auto-update and load current time if needed
    autoUpdateEnabled = wasAutoUpdateEnabled;
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    } else {
      // If auto-update is disabled, we still need to set some default date/time
      const now = new Date();
      const year = now.getUTCFullYear();
      const month = String(now.getUTCMonth() + 1).padStart(2, "0");
      const day = String(now.getUTCDate()).padStart(2, "0");
      formData.dateUTC = `${year}-${month}-${day}`;

      const hours = String(now.getUTCHours()).padStart(2, "0");
      const minutes = String(now.getUTCMinutes()).padStart(2, "0");
      formData.timeUTC = `${hours}${minutes}`;
      updateDateTimeFields();
    }

    // After clearing the form, refresh the logging list to filter by the selected frequency
    if (loggingListRef && typeof loggingListRef.refreshTable === "function") {
      const allLoggings = await GetAllLoggings();
      await loggingListRef.refreshTable(allLoggings);
    }

    console.log(
      "✅ Entry form cleared (frequency list, FCC list, and table data preserved)"
    );
  }

  async function resetForm() {
    console.log("🔄 Resetting form (cancel edit)...");

    // Store auto-update state
    const wasAutoUpdateEnabled = autoUpdateEnabled;
    autoUpdateEnabled = false;

    // Reset form data
    formData = {
      id: null,
      callSign: "",
      frequency: "",
      city: "",
      state: "",
      country: "",
      dateHeard: "",
      timeHeard: "",
      dateUTC: "",
      timeUTC: "",
      notes: "",
      latitude: "",
      longitude: "",
      distance: "",
      bearing: "",
      sunrise: "",
      sunset: "",
    };

    // Reset form-specific states
    stateValid = true;
    selectedStationData = null;
    sunriseTime = "N/A";
    sunsetTime = "N/A";
    error = null;

    // DO NOT clear frequency selection - keep frequency list and FCC list as they are

    // Restore auto-update and load current time
    autoUpdateEnabled = wasAutoUpdateEnabled;
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    } else {
      // Set default date/time even when auto-update is disabled
      const now = new Date();
      const year = now.getUTCFullYear();
      const month = String(now.getUTCMonth() + 1).padStart(2, "0");
      const day = String(now.getUTCDate()).padStart(2, "0");
      formData.dateUTC = `${year}-${month}-${day}`;

      const hours = String(now.getUTCHours()).padStart(2, "0");
      const minutes = String(now.getUTCMinutes()).padStart(2, "0");
      formData.timeUTC = `${hours}${minutes}`;
      updateDateTimeFields();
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
    const backendConnected = await testBackendConnection();

    if (!backendConnected) {
      error =
        "Backend connection failed. Please make sure the application is properly running.";
      return;
    }

    console.log("🚀 Starting application initialization...");

    // Load FCC data
    try {
      fccList = await LoadFCCList();
      console.log(`✅ Loaded ${fccList.length} FCC stations`);

      // If no FCC stations were loaded, try to import them
      if (fccList.length === 0) {
        console.log(
          "⚠️ No FCC stations found, attempting to import FCC data..."
        );
        await ImportFCCData();
        fccList = await LoadFCCList(); // Reload after import
        console.log(`✅ Reloaded FCC data, now has ${fccList.length} stations`);
      }
    } catch (err) {
      console.error("❌ Error loading FCC data:", err);
      error = "Error loading FCC data: " + err.message;
    }

    // Listen for the showSettingsDialog event
    runtime.EventsOn("showSettingsDialog", () => {
      showSettings = true;
    });

    setTimeout(async () => {
      if (autoUpdateEnabled) {
        await loadCurrentDateTime();
      }
      updateFrequencyDisplay();
    }, 500);
  });

  async function loadCurrentDateTime() {
    if (!autoUpdateEnabled) {
      console.log("Auto-update disabled - skipping date/time update");
      return;
    }

    try {
      const dateTimeString = await GetCurrentDateTime();
      console.log("Received datetime from backend:", dateTimeString);

      if (dateTimeString) {
        const [datePart, timePart] = dateTimeString.split(",");

        if (datePart && timePart) {
          formData.dateUTC = datePart;
          formData.timeUTC = timePart;
          updateDateTimeFields();
          return;
        }
      }

      console.log("Using fallback datetime calculation");
      const now = new Date();
      const year = now.getUTCFullYear();
      const month = String(now.getUTCMonth() + 1).padStart(2, "0");
      const day = String(now.getUTCDate()).padStart(2, "0");
      formData.dateUTC = `${year}-${month}-${day}`;

      const hours = String(now.getUTCHours()).padStart(2, "0");
      const minutes = String(now.getUTCMinutes()).padStart(2, "0");
      formData.timeUTC = `${hours}${minutes}`;

      updateDateTimeFields();
    } catch (err) {
      console.error("Error getting current datetime from backend:", err);

      if (autoUpdateEnabled) {
        const now = new Date();
        const year = now.getUTCFullYear();
        const month = String(now.getUTCMonth() + 1).padStart(2, "0");
        const day = String(now.getUTCDate()).padStart(2, "0");
        formData.dateUTC = `${year}-${month}-${day}`;

        const hours = String(now.getUTCHours()).padStart(2, "0");
        const minutes = String(now.getUTCMinutes()).padStart(2, "0");
        formData.timeUTC = `${hours}${minutes}`;

        updateDateTimeFields();
      }
    }
  }

  function updateDateTimeFields() {
    if (
      formData.dateUTC &&
      formData.timeUTC &&
      /^\d{4}$/.test(formData.timeUTC)
    ) {
      const hours = parseInt(formData.timeUTC.substring(0, 2));
      const minutes = parseInt(formData.timeUTC.substring(2, 4));

      if (hours >= 0 && hours <= 23 && minutes >= 0 && minutes <= 59) {
        formData.dateHeard = formData.dateUTC;
        formData.timeHeard = formData.timeUTC;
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

    // For validation, we check the original input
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

    if (!formData.dateUTC) {
      throw new Error("Date is required");
    }

    if (!formData.timeUTC) {
      throw new Error("Time is required");
    }

    if (!/^\d{4}$/.test(formData.timeUTC)) {
      throw new Error(
        "Time must be exactly 4 digits in HHMM format (e.g., 1430)"
      );
    }

    const hours = parseInt(formData.timeUTC.substring(0, 2));
    const minutes = parseInt(formData.timeUTC.substring(2, 4));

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

  function showEmptyTableState() {
    if (!table || !tableInitialized) {
      console.warn("⚠️ Cannot show empty table state - table not initialized");
      return;
    }

    try {
      console.log("📭 Showing empty table state");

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

      table.emptyState = true;

      console.log("✅ Empty table state shown");
    } catch (err) {
      console.error("❌ Error showing empty table state:", err);
    }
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
        latitude: String(formData.latitude || "").trim(),
        longitude: String(formData.longitude || "").trim(),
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

      // Call refreshTable on the LoggingList component instance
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
    clearFrequencySelection();
    sunriseTime = "N/A";
    sunsetTime = "N/A";

    console.log(
      "✅ Form reset after submit" +
        (autoUpdateEnabled ? " with current UTC" : " (date/time preserved)")
    );
  }

  function handleEdit(data) {
    console.log("Editing data:", data);
    if (data.dateHeard && data.timeHeard) {
      formData.dateUTC = data.dateHeard;
      formData.timeUTC = data.timeHeard;
      updateDateTimeFields();
    }

    formData.id = data.id;
    formData.callSign = data.callSign || "";
    formData.frequency = data.frequency || "";
    formData.city = data.city || "";
    formData.state = data.state || "";
    formData.country = data.country || "";
    formData.notes = data.notes || "";
    formData.latitude = data.latitude || "";
    formData.longitude = data.longitude || "";
    formData.distance = data.distance || "";
    formData.bearing = data.bearing || "";
    formData.sunrise = data.sunrise || "";
    formData.sunset = data.sunset || "";
    stateValid = validateState();

    selectedFrequency = null;
    clearFrequencySelection();

    document
      .querySelector(".form-container")
      ?.scrollIntoView({ behavior: "smooth" });
  }

  let deleteInProgress = false;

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

    // Store the current frequency BEFORE anything else
    const currentFrequency = selectedFrequency;
    console.log("Current frequency before logging:", currentFrequency);

    resetFormToAddMode(true); // Preserve station data when logging a station

    // IMPORTANT: Restore the frequency IMMEDIATELY after reset
    selectedFrequency = currentFrequency;
    console.log("Frequency restored after reset:", selectedFrequency);

    // Populate form data
    formData.callSign = stationData.station || "";
    formData.frequency = stationData.khz ? stationData.khz.trim() : "";
    formData.city = stationData.city || "";
    formData.state = stationData.state || "";
    formData.country = stationData.country || "";
    formData.latitude = stationData.latitude
      ? String(stationData.latitude)
      : "";
    formData.longitude = stationData.longitude
      ? String(stationData.longitude)
      : "";
    formData.distance = stationData.distance
      ? String(stationData.distance)
      : "";
    formData.bearing = stationData.bearing ? String(stationData.bearing) : "";

    if (formData.dateUTC && stationData.latitude && stationData.longitude) {
      const sunrise = calculateSunrise();
      const sunset = calculateSunset();
      formData.sunrise = sunrise !== "N/A" ? sunrise : "";
      formData.sunset = sunset !== "N/A" ? sunset : "";
    }

    selectedStationData = stationData;

    // Force update the FCC table with the preserved frequency
    if (fccTable && fccTableInitialized) {
      console.log("Updating FCC table with frequency:", selectedFrequency);
      // Update display regardless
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
    console.log("=== SUNRISE CALCULATION ===");

    if (!selectedStationData) {
      console.log("❌ No selectedStationData");
      return "N/A";
    }
    if (!formData.dateUTC) {
      console.log("❌ No dateUTC");
      return "N/A";
    }
    if (!selectedStationData.latitude || !selectedStationData.longitude) {
      console.log("❌ Missing lat/lon");
      return "N/A";
    }

    try {
      const lat = parseFloat(selectedStationData.latitude);
      const lon = parseFloat(selectedStationData.longitude);

      console.log("✅ Calculating sunrise with:", { date: formData.dateUTC, lat, lon });

      // Use the corrected function
      const sunrise = calculateSolarTime(formData.dateUTC, lat, lon, true);
      console.log("✅ Calculated sunrise:", sunrise);
      return sunrise;
    } catch (error) {
      console.error("Error in calculateSunrise:", error);
      return "Error";
    }
  }

  function calculateSunset() {
    console.log("=== SUNSET CALCULATION ===");

    if (!selectedStationData) {
      console.log("❌ No selectedStationData");
      return "N/A";
    }
    if (!formData.dateUTC) {
      console.log("❌ No dateUTC");
      return "N/A";
    }
    if (!selectedStationData.latitude || !selectedStationData.longitude) {
      console.log("❌ Missing lat/lon");
      return "N/A";
    }

    try {
      const lat = parseFloat(selectedStationData.latitude);
      const lon = parseFloat(selectedStationData.longitude);

      console.log("✅ Calculating sunset with:", { date: formData.dateUTC, lat, lon });

      const sunset = calculateSolarTime(formData.dateUTC, lat, lon, false);
      console.log("✅ Calculated sunset", sunset);
      return sunset
    } catch (error) {
      console.error("❌ Error calculating sunset:", error);
      return "N/A";
    }
  }

  function calculateSolarTime(
    dateString,
    latitude,
    longitude,
    isSunrise = true
  ) {
    if (!dateString || latitude === undefined || longitude === undefined) {
      console.error("Missing data for solar calculation:", {
        dateString,
        latitude,
        longitude,
      });
      return "N/A";
    }

    // 1. Create the date object correctly for the target day
    // The dateString is expected in 'YYYY-MM-DD' format (e.g., "2025-12-25").
    // Create it as local noon for reliability, then adjust.
    const date = new Date(dateString + "T12:00:00");
    const year = date.getFullYear();
    const month = date.getMonth(); // 0-indexed
    const day = date.getDate();

    // 2. Convert latitude/longitude to numbers and radians
    const latRad = (parseFloat(latitude) * Math.PI) / 180;
    const lon = parseFloat(longitude);

    // 3. Calculate the day of the year (1-365/366)
    const start = new Date(year, 0, 0);
    const diff = date - start;
    const oneDay = 1000 * 60 * 60 * 24;
    const dayOfYear = Math.floor(diff / oneDay);

    // 4. Solar declination calculation (simplified)
    const declination =
      0.4093 * Math.sin((2 * Math.PI * (dayOfYear - 81)) / 368);

    // 5. Hour angle from the zenith
    const hourAngle = Math.acos(-Math.tan(latRad) * Math.tan(declination));

    // 6. Calculate solar time in hours (UTC-based)
    let solarTimeHours;
    if (isSunrise) {
      solarTimeHours = 12 - (hourAngle * 180) / Math.PI / 15;
    } else {
      solarTimeHours = 12 + (hourAngle * 180) / Math.PI / 15;
    }

    // 7. CORRECT FOR LONGITUDE (ESSENTIAL STEP)
    // Adjust from solar time to local mean time: add longitude correction
    // 360° longitude = 24 hours, so 1° = 4 minutes
    const longitudeCorrection = lon / 15; // Convert longitude to hours
    solarTimeHours += longitudeCorrection;

    // 8. Ensure the time is within 0-24 range and format
    solarTimeHours = solarTimeHours % 24;
    if (solarTimeHours < 0) solarTimeHours += 24;

    const hours = Math.floor(solarTimeHours);
    const minutes = Math.floor((solarTimeHours - hours) * 60);
    return `${String(hours).padStart(2, "0")}${String(minutes).padStart(2, "0")}`;
  }


// Replace with this:
$: if (formData.callSign && formData.dateUTC && selectedStationData) {
    // Calculate and update form data
    const sunrise = calculateSunrise();
    const sunset = calculateSunset();
    
    formData.sunrise = sunrise;
    formData.sunset = sunset;
    
    // ALSO update the display variables
    sunriseTime = sunrise !== "N/A" ? sunrise + " UTC" : "N/A";
    sunsetTime = sunset !== "N/A" ? sunset + " UTC" : "N/A";
    
    console.log("Sun times updated:", sunriseTime, sunsetTime);
}

// Also update when date changes
$: if (formData.dateUTC && selectedStationData) {
    const sunrise = calculateSunrise();
    const sunset = calculateSunset();
    
    formData.sunrise = sunrise;
    formData.sunset = sunset;
    
    sunriseTime = sunrise !== "N/A" ? sunrise + " UTC" : "N/A";
    sunsetTime = sunset !== "N/A" ? sunset + " UTC" : "N/A";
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
    console.log(`match is ${match}`);
    if (match) {
      console.log("in match");
      formData.frequency = match.khz ? match.khz.trim() : "";
      formData.city = match.city || "";
      formData.state = match.state || "";
      formData.country = match.country || "";
      formData.latitude = match.latitude ? String(match.latitude) : "";
      formData.longitude = match.longitude ? String(match.longitude) : "";
      formData.distance = match.distance ? String(match.distance) : "";
      formData.bearing = match.bearing ? String(match.bearing) : "";

      selectedStationData = match;

      const sunrise = calculateSunrise();
        const sunset = calculateSunset();
        formData.sunrise = sunrise;
        formData.sunset = sunset;
        
        // Update display variables
        sunriseTime = sunrise !== "N/A" ? sunrise + " UTC" : "N/A";
        sunsetTime = sunset !== "N/A" ? sunset + " UTC" : "N/A";

      if (match.khz) {
        const freq = parseFloat(match.khz.trim());
        if (!isNaN(freq)) {
          // DON'T update selectedFrequency here - we want to preserve the current selection
          updateFrequencySelection(freq);
        }
      }

      console.log(`Found FCC station: ${match.station} on ${match.khz} kHz`);
      console.log(`Sunrise: ${sunriseTime}, Sunset: ${sunsetTime}`);
    } else {
      clearCallsignData();
    }
  }

  function updateFrequencySelection(freq) {
    console.log("Updating frequency selection to:", freq);
    selectedFrequency = freq;
    // Additional logic if needed to update the frequency selection in other components
  }

  function clearFrequencySelection() {
    console.log("Clearing frequency selection");
    selectedFrequency = null;
    // Additional logic if needed to clear the frequency selection in other components
  }

  let searchTimeout;

  function handleCallsignInput(event) {
    const value = event.target.value;
    formData.callSign = value; // Keep original case during typing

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
    const value = event.target.value;
    formData.frequency = value; // Store the value as entered

    // If the frequency field is not empty, update selectedFrequency
    if (value && value.trim() !== "") {
      const freq = parseFloat(value);
      if (!isNaN(freq)) {
        selectedFrequency = freq;
        updateFrequencyDisplay();
      }
    } else {
      // If the field is empty, clear the selection
      selectedFrequency = null;
    }

    // Clear callsign data when frequency is manually changed (to avoid conflicts)
    if (formData.callSign) {
      clearCallsignData();
    }
  }

  $: locationDisplay = {
    latitude: selectedStationData?.latitude?.toFixed(4) || "N/A",
    longitude: selectedStationData?.longitude?.toFixed(4) || "N/A",
    bearing: selectedStationData?.bearing
      ? Math.round(selectedStationData.bearing) + "°"
      : "N/A",
    distance: selectedStationData?.distance
      ? Math.round(selectedStationData.distance) + " km"
      : "N/A",
    sunrise: sunriseTime,
    sunset: sunsetTime,
  };

  function updateSunTimes() {
    if (selectedStationData && formData.dateUTC) {
      sunrise = calculateSunrise();
      const sunset = calculateSunset();
      return { sunrise, sunset };
    }
    return { sunrise: "N/A", sunset: "N/A" };
  }

  $: sunTimes = updateSunTimes();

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
        updateFrequencyDisplay();
      }}
    />

    <!-- Main Content Area - Right Side -->
    <div class="content-area">
      <!-- LOGGING LIST - Now above the form -->
      <LoggingList
        {formData}
        {selectedFrequency}
        w
        bind:this={loggingListRef}
        on:tableInitialized={(e) => {
          // Don't set the global table variable since it's managed in LoggingList
          tableInitialized = e.detail.tableInitialized;
        }}
        on:tableRef={(e) => {
          // Receive the table reference from LoggingList component
          table = e.detail.tableRef;
        }}
        on:editLogging={(e) => handleEdit(e.detail)}
        on:deleteLogging={(e) => handleDelete(e.detail.id)}
      />

      <!-- FORM CONTAINER - Now below the table -->
      <div class="form-container">
        <form on:submit={handleSubmit}>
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
                    on:click={toggleAutoUpdate}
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
                        stroke="#00d9ff"
                        stroke-width="2"
                        fill="#16213e"
                      />
                      <circle cx="12" cy="12" r="1.5" fill="#00d9ff" />
                      <line
                        x1="12"
                        y1="12"
                        x2="12"
                        y2="5"
                        stroke="#00d9ff"
                        stroke-width="2.5"
                        stroke-linecap="round"
                      />
                      <line
                        x1="12"
                        y1="12"
                        x2="16.5"
                        y2="12"
                        stroke="#00d9ff"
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
                <label for="dateUTC">Date (UTC)</label>
                <input
                  id="dateUTC"
                  type="date"
                  bind:value={formData.dateUTC}
                  on:change={updateDateTimeFields}
                  required
                  class:field-valid={formData.dateUTC}
                  class:field-empty={!formData.dateUTC}
                />
              </div>

              <div class="input-group compact time-group">
                <label for="timeUTC">Time (UTC)</label>
                <input
                  id="timeUTC"
                  type="text"
                  bind:value={formData.timeUTC}
                  on:input={updateDateTimeFields}
                  required
                  pattern="([01][0-9]|2[0-3])[0-5][0-9]"
                  maxlength="4"
                  title="Enter time as HHMM (00-23 hours, 00-59 minutes)"
                  class:field-valid={isTimeValid && formData.timeUTC}
                  class:field-invalid={formData.timeUTC && !isTimeValid}
                  class:field-empty={!formData.timeUTC}
                />
              </div>

              <div class="input-group compact freq-group">
                <label for="frequency">Freq (kHz)</label>
                <input
                  id="frequency"
                  type="number"
                  step="1"
                  value={formData.frequency}
                  on:blur={handleFrequencyInput}
                  on:wheel={(e) => e.preventDefault()}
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
                  on:blur={handleCallsignInput}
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
                />
              </div>

              <div class="input-group compact state-group">
                <label for="state">State/Prov</label>
                <div class="state-input-container">
                  <input
                    id="state"
                    type="text"
                    bind:value={formData.state}
                    on:input={handleStateInput}
                    on:keydown={handleStateKeydown}
                    maxlength="2"
                    style="text-transform: uppercase;"
                    class:field-valid={stateValid && formData.state}
                    class:field-invalid={formData.state && !stateValid}
                    class:field-empty={!formData.state}
                  />
                  <select
                    on:change={handleStateSelect}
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
                <input
                  id="country"
                  type="text"
                  bind:value={formData.country}
                  maxlength="50"
                  class:field-valid={formData.country}
                  class:field-empty={!formData.country}
                />
              </div>

              <!-- Add location information display here -->
              <div class="location-info">
                <div class="location-row">
                  <div class="location-pair">
                    <span class="location-label">Latitude: </span>
                    <span class="location-value location-number"
                      >{selectedStationData?.latitude?.toFixed(4) ||
                        "N/A"}</span
                    >
                    <span> </span>
                  </div>
                  <div class="location-pair">
                    <span class="location-label"> Longitude: </span>
                    <span class="location-value location-number"
                      >{selectedStationData?.longitude?.toFixed(4) ||
                        "N/A"}</span
                    >
                  </div>
                </div>
                <div class="location-row">
                  <div class="location-pair">
                    <span class="location-label">Distance: </span>
                    <span class="location-value location-number"
                      >{selectedStationData?.distance
                        ? Math.round(selectedStationData.distance) + " km"
                        : "N/A"}</span
                    >
                    <span> </span>
                  </div>
                  <div class="location-pair">
                    <span class="location-label">Bearing: </span>
                    <span class="location-value location-number"
                      >{selectedStationData?.bearing
                        ? Math.round(selectedStationData.bearing) + "°"
                        : "N/A"}</span
                    >
                  </div>
                </div>
                <div class="location-row">
                  <div class="location-pair">
                    <span class="location-label">Sunrise: </span>
                    <span class="location-value location-number"
                      >{sunriseTime}</span
                    >
                    <span> </span>
                  </div>
                  <div class="location-pair">
                    <span class="location-label">Sunset: </span>
                    <span class="location-value location-number"
                      >{sunsetTime}</span
                    >
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Second Line: Notes Only -->
          <div class="form-section">
            <div class="form-row">
              <div class="input-group notes-full-width">
                <label for="notes">Notes</label>
                <textarea
                  id="notes"
                  bind:value={formData.notes}
                  rows="2"
                  maxlength="500"
                  class:field-valid={formData.notes}
                  class:field-empty={!formData.notes}
                />
                <div class="char-count">{formData.notes.length}/500</div>
              </div>
            </div>
          </div>

          <div class="button-group">
            {#if formData.id}
              <button type="submit" class="update-btn" disabled={loading}>
                {#if loading}Updating...{:else}Update Logging{/if}
              </button>
              <button
                type="button"
                on:click={resetForm}
                class="cancel-btn"
                disabled={loading}
              >
                Cancel
              </button>
            {:else}
              <button type="submit" disabled={loading}>
                {#if loading}Adding...{:else}Add Logging{/if}
              </button>
              <button
                type="button"
                on:click={handleClearForm}
                class="clear-btn"
                disabled={loading}
              >
                Clear
              </button>
            {/if}
          </div>
        </form>
      </div>

      <!-- FCC LIST CONTAINER - Below the form -->
      <FCCList
        {selectedFrequency}
        {fccList}
        on:logStation={(e) => handleLogStation(e.detail)}
      />
    </div>
  </div>
</div>

{#if showSettings}
  <div
    class="settings-overlay"
    on:click={() => (showSettings = false)}
    on:keydown={(e) => e.key === "Escape" && (showSettings = false)}
  >
    <div
      class="settings-dialog-container"
      on:click={(e) => e.stopPropagation()}
      on:keydown={(e) => {
        if (e.key === "Escape") {
          e.stopPropagation();
          showSettings = false;
        }
      }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="settings-dialog-title"
    >
      <SettingsDialog
        onCloseSettings={() => (showSettings = false)}
        on:closeSettings={() => (showSettings = false)}
      />
    </div>
  </div>
{/if}

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  :global(body) {
    background: #1a1a2e;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Roboto",
      sans-serif;
    line-height: 1;
    color: #eee;
    min-width: 1120px;
    overflow-x: auto;
  }

  .app {
    padding: 10px;
    min-height: 100vh;
    max-width: 1500px;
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
    background: #da190b;
  }

  .close-btn {
    font-size: 1.2rem;
    font-weight: bold;
  }

  .form-container {
    background: #16213e;
    padding: 4px;
    padding-bottom: 0px;
    border-radius: 10px;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid #00d9ff;
    flex: 0 0 auto;
    min-width: 0;
    height: 230px;
    min-height: 230px;
    max-height: 230px;
    overflow: hidden;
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

  .input-group.compact input,
  .input-group.compact select {
    padding: 6px 8px;
    font-size: 0.9rem;
    height: 34px;
  }

  .input-group.notes-full-width {
    width: 100%;
    min-width: 200px;
    flex: 1 1 auto;
  }

  .input-group.notes-full-width textarea {
    height: 50px;
    font-size: 0.9rem;
    padding: 6px;
    resize: vertical;
    min-height: 50px;
    max-height: 50px;
  }

  /* Clock button styles */
  .date-time-group {
    position: relative;
    margin-left: 40px;
    width: 110px;
  }

  .clock-container {
    position: absolute;
    left: -40px;
    top: 17px;
  }

  .clock-button {
    width: 34px;
    height: 34px;
    border: 2px solid #00d9ff;
    border-radius: 50%;
    background: #16213e;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s;
    padding: 0;
    position: relative;
  }

  .clock-button:hover {
    background: #1a2540;
    transform: scale(1.1);
  }

  .clock-enabled {
    border-color: #00d9ff;
    background: #0f3460;
  }

  .clock-disabled {
    border-color: #ff4444;
  }

  .clock-face {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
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
    width: 70px;
  }

  .freq-group {
    margin-left: 40px;
    width: 70px;
  }

  .callsign-group {
    margin-left: 40px;
    width: 90px;
  }

  .city-group {
    margin-left: 40px;
    width: 110px;
  }

  .state-group {
    margin-left: 40px;
    width: 70px;
  }

  .country-group {
    margin-left: 40px;
    width: 110px;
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
    background: #0f3460;
    border: none;
    border-left: 1px solid #1a1a2e;
    color: #eee;
    cursor: pointer;
    font-size: 0.8rem;
    padding: 0 4px;
    max-height: 30px;
    overflow: hidden;
  }

  .state-dropdown:hover {
    background: #1a2540;
  }

  label {
    margin-bottom: 4px;
    font-weight: 300;
    color: #00d9ff;
    font-size: 0.9rem;
  }

  .form-row {
    display: grid;
    gap: 8px;
    margin-bottom: 8px;
  }

  .form-row.compact-line {
    grid-template-columns: 110px 70px 70px 90px 110px 70px 110px 1fr;
    gap: 10px;
    margin-bottom: 10px;
    align-items: end;
  }

  input,
  select,
  textarea {
    border: 1px solid #0f3460;
    border-radius: 4px;
    background: #0f3460;
    color: #eee;
    font-size: 14px;
    transition: all 0.3s;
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

  /* Blue border for empty fields (same color as labels) */
  .field-empty {
    border-color: #00d9ff !important;
  }

  /* Green border for valid fields with content */
  .field-valid {
    border-color: #4caf50 !important;
  }

  /* Red border for invalid fields */
  .field-invalid {
    border-color: #f44336 !important;
  }

  input:focus,
  select:focus,
  textarea:focus {
    outline: none;
    border-color: #00d9ff;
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
    color: #a0a0a0;
    margin-top: 2px;
  }

  .button-group {
    display: flex;
    gap: 6px;
    flex-wrap: wrap;
    margin-top: 8px;
    margin-bottom: 0;
    padding-top: 5px;
  }

  button {
    padding: 5px 13px;
    border: none;
    border-radius: 4px;
    background: #00d9ff;
    color: #1a1a2e;
    font-weight: bold;
    cursor: pointer;
    transition: all 0.3s;
    font-size: 14px;
  }

  button:hover:not(:disabled) {
    background: #00b8d4;
    transform: translateY(-1px);
  }

  button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    transform: none;
  }

  .update-btn {
    background: #4caf50;
  }

  .update-btn:hover:not(:disabled) {
    background: #45a049;
  }

  .cancel-btn {
    background: #f44336;
  }

  .cancel-btn:hover:not(:disabled) {
    background: #da190b;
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
    background: #0f3460 !important;
    color: #00d9ff;
    border: none;
    font-weight: 600;
    padding: 0 !important;
  }

  :global(.tabulator-col) {
    border-right: 1px solid #1a1a2e;
    background: #0f3460 !important;
    padding: 0 !important;
  }

  :global(.tabulator-row) {
    background: #16213e;
    color: #eee;
    border-bottom: 1px solid #0f3460;
    padding: 0 !important;
    height: 25px !important;
  }

  :global(.tabulator-row:hover) {
    background: #1f2d4a !important;
  }

  :global(.tabulator-row.tabulator-row-even) {
    background: #1a2540;
  }

  :global(.tabulator-cell) {
    border-right: 1px solid #0f3460;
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
    background: #f44336;
    color: white;
  }

  :global(.delete-btn:hover) {
    background: #da190b;
  }

  /* Remove extra padding from action column cells */
  :global(.tabulator-cell[title="Actions"]) {
    padding: 2px 4px !important;
  }

  /* Field sizing */
  #dateUTC {
    width: 110px;
  }

  #timeUTC {
    width: 70px;
  }

  #frequency {
    width: 70px;
  }

  #callSign {
    width: 90px;
  }

  #city {
    width: 110;
  }

  #state {
    width: 100%;
  }

  #country {
    width: 110px;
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

    .form-row.compact-line {
      grid-template-columns: 1fr;
      gap: 10px;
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

    :global(.tabulator) {
      font-size: 12px;
    }

    #dateUTC,
    #timeUTC,
    #frequency,
    #callSign,
    #city,
    #state,
    #country {
      width: 100%;
    }
  }

  /* Location information styles */
  .location-info {
    margin-left: 40px;
    padding: 8px;
    background: #0f3460;
    border-radius: 4px;
    border: 1px solid #00d9ff;
    font-size: 0.8rem;
    min-width: 300px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .location-row {
    display: flex;
    justify-content: space-between;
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

  .location-label {
    color: #00d9ff;
    font-weight: 300;
    font-size: 0.7rem;
    white-space: nowrap;
    text-align: left;
    min-width: 60px;
  }

  .location-value {
    color: #eee;
    font-weight: 400;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .location-number {
    text-align: right;
    min-width: 70px;
  }

  /* Log button styles */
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

  /* Adjust form layout to accommodate location info */
  .form-row.compact-line {
    grid-template-columns: 110px 70px 70px 90px 110px 70px 110px 1fr;
    gap: 10px;
    margin-bottom: 10px;
    align-items: end;
  }

  /* Ensure the location info stays aligned */
  .country-group {
    margin-left: 40px;
    width: 110px;
  }

  .clear-btn {
    background: #f44336 !important;
    color: white !important;
  }

  .clear-btn:hover:not(:disabled) {
    background: #da190b !important;
    transform: translateY(-1px);
  }

  .form-container {
    height: 100px;
  }

  /* Settings dialog styles */
  .settings-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0, 0, 0, 0.7);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
  }

  .settings-dialog-container {
    background: #16213e;
    border: 2px solid #00d9ff;
    border-radius: 10px;
    padding: 20px;
    min-width: 400px;
    max-width: 600px;
    max-height: 80vh;
    overflow-y: auto;
  }
</style>
