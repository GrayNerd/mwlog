<script>
  // Settings window logic. Four tabs (Radio, Location, Equipment, Propagation)
  // over the shared Cancel/Save footer. The Radio tab mirrors the Frequency
  // Browser application: the rig is described completely and the backend
  // starts or restarts the rigctld daemon from these values when Save is
  // pressed, reporting hamlib's own error when it refuses.
  import {
    GetSettings,
    SaveSettings,
    GetRigModels,
    GetSerialPorts,
    GetDaemonStatus,
    GetRigctlVersion,
  } from "../../bindings/mwlog/app.js";
  import { Window } from "@wailsio/runtime";
  import { onMount, tick } from "svelte";
  import { applyTheme, DEFAULT_THEME, THEME_OPTIONS } from "../theme.js";

  const DEFAULT_REMOTE_ADDRESS = "localhost:4532";
  const pollChoices = [250, 500, 1000, 2000, 5000];
  const baudChoices = [
    1200, 2400, 4800, 9600, 14400, 19200, 28800, 38400, 57600, 76800, 115200,
  ];

  let loading = true;
  let saving = false;
  let settingsWindow;
  let layoutReady = false;
  let windowSized = false;
  let fitAttempts = 0;
  let message = "";
  let messageIsError = false;
  let activeTab = "radio"; // Default to Radio tab

  // The settings as last loaded or saved; the form edits `settings` and Save
  // sends the whole object back.
  let clean = null;
  let settings = {
    radioAddress: "localhost:4532",
    rigModel: 0,
    remoteAddress: DEFAULT_REMOTE_ADDRESS,
    serialPort: "",
    baudRate: 19200,
    dataBits: "",
    stopBits: "",
    handshake: "",
    dtr: "",
    rts: "",
    pollIntervalMs: 2000,
    theme: DEFAULT_THEME,
    location: { description: "", latitude: "", longitude: "" },
    propagation: { greylineWidth: 1 },
    equipment: { receiver: "", antenna: "" },
  };

  // Rig list grouped by manufacturer: [{ mfg, models: [{id, model, portType}] }]
  let rigGroups = [];
  // Port type per rig model ("RS-232", "Network link", "None", ...), from the
  // rig list. A backend with no serial port must not be given one: rigctld
  // would start and then never answer, which shows up as an i/o timeout on
  // every tune.
  let rigPortTypes = new Map();
  let savedModelMissing = 0; // keep a saved rig selectable when hamlib dropped it

  let serialPorts = [];
  let hamlibVersion = "";
  let daemonHint = ""; // tooltip on the Save button

  function show(text, isError) {
    message = text;
    messageIsError = isError;
  }

  // A network backend (hamlib's NET rigctl, or any other network link) is
  // driven by the address of another rigctld rather than by a serial device,
  // so the CAT control box swaps its serial controls for a host:port field.
  $: networkBackend =
    rigPortTypes.get(Number(settings.rigModel)) === "Network link";

  // When measuring the window height the Radio tab is forced into its
  // tallest form (serial port controls plus every serial parameter), so the
  // fixed-size window is tall enough whichever backend is saved. Otherwise a
  // network rig would measure a short tab and leave the serial layout clipped
  // after the rig is changed.
  let measuringRadio = false;

  // A backend with no port at all ("None") cannot take a serial port either,
  // but it does not take a network address: it has nothing to configure.
  $: noPortBackend = rigPortTypes.get(Number(settings.rigModel)) === "None";

  // Which CAT-control fields to render. During the one-time height
  // measurement the serial form is shown even when the saved rig is a
  // network backend.
  $: showSerialControls =
    measuringRadio || (!networkBackend && !noPortBackend);
  $: showNetworkControls = !measuringRadio && networkBackend;

  // Preview the theme as soon as it is picked, so the window shows the
  // choice before it is saved. The main window follows the saved value when
  // Save is pressed (the backend emits themeChanged).
  $: if (!loading) applyTheme(settings.theme);

  // Fills the Rig dropdown from Hamlib's own model list, grouped by
  // manufacturer. The option value is hamlib's internal model number, which is
  // exactly what rigctld's -m option takes.
  async function loadRigModels() {
    let models = [];
    try {
      models = (await GetRigModels()) || [];
    } catch (err) {
      show(`Could not read the rig list from hamlib: ${err.message || err}`, true);
    }

    const portTypes = new Map();
    for (const model of models) {
      if (model && model.portType) {
        portTypes.set(Number(model.id), model.portType);
      }
    }
    rigPortTypes = portTypes;

    const groups = [];
    const byMfg = new Map();
    for (const model of models) {
      const mfg = model.mfg || "Other";
      if (!byMfg.has(mfg)) {
        const group = { mfg, models: [] };
        byMfg.set(mfg, group);
        groups.push(group);
      }
      byMfg.get(mfg).models.push(model);
    }

    // Keep the saved rig selectable even when this hamlib build no longer
    // lists it, so saving another field cannot silently drop it.
    savedModelMissing = 0;
    if (
      settings.rigModel > 0 &&
      !models.some((m) => Number(m.id) === Number(settings.rigModel))
    ) {
      savedModelMissing = settings.rigModel;
      groups.push({
        mfg: "Saved (not in this hamlib build)",
        models: [{ id: settings.rigModel, model: `Model ${settings.rigModel}`, portType: "" }],
      });
    }

    rigGroups = groups;
  }

  // Fills the Serial Port dropdown from the devices this machine exposes,
  // keeping a saved port that is currently unplugged so the setting is not
  // lost.
  async function loadSerialPorts() {
    let ports = [];
    try {
      ports = (await GetSerialPorts()) || [];
    } catch (err) {
      console.warn("Could not list serial ports:", err);
    }
    if (
      settings.serialPort &&
      !ports.some((p) => p.path === settings.serialPort)
    ) {
      ports = [
        { path: settings.serialPort, label: `${settings.serialPort} (not connected)` },
        ...ports,
      ];
    }
    serialPorts = ports;
  }

  // Shows which Hamlib is installed, from `rigctl -V`. This is the hamlib the
  // daemon will be started from, so it explains which rig models are
  // available.
  async function loadHamlibVersion() {
    try {
      hamlibVersion = (await GetRigctlVersion()) || "";
    } catch (err) {
      hamlibVersion = "Hamlib version unavailable";
      console.warn("Could not read the rigctl version:", err);
    }
  }

  // The Save button carries the daemon state as a tooltip, so the "external
  // daemon is not restarted" warning is visible where it matters.
  async function refreshDaemonStatus() {
    try {
      const status = await GetDaemonStatus();
      if (!status || !status.running) {
        daemonHint =
          "No rigctld daemon is running. Save starts one with these settings.";
        return;
      }
      const owner = status.owned
        ? `started by this app (pid ${status.pid})`
        : "already running, not started by this app";
      daemonHint =
        `rigctld is listening on ${status.address} - ${owner}.` +
        (status.note ? ` ${status.note}` : "");
    } catch (err) {
      daemonHint = "";
      console.warn("Could not read the daemon status:", err);
    }
  }

  // Loads the persisted settings into the form and fills every dropdown.
  async function loadCurrent() {
    try {
      const current = await GetSettings();
      clean = current;
      settings = { ...current };
      if (!settings.remoteAddress) {
        settings.remoteAddress = DEFAULT_REMOTE_ADDRESS;
      }
      await loadRigModels();
      await loadSerialPorts();
      show("", false);
      refreshDaemonStatus();
      await loadHamlibVersion();
    } catch (err) {
      show(`Failed to load current settings: ${err.message || err}`, true);
    } finally {
      loading = false;
      fitWindowToContent();
    }
  }

  // Reads the editable fields, clearing the serial/network values that do not
  // apply to the chosen backend so they are not persisted stale.
  function collect() {
    const network = networkBackend;
    const noPort = noPortBackend;
    return {
      ...settings,
      serialPort: network || noPort ? "" : settings.serialPort,
      remoteAddress: network ? (settings.remoteAddress || "").trim() : "",
    };
  }

  // SaveSettings restarts the daemon and reverts everything when it cannot
  // start, so hamlib's own explanation can be shown as-is.
  async function saveSettings() {
    if (saving) return;
    if (!settings.rigModel) {
      show("Choose your rig before saving.", true);
      return;
    }
    saving = true;
    show("", false);
    try {
      const saved = collect();
      await SaveSettings(saved);
      clean = saved;
      closeWindow();
    } catch (err) {
      show(err.message || String(err), true);
      refreshDaemonStatus();
    } finally {
      saving = false;
    }
  }

  // When the rig changes, make sure the CAT control box swaps serial and
  // network controls immediately, and pre-fill the network address once.
  function onRigChange() {
    const network =
      rigPortTypes.get(Number(settings.rigModel)) === "Network link";
    const noPort = rigPortTypes.get(Number(settings.rigModel)) === "None";
    if (network) {
      settings.serialPort = "";
      if (!(settings.remoteAddress || "").trim()) {
        settings.remoteAddress = DEFAULT_REMOTE_ADDRESS;
      }
    } else if (noPort) {
      settings.serialPort = "";
      settings.remoteAddress = "";
    }
  }

  // Close the native window this component is running in
  function closeWindow() {
    Window.Close();
  }

  // Size the window once to the Radio tab, the longest tab, so there is no
  // empty space above the buttons there and the window stays put as the user
  // switches tabs.
  async function fitWindowToContent() {
    await tick();
    if (!settingsWindow || loading || !layoutReady || windowSized) return;
    // Measure the Radio tab in its tallest form: serial port settings are
    // shown even when the saved rig is a network or port-less backend, so the
    // locked window can display them if the user picks a serial rig later.
    measuringRadio = true;
    await tick();
    // Release the viewport-filling height briefly so the content's natural
    // height can be measured.
    settingsWindow.style.height = "auto";
    const height = Math.ceil(settingsWindow.getBoundingClientRect().height);
    settingsWindow.style.height = "";
    measuringRadio = false;
    await tick();
    if (!height) {
      // The webview may not have laid the content out yet; retry.
      if (fitAttempts++ < 20) {
        setTimeout(fitWindowToContent, 50);
      }
      return;
    }
    windowSized = true;
    try {
      // Wails/GTK sizes the window by its content area, so no window-frame
      // chrome needs to be added here.
      const targetHeight = height;
      await Window.SetSize(640, targetHeight);
      // Lock the size so moving the window to a monitor with a different
      // scale/reflow cannot change it again.
      await Window.SetMinSize(640, targetHeight);
      await Window.SetMaxSize(640, targetHeight);
      // Keep the content invisible until the resize has actually been applied,
      // then reveal it.
      await new Promise((resolve) => setTimeout(resolve, 150));
      settingsWindow.style.opacity = "1";
    } catch (err) {
      console.warn("Could not resize the settings window:", err);
    }
  }

  // Handle Escape key to close the settings window
  function handleKeydown(event) {
    if (event.key === "Escape") {
      closeWindow();
    }
  }

  // Function to change active tab
  function changeTab(tabName) {
    activeTab = tabName;
  }

  // The Go side nudges the window once to force the initial WebKit layout;
  // after that has settled, size the window to the visible tab.
  onMount(() => {
    setTimeout(() => {
      layoutReady = true;
      fitWindowToContent();
    }, 350);
    // Never leave the dialog invisible if sizing failed for any reason.
    setTimeout(() => {
      if (settingsWindow) {
        settingsWindow.style.opacity = "1";
      }
    }, 3000);
  });

  loadCurrent();
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="settings-window" bind:this={settingsWindow}>
  {#if loading}
    <div class="settings-loading">Loading settings...</div>
  {:else}
    <!-- Tab Navigation -->
    <div class="tab-navigation">
      <button
        class="tab-button {activeTab === 'radio' ? 'active' : ''}"
        on:click={() => changeTab("radio")}
      >
        Radio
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
      <button
        class="tab-button {activeTab === 'appearance' ? 'active' : ''}"
        on:click={() => changeTab("appearance")}
      >
        Appearance
      </button>
    </div>

    <form class="settings-form" on:submit|preventDefault={saveSettings}>
      <div class="settings-body">
      <!-- Radio tab: the rig is described completely, and the app starts (or
           restarts) the rigctld daemon from these values when Save is
           pressed. -->
      {#if activeTab === "radio"}
        <div class="tab-content">
          <!-- Rig list and polling share one line: the rig needs room for
               long model names, polling only needs a few characters. -->
          <div class="rig-row">
            <div class="input-group rig-field">
              <label for="rig" class="input-label">Rig:</label>
              <select id="rig" class="input-field" bind:value={settings.rigModel}
                      on:change={onRigChange}>
                <option value={0}>Select a rig...</option>
                {#each rigGroups as group (group.mfg)}
                  <optgroup label={group.mfg}>
                    {#each group.models as model (model.id)}
                      <option value={Number(model.id)}>{model.model}</option>
                    {/each}
                  </optgroup>
                {/each}
              </select>
            </div>
            <div class="input-group poll-field">
              <label for="poll-interval" class="input-label">Polling:</label>
              <select id="poll-interval" class="input-field"
                      bind:value={settings.pollIntervalMs}>
                {#each pollChoices as choice (choice)}
                  <option value={choice}>{choice} ms</option>
                {/each}
                <option value={0}>Never</option>
              </select>
            </div>
          </div>

          <fieldset class="settings-group">
            <legend>CAT control</legend>

            <!-- Serial rigs get a device list; a network backend (hamlib's
                 NET rigctl) gets the address of the daemon it controls.
                 Only one of the two is ever shown. -->
            {#if showSerialControls}
              <div class="input-group">
                <label for="serial-port" class="input-label">Serial Port:</label>
                <select id="serial-port" class="input-field"
                        bind:value={settings.serialPort}>
                  <option value="">None (network or virtual rig)</option>
                  {#each serialPorts as port (port.path)}
                    <option value={port.path}>{port.label || port.path}</option>
                  {/each}
                </select>
              </div>
            {/if}

            {#if showNetworkControls}
              <div class="input-group">
                <label for="network-address" class="input-label">Network Server:</label>
                <input
                  id="network-address"
                  class="input-field"
                  type="text"
                  placeholder="localhost:4532"
                  spellcheck="false"
                  bind:value={settings.remoteAddress}
                />
              </div>
              <p class="hint">host:port of the rigctld daemon to control</p>
            {/if}

            {#if showSerialControls}
              <fieldset class="settings-group">
                <legend>Serial Port Parameters</legend>

                <div class="input-group">
                  <label for="baud-rate" class="input-label">Baud Rate:</label>
                  <select id="baud-rate" class="input-field"
                          bind:value={settings.baudRate}>
                    {#each baudChoices as choice (choice)}
                      <option value={choice}>{choice}</option>
                    {/each}
                  </select>
                </div>

                <fieldset class="settings-group">
                  <legend>Data Bits</legend>
                  <div class="radio-row">
                    <label><input type="radio" name="data-bits" value="" bind:group={settings.dataBits} /><span>Default</span></label>
                    <label><input type="radio" name="data-bits" value="7" bind:group={settings.dataBits} /><span>Seven</span></label>
                    <label><input type="radio" name="data-bits" value="8" bind:group={settings.dataBits} /><span>Eight</span></label>
                  </div>
                </fieldset>

                <fieldset class="settings-group">
                  <legend>Stop Bits</legend>
                  <div class="radio-row">
                    <label><input type="radio" name="stop-bits" value="" bind:group={settings.stopBits} /><span>Default</span></label>
                    <label><input type="radio" name="stop-bits" value="1" bind:group={settings.stopBits} /><span>One</span></label>
                    <label><input type="radio" name="stop-bits" value="2" bind:group={settings.stopBits} /><span>Two</span></label>
                  </div>
                </fieldset>

                <fieldset class="settings-group">
                  <legend>Handshake</legend>
                  <div class="radio-row">
                    <label><input type="radio" name="handshake" value="" bind:group={settings.handshake} /><span>Default</span></label>
                    <label><input type="radio" name="handshake" value="None" bind:group={settings.handshake} /><span>None</span></label>
                    <label><input type="radio" name="handshake" value="XONXOFF" bind:group={settings.handshake} /><span>XON/XOFF</span></label>
                    <label><input type="radio" name="handshake" value="Hardware" bind:group={settings.handshake} /><span>Hardware</span></label>
                  </div>
                </fieldset>

                <fieldset class="settings-group">
                  <legend>Force Control Lines</legend>
                  <div class="control-lines-row">
                    <div class="input-group">
                      <label for="dtr" class="control-label">DTR:</label>
                      <select id="dtr" class="input-field" bind:value={settings.dtr}>
                        <option value=""></option>
                        <option value="High">High</option>
                        <option value="Low">Low</option>
                      </select>
                    </div>
                    <div class="input-group">
                      <label for="rts" class="control-label">RTS:</label>
                      <select id="rts" class="input-field" bind:value={settings.rts}>
                        <option value=""></option>
                        <option value="High">High</option>
                        <option value="Low">Low</option>
                      </select>
                    </div>
                  </div>
                </fieldset>
              </fieldset>
            {/if}
          </fieldset>

          <p class="hint hamlib-version" title="Hamlib (rigctl) version">
            {hamlibVersion}
          </p>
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
              class="input-field"
              bind:value={settings.location.description}
              placeholder="e.g., Home station location"
            />
          </div>
          <div class="input-group">
            <label for="latitude" class="input-label">Latitude:</label>
            <input
              id="latitude"
              type="text"
              class="input-field coordinate-field"
              bind:value={settings.location.latitude}
              placeholder="e.g., 45.4215"
            />
          </div>
          <div class="input-group">
            <label for="longitude" class="input-label">Longitude:</label>
            <input
              id="longitude"
              type="text"
              class="input-field coordinate-field"
              bind:value={settings.location.longitude}
              placeholder="e.g., -75.6972"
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
              class="input-field"
              bind:value={settings.equipment.receiver}
              placeholder="e.g., SDR Receiver"
            />
          </div>
          <div class="input-group">
            <label for="antenna" class="input-label">Antenna:</label>
            <input
              id="antenna"
              type="text"
              class="input-field"
              bind:value={settings.equipment.antenna}
              placeholder="e.g., Dipole, Vertical, etc."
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
              class="input-field single-digit-field"
              bind:value={settings.propagation.greylineWidth}
              min="1"
              max="9"
            />
          </div>
        </div>
      {/if}

      <!-- Appearance Tab -->
      {#if activeTab === "appearance"}
        <div class="tab-content">
          <div class="input-group">
            <label for="theme" class="input-label">Theme:</label>
            <select id="theme" class="input-field" bind:value={settings.theme}>
              {#each THEME_OPTIONS as option (option.value)}
                <option value={option.value}>{option.label}</option>
              {/each}
            </select>
          </div>
          <p class="hint appearance-hint">
            Applies to the main window when the settings are saved.
          </p>
        </div>
      {/if}

      {#if message}
        <p class="message {messageIsError ? 'error' : ''}" role="alert">{message}</p>
      {/if}
      </div>

      <div class="button-group">
        <button type="button" on:click={closeWindow} class="cancel-button">Cancel</button>
        <button type="submit" class="save-button" disabled={saving}
                title={daemonHint}>
          {saving ? "Saving..." : "Save Settings"}
        </button>
      </div>
    </form>
  {/if}
</div>

<style>
  /* Full-window layout for the standalone settings window */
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

  .settings-window {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    padding: 14px 20px 10px;
    box-sizing: border-box;
    color: var(--fg);
    background-color: var(--bg);
    /* Hidden until the one-time content-based resize has completed. */
    opacity: 0;
  }

  .settings-loading {
    margin: auto;
    font-size: 14pt;
  }

  .tab-navigation {
    display: flex;
    border-bottom: 1px solid var(--border-strong);
    margin-bottom: 14px;
  }

  .tab-button {
    padding: 9px 14px;
    border: none;
    background: var(--bg-panel);
    color: var(--fg);
    cursor: pointer;
    border-radius: 4px 4px 0 0;
    margin-right: 2px;
    font-weight: bold;
    font-size: 11pt;
  }

  .tab-button.active {
    background: var(--bg-header);
    color: var(--accent);
  }

  .settings-form {
    display: flex;
    flex-direction: column;
    gap: 12px;
    flex: 1;
    min-height: 0;
  }

  .settings-body {
    flex: 1;
    overflow-y: auto;
    min-height: 0;
    /* Room for the focus ring of the first field, which would otherwise be
     * clipped by the scroll container. */
    padding: 4px 2px 2px;
  }

  .tab-content {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .input-group {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .input-label {
    min-width: 110px;
  }

  .control-label {
    min-width: 32px;
  }

  .input-field {
    flex: 1;
    padding: 7px;
    box-sizing: border-box;
    font-size: 11pt;
    color: var(--fg);
    background: var(--bg-panel);
    border: 1px solid var(--border);
    min-width: 0;
  }

  select.input-field {
    height: 2.2rem;
  }

  #baud-rate {
    flex: 0 0 auto;
    width: auto;
  }

  /* Coordinates only need room for a sign, three digits and a fraction. */
  .input-field.coordinate-field {
    flex: 0 0 auto;
    width: 13ch;
  }

  /* The greyline width is a single digit. */
  .input-field.single-digit-field {
    flex: 0 0 auto;
    width: 4.5ch;
  }

  .settings-group {
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    padding: 6px 12px 8px;
    margin: 3px 0;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .settings-group legend {
    /* A fieldset with display:flex makes its legend a flex item; default
     * align-items:stretch would stretch it full-width and erase the top
     * border (the legend's width is gapped out of the border by spec). */
    font-weight: bold;
    color: var(--accent);
    font-size: 10pt;
    padding: 0 4px;
    display: inline-block;
    width: auto;
    align-self: flex-start;
  }

  .rig-row {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .rig-row .rig-field {
    flex: 1 1 auto;
    min-width: 0;
  }

  .rig-row .rig-field .input-label {
    min-width: auto;
  }

  .rig-row .poll-field {
    flex: 0 0 auto;
  }

  .rig-row .poll-field .input-label {
    min-width: auto;
  }

  .rig-row .poll-field .input-field {
    flex: 0 0 auto;
    width: auto;
  }

  .radio-row {
    display: flex;
    gap: 16px;
    flex-wrap: wrap;
  }

  .radio-row label {
    display: flex;
    align-items: center;
    gap: 5px;
    cursor: pointer;
  }

  .control-lines-row {
    display: flex;
    gap: 16px;
  }

  .control-lines-row .input-group {
    flex: 1;
  }

  .hint {
    font-size: 9pt;
    opacity: 0.75;
    margin: 2px 0 0 122px;
    overflow-wrap: anywhere;
  }

  .hamlib-version {
    margin: 2px 0 0 0;
  }

  .message {
    font-weight: bold;
    margin: 6px 0 0 0;
    min-height: 1.2em;
  }

  .message.error {
    color: var(--danger);
  }

  .button-group {
    display: flex;
    justify-content: flex-end;
    gap: 10px;
    margin-top: 0;
  }

  .save-button {
    background: var(--success);
    padding: 8px 16px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    color: white;
    font-weight: bold;
  }

  .save-button:disabled {
    background: var(--success-dark);
    cursor: wait;
  }

  .cancel-button {
    background: var(--danger);
    padding: 8px 16px;
    border: none;
    border-radius: 4px;
    cursor: pointer;
    color: white;
    font-weight: bold;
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
</style>
