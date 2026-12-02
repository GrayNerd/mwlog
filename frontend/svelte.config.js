// The editor's Svelte language server (svelte-check) reads Svelte options
// from vite.config.js by looking for the `vite-plugin-svelte:config` plugin.
// This project uses an older vite-plugin-svelte that predates that plugin, so
// the language server reports "No Svelte configuration found in vite config".
// An explicit (empty) Svelte config gives it a config source to load; the
// build itself needs no preprocessing.
export default {};
