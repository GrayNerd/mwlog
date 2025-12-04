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

<div class="settings-dialog">
  {#if loading}
    <div>Loading settings...</div>
  {:else}
    <div
      style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 15px;"
    >
      <h2>Settings</h2>
    </div>

    <!-- Tab Navigation -->
    <div
      class="tab-navigation"
      style="display: flex; border-bottom: 1px solid #ddd; margin-bottom: 15px;"
    >
      <button
        class="tab-button {activeTab === 'rigControl' ? 'active' : ''}"
        on:click={() => changeTab("rigControl")}
        style="
          padding: 10px 15px;
          border: none;
          background: {activeTab === 'rigControl' ? '#888' : '#f5f5f5'};
          cursor: pointer;
          border-radius: 4px 4px 0 0;
          margin-right: 2px;
          font-weight: bold;
          font-size: 12pt;
          color: black;
        "
      >
        Rig Control
      </button>
      <button
        class="tab-button {activeTab === 'location' ? 'active' : ''}"
        on:click={() => changeTab("location")}
        style="
          padding: 10px 15px;
          border: none;
          background: {activeTab === 'location' ? '#888' : '#f5f5f5'};
          cursor: pointer;
          border-radius: 4px 4px 0 0;
          margin-right: 2px;
          font-weight: bold;
          font-size: 12pt;
          color: black;
        "
      >
        Location
      </button>
      <button
        class="tab-button {activeTab === 'equipment' ? 'active' : ''}"
        on:click={() => changeTab("equipment")}
        style="
          padding: 10px 15px; 
          border: none; 
          background: {activeTab === 'equipment' ? '#888' : '#f5f5f5'}; 
          cursor: pointer; 
          border-radius: 4px 4px 0 0;
          margin-right: 2px;
          font-weight: bold;
          font-size: 12pt;
          color: black;
        "
      >
        Equipment
      </button>
      <button
        class="tab-button {activeTab === 'propagation' ? 'active' : ''}"
        on:click={() => changeTab("propagation")}
        style="
          padding: 10px 15px;
          border: none;
          background: {activeTab === 'propagation' ? '#888' : '#f5f5f5'};
          cursor: pointer;
          border-radius: 4px 4px 0 0;
          margin-right: 2px;
          font-weight: bold;
          font-size: 12pt;
          color: black;
        "
      >
        Propagation
      </button>
    </div>

    <form
      on:submit|preventDefault={saveSettings}
      style="display: flex; flex-direction: column; gap: 15px;"
    >
      <!-- Rig Control Tab -->
      {#if activeTab === "rigControl"}
        <div style="display: flex; flex-direction: column; gap: 8px; min-height: 200px;">
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Host:</label>
            <input
              type="text"
              bind:value={settings.rigControl.host}
              placeholder="e.g., localhost"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Port:</label>
            <input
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
              style="flex: 1; padding: 8px; box-sizing: border-box; appearance: textfield; -moz-appearance: textfield; font-size: 12pt;"
            />
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Polling Interval:</label>
            <input
              type="number"
              bind:value={settings.rigControl.pollingInterval}
              placeholder="e.g., 2000"
              min="100"
              max="10000"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
            <span>ms</span>
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Reconnection Attempts:</label>
            <input
              type="number"
              bind:value={settings.rigControl.reconnectionAttempts}
              placeholder="e.g., 5"
              min="1"
              max="20"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Reconnection Interval:</label>
            <input
              type="number"
              bind:value={settings.rigControl.reconnectionInterval}
              placeholder="e.g., 5000"
              min="1000"
              max="60000"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
            <span>ms</span>
          </div>
        </div>
      {/if}

      <!-- Location Tab -->
      {#if activeTab === "location"}
        <div style="display: flex; flex-direction: column; gap: 8px; min-height: 200px;">
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Description:</label>
            <input
              type="text"
              bind:value={settings.location.description}
              placeholder="e.g., Home station location"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Latitude:</label>
            <input
              type="text"
              bind:value={settings.location.latitude}
              placeholder="e.g., 45.4215"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Longitude:</label>
            <input
              type="text"
              bind:value={settings.location.longitude}
              placeholder="e.g., -75.6972"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
        </div>
      {/if}

      <!-- Equipment Tab -->
      {#if activeTab === "equipment"}
        <div style="display: flex; flex-direction: column; gap: 8px; min-height: 200px;">
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Receiver:</label>
            <input
              type="text"
              bind:value={settings.equipment.receiver}
              placeholder="e.g., SDR Receiver"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Antenna:</label>
            <input
              type="text"
              bind:value={settings.equipment.antenna}
              placeholder="e.g., Dipole, Vertical, etc."
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
        </div>
      {/if}

      <!-- Propagation Tab -->
      {#if activeTab === "propagation"}
        <div style="display: flex; flex-direction: column; gap: 8px; min-height: 200px;">
          <div style="display: flex; align-items: center; gap: 8px;">
            <label style="min-width: 80px;">Greyline Width:</label>
            <input
              type="number"
              bind:value={settings.propagation.greylineWidth}
              min="1"
              max="10"
              style="flex: 1; padding: 8px; box-sizing: border-box; font-size: 12pt;"
            />
          </div>
        </div>
      {/if}

      <div style="display: flex; gap: 10px; margin-top: 15px;">
        <button
          type="submit"
          style="background: #4caf50; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer;"
          >Save Settings</button
        >
        <button
          type="button"
          on:click={closeSettings}
          style="background: #f4436; padding: 8px 16px; border: none; border-radius: 4px; cursor: pointer;"
          >Cancel</button
        >
      </div>
    </form>
  {/if}
</div>

<style>
  input[type="number"]::-webkit-outer-spin-button,
  input[type="number"]::-webkit-inner-spin-button {
    -webkit-appearance: none;
    margin: 0;
  }

  input[type="number"] {
    -moz-appearance: textfield;
    appearance: textfield;
  }
</style>
