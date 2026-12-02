// Distance and coordinate display helpers shared by the main window.
// Distances are stored in kilometres; the Settings window chooses whether to
// show them in kilometres or miles, always as a whole number.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const DISTANCE_KM = "km";
export const DISTANCE_MILES = "mi";
export const DEFAULT_DISTANCE_UNIT = DISTANCE_KM;

// Labels shown in Settings > Miscellaneous.
export const DISTANCE_OPTIONS = [
  { value: DISTANCE_KM, label: "Kilometers" },
  { value: DISTANCE_MILES, label: "Miles" },
];

const KM_PER_MILE = 1.609344;

// distanceUnit holds the current display unit so every table reacts to a
// change without the parent threading it through props.
export const distanceUnit = writable(DEFAULT_DISTANCE_UNIT);

export function setDistanceUnit(unit) {
  distanceUnit.set(unit === DISTANCE_MILES ? DISTANCE_MILES : DISTANCE_KM);
}

// loadPrefs reads the persisted display preferences. It is called once by each
// window on startup; a failed read leaves the defaults.
export async function loadPrefs() {
  try {
    const settings = await GetSettings();
    setDistanceUnit(settings?.distanceUnit);
  } catch (err) {
    setDistanceUnit(DEFAULT_DISTANCE_UNIT);
  }
}

// formatDistance renders a distance stored in kilometres as a whole number in
// the chosen unit. Empty or non-numeric values are returned unchanged.
export function formatDistance(km, unit) {
  if (km === null || km === undefined || km === "") return "";
  const value = typeof km === "number" ? km : parseFloat(km);
  if (isNaN(value)) return "";
  const miles = unit === DISTANCE_MILES;
  const converted = miles ? value / KM_PER_MILE : value;
  return `${Math.round(converted)} ${miles ? "mi" : "km"}`;
}

// formatCoordinate renders a latitude/longitude with three decimal places.
export function formatCoordinate(value) {
  if (value === null || value === undefined || value === "") return "";
  const number = typeof value === "number" ? value : parseFloat(value);
  if (isNaN(number)) return value;
  return number.toFixed(3);
}

// formatBearing renders a bearing in whole degrees.
export function formatBearing(value) {
  if (value === null || value === undefined || value === "") return "";
  const number = typeof value === "number" ? value : parseFloat(value);
  if (isNaN(number)) return "";
  return `${Math.round(number)}°`;
}
