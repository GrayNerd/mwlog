// Logging list layout modes shared by the Settings window and the main window.
// Dynamic fits the columns to the table width and locks them; Persistent lets
// the user reorder and resize columns and remembers that layout.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const LOGGING_LIST_DYNAMIC = "dynamic";
export const LOGGING_LIST_PERSISTENT = "persistent";
export const DEFAULT_LOGGING_LIST_MODE = LOGGING_LIST_DYNAMIC;

// Labels shown in Settings > Appearance.
export const LOGGING_LIST_MODE_OPTIONS = [
  { value: LOGGING_LIST_DYNAMIC, label: "Dynamic" },
  { value: LOGGING_LIST_PERSISTENT, label: "Persistent" },
];

const validModes = new Set(LOGGING_LIST_MODE_OPTIONS.map((option) => option.value));

export function normalizeLoggingListMode(value) {
  return validModes.has(value) ? value : DEFAULT_LOGGING_LIST_MODE;
}

// loggingListMode holds the active mode so the logging list reacts to a
// changed setting without threading it through every component.
export const loggingListMode = writable(DEFAULT_LOGGING_LIST_MODE);

export function setLoggingListMode(value) {
  loggingListMode.set(normalizeLoggingListMode(value));
}

// loadLoggingListMode reads the persisted mode. It is called once by each
// window on startup; a failed read leaves the default.
export async function loadLoggingListMode() {
  try {
    const settings = await GetSettings();
    const mode = normalizeLoggingListMode(settings?.loggingListMode);
    loggingListMode.set(mode);
    return mode;
  } catch (err) {
    loggingListMode.set(DEFAULT_LOGGING_LIST_MODE);
    return DEFAULT_LOGGING_LIST_MODE;
  }
}
