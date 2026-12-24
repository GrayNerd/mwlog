<script>
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { GetLicenceInfo, OpenProjectHomepage } from "../../bindings/mwlog/app.js";
  import { applyTheme } from "../theme.js";

  // What the backend reports about this build. The licence text is the embedded
  // LICENSE file, so this window shows the exact notice that ships with the app.
  let info = $state({
    name: "MW Log",
    version: "",
    description: "",
    copyright: "",
    homepage: "",
    licenseName: "MIT License",
    licenseText: "",
    credits: [],
  });
  let error = $state("");
  let unsubscribeTheme = null;

  // The homepage is opened by the backend in the system browser: a plain link
  // would navigate this webview away from the app and there is no way back.
  async function openHomepage(event) {
    event.preventDefault();
    try {
      await OpenProjectHomepage();
    } catch (err) {
      error = "Could not open the project page: " + (err?.message || err);
    }
  }

  onMount(async () => {
    unsubscribeTheme = Events.On("themeChanged", (event) => {
      applyTheme(event.data);
    });

    try {
      info = await GetLicenceInfo();
    } catch (err) {
      error = "Could not read the licence details: " + (err?.message || err);
    }

    return () => {
      if (unsubscribeTheme) unsubscribeTheme();
    };
  });
</script>

<div class="about-window">
  <header class="about-header">
    <h1>{info.name}</h1>
    <p class="about-meta">
      {info.description}
      {#if info.version}<span class="about-version">Version {info.version}</span>{/if}
    </p>
    <p class="about-copyright">{info.copyright}</p>
    {#if info.homepage}
      <!-- A button, not an anchor: the click is handed to the system browser. -->
      <p class="about-homepage">
        <button
          type="button"
          class="homepage-link"
          title="Open {info.homepage} in your browser"
          onclick={openHomepage}
        >{info.homepage}</button>
      </p>
    {/if}
  </header>

  {#if error}
    <p class="message">{error}</p>
  {/if}

  <section class="about-section">
    <h2>{info.licenseName}</h2>
    <!-- pre-wrap keeps the licence's own line breaks and paragraphing. -->
    <pre class="licence-text" aria-label="MIT License text">{info.licenseText}</pre>
  </section>

  <section class="about-section">
    <h2>Third-party software and data</h2>
    <p class="about-hint">
      These keep their own licences, which still apply.
    </p>
    <ul class="credits">
      {#each info.credits as credit}
        <li>{credit}</li>
      {/each}
    </ul>
  </section>
</div>

<style>
  :global(html),
  :global(body) {
    height: 100%;
    min-height: 100%;
    margin: 0;
  }

  :global(#app) {
    height: 100%;
  }

  .about-window {
    display: flex;
    flex-direction: column;
    gap: 12px;
    height: 100%;
    padding: 16px 20px;
    box-sizing: border-box;
    overflow-y: auto;
    color: var(--fg);
    background: var(--bg);
  }

  .about-header {
    border-bottom: 1px solid var(--border-strong);
    padding-bottom: 10px;
  }

  .about-header h1 {
    margin: 0;
    font-size: 16pt;
    font-weight: 600;
  }

  .about-meta {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 10px;
    margin: 4px 0 0;
    font-size: 10pt;
    color: var(--fg-dim);
  }

  .about-version {
    font-variant-numeric: tabular-nums;
  }

  .about-copyright {
    margin: 6px 0 0;
    font-size: 10pt;
    color: var(--fg-muted);
  }

  .about-homepage {
    margin: 8px 0 0;
  }

  /* Styled to read as a link, but it is a button so the click can be passed to
     the system browser instead of navigating this window. */
  .homepage-link {
    margin: 0;
    padding: 0;
    border: none;
    background: none;
    color: var(--accent);
    font: inherit;
    font-size: 10pt;
    text-decoration: underline;
    cursor: pointer;
    word-break: break-all;
  }

  .homepage-link:hover,
  .homepage-link:focus-visible {
    color: var(--accent-strong);
  }

  .homepage-link:focus-visible {
    outline: 1px solid var(--accent);
    outline-offset: 2px;
  }

  .about-section h2 {
    margin: 0 0 6px;
    font-size: 10pt;
    font-weight: 600;
    color: var(--fg-dim);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  /* The licence scrolls inside its own box so the window stays usable at the
     smallest allowed size. */
  .licence-text {
    margin: 0;
    max-height: 220px;
    overflow-y: auto;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--bg-alt);
    font-family: ui-monospace, "SFMono-Regular", "Consolas", monospace;
    font-size: 9pt;
    line-height: 1.45;
    white-space: pre-wrap;
    word-break: break-word;
  }

  .about-hint {
    margin: 0 0 6px;
    font-size: 9pt;
    color: var(--fg-dim);
  }

  .credits {
    margin: 0;
    padding-left: 18px;
    font-size: 9pt;
    line-height: 1.5;
    color: var(--fg-muted);
    word-break: break-word;
  }

  .message {
    margin: 0;
    font-size: 10pt;
    color: var(--danger);
  }
</style>
