// Logbook layout modes shared by the Settings window and the Logbook window.
// Dynamic fits the columns to the table width and locks them; Persistent lets
// the user reorder and resize columns and remembers that layout.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const LOGBOOK_DYNAMIC = "dynamic";
export const LOGBOOK_PERSISTENT = "persistent";
export const DEFAULT_LOGBOOK_MODE = LOGBOOK_DYNAMIC;

// Labels shown in Settings > Appearance.
export const LOGBOOK_MODE_OPTIONS = [
  { value: LOGBOOK_DYNAMIC, label: "Dynamic" },
  { value: LOGBOOK_PERSISTENT, label: "Persistent" },
];

const validModes = new Set(LOGBOOK_MODE_OPTIONS.map((option) => option.value));

export function normalizeLogbookMode(value) {
  return validModes.has(value) ? value : DEFAULT_LOGBOOK_MODE;
}

// logbookMode holds the active mode so the Logbook window reacts to a changed
// setting without threading it through every component.
export const logbookMode = writable(DEFAULT_LOGBOOK_MODE);

export function setLogbookMode(value) {
  logbookMode.set(normalizeLogbookMode(value));
}

// loadLogbookMode reads the persisted mode. It is called once by each window
// on startup; a failed read leaves the default.
export async function loadLogbookMode() {
  try {
    const settings = await GetSettings();
    const mode = normalizeLogbookMode(settings?.logbookMode);
    logbookMode.set(mode);
    return mode;
  } catch (err) {
    logbookMode.set(DEFAULT_LOGBOOK_MODE);
    return DEFAULT_LOGBOOK_MODE;
  }
}
