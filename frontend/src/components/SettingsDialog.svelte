<script>
  import { createEventDispatcher } from "svelte";
  import { GetConfig, SaveSettings } from "../../wailsjs/go/main/App.js";
  import { main } from "../../wailsjs/go/models";

  const dispatch = createEventDispatcher();

  // Settings state
  let settings = {
    rigControl: {
      host: "localhost",
      port: 4532,
      pollingInterval: 2000,
      reconnectionAttempts: 5,
      reconnectionInterval: 5000,
    },
    location: {
      description: "",
      latitude: "",
      longitude: "",
    },
    propagation: {
      greylineWidth: 1,
    },
    equipment: {
      receiver: "DefaultReceiver",
      antenna: "",
    },
  };

  let loading = true;
  let activeTab = "rigControl"; // Default to Rig Control tab

  // Load settings from app config when component mounts
  (async () => {
    try {
      const currentConfig = await GetConfig();
      if (currentConfig) {
        settings = currentConfig;
      }
    } catch (error) {
      console.error("Error loading config:", error);
    } finally {
      loading = false;
    }
  })();

  export let onCloseSettings;

  export function closeSettings() {
    if (onCloseSettings) {
      onCloseSettings();
    }
  }

  async function saveSettings() {
    try {
      // Convert the settings object to a Config instance to satisfy TypeScript requirements
      const configInstance = new main.Config(settings);
      await SaveSettings(configInstance);
      dispatch("closeSettings");
      if (onCloseSettings) {
        onCloseSettings();
      }
    } catch (error) {
      console.error("Error saving settings:", error);
    }
  }

  // Function to change active tab
  function changeTab(tabName) {
    activeTab = tabName;
  }
</script>

<div class="settings-dialog" role="document">
  {#if loading}
    <div>Loading settings...</div>
 {:else}
    <div class="settings-header">
      <h2 id="settings-dialog-title">Settings</h2>
    </div>

    <!-- Tab Navigation -->
    <div class="tab-navigation">
      <button
        class="tab-button {activeTab === 'rigControl' ? 'active' : ''}"
        on:click={() => changeTab("rigControl")}
      >
        Rig Control
      </button>
      <button
        class="tab-button {activeTab === 'location' ? 'active' : ''}"
        on:click={() => changeTab("location")}
      >
        Location
      </button>
      <button
        class="tab-button {activeTab === 'equipment' ? 'active' : ''}"
        on:click={() => changeTab("equipment")}
      >
        Equipment
      </button>
      <button
        class="tab-button {activeTab === 'propagation' ? 'active' : ''}"
        on:click={() => changeTab("propagation")}
      >
        Propagation
      </button>
    </div>

    <form class="settings-form" on:submit|preventDefault={saveSettings}>
      <!-- Rig Control Tab -->
      {#if activeTab === "rigControl"}
        <div class="tab-content">
          <div class="input-group">
            <label for="host" class="input-label">Host:</label>
            <input
              id="host"
              type="text"
              bind:value={settings.rigControl.host}
              placeholder="e.g., localhost"
              class="input-field"
            />
          </div>
          <div class="input-group">
            <label for="port" class="input-label">Port:</label>
            <input
              id="port"
              type="number"
              bind:value={settings.rigControl.port}
              placeholder="e.g., 4532"
              min="1"
              max="65535"
              on:input={(e) => {
                const target = e.target;
                if (target instanceof HTMLInputElement) {
                  let value = parseInt(target.value);
                  if (value < 1) {
                    settings.rigControl.port = 1;
                  } else if (value > 65535) {
                    settings.rigControl.port = 65535;
                  } else if (!isNaN(value)) {
                    settings.rigControl.port = value;
                  } else if (target.value === "") {
                    settings.rigControl.port = 1;
                  }
                }
              }}
              class="input-field appearance-textfield"
            />
          </div>
          <div class="input-group">
            <label for="pollingInterval" class="input-label">Polling Interval:</label>
            <input
              id="pollingInterval"
              type="number"
              bind:value={settings.rigControl.pollingInterval}
              placeholder="e.g., 2000"
              min="100"
              max="10000"
              class="input-field appearance-textfield"
            />
            <span>ms</span>
          </div>
          <div class="input-group">
            <label for="reconnectionAttempts" class="input-label">Reconnection Attempts:</label>
            <input
              id="reconnectionAttempts"
              type="number"
              bind:value={settings.rigControl.reconnectionAttempts}
              placeholder="e.g., 5"
              min="1"
              max="20"
              class="input-field"
            />
          </div>
          <div class="input-group">
            <label for="reconnectionInterval" class="input-label">Reconnection Interval:</label>
            <input
              id="reconnectionInterval"
              type="number"
              bind:value={settings.rigControl.reconnectionInterval}
              placeholder="e.g., 5000"
              min="1000"
              max="60000"
              class="input-field"
            />
            <span>ms</span>
          </div>
        </div>
      {/if}

      <!-- Location Tab -->
      {#if activeTab === "location"}
        <div class="tab-content">
          <div class="input-group">
            <label for="description" class="input-label">Description:</label>
            <input
              id="description"
              type="text"
              bind:value={settings.location.description}
              placeholder="e.g., Home station location"
              class="input-field"
            />
          </div>
          <div class="input-group">
            <label for="latitude" class="input-label">Latitude:</label>
            <input
              id="latitude"
              type="text"
              bind:value={settings.location.latitude}
              placeholder="e.g., 45.4215"
              class="input-field"
            />
          </div>
          <div class="input-group">
            <label for="longitude" class="input-label">Longitude:</label>
            <input
              id="longitude"
              type="text"
              bind:value={settings.location.longitude}
              placeholder="e.g., -75.6972"
              class="input-field"
            />
          </div>
        </div>
      {/if}

      <!-- Equipment Tab -->
      {#if activeTab === "equipment"}
        <div class="tab-content">
          <div class="input-group">
            <label for="receiver" class="input-label">Receiver:</label>
            <input
              id="receiver"
              type="text"
              bind:value={settings.equipment.receiver}
              placeholder="e.g., SDR Receiver"
              class="input-field"
            />
          </div>
          <div class="input-group">
            <label for="antenna" class="input-label">Antenna:</label>
            <input
              id="antenna"
              type="text"
              bind:value={settings.equipment.antenna}
              placeholder="e.g., Dipole, Vertical, etc."
              class="input-field"
            />
          </div>
        </div>
      {/if}

      <!-- Propagation Tab -->
      {#if activeTab === "propagation"}
        <div class="tab-content">
          <div class="input-group">
            <label for="greylineWidth" class="input-label">Greyline Width:</label>
            <input
              id="greylineWidth"
              type="number"
              bind:value={settings.propagation.greylineWidth}
              min="1"
              max="10"
              class="input-field"
            />
          </div>
        </div>
      {/if}

      <div class="button-group">
        <button type="submit" class="save-button">Save Settings</button>
        <button type="button" on:click={closeSettings} class="cancel-button">Cancel</button>
      </div>
    </form>
  {/if}
</div>

<style>
  .settings-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 15px;
  }

  .tab-navigation {
    display: flex;
    border-bottom: 1px solid #ddd;
    margin-bottom: 15px;
  }

  .tab-button {
    padding: 10px 15px;
    border: none;
    background: #f5f5f5;
    cursor: pointer;
    border-radius: 4px 4px 0 0;
    margin-right: 2px;
    font-weight: bold;
    font-size: 12pt;
    color: black;
 }

  .tab-button.active {
    background: #888;
  }

  .settings-form {
    display: flex;
    flex-direction: column;
    gap: 15px;
  }

  .tab-content {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-height: 200px;
  }

  .input-group {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .input-label {
    min-width: 80px;
  }

  .input-field {
    flex: 1;
    padding: 8px;
    box-sizing: border-box;
    font-size: 12pt;
  }

  .button-group {
    display: flex;
    gap: 10px;
    margin-top: 15px;
  }

  .save-button {
    background: #4caf50;
    padding: 8px 16px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
  }

  .cancel-button {
    background: #f44336;
    padding: 8px 16px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
  }

  input[type="number"]::-webkit-outer-spin-button,
  input[type="number"]::-webkit-inner-spin-button {
    -webkit-appearance: none;
    margin: 0;
  }

  input[type="number"] {
    -moz-appearance: textfield;
    appearance: textfield;
  }

  .input-field.appearance-textfield {
    appearance: textfield;
    -moz-appearance: textfield;
  }
</style>
