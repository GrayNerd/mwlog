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
  let unsubscribeTheme = null;
  let unsubscribeTarget = null;

  function closeWindow() {
    Window.Close();
  }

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
    loggingID = next;
    await loadAudio();
  }

  async function handleDelete() {
    if (busy) return;
    busy = true;
    try {
      // Stop playback before the blob is removed from the database.
      if (audioElement) {
        audioElement.pause();
      }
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

    try {
      loggingID = Number(await GetAudioPlayerTarget()) || 0;
    } catch (err) {
      console.warn("Could not read the audio player target:", err);
    }
    await loadAudio();

    return () => {
      if (unsubscribeTheme) {
        unsubscribeTheme();
        unsubscribeTheme = null;
      }
      if (unsubscribeTarget) {
        unsubscribeTarget();
        unsubscribeTarget = null;
      }
    };
  });
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="player-window">
  <fieldset class="player-group">
    <legend>Audio</legend>
    {#if audioUrl}
      <audio class="player" bind:this={audioElement} src={audioUrl} controls></audio>
    {:else}
      <p class="empty">No audio attachment.</p>
    {/if}
  </fieldset>

  <p class="message {messageIsError ? 'error' : ''}" role="status">{message}</p>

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
    padding: 14px 20px 12px;
    box-sizing: border-box;
    color: var(--fg);
    background: var(--bg);
  }

  .player-group {
    margin: 0;
    padding: 8px 12px 12px;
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
    height: 32px;
  }

  .empty {
    margin: 0;
    font-size: 10pt;
    color: var(--fg-dim);
  }

  .message {
    margin: 10px 0 0;
    min-height: 1.3em;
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
