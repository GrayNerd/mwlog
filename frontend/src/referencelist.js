// Reference list layout modes shared by the Settings window and the main window.
// Dynamic fits the columns to the table width and locks them; Persistent lets
// the user reorder and resize columns and remembers that layout.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const REFERENCE_LIST_DYNAMIC = "dynamic";
export const REFERENCE_LIST_PERSISTENT = "persistent";
export const DEFAULT_REFERENCE_LIST_MODE = REFERENCE_LIST_DYNAMIC;

// Labels shown in Settings > Appearance.
export const REFERENCE_LIST_MODE_OPTIONS = [
  { value: REFERENCE_LIST_DYNAMIC, label: "Dynamic" },
  { value: REFERENCE_LIST_PERSISTENT, label: "Persistent" },
];

const validModes = new Set(
  REFERENCE_LIST_MODE_OPTIONS.map((option) => option.value)
);

export function normalizeReferenceListMode(value) {
  return validModes.has(value) ? value : DEFAULT_REFERENCE_LIST_MODE;
}

// referenceListMode holds the active mode so the reference list reacts to a
// changed setting without threading it through every component.
export const referenceListMode = writable(DEFAULT_REFERENCE_LIST_MODE);

export function setReferenceListMode(value) {
  referenceListMode.set(normalizeReferenceListMode(value));
}

// loadReferenceListMode reads the persisted mode. It is called once by each
// window on startup; a failed read leaves the default.
export async function loadReferenceListMode() {
  try {
    const settings = await GetSettings();
    const mode = normalizeReferenceListMode(settings?.referenceListMode);
    referenceListMode.set(mode);
    return mode;
  } catch (err) {
    referenceListMode.set(DEFAULT_REFERENCE_LIST_MODE);
    return DEFAULT_REFERENCE_LIST_MODE;
  }
}
