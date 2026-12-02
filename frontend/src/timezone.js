// Time-zone helpers shared by the main window. Logging times are always
// stored in UTC; the Settings window chooses the zone used to enter and
// display them. Offsets are fixed (no daylight saving), matching the choices
// offered in Settings.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const TIMEZONE_OPTIONS = [
  { value: "UTC", label: "UTC", offset: 0 },
  { value: "Newfoundland", label: "Newfoundland (UTC-3:30)", offset: -210 },
  { value: "Atlantic", label: "Atlantic (UTC-4)", offset: -240 },
  { value: "Eastern", label: "Eastern (UTC-5)", offset: -300 },
  { value: "Central", label: "Central (UTC-6)", offset: -360 },
  { value: "Mountain", label: "Mountain (UTC-7)", offset: -420 },
  { value: "Pacific", label: "Pacific (UTC-8)", offset: -480 },
  { value: "Alaska", label: "Alaska (UTC-9)", offset: -540 },
  { value: "Hawaii-Aleutian", label: "Hawaii-Aleutian (UTC-10)", offset: -600 },
];

export const DEFAULT_TIMEZONE = "UTC";

const offsets = new Map(TIMEZONE_OPTIONS.map((option) => [option.value, option.offset]));
const MINUTES = 60 * 1000;

export function normalizeTimeZone(value) {
  return offsets.has(value) ? value : DEFAULT_TIMEZONE;
}

export function zoneOffsetMinutes(value) {
  return offsets.get(normalizeTimeZone(value)) || 0;
}

// timeZone holds the current entry/display zone so every view reacts to a
// change without the parent threading it through props.
export const timeZone = writable(DEFAULT_TIMEZONE);

export function setTimeZone(value) {
  timeZone.set(normalizeTimeZone(value));
}

// loadTimeZone reads the persisted zone. It is called once by each window on
// startup; a failed read leaves UTC.
export async function loadTimeZone() {
  try {
    const settings = await GetSettings();
    setTimeZone(settings?.timeZone);
  } catch (err) {
    setTimeZone(DEFAULT_TIMEZONE);
  }
}

const pad2 = (n) => String(n).padStart(2, "0");

function parseDate(value) {
  if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return null;
  const [y, m, d] = value.split("-").map(Number);
  if (!y || m < 1 || m > 12 || d < 1 || d > 31) return null;
  return { y, m, d };
}

function parseTime(value) {
  if (!value || !/^\d{4}$/.test(value)) return null;
  const h = Number(value.slice(0, 2));
  const min = Number(value.slice(2, 4));
  if (h > 23 || min > 59) return null;
  return { h, min };
}

// wallToUtcMs treats the given date/time as wall-clock time in the zone and
// returns the corresponding UTC instant (epoch ms), or null if unparseable.
export function wallToUtcMs(dateStr, timeStr, zoneValue) {
  const date = parseDate(dateStr);
  const time = parseTime(timeStr);
  if (!date || !time) return null;
  const wallMs = Date.UTC(date.y, date.m - 1, date.d, time.h, time.min);
  return wallMs - zoneOffsetMinutes(zoneValue) * MINUTES;
}

// msToZone turns a UTC instant into wall-clock date/time strings for the zone.
export function msToZone(ms, zoneValue) {
  const shifted = new Date(ms + zoneOffsetMinutes(zoneValue) * MINUTES);
  return {
    date: `${shifted.getUTCFullYear()}-${pad2(
      shifted.getUTCMonth() + 1
    )}-${pad2(shifted.getUTCDate())}`,
    time: `${pad2(shifted.getUTCHours())}${pad2(shifted.getUTCMinutes())}`,
  };
}

// toUtc converts entered zone date/time to the UTC strings that get stored.
export function toUtc(dateStr, timeStr, zoneValue) {
  const ms = wallToUtcMs(dateStr, timeStr, zoneValue);
  if (ms === null) return { date: "", time: "" };
  const d = new Date(ms);
  return {
    date: `${d.getUTCFullYear()}-${pad2(d.getUTCMonth() + 1)}-${pad2(
      d.getUTCDate()
    )}`,
    time: `${pad2(d.getUTCHours())}${pad2(d.getUTCMinutes())}`,
  };
}

// toZone converts stored UTC strings to wall-clock strings for display/entry.
export function toZone(dateStr, timeStr, zoneValue) {
  const date = parseDate(dateStr);
  const time = parseTime(timeStr);
  if (!date || !time) return { date: dateStr || "", time: timeStr || "" };
  const utcMs = Date.UTC(date.y, date.m - 1, date.d, time.h, time.min);
  return msToZone(utcMs, zoneValue);
}

// nowInZone returns the current instant as zone wall-clock strings.
export function nowInZone(zoneValue) {
  return msToZone(Date.now(), zoneValue);
}
