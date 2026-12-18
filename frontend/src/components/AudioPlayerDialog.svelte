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

  // closeWindow stops playback, then closes the window. The backend cancels the
  // window's first close (a title-bar close arrives without this code running at
  // all) and emits audioPlayerStop, which calls this same function once the
  // element is silent.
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
  <fieldset class="player-group">
    <legend>Audio</legend>
    {#if audioUrl}
      <div class="player-row">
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
      <audio class="player" bind:this={audioElement} src={audioUrl} controls></audio>
    {:else}
      <p class="empty">No audio attachment.</p>
    {/if}
  </fieldset>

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
    padding: 10px 16px 10px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
  }

  .player-group {
    margin: 0;
    padding: 6px 10px 10px;
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    min-width: 0;
  }

  .player-group legend {
    padding: 0 6px;
    font-size: 9pt;
    font-weight: 600;
    color: var(--fg-dim);
  }

  .player {
    width: 100%;
    height: 30px;
  }

  /* The speaker icon doubles as the mute button and sits on the same row as the
     volume slider, so volume is one combined control rather than a separate
     block. The native player has no volume control of its own. */
  .player-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }

  .speaker {
    flex: 0 0 auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 26px;
    padding: 0;
    border: 0;
    border-radius: 4px;
    background: transparent;
    color: var(--fg);
    cursor: pointer;
  }

  .speaker svg {
    width: 20px;
    height: 20px;
    fill: currentColor;
    stroke: currentColor;
    stroke-width: 1.6;
    stroke-linecap: round;
    fill-rule: evenodd;
  }

  .speaker svg .stroke {
    fill: none;
  }

  .volume-slider {
    flex: 1 1 auto;
    min-width: 0;
    height: 16px;
    cursor: pointer;
    accent-color: var(--accent);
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
