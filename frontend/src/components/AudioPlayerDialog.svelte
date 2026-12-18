<script>
  import { onMount } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import {
    DeleteAudioAttachment,
    GetAudioAttachmentDataURL,
    GetAudioPlayerTarget,
  } from "../../bindings/mwlog/app.js";
  import { applyTheme } from "../theme.js";

  // The logging whose audio is shown. It differs per logging, so the player is
  // retargeted when an open window is reused for a different one.
  let loggingID = $state(0);
  let audioUrl = $state("");
  let audioElement = $state();
  let message = $state("");
  let messageIsError = $state(false);
  let busy = $state(false);
  // Playback preferences survive a retarget, so opening another logging keeps
  // the volume the user already chose.
  let volume = $state(1);
  let muted = $state(false);
  let unsubscribeTheme = null;
  let unsubscribeTarget = null;
  let unsubscribeStop = null;

  // The native media control only offers mute, so the window carries its own
  // volume slider. Keep the element in step with volume/muted.
  $effect(() => {
    if (!audioElement) return;
    audioElement.volume = volume;
    audioElement.muted = muted;
  });

  // stopPlayback halts the audio element. It runs before the window goes away
  // so closing the dialog never leaves the clip playing.
  function stopPlayback() {
    if (audioElement) {
      audioElement.pause();
    }
  }

  // Closing from the window manager (the title-bar X) is the one path this
  // component's own handlers never see, and Wails' Linux backend reports it with
  // a different event depending on version. So also listen for the page being
  // torn down or hidden and stop playback then. These fire regardless of which
  // Wails event (if any) is delivered, so the audio cannot outlive the window.
  function addCloseSafeguards() {
    window.addEventListener("pagehide", stopPlayback);
    window.addEventListener("beforeunload", stopPlayback);

    const onVisibility = () => {
      if (document.visibilityState === "hidden") {
        stopPlayback();
      }
    };
    document.addEventListener("visibilitychange", onVisibility);

    return () => {
      window.removeEventListener("pagehide", stopPlayback);
      window.removeEventListener("beforeunload", stopPlayback);
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }

  let removeCloseSafeguards = () => {};

  // closeWindow stops playback, then closes the window.
  function closeWindow() {
    stopPlayback();
    Window.Close();
  }

  function toggleMute() {
    muted = !muted;
  }

  /** @param {Event} event */
  function handleVolumeInput(event) {
    const value = Number(/** @type {HTMLInputElement} */ (event.target).value);
    volume = Number.isFinite(value) ? value : 1;
    // Moving the slider is an explicit request to hear something.
    if (volume > 0) {
      muted = false;
    }
  }

  // volumeLabel reports the level as a percentage, and "Muted" when silenced.
  let volumeLabel = $derived(muted ? "Muted" : `${Math.round(volume * 100)}%`);

  // Transport state for the hand-built player row. The native WebKit control
  // cannot have its extra buttons (15 s skip, mute, gear) removed, so the row
  // is built from primitives with only play/pause, the times and the seek bar.
  let playing = $state(false);
  let currentTime = $state(0);
  let duration = $state(0);

  function togglePlay() {
    if (!audioElement) return;
    if (audioElement.paused) {
      audioElement.play().catch((err) => {
        console.warn("Audio playback failed:", err);
      });
    } else {
      audioElement.pause();
    }
  }

  function handleTimeUpdate() {
    if (audioElement) {
      currentTime = audioElement.currentTime;
    }
  }

  function handleLoadedMetadata() {
    if (audioElement && Number.isFinite(audioElement.duration)) {
      duration = audioElement.duration;
    }
  }

  /** @param {Event} event */
  function handleSeekInput(event) {
    const value = Number(/** @type {HTMLInputElement} */ (event.target).value);
    if (!Number.isFinite(value)) return;
    currentTime = value;
    if (audioElement) {
      audioElement.currentTime = value;
    }
  }

  // formatTime renders seconds as h:mm:ss (h dropped below an hour).
  function formatTime(t) {
    if (!Number.isFinite(t) || t < 0) t = 0;
    const s = Math.floor(t % 60);
    const m = Math.floor(t / 60) % 60;
    const h = Math.floor(t / 3600);
    return (
      (h > 0 ? `${h}:` : "") +
      `${h > 0 ? String(m).padStart(2, "0") : m}:${String(s).padStart(2, "0")}`
    );
  }

  let seekPercent = $derived(
    duration > 0 ? Math.min(100, (currentTime / duration) * 100) : 0
  );

  // loadAudio fetches the attachment for the current target and starts it
  // playing. Autoplay can be refused; the controls still allow playing.
  async function loadAudio() {
    message = "";
    messageIsError = false;
    audioUrl = "";
    try {
      const url = await GetAudioAttachmentDataURL(loggingID);
      audioUrl = url;
      await Promise.resolve();
      if (audioElement) {
        audioElement.load();
        await audioElement.play().catch((err) => {
          console.warn("Audio autoplay was blocked:", err);
        });
      }
    } catch (err) {
      message = `Could not load the audio attachment: ${err}`;
      messageIsError = true;
    }
  }

  // retarget points the player at another logging (or an unsaved one, ID 0).
  async function retarget(id) {
    const next = Number(id) || 0;
    if (next === loggingID && audioUrl) return;
    stopPlayback();
    loggingID = next;
    await loadAudio();
  }

  async function handleDelete() {
    if (busy) return;
    busy = true;
    try {
      // Stop playback before the blob is removed from the database.
      stopPlayback();
      await DeleteAudioAttachment(loggingID);
      closeWindow();
    } catch (err) {
      message = `Could not delete the audio attachment: ${err}`;
      messageIsError = true;
      busy = false;
    }
  }

  function handleKeydown(event) {
    if (event.key === "Escape") {
      closeWindow();
    }
  }

  onMount(async () => {
    removeCloseSafeguards = addCloseSafeguards();

    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });
    unsubscribeTarget = Events.On("audioPlayerTarget", (event) => {
      retarget(event.data);
    });
    // A close from the window manager is reported by the backend as
    // audioPlayerStop (Linux sends linux:WindowDeleteEvent, not WindowClosing),
    // so playback is stopped before the window is really closed.
    unsubscribeStop = Events.On("audioPlayerStop", () => {
      closeWindow();
    });

    try {
      loggingID = Number(await GetAudioPlayerTarget()) || 0;
    } catch (err) {
      console.warn("Could not read the audio player target:", err);
    }
    await loadAudio();

    return () => {
      removeCloseSafeguards();
      // Belt and braces: destroying the webview must never leave audio running,
      // even if this component unmounts without going through closeWindow.
      stopPlayback();
      if (unsubscribeTheme) {
        unsubscribeTheme();
        unsubscribeTheme = null;
      }
      if (unsubscribeTarget) {
        unsubscribeTarget();
        unsubscribeTarget = null;
      }
      if (unsubscribeStop) {
        unsubscribeStop();
        unsubscribeStop = null;
      }
    };
  });
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="player-window">
  {#if audioUrl}
    <audio
      class="media"
      bind:this={audioElement}
      src={audioUrl}
      onplay={() => (playing = true)}
      onpause={() => (playing = false)}
      onended={() => (playing = false)}
      ontimeupdate={handleTimeUpdate}
      onloadedmetadata={handleLoadedMetadata}
    ></audio>
    <div class="transport">
      <button
        type="button"
        class="play"
        onclick={togglePlay}
        aria-label={playing ? "Pause" : "Play"}
      >
        {#if playing}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M7 5h4v14H7zM13 5h4v14h-4z" />
          </svg>
        {:else}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M8 5v14l11-7z" />
          </svg>
        {/if}
      </button>
      <span class="time">{formatTime(currentTime)}</span>
      <input
        class="seek-slider"
        type="range"
        min="0"
        max={duration || 0}
        step="0.1"
        value={currentTime}
        style={`--pos:${seekPercent}%`}
        aria-label="Seek"
        oninput={handleSeekInput}
      />
      <span class="time">{formatTime(duration)}</span>
    </div>
    <div class="volume-row">
      <button
        type="button"
        class="speaker"
        onclick={toggleMute}
        aria-pressed={muted}
        aria-label={muted ? "Unmute" : "Mute"}
        title={muted ? "Unmute" : "Mute"}
      >
        {#if muted || volume === 0}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 9h4l5-4v14l-5-4H4z" />
            <path class="stroke" d="M16 9l5 6M21 9l-5 6" />
          </svg>
        {:else if volume < 0.5}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 9h4l5-4v14l-5-4H4z" />
            <path class="stroke" d="M16.5 9.5a4 4 0 0 1 0 5" />
          </svg>
        {:else}
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 9h4l5-4v14l-5-4H4z" />
            <path class="stroke" d="M16 9a4.5 4.5 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11" />
          </svg>
        {/if}
      </button>
      <input
        class="volume-slider"
        type="range"
        min="0"
        max="1"
        step="0.01"
        value={volume}
        aria-label="Volume"
        title={`Volume ${volumeLabel}`}
        oninput={handleVolumeInput}
      />
    </div>
  {:else}
    <p class="empty">No audio attachment.</p>
  {/if}

  {#if message}
    <p class="message {messageIsError ? 'error' : ''}" role="status">{message}</p>
  {/if}

  <div class="button-group">
    <button
      type="button"
      class="delete-button"
      onclick={handleDelete}
      disabled={busy || !audioUrl}
    >
      {busy ? "Deleting…" : "Delete"}
    </button>
    <button type="button" class="ok-button" onclick={closeWindow} disabled={busy}>
      Close
    </button>
  </div>
</div>

<style>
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

  .player-window {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    padding: 10px 14px 10px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
  }

  /* The transport row replaces the native control: WebKitGTK's own buttons
     (15 s skip, mute, gear) cannot be removed with CSS, so the row is built
     from primitives. Colours are the ones measured from the native control
     (#333334 pill, #a3a3a3 glyphs, #979797 played / #49494a remaining track). */
  .media {
    display: none;
  }

  .transport {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 30px;
    padding: 0 10px;
    box-sizing: border-box;
    border-radius: 6px;
    background: #333334;
  }

  .play {
    flex: 0 0 auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    padding: 0;
    border: 0;
    border-radius: 4px;
    background: transparent;
    color: #a3a3a3;
    cursor: pointer;
  }

  .play:hover {
    color: #ffffff;
  }

  .play svg {
    width: 18px;
    height: 18px;
    fill: currentColor;
  }

  .time {
    flex: 0 0 auto;
    font-size: 10px;
    color: #a3a3a3;
    font-variant-numeric: tabular-nums;
  }

  .seek-slider {
    flex: 1 1 auto;
    min-width: 0;
    height: 14px;
    margin: 0;
    cursor: pointer;
    background: transparent;
    -webkit-appearance: none;
    appearance: none;
  }

  .seek-slider::-webkit-slider-runnable-track {
    height: 5px;
    border-radius: 2px;
    background: linear-gradient(
      to right,
      #979797 var(--pos, 0%),
      #49494a var(--pos, 0%)
    );
  }

  .seek-slider::-webkit-slider-thumb {
    -webkit-appearance: none;
    appearance: none;
    width: 5px;
    height: 14px;
    margin-top: -4.5px;
    border: 0;
    border-radius: 2px;
    background: #e8e8e8;
  }

  .seek-slider::-moz-range-track {
    height: 5px;
    border-radius: 2px;
    background: linear-gradient(
      to right,
      #979797 var(--pos, 0%),
      #49494a var(--pos, 0%)
    );
  }

  .seek-slider::-moz-range-thumb {
    width: 5px;
    height: 14px;
    border: 0;
    border-radius: 2px;
    background: #e8e8e8;
  }

  /* The native player has no volume control, so the speaker (the mute button)
     and the slider sit on their own row directly below it. */
  .volume-row {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 6px;
  }

  .speaker {
    flex: 0 0 auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 20px;
    padding: 0;
    border: 0;
    border-radius: 3px;
    background: transparent;
    /* The native control's glyph colour, rgba(255,255,255,0.64) over the pill. */
    color: #a3a3a3;
    cursor: pointer;
  }

  .speaker:hover {
    /* Brightens the way the native glyphs do when hovered. */
    color: #ffffff;
  }

  .speaker svg {
    width: 17px;
    height: 17px;
    fill: currentColor;
    stroke: currentColor;
    stroke-width: 1.7;
    stroke-linecap: round;
    fill-rule: evenodd;
  }

  .speaker svg .stroke {
    fill: none;
  }

  /* Matched to WebKitGTK 6.0's own inline audio control, measured by rendering
     it: a rounded pill of #333334 with a 31px bar height, glyphs at #a3a3a3
     (rgba(255,255,255,0.64)), a 5px seek track (played #979797, remaining
     #49494a) and a #cccccc thumb. The slider below reuses those colours at a
     smaller scale so it reads as part of the same control. */
  .volume-slider {
    flex: 1 1 auto;
    min-width: 0;
    height: 12px;
    margin: 0;
    cursor: pointer;
    background: transparent;
    -webkit-appearance: none;
    appearance: none;
  }

  .volume-slider::-webkit-slider-runnable-track {
    height: 3px;
    border-radius: 2px;
    background: #49494a;
  }

  .volume-slider::-webkit-slider-thumb {
    -webkit-appearance: none;
    appearance: none;
    width: 9px;
    height: 9px;
    margin-top: -3px;
    border: 0;
    border-radius: 50%;
    background: #cccccc;
  }

  .volume-slider:hover::-webkit-slider-thumb {
    background: #ffffff;
  }

  .volume-slider::-moz-range-track {
    height: 3px;
    border-radius: 2px;
    background: #49494a;
  }

  .volume-slider::-moz-range-thumb {
    width: 9px;
    height: 9px;
    border: 0;
    border-radius: 50%;
    background: #cccccc;
  }

  .volume-slider:hover::-moz-range-thumb {
    background: #ffffff;
  }

  .empty {
    margin: 0;
    font-size: 10pt;
    color: var(--fg-dim);
  }

  .message {
    margin: 8px 0 0;
    font-size: 10pt;
    line-height: 1.3;
    color: var(--fg);
    overflow: auto;
    overflow-wrap: anywhere;
  }

  .message.error {
    color: var(--danger);
  }

  .button-group {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    gap: 10px;
    margin-top: 8px;
  }

  .delete-button,
  .ok-button {
    padding: 8px 20px;
    border-radius: 4px;
    cursor: pointer;
    font-weight: bold;
  }

  .delete-button:disabled,
  .ok-button:disabled {
    cursor: wait;
  }
</style>
