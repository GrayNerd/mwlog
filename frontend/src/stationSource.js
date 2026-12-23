// Shared station-list source for the main window's station table and the
// logging form's callsign lookup. The source is one of fcc, ised, or hybrid;
// hybrid uses ISED for Canadian stations and FCC for everything else.
import { writable } from "svelte/store";
import {
  GetReferenceListSource,
  SetReferenceListSource,
} from "../bindings/mwlog/app.js";

export const STATION_SOURCE_FCC = "fcc";
export const STATION_SOURCE_ISED = "ised";
export const STATION_SOURCE_HYBRID = "hybrid";
export const DEFAULT_STATION_SOURCE = STATION_SOURCE_FCC;

const validSources = new Set([
  STATION_SOURCE_FCC,
  STATION_SOURCE_ISED,
  STATION_SOURCE_HYBRID,
]);

export function normalizeStationSource(value) {
  return validSources.has(value) ? value : DEFAULT_STATION_SOURCE;
}

export function isCanadianStation(station) {
  return String(station?.country ?? "").trim().toLowerCase() === "canada";
}

// stationsForSource returns the station list selected by the source radio
// buttons, preserving the order used by the reference list.
export function stationsForSource(source, referenceList = [], isedList = []) {
  const normalized = normalizeStationSource(source);
  if (normalized === STATION_SOURCE_ISED) {
    return isedList;
  }
  if (normalized === STATION_SOURCE_HYBRID) {
    return [
      ...isedList.filter(isCanadianStation),
      ...referenceList.filter((station) => !isCanadianStation(station)),
    ];
  }
  return referenceList;
}

// stationSource holds the current choices so both views react when the radio
// buttons change without threading a prop into the logging form.
export const stationSource = writable(DEFAULT_STATION_SOURCE);

export function setStationSource(source) {
  stationSource.set(normalizeStationSource(source));
}

// loadStationSource reads the persisted choice. A failed read leaves the
// first-run default.
export async function loadStationSource() {
  try {
    setStationSource(await GetReferenceListSource());
  } catch (err) {
    setStationSource(DEFAULT_STATION_SOURCE);
  }
}

export function saveStationSource(source) {
  return SetReferenceListSource(normalizeStationSource(source));
}
