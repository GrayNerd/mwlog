<script>
  import { onMount, tick } from 'svelte';
  import { 
    GetAllLoggings, AddLogging, UpdateLogging, DeleteLogging, GetCurrentDateTime, 
    GetCurrentFrequency, SetFrequency, FindClosestMWFrequency, GetRigStatus,
    GetRigAddress, SetRigAddress, TestRigConnection, GetMode, SendCustomCommand,
    AttemptReconnection
  } from '../wailsjs/go/main/App';
  import { TabulatorFull as Tabulator } from 'tabulator-tables';

  let table;
  let loading = false;
  let error = null;
  let tableInitialized = false;
  let autoUpdateEnabled = true;
  let updateInterval;
  let freqTable;
  let selectedFrequency = null;
  
  // Hamlib integration state
  let currentRadioFrequency = 0;
  let closestMWFrequency = 0;
  let isRigConnected = false;
  let rigStatusMessage = 'Disconnected';
  let rigAddress = 'localhost:4532';
  let radioMode = '';
  let frequencyPollInterval;
  let reconnectionAttempts = 0;
  const MAX_RECONNECTION_ATTEMPTS = 5;

  // Country mapping for states/provinces
  const stateToCountry = {
    // US States -> United States
    'AL': 'United States', 'AK': 'United States', 'AZ': 'United States', 'AR': 'United States',
    'CA': 'United States', 'CO': 'United States', 'CT': 'United States', 'DE': 'United States',
    'FL': 'United States', 'GA': 'United States', 'HI': 'United States', 'ID': 'United States',
    'IL': 'United States', 'IN': 'United States', 'IA': 'United States', 'KS': 'United States',
    'KY': 'United States', 'LA': 'United States', 'ME': 'United States', 'MD': 'United States',
    'MA': 'United States', 'MI': 'United States', 'MN': 'United States', 'MS': 'United States',
    'MO': 'United States', 'MT': 'United States', 'NE': 'United States', 'NV': 'United States',
    'NH': 'United States', 'NJ': 'United States', 'NM': 'United States', 'NY': 'United States',
    'NC': 'United States', 'ND': 'United States', 'OH': 'United States', 'OK': 'United States',
    'OR': 'United States', 'PA': 'United States', 'RI': 'United States', 'SC': 'United States',
    'SD': 'United States', 'TN': 'United States', 'TX': 'United States', 'UT': 'United States',
    'VT': 'United States', 'VA': 'United States', 'WA': 'United States', 'WV': 'United States',
    'WI': 'United States', 'WY': 'United States',
    // Canadian Provinces -> Canada
    'AB': 'Canada', 'BC': 'Canada', 'MB': 'Canada', 'NB': 'Canada', 'NL': 'Canada',
    'NS': 'Canada', 'NT': 'Canada', 'NU': 'Canada', 'ON': 'Canada', 'PE': 'Canada',
    'QC': 'Canada', 'SK': 'Canada', 'YT': 'Canada'
  };

  // Get states and provinces from stateToCountry keys
  const statesAndProvinces = Object.keys(stateToCountry);

  // North American MW frequencies (530-1700 kHz in 10 kHz steps)
  const mwFrequencies = Array.from({ length: 118 }, (_, i) => 530 + i * 10);

  let formData = {
    id: null,
    callSign: '',
    frequency: '',
    city: '',
    state: '',
    country: '',
    dateHeard: '',
    timeHeard: '',
    dateUTC: '',
    timeUTC: '',
    notes: ''
  };

  let stateValid = true;

  // Computed property for time validation
  $: isTimeValid = (() => {
    if (!formData.timeUTC) return false;
    if (!/^\d{4}$/.test(formData.timeUTC)) return false;
    
    const hours = parseInt(formData.timeUTC.substring(0, 2));
    const minutes = parseInt(formData.timeUTC.substring(2, 4));
    
    return !isNaN(hours) && !isNaN(minutes) && 
           hours >= 0 && hours <= 23 && 
           minutes >= 0 && minutes <= 59;
  })();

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
      document.getElementById('notes').focus();
    }, 10);
  }

  // Handle frequency input
  function handleFrequencyInput(event) {
    const value = event.target.value;
    if (value === '' || (value >= 530 && value <= 1700)) {
      formData.frequency = value;
      selectedFrequency = null;
      clearFrequencySelection();
    }
  }

  // Handle tab key on state field to skip to notes
  function handleStateKeydown(event) {
    if (event.key === 'Tab') {
      event.preventDefault();
      document.getElementById('notes').focus();
    }
  }

  // Handle frequency selection from frequency list
  function handleFrequencySelect(freq, row) {
    formData.frequency = freq.toString();
    selectedFrequency = freq;
    
    clearFrequencySelection();
    if (row) {
      row.getElement().classList.add('frequency-selected');
    }
    
    if (isRigConnected) {
      setRadioFrequency(freq);
    } else {
      error = 'Radio is disconnected - cannot set frequency';
      attemptReconnection();
    }
    
    setTimeout(() => {
      document.getElementById('callSign').focus();
    }, 10);
  }

  // Clear frequency selection highlighting
  function clearFrequencySelection() {
    if (freqTable) {
      const rows = freqTable.getRows();
      rows.forEach(row => {
        row.getElement().classList.remove('frequency-selected');
      });
    }
  }

  // Hamlib integration functions with auto-reconnection
  async function readRadioFrequency() {
    try {
      const freq = await GetCurrentFrequency();
      currentRadioFrequency = Math.round(freq);
      await findClosestFrequency();
      
      try {
        radioMode = await GetMode();
      } catch (modeErr) {
        radioMode = 'Unknown';
      }
      
      if (!isRigConnected) {
        console.log('✅ Radio reconnected successfully');
        reconnectionAttempts = 0;
      }
      isRigConnected = true;
      rigStatusMessage = `Connected: ${currentRadioFrequency} kHz ${radioMode}`;
      
    } catch (error) {
      console.error('Failed to read radio frequency:', error);
      handleRadioDisconnection(error);
    }
  }

  async function findClosestFrequency() {
    try {
      const freq = await FindClosestMWFrequency();
      closestMWFrequency = freq;
      
      if (freqTable) {
        const rows = freqTable.getRows();
        rows.forEach(row => {
          const rowFreq = row.getData().frequency;
          if (rowFreq === closestMWFrequency) {
            row.getElement().classList.add('frequency-selected');
            selectedFrequency = rowFreq;
          } else {
            row.getElement().classList.remove('frequency-selected');
          }
        });
      }
    } catch (error) {
      console.error('Failed to find closest frequency:', error);
    }
  }

  async function setRadioFrequency(freq) {
    try {
      await SetFrequency(freq);
      await readRadioFrequency();
    } catch (error) {
      console.error('Failed to set frequency:', error);
      handleRadioDisconnection(error);
    }
  }

  function handleRadioDisconnection(error) {
    if (isRigConnected) {
      console.log('📻 Radio disconnected:', error.message);
      isRigConnected = false;
      rigStatusMessage = `Disconnected - ${error.message}`;
      radioMode = '';
      
      attemptReconnection();
    } else {
      rigStatusMessage = `Disconnected - ${error.message}`;
    }
  }

  async function attemptReconnection() {
    if (reconnectionAttempts >= MAX_RECONNECTION_ATTEMPTS) {
      console.log('Max reconnection attempts reached, giving up');
      rigStatusMessage = 'Disconnected - Max reconnection attempts reached';
      return;
    }

    reconnectionAttempts++;
    console.log(`Attempting reconnection (${reconnectionAttempts}/${MAX_RECONNECTION_ATTEMPTS})...`);
    
    try {
      const reconnected = await AttemptReconnection();
      if (reconnected) {
        console.log('✅ Successfully reconnected to radio');
        isRigConnected = true;
        reconnectionAttempts = 0;
        await readRadioFrequency();
      } else {
        console.log(`❌ Reconnection attempt ${reconnectionAttempts} failed`);
        const backoffTime = Math.min(1000 * Math.pow(2, reconnectionAttempts), 30000);
        setTimeout(attemptReconnection, backoffTime);
      }
    } catch (err) {
      console.log(`❌ Reconnection attempt ${reconnectionAttempts} failed:`, err);
      const backoffTime = Math.min(1000 * Math.pow(2, reconnectionAttempts), 30000);
      setTimeout(attemptReconnection, backoffTime);
    }
  }

  async function checkRigStatus() {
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
        rigStatusMessage = 'Disconnected - rigctld not available';
        attemptReconnection();
      }
    } catch (error) {
      console.error('Failed to check rig status:', error);
      isRigConnected = false;
      rigStatusMessage = 'Disconnected - rigctld not available';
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
      error = 'Failed to connect to rigctld: ' + err.message;
      console.error('Failed to update rig address:', err);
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
        error = 'Failed to connect to rigctld';
        handleRadioDisconnection(new Error('Test connection failed'));
      }
    } catch (err) {
      error = 'Failed to connect to rigctld: ' + err.message;
      handleRadioDisconnection(err);
    }
  }

  async function manualReconnect() {
    console.log('Manual reconnection requested');
    reconnectionAttempts = 0;
    await attemptReconnection();
  }

  function startFrequencyPolling() {
    if (frequencyPollInterval) {
      clearInterval(frequencyPollInterval);
    }
    
    frequencyPollInterval = setInterval(async () => {
      if (isRigConnected) {
        await readRadioFrequency();
      } else {
        if (reconnectionAttempts === 0) {
          attemptReconnection();
        }
      }
    }, 2000);
  }

  async function testBackendConnection() {
    try {
      console.log('Testing backend connection...');
      const currentTime = await GetCurrentDateTime();
      console.log('Current time from backend:', currentTime);
      
      if (currentTime) {
        console.log('✅ Backend connection successful');
        return true;
      } else {
        console.log('❌ Backend returned empty response');
        return false;
      }
    } catch (err) {
      console.error('❌ Backend connection failed:', err);
      return false;
    }
  }

  onMount(async () => {
    await tick();
    
    const backendConnected = await testBackendConnection();
    
    if (!backendConnected) {
      error = 'Backend connection failed. Please make sure the application is properly running.';
      return;
    }
    
    await loadCurrentDateTime();
    await checkRigStatus();
    await initFrequencyTable();
    await initTable();
    
    if (autoUpdateEnabled) {
      updateInterval = setInterval(async () => {
        await loadCurrentDateTime();
      }, 60000);
    }
    
    startFrequencyPolling();
    
    return () => {
      if (updateInterval) clearInterval(updateInterval);
      if (frequencyPollInterval) clearInterval(frequencyPollInterval);
    };
  });

  async function loadCurrentDateTime() {
    try {
      const dateTimeString = await GetCurrentDateTime();
      console.log('Received datetime from backend:', dateTimeString);
      
      if (dateTimeString) {
        const [datePart, timePart] = dateTimeString.split(',');
        
        if (datePart && timePart) {
          formData.dateUTC = datePart;
          formData.timeUTC = timePart;
          updateDateTimeFields();
          return;
        }
      }
      
      console.log('Using fallback datetime calculation');
      const now = new Date();
      const year = now.getUTCFullYear();
      const month = String(now.getUTCMonth() + 1).padStart(2, '0');
      const day = String(now.getUTCDate()).padStart(2, '0');
      formData.dateUTC = `${year}-${month}-${day}`;
      
      const hours = String(now.getUTCHours()).padStart(2, '0');
      const minutes = String(now.getUTCMinutes()).padStart(2, '0');
      formData.timeUTC = `${hours}${minutes}`;
      
      updateDateTimeFields();
      
    } catch (err) {
      console.error('Error getting current datetime from backend:', err);
      const now = new Date();
      const year = now.getUTCFullYear();
      const month = String(now.getUTCMonth() + 1).padStart(2, '0');
      const day = String(now.getUTCDate()).padStart(2, '0');
      formData.dateUTC = `${year}-${month}-${day}`;
      
      const hours = String(now.getUTCHours()).padStart(2, '0');
      const minutes = String(now.getUTCMinutes()).padStart(2, '0');
      formData.timeUTC = `${hours}${minutes}`;
      
      updateDateTimeFields();
    }
  }

  function updateDateTimeFields() {
    if (formData.dateUTC && formData.timeUTC && /^\d{4}$/.test(formData.timeUTC)) {
      const hours = parseInt(formData.timeUTC.substring(0, 2));
      const minutes = parseInt(formData.timeUTC.substring(2, 4));
      
      if (hours >= 0 && hours <= 23 && minutes >= 0 && minutes <= 59) {
        formData.dateHeard = formData.dateUTC;
        formData.timeHeard = formData.timeUTC;
        return;
      }
    }
    formData.dateHeard = '';
    formData.timeHeard = '';
  }

  function validateForm() {
    const callSign = formData.callSign.toUpperCase().trim();
    if (!callSign) {
      throw new Error('Call sign is required');
    }
    
    if (!formData.frequency) {
      throw new Error('Frequency is required');
    }
    
    const freq = parseFloat(formData.frequency);
    if (isNaN(freq) || freq < 530 || freq > 1700) {
      throw new Error('Frequency must be between 530 and 1700 kHz');
    }
    
    if (!formData.dateUTC) {
      throw new Error('Date is required');
    }
    
    if (!formData.timeUTC) {
      throw new Error('Time is required');
    }
    
    if (!/^\d{4}$/.test(formData.timeUTC)) {
      throw new Error('Time must be exactly 4 digits in HHMM format (e.g., 1430)');
    }
    
    const hours = parseInt(formData.timeUTC.substring(0, 2));
    const minutes = parseInt(formData.timeUTC.substring(2, 4));
    
    if (isNaN(hours) || isNaN(minutes)) {
      throw new Error('Time must contain only numbers');
    }
    
    if (hours < 0 || hours > 23) {
      throw new Error('Hours must be between 00 and 23');
    }
    if (minutes < 0 || minutes > 59) {
      throw new Error('Minutes must be between 00 and 59');
    }
    
    if (formData.state && !validateState()) {
      throw new Error('State/Province must be a valid US state or Canadian province code');
    }
    
    updateDateTimeFields();
  }

  async function initFrequencyTable() {
    try {
      await tick();
      
      const freqElement = document.getElementById('frequency-list');
      if (!freqElement) {
        throw new Error('Frequency list element #frequency-list not found in DOM');
      }
      
      console.log('Initializing frequency table...');
      
      const freqData = mwFrequencies.map(freq => ({
        frequency: freq,
        display: `${freq}`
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
            headerSort: false,
            formatter: function(cell) {
              const freq = cell.getData().frequency;
              const isSelected = selectedFrequency === freq;
              return `<div class="frequency-cell ${isSelected ? 'frequency-selected' : ''}">${cell.getValue()}</div>`;
            }
          }
        ]
      });
      
      freqTable.on("rowClick", function(e, row) {
        const freq = row.getData().frequency;
        handleFrequencySelect(freq, row);
      });
      
      console.log('Frequency table initialized successfully');
      
    } catch (err) {
      console.error('Error initializing frequency table:', err);
    }
  }

  async function initTable() {
    try {
      console.log('Loading loggings data...');
      
      if (typeof GetAllLoggings !== 'function') {
        throw new Error('GetAllLoggings is not a function. Check Wails bindings.');
      }
      
      const data = await GetAllLoggings();
      console.log('Received data:', data);
      
      if (data === undefined) {
        throw new Error('GetAllLoggings returned undefined');
      }
      
      if (data === null) {
        throw new Error('GetAllLoggings returned null');
      }
      
      const tableData = Array.isArray(data) ? data : [];
      console.log(`Loaded ${tableData.length} loggings`);
      
      await tick();
      
      const tableElement = document.getElementById('logging-table');
      if (!tableElement) {
        throw new Error('Table element #logging-table not found in DOM');
      }
      
      console.log('Table element found, initializing Tabulator...');
      
      table = new Tabulator("#logging-table", {
        data: tableData,
        layout: "fitColumns",
        responsiveLayout: "hide",
        rowHeight: 35,
        columnDefaults: {
          resizable: false
        },
        columns: [
          { 
            title: "Date", 
            field: "dateHeard", 
            width: 100, 
            minWidth: 100, 
            maxWidth: 100,
            headerHozAlign: "center",
            hozAlign: "center"
          },
          { 
            title: "Time", 
            field: "timeHeard", 
            width: 80, 
            minWidth: 80, 
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center"
          },
          { 
            title: "Freq", 
            field: "frequency", 
            width: 80, 
            minWidth: 80, 
            maxWidth: 80,
            headerHozAlign: "center",
            hozAlign: "center"
          },
          { 
            title: "Callsign", 
            field: "callSign", 
            width: 90, 
            minWidth: 90, 
            maxWidth: 90,
            headerHozAlign: "center",
            hozAlign: "center"
          },
          { 
            title: "City", 
            field: "city", 
            width: 120, 
            minWidth: 120, 
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left"
          },
          { 
            title: "State", 
            field: "state", 
            width: 70, 
            minWidth: 70, 
            maxWidth: 70,
            headerHozAlign: "center",
            hozAlign: "center"
          },
          { 
            title: "Country", 
            field: "country", 
            width: 120, 
            minWidth: 120, 
            maxWidth: 120,
            headerHozAlign: "center",
            hozAlign: "left"
          },
          { 
            title: "Notes", 
            field: "notes", 
            widthGrow: 1,
            minWidth: 100,
            headerHozAlign: "center",
            hozAlign: "left",
            headerSort: false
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
            formatter: () => '<button class="edit-btn">Edit</button><button class="delete-btn">Delete</button>',
            cellClick: (e, cell) => {
              const row = cell.getRow();
              const data = row.getData();
              
              if (e.target.classList?.contains('delete-btn')) {
                if (confirm('Delete this logging?')) {
                  handleDelete(data.id);
                }
              } else if (e.target.classList?.contains('edit-btn')) {
                handleEdit(data);
              }
            }
          }
        ]
      });
      
      tableInitialized = true;
      
      if (tableData.length === 0) {
        handleEmptyTable();
      }
      
      console.log('Table initialized successfully');
      
    } catch (err) {
      console.error('Error loading table data:', err);
      let errorMessage = 'Error loading table data: ';
      if (err.message.includes('not a function')) {
        errorMessage += 'Backend function not available.';
      } else if (err.message.includes('undefined') || err.message.includes('null')) {
        errorMessage += 'No data returned from backend.';
      } else if (err.message.includes('not found in DOM')) {
        errorMessage += 'Table element not found. Please refresh the application.';
      } else {
        errorMessage += err.message || 'Unknown error occurred';
      }
      
      error = errorMessage;
    }
  }

  function handleEmptyTable() {
    if (!table || !tableInitialized) return;
    
    try {
      table.setData([{
        callSign: 'No loggings yet',
        frequency: '',
        city: '',
        state: '',
        country: '',
        dateHeard: '',
        timeHeard: '',
        notes: 'Add your first logging using the form above!'
      }]);
      
      table.updateColumnDefinition("Actions", {
        formatter: () => '',
        cellClick: () => {}
      });
    } catch (err) {
      console.error('Error handling empty table:', err);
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
        frequency: String(formData.frequency || ''),
        city: String(formData.city || '').trim(),
        state: upperState,
        country: String(formData.country || '').trim(),
        dateHeard: formData.dateHeard,
        timeHeard: formData.timeHeard,
        notes: String(formData.notes || '').trim()
      };
      
      console.log('Submitting data:', submissionData);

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
          submissionData.notes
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
          submissionData.notes
        );
      }
      
      console.log('Save result:', result);
      await resetForm();
      await refreshTable();
      console.log('Successfully saved logging');
      
    } catch (err) {
      console.error('Error saving logging:', err);
      error = 'Error saving logging: ' + err.message;
    } finally {
      loading = false;
    }
  }

  function handleEdit(data) {
    console.log('Editing data:', data);
    if (data.dateHeard && data.timeHeard) {
      formData.dateUTC = data.dateHeard;
      formData.timeUTC = data.timeHeard;
      updateDateTimeFields();
    }
    
    formData.id = data.id;
    formData.callSign = data.callSign || '';
    formData.frequency = data.frequency || '';
    formData.city = data.city || '';
    formData.state = data.state || '';
    formData.country = data.country || '';
    formData.notes = data.notes || '';
    stateValid = validateState();
    
    selectedFrequency = null;
    clearFrequencySelection();
    
    document.querySelector('.form-container')?.scrollIntoView({ behavior: 'smooth' });
  }

  async function handleDelete(id) {
    if (!confirm('Are you sure you want to delete this logging?')) {
      return;
    }
    
    try {
      await DeleteLogging(id);
      await refreshTable();
    } catch (err) {
      error = 'Error deleting logging: ' + err.message;
    }
  }

  async function resetForm() {
    await loadCurrentDateTime();
    formData.id = null;
    formData.callSign = '';
    formData.frequency = '';
    formData.city = '';
    formData.state = '';
    formData.country = '';
    formData.notes = '';
    stateValid = true;
    error = null;
    selectedFrequency = null;
    clearFrequencySelection();
  }

  async function refreshTable() {
    try {
      console.log('Refreshing table data...');
      
      if (typeof GetAllLoggings !== 'function') {
        throw new Error('GetAllLoggings is not available');
      }
      
      const data = await GetAllLoggings();
      console.log('Refresh received data:', data);
      
      const tableData = Array.isArray(data) ? data : [];
      
      if (table) {
        table.setData(tableData);
        
        if (tableData.length === 0) {
          handleEmptyTable();
        } else {
          table.updateColumnDefinition("Actions", {
            headerSort: false,
            formatter: () => '<button class="edit-btn">Edit</button><button class="delete-btn">Delete</button>',
            cellClick: (e, cell) => {
              const row = cell.getRow();
              const data = row.getData();
              
              if (e.target.classList?.contains('delete-btn')) {
                if (confirm('Delete this logging?')) {
                  handleDelete(data.id);
                }
              } else if (e.target.classList?.contains('edit-btn')) {
                handleEdit(data);
              }
            }
          });
        }
        
        console.log(`Table refreshed with ${tableData.length} items`);
      }
    } catch (err) {
      console.error('Error refreshing table:', err);
      error = 'Error refreshing table: ' + (err.message || 'Unknown error');
    }
  }

  function clearError() {
    error = null;
  }
</script>

<div class="app">
  
  {#if error}
    <button class="error-message" on:click={clearError} aria-label="Dismiss error message">
      {error}
      <span class="close-btn">×</span>
    </button>
  {/if}

  <div class="main-container">
    <!-- Frequency List Panel - Left Side -->
    <div class="frequency-panel">
      <div class="rig-controls">
        <div class="rig-status {isRigConnected ? 'connected' : 'disconnected'}">
          {isRigConnected ? '📻 ' : '❌ '}{rigStatusMessage}
          {#if !isRigConnected && reconnectionAttempts > 0}
            <div class="reconnection-info">
              Reconnecting... ({reconnectionAttempts}/{MAX_RECONNECTION_ATTEMPTS})
            </div>
          {/if}
        </div>
        <div class="rig-address-control">
          <label for="rigAddress">Rigctld:</label>
          <input 
            id="rigAddress"
            type="text" 
            bind:value={rigAddress}
            placeholder="localhost:4532"
          />
          <button on:click={updateRigAddress} class="small-btn">Update</button>
          <button on:click={testRigConnection} class="small-btn">Test</button>
          {#if !isRigConnected}
            <button on:click={manualReconnect} class="small-btn reconnect-btn">Reconnect</button>
          {/if}
        </div>
      </div>
      <div id="frequency-list" class="frequency-list"></div>
    </div>

    <!-- Main Content Area - Right Side -->
    <div class="content-area">
      <!-- FORM CONTAINER - Compact layout with Notes on second row -->
      <div class="form-container">
        <form on:submit={handleSubmit}>
          <!-- First Line: All fields except Notes -->
          <div class="form-section">
            <div class="form-row compact-line">
              <div class="input-group compact date-time-group">
                <div class="clock-container">
                  <button 
                    type="button" 
                    class="clock-button {autoUpdateEnabled ? 'clock-enabled' : 'clock-disabled'}"
                    on:click={toggleAutoUpdate}
                    title="{autoUpdateEnabled ? 'Auto-update enabled - Click to disable' : 'Auto-update disabled - Click to enable'}"
                  >
                    <svg class="clock-face" width="24" height="24" viewBox="0 0 24 24" fill="none">
                      <circle cx="12" cy="12" r="11" stroke="#00d9ff" stroke-width="2" fill="#16213e"/>
                      <circle cx="12" cy="12" r="1.5" fill="#00d9ff"/>
                      <line x1="12" y1="12" x2="12" y2="5" stroke="#00d9ff" stroke-width="2.5" stroke-linecap="round"/>
                      <line x1="12" y1="12" x2="16.5" y2="12" stroke="#00d9ff" stroke-width="2" stroke-linecap="round"/>
                    </svg>
                    
                    {#if !autoUpdateEnabled}
                      <svg class="not-symbol" width="24" height="24" viewBox="0 0 24 24" fill="none">
                        <line x1="6" y1="6" x2="18" y2="18" stroke="#ff4444" stroke-width="3" stroke-linecap="round" opacity="0.7"/>
                        <line x1="18" y1="6" x2="6" y2="18" stroke="#ff4444" stroke-width="3" stroke-linecap="round" opacity="0.7"/>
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
                  class:field-invalid={formData.frequency && !validateFrequency()}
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
                  <select on:change={handleStateSelect} class="state-dropdown" tabindex="-1">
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
            </div>
          </div>

          <!-- Second Line: Notes Only -->
          <div class="form-section">
            <div class="form-row">
              <div class="input-group notes-full-width">
                <label for="notes">Notes</label>
                <textarea
                  id="notes"
                  placeholder="Additional notes about the logging..."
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
              <button type="button" on:click={resetForm} class="cancel-btn" disabled={loading}>
                Cancel
              </button>
            {:else}
              <button type="submit" disabled={loading}>
                {#if loading}Adding...{:else}Add Logging{/if}
              </button>
            {/if}
          </div>
        </form>
      </div>

      <div class="table-container">
        <div id="logging-table" class="logging-table">
          {#if !tableInitialized}
            <div class="loading">
              <div>Loading logging data...</div>
              <div class="loading-details">Initializing table</div>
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
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', sans-serif;
    line-height: 1.0;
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
    width: 80px;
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
    font-size: 0.7rem;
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
    font-size: 0.6rem;
    margin-top: 2px;
    opacity: 0.8;
    font-weight: normal;
  }

  .rig-address-control {
    display: flex;
    gap: 4px;
    align-items: center;
  }

  .rig-address-control label {
    font-size: 0.6rem;
    color: #00d9ff;
    margin-bottom: 0;
    white-space: nowrap;
  }

  .rig-address-control input {
    flex: 1;
    padding: 3px 4px;
    font-size: 0.7rem;
    height: 22px;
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

  :global(#frequency-list .tabulator-col) {
    border-right: none;
    background: transparent !important;
    padding: 0 !important;
  }

  :global(#frequency-list .tabulator-row) {
    background: #16213e;
    color: #eee;
    border-bottom: 1px solid #0f3460;
    cursor: pointer;
    height: 24px !important;
    min-height: 24px !important;
  }

  :global(#frequency-list .tabulator-row:hover) {
    background: #1f2d4a !important;
  }

  :global(#frequency-list .tabulator-row.tabulator-row-even) {
    background: #1a2540;
  }

  :global(#frequency-list .tabulator-row.frequency-selected),
  :global(#frequency-list .frequency-cell.frequency-selected) {
    background: #0f3460 !important;
    color: #00d9ff !important;
    font-weight: bold;
    border: 1px solid #00d9ff !important;
  }

  :global(#frequency-list .tabulator-cell) {
    border-right: none;
    padding: 2px 1px !important;
    text-align: center;
    line-height: 1 !important;
    height: 24px !important;
  }

  :global(#frequency-list .frequency-cell) {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    width: 100%;
    border-radius: 3px;
    transition: all 0.2s ease;
  }

  /* Content Area */
  .content-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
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

  .form-container {
    background: #16213e;
    padding: 20px;
    border-radius: 10px;
    box-shadow: 0 6px 12px rgba(0,0,0,0.3);
    border: 2px solid #00d9ff;
    min-width: 0;
  }

  .form-section {
    margin-bottom: 15px;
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
    height: 60px;
    font-size: 0.9rem;
    padding: 8px;
    resize: vertical;
    min-height: 60px;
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
    gap: 10px;
    margin-bottom: 15px;
  }

  .form-row.compact-line {
    grid-template-columns: 110px 70px 70px 90px 110px 70px 110px 1fr;
    gap: 10px;
    margin-bottom: 10px;
    align-items: end;
  }

  input, select, textarea {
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

  input:focus, select:focus, textarea:focus {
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
    gap: 10px;
    flex-wrap: wrap;
    margin-top: 10px;
    margin-bottom: 5px;
  }

  button {
    padding: 8px 16px;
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

  .table-container {
    background: #16213e;
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 6px 12px rgba(0,0,0,0.3);
    border: 2px solid #00d9ff;
    flex: 1;
    min-width: 0;
  }

  .logging-table {
    padding: 0;
    height: 100%;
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
    min-height: 35px !important;
    height: 35px !important;
  }

  :global(.tabulator-row:hover) {
    background: #1f2d4a !important;
  }

  :global(.tabulator-row.tabulator-row-even) {
    background: #1a2540;
  }

  :global(.tabulator-cell) {
    border-right: 1px solid #0f3460;
    padding: 6px 8px !important;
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
  :global(.edit-btn), :global(.delete-btn) {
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
    background: #2196F3;
    color: white;
  }

  :global(.edit-btn:hover) {
    background: #1976D2;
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

    #dateUTC, #timeUTC, #frequency, #callSign, #city, #state, #country {
      width: 100%;
    }
  }
</style>