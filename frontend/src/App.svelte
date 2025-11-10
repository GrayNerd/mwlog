<script>
  import { onMount, tick } from "svelte";
  import {
    GetAllLoggings,
    AddLogging,
    UpdateLogging,
    DeleteLogging,
    GetCurrentDateTime,
    GetCurrentFrequency,
    SetFrequency,
    FindClosestMWFrequency,
    GetRigStatus,
    GetRigAddress,
    SetRigAddress,
    TestRigConnection,
    GetMode,
    SendCustomCommand,
    AttemptReconnection,
    LoadFCCList,
    GetFCCDataPath,
  } from "../wailsjs/go/main/App";

  import { TabulatorFull as Tabulator } from "tabulator-tables";
  // import { Dialog, DialogDescription, DialogTitle } from "../lib/dialog";

  let table;
  let loading = false;
  let error = null;
  let tableInitialized = false;
  let autoUpdateEnabled = true;
  let updateInterval;
  let freqTable;
  let selectedFrequency = null;
  let fccTable;
  let fccList = []; // Store FCC data
  let fccTableInitialized = false;

  // Hamlib integration state
  let currentRadioFrequency = 0;
  let closestMWFrequency = 0;
  let isRigConnected = false;
  let rigStatusMessage = "Disconnected";
  let rigAddress = "localhost:4532";
  let radioMode = "";
  let frequencyPollInterval;
  let reconnectionAttempts = 0;
  const MAX_RECONNECTION_ATTEMPTS = 5;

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

  // Get states and provinces from stateToCountry keys
  const statesAndProvinces = Object.keys(stateToCountry);

  // North American MW frequencies (530-1700 kHz in 10 kHz steps)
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
  let allLoggings = []; // Store all loggings for filtering
  let filteredLoggings = []; // Store filtered loggings for display

  let sunriseTime = "N/A";
  let sunsetTime = "N/A";
  let connectionEnabled = true;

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

  // Filter loggings when callsign or frequency changes
  $: {
    if (formData.callSign && formData.callSign.trim() !== "") {
      // When callsign is entered, filter by callsign
      const callSignUpper = formData.callSign.toUpperCase().trim();
      filteredLoggings = allLoggings.filter(
        (log) => log.callSign.toUpperCase() === callSignUpper
      );

      // Search FCC list when callsign is entered
      handleCallsignSearch();
    } else if (formData.frequency && formData.frequency.trim() !== "") {
      // When frequency is entered but callsign is blank, filter by frequency
      const freq = parseFloat(formData.frequency);
      if (!isNaN(freq)) {
        filteredLoggings = allLoggings.filter(
          (log) => parseFloat(log.frequency) === freq
        );
      } else {
        // Invalid frequency, show all
        filteredLoggings = [...allLoggings].sort((a, b) => {
          const dateCompare = b.dateHeard.localeCompare(a.dateHeard);
          if (dateCompare !== 0) return dateCompare;
          return b.timeHeard.localeCompare(a.timeHeard);
        });
      }
    } else {
      // When no callsign and no frequency, show all stations (most recent first)
      filteredLoggings = [...allLoggings].sort((a, b) => {
        const dateCompare = b.dateHeard.localeCompare(a.dateHeard);
        if (dateCompare !== 0) return dateCompare;
        return b.timeHeard.localeCompare(a.timeHeard);
      });
    }

    // Update table if it exists - but don't override with empty state if we have real data
    if (table && tableInitialized && filteredLoggings.length > 0) {
      table.setData(filteredLoggings);
      enableActionsColumn(); // Always enable actions when we have real data
    } else if (table && tableInitialized && filteredLoggings.length === 0) {
      // Only show empty state if we truly have no data
      showEmptyTableState();
    }
  }

  // Add this with your other variable declarations
  let frequencyInputTimeout;

  // Simple reactive statement to update FCC table when frequency changes
  $: if (selectedFrequency !== null && fccTable && fccTableInitialized) {
    updateFCCListForFrequency(selectedFrequency);
    updateFrequencyDisplay(); // Add this line
  }

  function updateFCCListForFrequency(frequency) {
    if (!fccTable || !fccTableInitialized) {
      console.log(
        "FCC table not ready yet, skipping update for frequency:",
        frequency
      );
      return;
    }

    // Ensure we have FCC data loaded
    if (!fccList || fccList.length === 0) {
      fccTable.setData([
        {
          station: "No FCC data available",
          khz: "",
          city: "",
          state: "",
          country: "",
          dayPower: "",
          nightPower: "",
          distance: "",
          bearing: "",
          status: "Import FCC data first",
        },
      ]);
      return;
    }

    const filteredFCC = fccList.filter((station) => {
      if (!station.khz) return false;
      // Parse the frequency string (remove leading spaces and convert to number)
      const stationFreq = parseFloat(station.khz.trim());
      return !isNaN(stationFreq) && stationFreq === frequency;
    });

    fccTable.setData(filteredFCC);

    if (filteredFCC.length === 0) {
      fccTable.setData([
        {
          station: "No FCC stations found",
          khz: frequency.toString(),
          city: "",
          state: "",
          country: "",
          dayPower: "",
          nightPower: "",
          distance: "",
          bearing: "",
          status: "No stations on this frequency",
        },
      ]);
    }

    // Update the frequency display in the FCC table header
    updateFrequencyDisplay();
  }

  // Update the frequency display in the FCC table header
  function updateFrequencyDisplay() {
    const frequencyDisplayElement = document.querySelector(
      ".fcc-container .frequency-display"
    );
    const tableInfoElement = document.querySelector(
      ".fcc-container .table-info"
    );

    if (frequencyDisplayElement) {
      frequencyDisplayElement.textContent = selectedFrequency
        ? selectedFrequency + " kHz"
        : "Select a frequency";
    }

    if (tableInfoElement) {
      if (selectedFrequency) {
        tableInfoElement.textContent = "";
      } else {
        tableInfoElement.textContent =
          "Click a frequency in the left panel to see FCC stations";
      }
    }
  }

  // Validate frequency
  function validateFrequency() {
    if (!formData.frequency) return false;
    const freq = parseFloat(formData.frequency);
    return !isNaN(freq) && freq >= 530 && freq <= 1700;
  }

  // Validate state
  function validateState() {
    if (!formData.state) return false;
    const stateUpper = formData.state.toUpperCase().trim();
    return statesAndProvinces.includes(stateUpper);
  }

  // Toggle auto-update clock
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

  // Handle state input - auto-fill country
  function handleStateInput(event) {
    const value = event.target.value.toUpperCase();
    formData.state = value;
    stateValid = validateState();

    if (stateValid && stateToCountry[value]) {
      formData.country = stateToCountry[value];
    }
  }

  // Handle state selection from dropdown - auto-fill country
  function handleStateSelect(event) {
    const value = event.target.value;
    formData.state = value;
    stateValid = true;

    if (value && stateToCountry[value]) {
      formData.country = stateToCountry[value];
    }

    setTimeout(() => {
      document.getElementById("notes").focus();
    }, 10);
  }

  function handleFrequencyInput(event) {
    const value = event.target.value;
    console.log("Frequency input:", value);

    if (value === "" || (value >= 530 && value <= 1700)) {
      formData.frequency = value;

      if (value && value.trim() !== "") {
        const freq = parseFloat(value);
        if (!isNaN(freq)) {
          // Clear previous timeout
          if (frequencyInputTimeout) {
            clearTimeout(frequencyInputTimeout);
          }

          // Set new timeout to avoid excessive updates during typing
          frequencyInputTimeout = setTimeout(() => {
            console.log("Setting frequency from input:", freq);

            // Clear callsign if changing frequency manually
            if (formData.callSign) {
              clearCallsignData();
            }

            selectedFrequency = freq;
            updateFrequencySelection(freq);

            // Update FCC table AND header
            if (fccTable && fccTableInitialized) {
              updateFCCListForFrequency(freq);
              updateFrequencyDisplay(); // Add this line
            }
          }, 800); // Increased delay to avoid conflicts
        }
      } else {
        // Clear selection when frequency is empty
        selectedFrequency = null;
        clearFrequencySelection();
        // Reset FCC table AND header
        if (fccTable && fccTableInitialized) {
          fccTable.setData([
            {
              station: "Select a frequency",
              khz: "",
              city: "",
              state: "",
              country: "",
              dayPower: "",
              nightPower: "",
              distance: "",
              bearing: "",
              status: "Click a frequency to see stations",
            },
          ]);
          updateFrequencyDisplay(); // Ensure header is updated
        }
      }
    }
  }

  // Handle tab key on state field to skip to notes
  function handleStateKeydown(event) {
    if (event.key === "Tab") {
      event.preventDefault();
      document.getElementById("notes").focus();
    }
  }

  function clearCallsignData() {
    console.log("Clearing callsign data");

    // Store the values we want to keep
    const keepDateUTC = formData.dateUTC;
    const keepTimeUTC = formData.timeUTC;
    const keepFrequency = formData.frequency;

    // Clear all form fields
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

    // Restore the values we want to keep
    formData.dateUTC = keepDateUTC;
    formData.timeUTC = keepTimeUTC;
    formData.frequency = keepFrequency;

    // Also update the heard fields to match UTC
    formData.dateHeard = keepDateUTC;
    formData.timeHeard = keepTimeUTC;

    selectedStationData = null;
    stateValid = true;

    // Reset sunrise/sunset display
    sunriseTime = "N/A";
    sunsetTime = "N/A";

    console.log(
      "✅ Callsign and related data cleared - kept date, time, and frequency"
    );
  }

  // Clear frequency selection highlighting
  function clearFrequencySelection() {
    if (freqTable) {
      const rows = freqTable.getRows();
      rows.forEach((row) => {
        row.getElement().classList.remove("frequency-selected");
      });
    }
    // Also update the FCC header when clearing selection
    updateFrequencyDisplay();
  }

  // Hamlib integration functions with auto-reconnection
  async function readRadioFrequency() {
    if (!connectionEnabled) return;

    try {
      const freq = await GetCurrentFrequency();
      currentRadioFrequency = Math.round(freq);
      await findClosestFrequency();

      try {
        radioMode = await GetMode();
      } catch (modeErr) {
        radioMode = "Unknown";
      }

      if (!isRigConnected) {
        console.log("✅ Radio reconnected successfully");
        reconnectionAttempts = 0;
      }
      isRigConnected = true;
      rigStatusMessage = `Connected ${currentRadioFrequency} kHz`;
    } catch (error) {
      console.error("Failed to read radio frequency:", error);
      handleRadioDisconnection(error);
    }
  }

  async function findClosestFrequency() {
    try {
      const freq = await FindClosestMWFrequency();
      closestMWFrequency = freq;

      if (freqTable) {
        const rows = freqTable.getRows();
        rows.forEach((row) => {
          const rowFreq = row.getData().frequency;
          if (rowFreq === closestMWFrequency) {
            row.getElement().classList.add("frequency-selected");
            selectedFrequency = rowFreq;
          } else {
            row.getElement().classList.remove("frequency-selected");
          }
        });
      }
    } catch (error) {
      console.error("Failed to find closest frequency:", error);
    }
  }

  async function setRadioFrequency(freq) {
    try {
      await SetFrequency(freq);
      await readRadioFrequency();
    } catch (error) {
      console.error("Failed to set frequency:", error);
      handleRadioDisconnection(error);
    }
  }

  function handleRadioDisconnection(error) {
    if (isRigConnected) {
      console.log("📻 Radio disconnected:", error.message);
      isRigConnected = false;
      rigStatusMessage = `Disconnected - ${error.message}`;
      radioMode = "";

      attemptReconnection();
    } else {
      rigStatusMessage = `Disconnected - ${error.message}`;
    }
  }

  async function attemptReconnection() {
    if (reconnectionAttempts >= MAX_RECONNECTION_ATTEMPTS) {
      console.log("Max reconnection attempts reached, giving up");
      rigStatusMessage = "Disconnected - Max reconnection attempts reached";
      return;
    }

    reconnectionAttempts++;
    console.log(
      `Attempting reconnection (${reconnectionAttempts}/${MAX_RECONNECTION_ATTEMPTS})...`
    );

    try {
      const reconnected = await AttemptReconnection();
      if (reconnected) {
        console.log("✅ Successfully reconnected to radio");
        isRigConnected = true;
        reconnectionAttempts = 0;
        await readRadioFrequency();
      } else {
        console.log(`❌ Reconnection attempt ${reconnectionAttempts} failed`);
        const backoffTime = Math.min(
          1000 * Math.pow(2, reconnectionAttempts),
          30000
        );
        setTimeout(attemptReconnection, backoffTime);
      }
    } catch (err) {
      console.log(
        `❌ Reconnection attempt ${reconnectionAttempts} failed:`,
        err
      );
      const backoffTime = Math.min(
        1000 * Math.pow(2, reconnectionAttempts),
        30000
      );
      setTimeout(attemptReconnection, backoffTime);
    }
  }

  function toggleRigConnection() {
    connectionEnabled = !connectionEnabled;

    if (!connectionEnabled) {
      // Manually disconnect
      isRigConnected = false;
      rigStatusMessage = "Not Connected";

      // Stop polling
      if (frequencyPollInterval) {
        clearInterval(frequencyPollInterval);
        frequencyPollInterval = null;
      }

      // Stop reconnection attempts
      reconnectionAttempts = 0; // Reset to 0 so no message shows

      console.log("📻 Manual disconnect - connection disabled");
    } else {
      // Re-enable connection
      reconnectionAttempts = 0;
      rigStatusMessage = "Connecting...";

      // Restart polling and connection attempts
      startFrequencyPolling();
      attemptReconnection();

      console.log("📻 Manual connect - connection enabled");
    }
  }

  // Modify the existing checkRigStatus function to respect the connectionEnabled flag
  async function checkRigStatus() {
    if (!connectionEnabled) {
      isRigConnected = false;
      rigStatusMessage = "Not Connected";
      return;
    }

    try {
      const status = await GetRigStatus();
      const address = await GetRigAddress();
      rigAddress = address;

      if (status) {
        isRigConnected = true;
        reconnectionAttempts = 0;
        await readRadioFrequency();
      } else {
        isRigConnected = false;
        rigStatusMessage = "Disconnected - rigctld not available";
        attemptReconnection();
      }
    } catch (error) {
      console.error("Failed to check rig status:", error);
      isRigConnected = false;
      rigStatusMessage = "Disconnected - rigctld not available";
      attemptReconnection();
    }
  }

  async function updateRigAddress() {
    try {
      await SetRigAddress(rigAddress);
      reconnectionAttempts = 0;
      await checkRigStatus();
      error = null;
    } catch (err) {
      error = "Failed to connect to rigctld: " + err.message;
      console.error("Failed to update rig address:", err);
      handleRadioDisconnection(err);
    }
  }

  async function testRigConnection() {
    try {
      const connected = await TestRigConnection();
      if (connected) {
        reconnectionAttempts = 0;
        await checkRigStatus();
        error = null;
      } else {
        error = "Failed to connect to rigctld";
        handleRadioDisconnection(new Error("Test connection failed"));
      }
    } catch (err) {
      error = "Failed to connect to rigctld: " + err.message;
      handleRadioDisconnection(err);
    }
  }

  async function manualReconnect() {
    console.log("Manual reconnection requested");
    reconnectionAttempts = 0;
    await attemptReconnection();
  }

  function startFrequencyPolling() {
    if (frequencyPollInterval) {
      clearInterval(frequencyPollInterval);
    }

    frequencyPollInterval = setInterval(async () => {
      if (isRigConnected && connectionEnabled) {
        await readRadioFrequency();
      } else if (connectionEnabled && reconnectionAttempts === 0) {
        attemptReconnection();
      }
    }, 2000);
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

  async function loadFCCData() {
    try {
      console.log("Loading FCC data...");

      // Call the backend to load FCC data from JSON file
      fccList = await LoadFCCList();
      console.log("FCC data loaded:", fccList.length, "stations");

      // Get the FCC data file path for informational purposes
      try {
        const fccDataPath = await GetFCCDataPath();
        console.log("FCC data path:", fccDataPath);
      } catch (pathErr) {
        console.log("Could not get FCC data path:", pathErr);
      }

      // Update FCC table with the loaded data
      if (fccTable && fccTableInitialized) {
        if (fccList.length > 0) {
          // If we have a frequency selected, filter for that frequency
          if (selectedFrequency !== null) {
            updateFCCListForFrequency(selectedFrequency);
          } else {
            // Otherwise show all stations with a message
            fccTable.setData([
              {
                station: "Select a frequency",
                khz: "",
                city: "",
                state: "",
                country: "",
                dayPower: "",
                nightPower: "",
                distance: "",
                bearing: "",
                status: "Click a frequency to see stations",
              },
            ]);
          }
        } else {
          // No FCC data available
          fccTable.setData([
            {
              station: "No FCC data available",
              khz: "",
              city: "",
              state: "",
              country: "",
              dayPower: "",
              nightPower: "",
              distance: "",
              bearing: "",
              status: "Import FCC data from File menu",
            },
          ]);
        }
      }
    } catch (err) {
      console.error("Error loading FCC data:", err);
      error = "Failed to load FCC data: " + err.message;

      // Initialize FCC table with error message
      if (fccTable && fccTableInitialized) {
        fccTable.setData([
          {
            station: "Error loading FCC data",
            khz: "",
            city: "",
            state: "",
            country: "",
            dayPower: "",
            nightPower: "",
            distance: "",
            bearing: "",
            status: "Check console for details",
          },
        ]);
      }
    }
  }

  onMount(async () => {
    await tick();

    const backendConnected = await testBackendConnection();

    if (!backendConnected) {
      error =
        "Backend connection failed. Please make sure the application is properly running.";
      return;
    }

    console.log("🚀 Starting application initialization...");

    // Initialize tables first
    await initTable();
    await initFrequencyTable();
    await initFCCTable();

    // Load other data after a short delay to let tables initialize
    setTimeout(async () => {
      // Only load current date/time if auto-update is enabled
      if (autoUpdateEnabled) {
        await loadCurrentDateTime();
      }
      await checkRigStatus();
      await loadFCCData();

      // Initialize frequency display
      updateFrequencyDisplay();
    }, 500);

    // ... rest of the onMount function remains the same
  });

  async function loadCurrentDateTime() {
    // Only update date/time if auto-update is enabled OR if we're manually calling it (like on form reset)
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

      // Only update with fallback if auto-update is enabled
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
    const callSign = formData.callSign.toUpperCase().trim();
    if (!callSign) {
      throw new Error("Call sign is required");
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

  async function initFrequencyTable() {
    try {
      await tick();

      const freqElement = document.getElementById("frequency-list");
      if (!freqElement) {
        throw new Error(
          "Frequency list element #frequency-list not found in DOM"
        );
      }

      console.log("Initializing frequency table...");

      const freqData = mwFrequencies.map((freq) => ({
        frequency: freq,
        display: `${freq}`,
      }));

      freqTable = new Tabulator("#frequency-list", {
        data: freqData,
        layout: "fitColumns",
        responsiveLayout: "hide",
        rowHeight: 24,
        height: "100%",
        headerVisible: false,
        columns: [
          {
            title: "",
            field: "display",
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
            vertAlign: "middle", // Add vertical alignment
            headerSort: false,
            formatter: function (cell) {
              const freq = cell.getData().frequency;
              const isSelected = selectedFrequency === freq;
              return `<div class="frequency-cell ${isSelected ? "frequency-selected" : ""}" style="display: flex; align-items: center; justify-content: center; width: 100%; height: 100%;">${cell.getValue()}</div>`;
            },
          },
        ],
      });

      freqTable.on("rowClick", function (e, row) {
        console.log("Frequency table row clicked:", row.getData());
        const freq = row.getData().frequency;
        handleFrequencySelect(freq, row);
      });

      console.log("Frequency table initialized successfully");
    } catch (err) {
      console.error("Error initializing frequency table:", err);
    }
  }

  // Handle frequency selection from frequency list
  function handleFrequencySelect(freq, row) {
    console.log("Frequency selected:", freq);

    // Clear callsign and related fields when frequency changes
    if (formData.callSign) {
      clearCallsignData();
    }

    // Update the form frequency field
    formData.frequency = freq.toString();

    // Update selected frequency and visual selection
    selectedFrequency = freq;
    updateFrequencySelection(freq);

    // Update FCC table AND header
    if (fccTable && fccTableInitialized) {
      updateFCCListForFrequency(freq);
      updateFrequencyDisplay(); // Add this line to update the header
    }

    // Only try to set radio frequency if connection is enabled AND connected
    if (isRigConnected && connectionEnabled) {
      setRadioFrequency(freq);
    } else if (!connectionEnabled) {
      // Connection is manually disabled - don't show error, just update the form
      console.log(
        "Frequency selected but radio connection is manually disabled"
      );
      // No error message for manual disconnection
    } else {
      // Connection is enabled but not connected - show error and attempt reconnection
      error = "Radio is disconnected - cannot set frequency";
      attemptReconnection();
    }

    setTimeout(() => {
      document.getElementById("callSign").focus();
    }, 10);
  }
  async function initTable() {
    try {
      console.log("Initializing main table...");

      await tick(); // Wait for DOM

      const tableElement = document.getElementById("logging-table");
      if (!tableElement) {
        console.error("Table element #logging-table not found in DOM");
        throw new Error("Table element #logging-table not found in DOM");
      }

      console.log("Table element found, initializing Tabulator...");

      // Create table with empty data first
      table = new Tabulator("#logging-table", {
        data: [], // Start with empty array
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
          },
          {
            title: "Time",
            field: "timeHeard",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Freq",
            field: "frequency",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Callsign",
            field: "callSign",
            width: 90,
            minWidth: 90,
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "City",
            field: "city",
            width: 120,
            minWidth: 120,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left",
          },
          {
            title: "State",
            field: "state",
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Country",
            field: "country",
            width: 120,
            minWidth: 120,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left",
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
          },
          {
            title: "Distance",
            field: "distance",
            width: 90,
            minWidth: 90,
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center",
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
              // Don't show action buttons for placeholder rows
              if (
                data.callSign === "No loggings found" ||
                data.callSign === "No loggings yet"
              ) {
                return '<div style="color: #666; font-style: italic;">N/A</div>';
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

              // Don't allow actions on placeholder rows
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
                e.stopImmediatePropagation(); // Prevent other handlers
                const id = parseInt(e.target.getAttribute("data-id"));
                handleDelete(id);
              } else if (
                e.target instanceof HTMLElement &&
                e.target.classList.contains("edit-btn")
              ) {
                e.stopImmediatePropagation(); // Prevent other handlers
                handleEdit(data);
              }
            },
          },
        ],
      });

      // Wait for table to be fully built before marking as initialized
      table.on("tableBuilt", function () {
        console.log("✅ Table built successfully");
        tableInitialized = true;

        // Force columns to render properly
        setTimeout(() => {
          table.redraw(true);
          resetTableColumns();
        }, 100);

        // Now load the data after table is fully built
        setTimeout(async () => {
          console.log("Loading data into table...");
          await refreshTable();
        }, 100);
      });
    } catch (err) {
      console.error("❌ Error initializing table:", err);
      error = "Error initializing table: " + (err.message || "Unknown error");
      tableInitialized = false;
    }
  }

  function resetTableColumns() {
    if (!table || !tableInitialized) return;

    try {
      console.log("🔄 Resetting table columns...");

      // Always enable the Actions column
      enableActionsColumn();

      // Redraw the table to ensure changes are visible
      setTimeout(() => {
        table.redraw(true);
      }, 50);
    } catch (err) {
      console.error("❌ Error resetting table columns:", err);
    }
  }

  async function initFCCTable() {
    try {
      await tick();

      const fccElement = document.getElementById("fcc-table");
      if (!fccElement) {
        throw new Error("FCC table element #fcc-table not found in DOM");
      }

      console.log("Initializing FCC table...");

      const initialData = [
        {
          station: "Loading FCC data...",
          khz: "",
          city: "",
          state: "",
          country: "",
          dayPower: "",
          nightPower: "",
          distance: "",
          bearing: "",
          latitude: 0,
          longitude: 0,
          status: "Please wait",
        },
      ];

      fccTable = new Tabulator("#fcc-table", {
        data: initialData,
        layout: "fitColumns", // Same as station table
        responsiveLayout: "hide", // Same as station table
        rowHeight: 35, // Same as station table
        height: "100%", // Same as station table
        columnDefaults: {
          resizable: false, // Same as station table - disable resizing
        },
        columns: [
          {
            title: "Station",
            field: "station",
            width: 90,
            minWidth: 90,
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center",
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
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Country",
            field: "country",
            width: 120,
            minWidth: 120,
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left",
          },
          {
            title: "Day Pwr",
            field: "dayPower",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Night Pwr",
            field: "nightPower",
            width: 80,
            minWidth: 80,
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center",
          },
          {
            title: "Latitude",
            field: "latitude",
            widthGrow: 1,
            minWidth: 50,
            headerHozAlign: "center",
            hozAlign: "center",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && !isNaN(value)) {
                return value.toFixed(4);
              }
              return value;
            },
          },
          {
            title: "Longitude",
            field: "longitude",
            widthGrow: 1,
            minWidth: 50,
            headerHozAlign: "center",
            hozAlign: "center",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && !isNaN(value)) {
                return value.toFixed(4);
              }
              return value;
            },
          },
          {
            title: "Distance",
            field: "distance",
            width: 90,
            minWidth: 90,
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center",
            formatter: function (cell) {
              const value = cell.getValue();
              if (value && value > 0) {
                return Math.round(value) + " km";
              }
              return value;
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
          {
            title: "Actions",
            field: "actions",
            width: 70,
            minWidth: 70,
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center",
            headerSort: false,
            formatter: function () {
              return '<button class="log-btn">Log</button>';
            },
            cellClick: function (e, cell) {
              // Ensure target is an HTMLElement before accessing classList
              const target = e.target;
              if (
                target instanceof HTMLElement &&
                target.classList.contains("log-btn")
              ) {
                const rowData = cell.getRow().getData();
                handleLogStation(rowData);
              }
            },
          },
        ],
      });

      fccTable.on("tableBuilt", function () {
        console.log("FCC table built successfully");
        fccTableInitialized = true;
        loadFCCDataAfterTableInit();
      });

      console.log("FCC table initialization started");
    } catch (err) {
      console.error("Error initializing FCC table:", err);
      fccTableInitialized = false;
    }
  }

  // In your loadFCCDataAfterTableInit function, update the error handling:
  async function loadFCCDataAfterTableInit() {
    try {
      console.log("Loading FCC data after table initialization...");

      // Call the backend to load FCC data from JSON file
      fccList = await LoadFCCList();
      console.log("FCC data loaded:", fccList.length, "stations");

      // Get the FCC data file path for informational purposes
      try {
        const fccDataPath = await GetFCCDataPath();
        console.log("FCC data path:", fccDataPath);
      } catch (pathErr) {
        console.log("Could not get FCC data path:", pathErr);
      }

      // Update FCC table with the loaded data
      if (fccTable && fccTableInitialized) {
        if (fccList.length > 0) {
          // If we have a frequency selected, filter for that frequency
          if (selectedFrequency !== null) {
            updateFCCListForFrequency(selectedFrequency);
          } else {
            // Otherwise show message to select frequency
            fccTable.setData([
              {
                station: "Select a frequency",
                khz: "",
                city: "",
                state: "",
                country: "",
                dayPower: "",
                nightPower: "",
                distance: "",
                bearing: "",
                status: "Click a frequency to see stations",
              },
            ]);
          }
        } else {
          // No FCC data available - update message to show correct filename
          fccTable.setData([
            {
              station: "No FCC data available",
              khz: "",
              city: "",
              state: "",
              country: "",
              dayPower: "",
              nightPower: "",
              distance: "",
              bearing: "",
              status: "Import FCC data or place FCCData.json in app directory",
            },
          ]);
        }
      }
    } catch (err) {
      console.error("Error loading FCC data:", err);
      error = "Failed to load FCC data: " + err.message;

      // Update FCC table with error message
      if (fccTable && fccTableInitialized) {
        fccTable.setData([
          {
            station: "Error loading FCC data",
            khz: "",
            city: "",
            state: "",
            country: "",
            dayPower: "",
            nightPower: "",
            distance: "",
            bearing: "",
            status: "Check console for details",
          },
        ]);
      }
    }
  }

  function handleEmptyTable() {
    if (!table || !tableInitialized) {
      console.warn("⚠️ Cannot handle empty table - table not initialized");
      return;
    }

    try {
      console.log("📭 Handling empty table state");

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
          notes: formData.callSign
            ? `No previous loggings for callsign: ${formData.callSign.toUpperCase()}`
            : "Add your first logging using the form below!",
        },
      ];

      table.setData(emptyData);

      // Make sure Actions column is visible and functional
      const actionsColumn = table.getColumn("actions");
      if (actionsColumn) {
        // Reset the column definition to show buttons
        actionsColumn.updateDefinition({
          formatter: () =>
            '<button class="edit-btn" disabled>Edit</button><button class="delete-btn" disabled>Delete</button>',
          cellClick: () => {}, // No action for disabled buttons
        });
      }

      console.log("✅ Empty table state applied with Actions column");
    } catch (err) {
      console.error("❌ Error handling empty table:", err);
    }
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

      // Set a special flag on the table to indicate it's in empty state
      table.emptyState = true;

      console.log("✅ Empty table state shown");
    } catch (err) {
      console.error("❌ Error showing empty table state:", err);
    }
  }

  function enableActionsColumn() {
    if (!table || !tableInitialized) return;

    try {
      console.log("🔧 Enabling Actions column...");

      const actionsColumn = table.getColumn("actions");
      if (actionsColumn) {
        // Update to the full functional formatter
        actionsColumn.updateDefinition({
          formatter: function (cell, formatterParams, onRendered) {
            const data = cell.getRow().getData();
            // Only show disabled for actual empty state rows
            if (
              data.callSign === "No loggings found" ||
              data.callSign === "No loggings yet"
            ) {
              return '<div style="color: #666; font-style: italic;">N/A</div>';
            }
            return '<button class="edit-btn">Edit</button><button class="delete-btn">Delete</button>';
          },
          cellClick: function (e, cell) {
            const row = cell.getRow();
            const data = row.getData();

            // Only allow actions on real data rows
            if (
              data.callSign === "No loggings found" ||
              data.callSign === "No loggings yet"
            ) {
              return;
            }

            if (e.target.classList?.contains("delete-btn")) {
              if (confirm("Delete this logging?")) {
                handleDelete(data.id);
              }
            } else if (e.target.classList?.contains("edit-btn")) {
              handleEdit(data);
            }
          },
        });

        // Remove the empty state flag
        table.emptyState = false;

        console.log("✅ Actions column enabled");
      }
    } catch (err) {
      console.error("❌ Error enabling Actions column:", err);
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

      // Reset form but preserve date/time if auto-update is disabled
      await resetFormAfterSubmit();

      // Force a complete refresh of the table
      await refreshTable();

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

    // Only update date/time if auto-update is enabled
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    } else {
      // If auto-update is disabled, keep the current date/time values
      // but reset all other fields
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
      await refreshTable();
    } catch (err) {
      error = "Error deleting logging: " + err.message;
    }
  }

  async function resetForm() {
    console.log("🔄 Resetting form completely...");

    // Only update date/time if auto-update is enabled
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    }

    formData.id = null; // Ensure this is always null when resetting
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
      "✅ Form completely reset" +
        (autoUpdateEnabled ? " with current UTC" : " (date/time preserved)")
    );
  }

  async function refreshTable() {
    try {
      console.log("🔄 Refreshing table data...");

      if (!tableInitialized) {
        console.warn("⚠️ Table not initialized yet, skipping refresh");
        return;
      }

      if (typeof GetAllLoggings !== "function") {
        console.error("❌ GetAllLoggings is not a function");
        throw new Error("GetAllLoggings is not available");
      }

      console.log("📡 Calling GetAllLoggings...");
      const data = await GetAllLoggings();
      console.log("📦 Data received:", data);

      if (!data) {
        console.warn("⚠️ GetAllLoggings returned null or undefined");
        allLoggings = [];
      } else if (!Array.isArray(data)) {
        console.warn("⚠️ GetAllLoggings returned non-array data:", typeof data);
        allLoggings = [];
      } else {
        allLoggings = data;
        console.log(`✅ Loaded ${allLoggings.length} loggings from database`);
      }

      // Re-apply the current filter with new data
      if (formData.callSign && formData.callSign.trim() !== "") {
        const callSignUpper = formData.callSign.toUpperCase().trim();
        filteredLoggings = allLoggings.filter(
          (log) => log.callSign.toUpperCase() === callSignUpper
        );
        console.log(
          `🔍 Filtered to ${filteredLoggings.length} loggings for callsign: ${callSignUpper}`
        );
      } else {
        filteredLoggings = [...allLoggings].sort((a, b) => {
          const dateCompare = b.dateHeard.localeCompare(a.dateHeard);
          if (dateCompare !== 0) return dateCompare;
          return b.timeHeard.localeCompare(a.timeHeard);
        });
        console.log(
          `👁️ Showing all ${filteredLoggings.length} loggings (no filter)`
        );
      }

      if (table && tableInitialized) {
        console.log("📊 Setting data to table...");

        // Clear the table first to ensure clean state
        table.clearData();

        // Set the new data
        table.setData(filteredLoggings);

        // Always reset columns to ensure Actions are enabled
        resetTableColumns();

        if (filteredLoggings.length === 0) {
          console.log("📭 No data found, showing empty state");
          // Use the improved empty table handler
          showEmptyTableState();
        } else {
          console.log(
            `✅ Table updated with ${filteredLoggings.length} records`
          );
          // Ensure Actions column is fully enabled for real data
          enableActionsColumn();
        }

        // Force a redraw to ensure everything renders correctly
        setTimeout(() => {
          table.redraw(true);
        }, 50);
      } else {
        console.warn("⚠️ Table not ready for data update");
      }
    } catch (err) {
      console.error("❌ Error refreshing table:", err);
      error = "Error refreshing table: " + (err.message || "Unknown error");

      // Try to show error in table but keep Actions enabled
      if (table && tableInitialized) {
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
        resetTableColumns();
      }
    }
  }

  function clearError() {
    error = null;
  }

  // Handle Log button click from FCC table
  function handleLogStation(stationData) {
    console.log("Logging station:", stationData);

    // First reset the form completely to exit edit mode
    resetFormToAddMode();

    // Then populate form fields with station data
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

    // Calculate sunrise/sunset times
    if (formData.dateUTC && stationData.latitude && stationData.longitude) {
      const sunrise = calculateSunrise();
      const sunset = calculateSunset();
      formData.sunrise = sunrise !== "N/A" ? sunrise : "";
      formData.sunset = sunset !== "N/A" ? sunset : "";
    }

    // Set selected station data for location display
    selectedStationData = stationData;

    // Scroll to form
    document
      .querySelector(".form-container")
      ?.scrollIntoView({ behavior: "smooth" });

    // Focus on notes field for quick entry (since other fields are populated)
    setTimeout(() => {
      document.getElementById("notes")?.focus();
    }, 100);

    console.log("✅ Form reset to add mode and populated with station data");
  }

  function resetFormToAddMode() {
    console.log("🔄 Resetting form to add mode...");

    // Clear the ID to exit edit mode
    formData.id = null;

    // Keep the current date/time (don't reset these)
    // formData.dateUTC and formData.timeUTC remain as they are

    // Clear other fields that will be populated by station data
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

    // Reset validation states
    stateValid = true;

    // Clear any selection states
    selectedFrequency = null;
    selectedStationData = null;
    clearFrequencySelection();

    // Reset sunrise/sunset display
    sunriseTime = "N/A";
    sunsetTime = "N/A";

    console.log("✅ Form reset to add mode");
  }

  // Add this variable with your other declarations
  let selectedStationData = null;

  function calculateSunrise() {
    console.log("=== SUNRISE CALCULATION ===");
    console.log("selectedStationData:", selectedStationData);
    console.log("formData.dateUTC:", formData.dateUTC);

    if (!selectedStationData) {
      console.log("❌ No selectedStationData");
      return "N/A";
    }
    if (!formData.dateUTC) {
      console.log("❌ No dateUTC");
      return "N/A";
    }
    if (!selectedStationData.latitude || !selectedStationData.longitude) {
      console.log("❌ Missing lat/lon:", {
        lat: selectedStationData.latitude,
        lon: selectedStationData.longitude,
      });
      return "N/A";
    }

    try {
      const date = new Date(formData.dateUTC + "T12:00:00Z");
      const lat = parseFloat(selectedStationData.latitude);
      const lon = parseFloat(selectedStationData.longitude);

      console.log("✅ Calculating with:", { date, lat, lon });

      const sunrise = calculateSolarTime(date, lat, lon, true);
      console.log("✅ Calculated sunrise:", sunrise);
      return sunrise;
    } catch (error) {
      console.error("❌ Error in calculateSunrise:", error);
      return "Error";
    }
  }

  function calculateSunset() {
    if (
      !selectedStationData ||
      !formData.dateUTC ||
      !selectedStationData.latitude ||
      !selectedStationData.longitude
    ) {
      return "N/A";
    }

    try {
      const date = new Date(formData.dateUTC + "T12:00:00Z"); // Use noon UTC as reference
      const lat = selectedStationData.latitude;
      const lon = selectedStationData.longitude;

      // More accurate calculation using solar position algorithms
      const sunset = calculateSolarTime(date, lat, lon, false);
      return sunset;
    } catch (error) {
      console.error("Error calculating sunset:", error);
      return "N/A";
    }
  }

  // Main solar time calculation function
  function calculateSolarTime(date, latitude, longitude, isSunrise = true) {
    // Convert to radians
    const latRad = (latitude * Math.PI) / 180;

    // Calculate day of year
    const start = new Date(date.getFullYear(), 0, 0);
    const diff = date.getTime() - start.getTime();
    const oneDay = 1000 * 60 * 60 * 24;
    const dayOfYear = Math.floor(diff / oneDay);

    // Calculate solar declination (simplified)
    const declination =
      0.4093 * Math.sin((2 * Math.PI * (dayOfYear - 81)) / 368);

    // Calculate hour angle
    const hourAngle = Math.acos(-Math.tan(latRad) * Math.tan(declination));

    // Calculate solar time (in hours)
    let solarTimeHours;
    if (isSunrise) {
      solarTimeHours = 12 - (hourAngle * 180) / Math.PI / 15 - longitude / 15;
    } else {
      solarTimeHours = 12 + (hourAngle * 180) / Math.PI / 15 - longitude / 15;
    }

    // Adjust for timezone (UTC)
    solarTimeHours = solarTimeHours % 24;
    if (solarTimeHours < 0) solarTimeHours += 24;

    // Convert to hours and minutes
    const hours = Math.floor(solarTimeHours);
    const minutes = Math.floor((solarTimeHours - hours) * 60);
    return `${String(hours).padStart(2, "0")}${String(minutes).padStart(2, "0")}`;
  }

  // Alternative simpler calculation that's more reliable
  function calculateSimpleSolarTime(date, latitude, isSunrise = true) {
    // Simple calculation based on latitude and day of year
    const start = new Date(date.getFullYear(), 0, 0);
    const diff = date.getTime() - start.getTime();
    const oneDay = 1000 * 60 * 60 * 24;
    const dayOfYear = Math.floor(diff / oneDay);

    // Calculate the equation of time (simplified)
    const B = (2 * Math.PI * (dayOfYear - 81)) / 365;
    const equationOfTime =
      9.87 * Math.sin(2 * B) - 7.53 * Math.cos(B) - 1.5 * Math.sin(B);

    // Calculate solar noon (in hours)
    const solarNoon = 12 + equationOfTime / 60;

    // Calculate day length based on latitude
    const latRad = (latitude * Math.PI) / 180;
    const declination =
      0.4093 * Math.sin((2 * Math.PI * (dayOfYear - 81)) / 368);
    const hourAngle = Math.acos(-Math.tan(latRad) * Math.tan(declination));
    const dayLength = (24 * hourAngle) / Math.PI;

    let solarTimeHours;
    if (isSunrise) {
      solarTimeHours = solarNoon - dayLength / 2;
    } else {
      solarTimeHours = solarNoon + dayLength / 2;
    }

    // Convert to UTC and ensure valid range
    solarTimeHours = solarTimeHours % 24;
    if (solarTimeHours < 0) solarTimeHours += 24;

    const hours = Math.floor(solarTimeHours);
    const minutes = Math.floor((solarTimeHours - hours) * 60);

    return `${String(hours).padStart(2, "0")}${String(minutes).padStart(2, "0")}`;
  }

  // Update calculations when date changes
  $: if (formData.dateUTC && selectedStationData) {
    // Trigger reactive updates for sunrise/sunset
    calculateSunrise();
    calculateSunset();
  }

  // Add this function to handle callsign search and auto-fill
  function handleCallsignSearch() {
    if (!formData.callSign || formData.callSign.trim() === "") {
      return;
    }

    const callsignUpper = formData.callSign.toUpperCase().trim();

    // Search FCC list for matching callsign
    const matchingStation = fccList.find(
      (station) =>
        station.station && station.station.toUpperCase() === callsignUpper
    );

    if (matchingStation) {
      // Populate form with FCC data
      formData.frequency = matchingStation.khz
        ? matchingStation.khz.trim()
        : "";
      formData.city = matchingStation.city || "";
      formData.state = matchingStation.state || "";
      formData.country = matchingStation.country || "";
      formData.latitude = matchingStation.latitude
        ? String(matchingStation.latitude)
        : "";
      formData.longitude = matchingStation.longitude
        ? String(matchingStation.longitude)
        : "";
      formData.distance = matchingStation.distance
        ? String(matchingStation.distance)
        : "";
      formData.bearing = matchingStation.bearing
        ? String(matchingStation.bearing)
        : "";

      // Calculate and set sunrise/sunset
      sunriseTime = calculateSunrise() + " UTC";
      sunsetTime = calculateSunset() + " UTC";
      formData.sunrise =
        sunriseTime !== "N/A UTC" ? sunriseTime.replace(" UTC", "") : "";
      formData.sunset =
        sunsetTime !== "N/A UTC" ? sunsetTime.replace(" UTC", "") : "";

      // Set selected station data for location display
      selectedStationData = matchingStation;

      // Update selected frequency and highlight it
      if (matchingStation.khz) {
        const freq = parseFloat(matchingStation.khz.trim());
        if (!isNaN(freq)) {
          selectedFrequency = freq;
          updateFrequencySelection(freq);
        }
      }

      console.log(
        `Found FCC station: ${matchingStation.station} on ${matchingStation.khz} kHz`
      );
    } else {
      console.log(`No FCC station found for callsign: ${callsignUpper}`);
      // Clear location fields if no match found
      formData.latitude = "";
      formData.longitude = "";
      formData.distance = "";
      formData.bearing = "";
      formData.sunrise = "";
      formData.sunset = "";
    }
  }

  // Helper function to update frequency selection
  function updateFrequencySelection(freq) {
    console.log("Updating frequency selection:", freq);

    if (freqTable) {
      clearFrequencySelection();
      const rows = freqTable.getRows();
      const targetRow = rows.find((row) => row.getData().frequency === freq);
      if (targetRow) {
        targetRow.getElement().classList.add("frequency-selected");
        console.log("Found and highlighted frequency row");
      } else {
        console.log("Frequency row not found for:", freq);
      }
    }
  }

  // Add debounced search for better performance
  let searchTimeout;

  function handleCallsignInput() {
    // Don't clear timeout if we're just typing frequency
    if (searchTimeout) {
      clearTimeout(searchTimeout);
    }

    // Set new timeout for search (500ms delay)
    searchTimeout = setTimeout(() => {
      // If callsign is empty, clear all related fields
      if (!formData.callSign || formData.callSign.trim() === "") {
        clearCallsignData();
      } else {
        // Only search if callsign is not empty and frequency hasn't just changed
        handleCallsignSearch();
      }
    }, 500);
  }

  // Handle manual frequency change (when user wants to override callsign data)
  function handleManualFrequencyChange() {
    if (formData.callSign) {
      clearCallsignData();
    }

    // Trigger frequency update
    if (formData.frequency && formData.frequency.trim() !== "") {
      const freq = parseFloat(formData.frequency);
      if (!isNaN(freq)) {
        selectedFrequency = freq;
        updateFrequencySelection(freq);
      }
    }
  }

  // Handle clearing the form and resetting to current UTC
  async function handleClearForm() {
    await resetForm(); // This already resets to add mode

    // Only update date/time if auto-update is enabled
    if (autoUpdateEnabled) {
      await loadCurrentDateTime();
    }

    console.log(
      "Form cleared" +
        (autoUpdateEnabled
          ? " and reset to current UTC"
          : " (date/time preserved)") +
        " in add mode"
    );
  }

  // Update the location display to use these reactive variables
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

  // Add this function
  function updateSunTimes() {
    // This forces Svelte to recognize the dependency
    if (selectedStationData && formData.dateUTC) {
      const sunrise = calculateSunrise();
      const sunset = calculateSunset();
      return { sunrise, sunset };
    }
    return { sunrise: "N/A", sunset: "N/A" };
  }

  // Use it in a reactive statement
  $: sunTimes = updateSunTimes();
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
    <div class="frequency-panel">
      <div class="rig-controls">
        <div
          class="rig-status {isRigConnected && connectionEnabled
            ? 'connected'
            : 'disconnected'}
        {connectionEnabled ? 'enabled' : 'disabled'}"
          on:click={toggleRigConnection}
          on:keydown={toggleRigConnection}
          style="cursor: pointer;"
          title={connectionEnabled ? "Click to disconnect" : "Click to connect"}
        >
          {#if connectionEnabled}
            {isRigConnected ? "📻 " : "❌ "}{rigStatusMessage}
            {#if !isRigConnected && reconnectionAttempts > 0}
              <div class="reconnection-info">
                Reconnecting... ({reconnectionAttempts}/{MAX_RECONNECTION_ATTEMPTS})
              </div>
            {/if}
          {:else}
            ⚫ Not Connected
          {/if}
        </div>

        <div class="rig-address-control">
          {#if !isRigConnected && connectionEnabled && reconnectionAttempts === 0}
            <button on:click={manualReconnect} class="small-btn reconnect-btn"
              >Reconnect</button
            >
          {/if}
        </div>
      </div>
      <div id="frequency-list" class="frequency-list"></div>
    </div>

    <!-- Main Content Area - Right Side -->
    <div class="content-area">
      <!-- TABLE CONTAINER - Now above the form -->
      <div class="table-container">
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
          {#if !tableInitialized}
            <div class="loading">
              <div>Loading logging data...</div>
              <div class="loading-details">Initializing table</div>
            </div>
          {/if}
        </div>
      </div>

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
                  bind:value={formData.frequency}
                  on:input={handleFrequencyInput}
                  required
                  min="530"
                  max="1700"
                  class:field-valid={validateFrequency() && formData.frequency}
                  class:field-invalid={formData.frequency &&
                    !validateFrequency()}
                  class:field-empty={!formData.frequency}
                  on:wheel={(e) => e.preventDefault()}
                />
              </div>

              <div class="input-group compact callsign-group">
                <label for="callSign">Callsign</label>
                <input
                  id="callSign"
                  type="text"
                  bind:value={formData.callSign}
                  on:input={handleCallsignInput}
                  required
                  style="text-transform: uppercase;"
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
      <div class="fcc-container">
        <div class="table-header">
          <h3>
            Stations on: <span class="frequency-display"
              >{selectedFrequency
                ? selectedFrequency + " kHz"
                : "Select a frequency"}</span
            >
          </h3>
          <div class="table-info">
            {#if !selectedFrequency}
              Click a frequency in the left panel to see FCC stations
            {/if}
          </div>
        </div>
        <div id="fcc-table" class="fcc-table">
          {#if !fccTableInitialized}
            <div class="loading">
              <div>Loading FCC data...</div>
              <div class="loading-details">Initializing FCC table</div>
            </div>
          {/if}
        </div>
      </div>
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

  /* Frequency Panel */
  .frequency-panel {
    width: 90px;
    min-width: 80px;
    background: #16213e;
    border-radius: 10px;
    border: 2px solid #00d9ff;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .rig-controls {
    padding: 8px;
    background: #0f3460;
    border-bottom: 1px solid #00d9ff;
  }

  .rig-status {
    padding: 6px;
    font-size: 0.5rem;
    text-align: center;
    border-radius: 4px;
    margin-bottom: 6px;
    font-weight: bold;
  }

  .rig-status.connected {
    background: #1b5e20;
    color: #a5d6a7;
    border: 1px solid #4caf50;
  }

  .rig-status.disconnected {
    background: #b71c1c;
    color: #ffcdd2;
    border: 1px solid #f44336;
  }

  .reconnection-info {
    font-size: 0.4rem;
    margin-top: 2px;
    opacity: 0.8;
    font-weight: normal;
  }

  .rig-address-control {
    display: flex;
    gap: 4px;
    align-items: center;
  }

  .rig-status.connected.enabled {
    background: #4caf50 !important; /* Light green when connected and enabled */
    font-size: 0.67rem;
    color: #000 !important;
    border: 1px solid #81c784 !important;
  }

  .rig-status.connected.enabled:hover {
    background: #45a049 !important;
    border: 1px solid #66bb6a !important;
  }

  .rig-status.disconnected.enabled {
    background: #f44336 !important; /* Red when disconnected but enabled */
    color: #ffebee !important;
    border: 1px solid #ef9a9a !important;
  }

  .rig-status.disconnected.enabled:hover {
    background: #e53935 !important;
    border: 1px solid #e57373 !important;
  }

  .rig-status.disabled {
    background: #d4bb1b !important; /* Dark green when manually disabled */
    color: #0c0d0c !important;
    border: 1px solid #4caf50 !important;
  }

  .rig-status.disabled:hover {
    background: #9e8a0c !important;
    border: 1px solid #388e3c !important;
  }

  .small-btn {
    padding: 3px 6px;
    font-size: 0.6rem;
    height: 22px;
    white-space: nowrap;
  }

  .reconnect-btn {
    background: #ff9800;
    color: #1a1a2e;
  }

  .reconnect-btn:hover {
    background: #f57c00;
  }

  .frequency-list {
    flex: 1;
    overflow: hidden;
  }

  /* Frequency Tabulator Styling */
  :global(#frequency-list) {
    background: transparent;
    border: none;
  }

  :global(#frequency-list .tabulator) {
    background: transparent;
    border: none;
    font-size: 11px;
  }

  :global(#frequency-list .tabulator-header) {
    display: none !important;
  }

  :global(#frequency-list .tabulator-table) {
    width: 100% !important;
  }

  :global(#frequency-list .tabulator-col) {
    border-right: none;
    background: transparent !important;
    padding: 0 !important;
    width: 70px !important; /* Match the column width */
    min-width: 70px !important;
    max-width: 70px !important;
  }

  :global(#frequency-list .tabulator-row) {
    background: #16213e;
    color: #eee;
    border-bottom: 1px solid #0f3460;
    cursor: pointer;
    height: 24px !important;
    min-height: 24px !important;
    margin: 0 !important;
    padding: 0 !important;
  }

  :global(#frequency-list .tabulator-row:hover) {
    background: #1f2d4a !important;
  }

  :global(#frequency-list .tabulator-row.tabulator-row-even) {
    background: #1a2540;
  }

  :global(#frequency-list .tabulator-row.frequency-selected) {
    background: #0f3460 !important;
    color: #00d9ff !important;
    font-weight: bold;
    border: 1px solid #00d9ff !important;
    box-shadow: 0 0 5px rgba(0, 217, 255, 0.5);
  }

  :global(#frequency-list .frequency-cell.frequency-selected) {
    background: #0f3460 !important;
    color: #00d9ff !important;
    font-weight: bold;
  }

  :global(#frequency-list .tabulator-cell) {
    border-right: none;
    padding: 0 !important;
    text-align: center;
    line-height: 24px !important;
    height: 24px !important;
    display: block !important;
    width: 70px !important;
  }

  :global(#frequency-list .frequency-cell) {
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    height: 24px !important;
    width: 70px !important;
    border-radius: 3px;
    transition: all 0.2s ease;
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

  .error-message {
    background: #f44336;
    color: white;
    padding: 12px 15px;
    border-radius: 6px;
    margin-bottom: 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    cursor: pointer;
    transition: background 0.3s;
    border: none;
    width: 100%;
    text-align: left;
    font-family: inherit;
    font-size: inherit;
  }

  .error-message:hover {
    background: #da190b;
  }

  .close-btn {
    font-size: 1.2rem;
    font-weight: bold;
  }

  /* Table Container */
  .table-container {
    background: #16213e;
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid #00d9ff;
    flex: 1 1 auto;
    min-height: 200px;
    height: 200px;
  }

  .fcc-container {
    background: #16213e;
    padding: 0px;
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0, 0, 0, 0.3);
    border: 2px solid #00d9ff;
    flex: 1 1 auto;
    min-height: 200px;
  }

  .table-header {
    padding: 10px 15px;
    background: #0f3460;
    border-bottom: 1px solid #00d9ff;
  }

  .fcc-container .table-header {
    padding: 10px 15px;
    background: #0f3460;
    border-bottom: 1px solid #00d9ff;
  }

  .table-header h3 {
    color: #00d9ff;
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
  }

  .fcc-container .table-header h3 {
    color: #00d9ff;
    font-size: 1rem;
    margin: 0;
    font-weight: 600;
  }

  .callsign-filter {
    color: #4caf50;
    font-weight: bold;
  }

  .frequency-display {
    color: #4caf50;
    font-weight: bold;
  }

  .table-info {
    font-size: 0.8rem;
    color: #a0a0a0;
    margin-top: 2px;
  }

  .logging-table {
    padding: 0;
    height: 100%;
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

  /* Remove margin from the last form section */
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

  /* Tighter button spacing */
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

  .loading {
    padding: 40px;
    text-align: center;
    color: #00d9ff;
    font-size: 1.1rem;
  }

  .loading-details {
    font-size: 0.9rem;
    color: #a0a0a0;
    margin-top: 5px;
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

    .logging-table {
      padding: 0;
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
    min-width: 60px; /* Fixed width for labels to ensure alignment */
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
    min-width: 70px; /* Fixed width for values to ensure alignment */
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
</style>
