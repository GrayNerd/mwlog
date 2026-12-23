// Time-zone helpers shared by every window. Logging times are always stored in
// UTC; the Settings window chooses the IANA time zone used to enter and display
// them, and timezone conversions follow that zone's daylight saving rules.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

// Curated IANA zones covering every current UTC offset, DST and non-DST
// variants, and the unique half/quarter-hour and fixed-offset zones. Settings
// still accept any other valid IANA zone if one is already saved.
const CURATED_TIME_ZONES = [
  "UTC",
  "Africa/Abidjan",
  "Africa/Cairo",
  "Africa/Johannesburg",
  "Africa/Lagos",
  "Africa/Nairobi",
  "America/Anchorage",
  "America/Argentina/Buenos_Aires",
  "America/Asuncion",
  "America/Bogota",
  "America/Cancun",
  "America/Caracas",
  "America/Chicago",
  "America/Denver",
  "America/Edmonton",
  "America/Guatemala",
  "America/Halifax",
  "America/La_Paz",
  "America/Los_Angeles",
  "America/New_York",
  "America/Noronha",
  "America/Phoenix",
  "America/Regina",
  "America/Santiago",
  "America/Sao_Paulo",
  "America/St_Johns",
  "America/Vancouver",
  "America/Whitehorse",
  "Asia/Almaty",
  "Asia/Bangkok",
  "Asia/Dhaka",
  "Asia/Dubai",
  "Asia/Kabul",
  "Asia/Kamchatka",
  "Asia/Karachi",
  "Asia/Kathmandu",
  "Asia/Kolkata",
  "Asia/Novosibirsk",
  "Asia/Riyadh",
  "Asia/Seoul",
  "Asia/Shanghai",
  "Asia/Singapore",
  "Asia/Tehran",
  "Asia/Tokyo",
  "Asia/Ulaanbaatar",
  "Asia/Yangon",
  "Asia/Yekaterinburg",
  "Atlantic/Azores",
  "Atlantic/Cape_Verde",
  "Australia/Adelaide",
  "Australia/Brisbane",
  "Australia/Darwin",
  "Australia/Eucla",
  "Australia/Lord_Howe",
  "Australia/Perth",
  "Australia/Sydney",
  "Etc/GMT+12",
  "Europe/Athens",
  "Europe/London",
  "Europe/Moscow",
  "Europe/Paris",
  "Indian/Mauritius",
  "Pacific/Apia",
  "Pacific/Auckland",
  "Pacific/Chatham",
  "Pacific/Guadalcanal",
  "Pacific/Guam",
  "Pacific/Honolulu",
  "Pacific/Kiritimati",
  "Pacific/Marquesas",
  "Pacific/Noumea",
  "Pacific/Pago_Pago",
  "Pacific/Pitcairn",
  "Pacific/Tarawa",
  "Pacific/Tongatapu",
];

export const TIMEZONE_OPTIONS = CURATED_TIME_ZONES.map((value) => ({
  value,
  label: value,
}));

export const DEFAULT_TIMEZONE = "UTC";

// Older settings stored friendly keys; normalize them to IANA IDs.
const legacyTimeZoneAliases = new Map([
  ["Newfoundland", "America/St_Johns"],
  ["Atlantic", "America/Halifax"],
  ["Eastern", "America/New_York"],
  ["Central", "America/Chicago"],
  ["Mountain", "America/Denver"],
  ["Pacific", "America/Los_Angeles"],
  ["Alaska", "America/Anchorage"],
  ["Hawaii-Aleutian", "Pacific/Honolulu"],
  ["Saskatchewan", "America/Regina"],
  ["Alberta", "America/Edmonton"],
  ["BritishColumbia", "America/Vancouver"],
  ["Yukon", "America/Whitehorse"],
  ["Arizona", "America/Phoenix"],
]);

// Fallback UTC offsets used only if Intl has no data for the IANA zone.
const fallbackOffsets = new Map([
  ["UTC", 0],
  ["America/St_Johns", -210],
  ["America/Halifax", -240],
  ["America/New_York", -300],
  ["America/Chicago", -360],
  ["America/Denver", -420],
  ["America/Los_Angeles", -480],
  ["America/Anchorage", -540],
  ["Pacific/Honolulu", -600],
  ["America/Regina", -360],
  ["America/Edmonton", -420],
  ["America/Vancouver", -480],
  ["America/Whitehorse", -420],
  ["America/Phoenix", -420],
]);

const MINUTES = 60 * 1000;
const formatters = new Map();

export function normalizeTimeZone(value) {
  const trimmed = String(value ?? "").trim();
  const mapped = legacyTimeZoneAliases.get(trimmed) || trimmed || DEFAULT_TIMEZONE;
  if (mapped === "UTC") return "UTC";
  return formatterFor(mapped) ? mapped : DEFAULT_TIMEZONE;
}

// Dropdown options including an already-saved IANA zone that is not in the
// curated list, so old/custom selections remain visible and selectable.
export function withCurrentTimeZone(current) {
  const trimmed = String(current ?? "").trim();
  if (!trimmed) return TIMEZONE_OPTIONS;
  if (TIMEZONE_OPTIONS.some((option) => option.value === trimmed)) {
    return TIMEZONE_OPTIONS;
  }
  if (!formatterFor(trimmed)) return TIMEZONE_OPTIONS;
  return [...TIMEZONE_OPTIONS, { value: trimmed, label: trimmed }].sort((a, b) => {
    if (a.value === "UTC") return -1;
    if (b.value === "UTC") return 1;
    return a.value < b.value ? -1 : a.value > b.value ? 1 : 0;
  });
}

function pad2(n) {
  return String(n).padStart(2, "0");
}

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

function formatterFor(zone) {
  if (formatters.has(zone)) return formatters.get(zone);
  let formatter = null;
  try {
    formatter = new Intl.DateTimeFormat("en-US", {
      timeZone: zone,
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
      hourCycle: "h23",
    });
  } catch (err) {
    formatter = null;
  }
  formatters.set(zone, formatter);
  return formatter;
}

function shiftedParts(ms, offsetMinutes) {
  const shifted = new Date(ms + offsetMinutes * MINUTES);
  return {
    year: shifted.getUTCFullYear(),
    month: shifted.getUTCMonth() + 1,
    day: shifted.getUTCDate(),
    hour: shifted.getUTCHours(),
    minute: shifted.getUTCMinutes(),
    second: shifted.getUTCSeconds(),
  };
}

// zonePartsAt returns the wall-clock parts of a UTC instant (epoch ms) in the
// selected IANA zone, with daylight saving applied by Intl.
function zonePartsAt(ms, zoneValue) {
  const value = normalizeTimeZone(zoneValue);
  const formatter = formatterFor(value);
  if (!formatter) {
    return shiftedParts(ms, fallbackOffsets.get(value) || 0);
  }
  const values = {};
  for (const part of formatter.formatToParts(new Date(ms))) {
    if (part.type !== "literal") values[part.type] = part.value;
  }
  let hour = Number(values.hour);
  if (hour === 24) hour = 0;
  return {
    year: Number(values.year),
    month: Number(values.month),
    day: Number(values.day),
    hour,
    minute: Number(values.minute),
    second: Number(values.second) || 0,
  };
}

// offsetMsAt returns the zone's UTC offset at a UTC instant (positive east of
// UTC; negative in the Americas), including daylight saving when in effect.
function offsetMsAt(ms, zoneValue) {
  const value = normalizeTimeZone(zoneValue);
  const parts = zonePartsAt(ms, value);
  const asUTC = Date.UTC(
    parts.year,
    parts.month - 1,
    parts.day,
    parts.hour,
    parts.minute,
    parts.second
  );
  const wholeSecond = Math.floor(ms / 1000) * 1000;
  return asUTC - wholeSecond;
}

// zoneOffsetMinutes returns the zone's UTC offset at the given UTC instant
// (default now), including daylight saving time.
export function zoneOffsetMinutes(value, atMs = Date.now()) {
  return Math.round(offsetMsAt(atMs, value) / MINUTES);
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

// wallToUtcMs treats the given date/time as wall-clock time in the zone and
// returns the corresponding UTC instant (epoch ms), or null if unparseable.
function wallToUtcMs(dateStr, timeStr, zoneValue) {
  const date = parseDate(dateStr);
  const time = parseTime(timeStr);
  if (!date || !time) return null;
  const zone = normalizeTimeZone(zoneValue);
  const wallMs = Date.UTC(date.y, date.m - 1, date.d, time.h, time.min);
  if (zone === "UTC") return wallMs;

  const offset1 = offsetMsAt(wallMs, zone);
  const utc1 = wallMs - offset1;
  const offset2 = offsetMsAt(utc1, zone);
  if (offset2 === offset1) return utc1;

  const utc2 = wallMs - offset2;
  const offset3 = offsetMsAt(utc2, zone);
  if (offset3 === offset2) return utc2;

  // Nonexistent wall time in the spring-forward gap: use the first candidate,
  // which corresponds to the daylight-time side of the change.
  return utc1;
}

// msToZone turns a UTC instant into wall-clock date/time strings for the zone.
export function msToZone(ms, zoneValue) {
  const parts = zonePartsAt(ms, zoneValue);
  const year = String(parts.year).padStart(4, "0");
  return {
    date: `${year}-${pad2(parts.month)}-${pad2(parts.day)}`,
    time: `${pad2(parts.hour)}${pad2(parts.minute)}`,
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
