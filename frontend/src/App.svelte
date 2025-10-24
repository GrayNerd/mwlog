<script>
  import { onMount, tick } from 'svelte';
  import { GetAllReceptions, AddReception, UpdateReception, DeleteReception, GetCurrentDateTime } from '../wailsjs/go/main/App';
  import { TabulatorFull as Tabulator } from 'tabulator-tables';

  let table;
  let loading = false;
  let error = null;
  let tableInitialized = false;
  let autoUpdateEnabled = true; // Default to active mode
  let updateInterval;
  let formWidth = 0;

  // Country mapping for states/provinces - this now serves as our single source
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
      // Start auto-update interval
      updateInterval = setInterval(async () => {
        await loadCurrentDateTime();
      }, 60000); // Update every minute
      // Do initial update immediately
      loadCurrentDateTime();
    } else {
      // Stop auto-update interval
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
    
    // Auto-fill country based on state
    if (stateValid && stateToCountry[value]) {
      formData.country = stateToCountry[value];
    }
  }

  // Handle state selection from dropdown - auto-fill country
  function handleStateSelect(event) {
    const value = event.target.value;
    formData.state = value;
    stateValid = true;
    
    // Auto-fill country based on state
    if (value && stateToCountry[value]) {
      formData.country = stateToCountry[value];
    }
    
    // After selecting from dropdown, focus on notes field
    setTimeout(() => {
      document.getElementById('notes').focus();
    }, 10);
  }

  // Handle frequency input
  function handleFrequencyInput(event) {
    const value = event.target.value;
    if (value === '' || (value >= 530 && value <= 1700)) {
      formData.frequency = value;
    }
  }

  // Handle tab key on state field to skip to notes
  function handleStateKeydown(event) {
    if (event.key === 'Tab') {
      event.preventDefault();
      document.getElementById('notes').focus();
    }
  }

  // Track form width changes
  function trackFormWidth() {
    const formContainer = document.querySelector('.form-container');
    if (formContainer) {
      const resizeObserver = new ResizeObserver(entries => {
        for (let entry of entries) {
          const newWidth = Math.round(entry.contentRect.width);
          if (newWidth !== formWidth) {
            formWidth = newWidth;
            console.log(`Form width changed to: ${formWidth}px`);
          }
        }
      });
      
      resizeObserver.observe(formContainer);
    }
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
    // Wait for DOM to be fully rendered
    await tick();
    
    // Test backend first
    const backendConnected = await testBackendConnection();
    
    if (!backendConnected) {
      error = 'Backend connection failed. Please make sure the application is properly running.';
      return;
    }
    
    await loadCurrentDateTime();
    await initTable();
    
    // Start auto-update interval since it defaults to enabled
    if (autoUpdateEnabled) {
      updateInterval = setInterval(async () => {
        await loadCurrentDateTime();
      }, 60000);
    }
    
    // Start tracking form width
    trackFormWidth();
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
      
      // Fallback to JavaScript if backend fails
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
      // Fallback to JavaScript calculation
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

  async function initTable() {
    try {
      console.log('Loading receptions data...');
      
      if (typeof GetAllReceptions !== 'function') {
        throw new Error('GetAllReceptions is not a function. Check Wails bindings.');
      }
      
      const data = await GetAllReceptions();
      console.log('Received data:', data);
      
      if (data === undefined) {
        throw new Error('GetAllReceptions returned undefined');
      }
      
      if (data === null) {
        throw new Error('GetAllReceptions returned null');
      }
      
      const tableData = Array.isArray(data) ? data : [];
      console.log(`Loaded ${tableData.length} receptions`);
      
      // Wait for DOM to be ready and ensure table element exists
      await tick();
      
      const tableElement = document.getElementById('reception-table');
      if (!tableElement) {
        throw new Error('Table element #reception-table not found in DOM');
      }
      
      console.log('Table element found, initializing Tabulator...');
      
      // Initialize table with the data - reordered to match new form order
      table = new Tabulator("#reception-table", {
        data: tableData,
        layout: "fitColumns",
        responsiveLayout: "hide",
        rowHeight: 35, // Reduced row height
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
            sorter: false // Disable sorting for notes column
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
            sorter: false, // Disable sorting for actions column
            formatter: () => '<button class="edit-btn">Edit</button><button class="delete-btn">Delete</button>',
            cellClick: (e, cell) => {
              const row = cell.getRow();
              const data = row.getData();
              
              if (e.target.classList?.contains('delete-btn')) {
                if (confirm('Delete this reception log?')) {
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
      
      // Handle empty data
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
        callSign: 'No receptions logged yet',
        frequency: '',
        city: '',
        state: '',
        country: '',
        dateHeard: '',
        timeHeard: '',
        notes: 'Add your first reception using the form above!'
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
        notes: String(formData.notes || '').trim() // Ensure notes is included
      };
      
      console.log('Submitting data:', submissionData);

      let result;
      if (formData.id) {
        result = await UpdateReception(
          formData.id,
          submissionData.callSign,
          submissionData.frequency,
          submissionData.city,
          submissionData.state,
          submissionData.country,
          submissionData.dateHeard,
          submissionData.timeHeard,
          submissionData.notes // Added notes parameter
        );
      } else {
        result = await AddReception(
          submissionData.callSign,
          submissionData.frequency,
          submissionData.city,
          submissionData.state,
          submissionData.country,
          submissionData.dateHeard,
          submissionData.timeHeard,
          submissionData.notes // Added notes parameter
        );
      }
      
      console.log('Save result:', result);
      await resetForm();
      await refreshTable();
      console.log('Successfully saved reception');
      
    } catch (err) {
      console.error('Error saving reception:', err);
      error = 'Error saving reception: ' + err.message;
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
    formData.notes = data.notes || ''; // Ensure notes is loaded when editing
    stateValid = validateState();
    
    document.querySelector('.form-container')?.scrollIntoView({ behavior: 'smooth' });
  }

  async function handleDelete(id) {
    if (!confirm('Are you sure you want to delete this reception log?')) {
      return;
    }
    
    try {
      await DeleteReception(id);
      await refreshTable();
    } catch (err) {
      error = 'Error deleting reception: ' + err.message;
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
  }

  async function refreshTable() {
    try {
      console.log('Refreshing table data...');
      
      if (typeof GetAllReceptions !== 'function') {
        throw new Error('GetAllReceptions is not available');
      }
      
      const data = await GetAllReceptions();
      console.log('Refresh received data:', data);
      
      const tableData = Array.isArray(data) ? data : [];
      
      if (table) {
        table.setData(tableData);
        
        if (tableData.length === 0) {
          handleEmptyTable();
        } else {
          table.updateColumnDefinition("Actions", {
            formatter: () => '<button class="edit-btn">Edit</button><button class="delete-btn">Delete</button>',
            cellClick: (e, cell) => {
              const row = cell.getRow();
              const data = row.getData();
              
              if (e.target.classList?.contains('delete-btn')) {
                if (confirm('Delete this reception log?')) {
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
                <!-- Clock face (always visible) -->
                <svg class="clock-face" width="24" height="24" viewBox="0 0 24 24" fill="none">
                  <circle cx="12" cy="12" r="11" stroke="#00d9ff" stroke-width="2" fill="#16213e"/>
                  <circle cx="12" cy="12" r="1.5" fill="#00d9ff"/>
                  <!-- Hour hand - larger to fill more space -->
                  <line x1="12" y1="12" x2="12" y2="5" stroke="#00d9ff" stroke-width="2.5" stroke-linecap="round"/>
                  <!-- Minute hand - larger to fill more space -->
                  <line x1="12" y1="12" x2="16.5" y2="12" stroke="#00d9ff" stroke-width="2" stroke-linecap="round"/>
                </svg>
                
                <!-- NOT symbol (only when disabled) -->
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
              placeholder="Additional notes about the reception..."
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
            {#if loading}Updating...{:else}Update Reception{/if}
          </button>
          <button type="button" on:click={resetForm} class="cancel-btn" disabled={loading}>
            Cancel
          </button>
        {:else}
          <button type="submit" disabled={loading}>
            {#if loading}Adding...{:else}Add Reception{/if}
          </button>
        {/if}
      </div>
    </form>
  </div>

  <div class="table-container">
    <!-- Always render the table element, just conditionally show loading state -->
    <div id="reception-table" class="reception-table">
      {#if !tableInitialized}
        <div class="loading">
          <div>Loading reception data...</div>
          <div class="loading-details">Initializing table</div>
        </div>
      {/if}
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
    min-width: 1024px; /* Changed to 1024px minimum width */
    overflow-x: auto; /* Allow horizontal scrolling if needed */
  }

  .app {
    padding: 10px;
    min-height: 100vh;
    max-width: 1400px;
    margin: 0 auto;
    min-width: 1024px; /* Changed to 1024px minimum width */
  }

  .header {
    text-align: center;
    margin-bottom: 10px;
    padding: 5px 0;
  }

  h1 {
    font-size: 1rem;
    margin-bottom: 10px;
    color: #00d9ff;
    text-shadow: 0 2px 4px rgba(0,0,0,0.3);
  }

  .header p {
    color: #a0a0a0;
    font-size: 1.1rem;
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
    margin-bottom: 20px;
    box-shadow: 0 6px 12px rgba(0,0,0,0.3);
    border: 2px solid #00d9ff;
    min-width: 984px; /* Adjusted to account for 1024px window */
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

  /* Clock button styles - FIXED POSITIONING */
  .date-time-group {
    position: relative;
    margin-left: 40px; /* Push everything right to make space for clock */
    width: 110px; /* Fixed width for date group */
  }

  .clock-container {
    position: absolute;
    left: -40px; /* Position inside the left border */
    top: 17px; /* Changed from 30px to 17px */
  }

  .clock-button {
    width: 34px; /* Match the height of input fields */
    height: 34px; /* Match the height of input fields */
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

  .time-group {
    margin-left: 40px; 
    width: 85px; 
  }

  .freq-group {
    margin-left: 40px; 
    width: 80px;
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
    max-height: 30px; /* Prevent dropdown from being too tall */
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
    grid-template-columns: 110px 85px 80px 90px 110px 70px 110px 1fr;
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

  .button-group {
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
    margin-top: 15px;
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
    min-width: 984px; /* Adjusted to match form width */
  }

  .table-container h2 {
    padding: 20px 25px 0;
    color: #00d9ff;
    font-size: 1.5rem;
  }

  .reception-table {
    padding: 0; /* Remove padding to eliminate blank space on sides */
    min-height: 400px;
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

  /* Tabulator styling - Remove padding and ensure full width */
  :global(#reception-table) {
    background: transparent;
    border: none;
    border-radius: 6px;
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

  /* Remove sort indicator from notes and actions columns */
  :global(.tabulator-col[field="notes"] .tabulator-col-sorter),
  :global(.tabulator-col[field="actions"] .tabulator-col-sorter) {
    display: none !important;
  }

  /* Make notes and actions columns not clickable for sorting */
  :global(.tabulator-col[field="notes"]),
  :global(.tabulator-col[field="actions"]) {
    pointer-events: none;
  }

  :global(.tabulator-col[field="notes"] .tabulator-col-title),
  :global(.tabulator-col[field="actions"] .tabulator-col-title) {
    pointer-events: none;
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
    padding: 6px 8px !important; /* Reduced vertical padding */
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

  /* Action buttons styling - remove padding and make compact */
  :global(.edit-btn), :global(.delete-btn) {
    padding: 4px 8px !important; /* Reduced padding */
    margin: 0 2px !important; /* Reduced margin */
    font-size: 11px !important; /* Smaller font */
    border-radius: 3px !important;
    border: none;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s;
    line-height: 1 !important;
    height: 22px !important; /* Fixed height */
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
    padding: 2px 4px !important; /* Minimal padding */
  }

  /* Field sizing - tighter layout */
  #dateUTC {
    width: 110px;
  }

  #timeUTC {
    width: 85px;
  }

  #frequency {
    width: 80px;
  }

  #callSign {
    width: 90px;
  }

  #city {
    width: 110px;
  }

  #state {
    width: 100%;
  }

  #country {
    width: 110px;
  }

  /* Prevent window from being resized smaller than minimum */
  @media (max-width: 1024px) {
    :global(body) {
      min-width: 1024px;
    }
    
    .app {
      min-width: 1024px;
    }
    
    .form-container {
      min-width: 984px;
    }
    
    .table-container {
      min-width: 984px;
    }
  }

  @media (max-width: 768px) {
    :global(body) {
      min-width: 1024px; /* Keep 1024px minimum */
    }
    
    .app {
      min-width: 1024px;
      padding: 10px;
    }
    
    .form-container {
      min-width: 984px;
    }
    
    .table-container {
      min-width: 984px;
    }
    
    h1 {
      font-size: 2rem;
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
    
    .reception-table {
      padding: 0;
    }
    
    :global(.tabulator) {
      font-size: 12px;
    }

    #dateUTC, #timeUTC, #frequency, #callSign, #city, #state, #country {
      width: 100%;
    }
  }

  @media (max-width: 480px) {
    :global(body) {
      min-width: 1024px; /* Keep 1024px minimum */
    }
    
    .app {
      min-width: 1024px;
    }
    
    .form-container {
      padding: 15px;
      min-width: 984px;
    }
    
    .table-container {
      min-width: 984px;
    }
    
    h1 {
      font-size: 1.75rem;
    }
    
    .header p {
      font-size: 1rem;
    }
  }
</style>