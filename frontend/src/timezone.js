// Time-zone helpers shared by every window. Logging times are always stored
// in UTC; the Settings window chooses the zone used to enter and display them.
// Each zone key maps to an IANA time zone, so conversions to and from UTC
// honour daylight saving time.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const TIMEZONE_OPTIONS = [
  { value: "UTC", label: "UTC", zone: "UTC" },
  {
    value: "Newfoundland",
    label: "Newfoundland (UTC-3:30 / UTC-2:30)",
    zone: "America/St_Johns",
  },
  {
    value: "Atlantic",
    label: "Atlantic (UTC-4 / UTC-3)",
    zone: "America/Halifax",
  },
  {
    value: "Eastern",
    label: "Eastern (UTC-5 / UTC-4)",
    zone: "America/New_York",
  },
  {
    value: "Central",
    label: "Central (UTC-6 / UTC-5)",
    zone: "America/Chicago",
  },
  {
    value: "Mountain",
    label: "Mountain (UTC-7 / UTC-6)",
    zone: "America/Denver",
  },
  {
    value: "Pacific",
    label: "Pacific (UTC-8 / UTC-7)",
    zone: "America/Los_Angeles",
  },
  {
    value: "Alaska",
    label: "Alaska (UTC-9 / UTC-8)",
    zone: "America/Anchorage",
  },
  {
    value: "Hawaii-Aleutian",
    label: "Hawaii-Aleutian (UTC-10)",
    zone: "Pacific/Honolulu",
  },
  {
    value: "Saskatchewan",
    label: "Saskatchewan (UTC-6, no DST)",
    offsetMinutes: -360,
  },
  {
    value: "Alberta",
    label: "Alberta (UTC-6, no DST)",
    offsetMinutes: -360,
  },
  {
    value: "BritishColumbia",
    label: "British Columbia (UTC-7, no DST)",
    offsetMinutes: -420,
  },
  {
    value: "Yukon",
    label: "Yukon (UTC-7, no DST)",
    offsetMinutes: -420,
  },
  {
    value: "Arizona",
    label: "Arizona (UTC-7, no DST)",
    offsetMinutes: -420,
  },
];

export const DEFAULT_TIMEZONE = "UTC";

const zoneByValue = new Map(
  TIMEZONE_OPTIONS.filter((option) => option.zone).map((option) => [option.value, option.zone])
);
const fixedOffsetByValue = new Map(
  TIMEZONE_OPTIONS.filter((option) => option.offsetMinutes !== undefined).map((option) => [
    option.value,
    option.offsetMinutes,
  ])
);

// Standard-time offsets used only if Intl has no data for the IANA zone.
const fallbackOffsets = new Map([
  ["UTC", 0],
  ["Newfoundland", -210],
  ["Atlantic", -240],
  ["Eastern", -300],
  ["Central", -360],
  ["Mountain", -420],
  ["Pacific", -480],
  ["Alaska", -540],
  ["Hawaii-Aleutian", -600],
  ["Saskatchewan", -360],
  ["Alberta", -360],
  ["BritishColumbia", -420],
  ["Yukon", -420],
  ["Arizona", -420],
]);

const MINUTES = 60 * 1000;
const formatters = new Map();

export function normalizeTimeZone(value) {
  return zoneByValue.has(value) || fixedOffsetByValue.has(value)
    ? value
    : DEFAULT_TIMEZONE;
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

// zonePartsAt returns the wall-clock parts of a UTC instant (epoch ms) in the
// selected zone, with daylight saving applied by Intl.
function zonePartsAt(ms, zoneValue) {
  const value = normalizeTimeZone(zoneValue);
  const fixed = fixedOffsetByValue.get(value);
  if (fixed !== undefined) {
    const shifted = new Date(ms + fixed * MINUTES);
    return {
      year: shifted.getUTCFullYear(),
      month: shifted.getUTCMonth() + 1,
      day: shifted.getUTCDate(),
      hour: shifted.getUTCHours(),
      minute: shifted.getUTCMinutes(),
      second: shifted.getUTCSeconds(),
    };
  }
  const zone = zoneByValue.get(value) || "UTC";
  const formatter = formatterFor(zone);
  if (!formatter) {
    const shifted = new Date(ms + (fallbackOffsets.get(value) || 0) * MINUTES);
    return {
      year: shifted.getUTCFullYear(),
      month: shifted.getUTCMonth() + 1,
      day: shifted.getUTCDate(),
      hour: shifted.getUTCHours(),
      minute: shifted.getUTCMinutes(),
      second: shifted.getUTCSeconds(),
    };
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
  const fixed = fixedOffsetByValue.get(value);
  if (fixed !== undefined) return fixed * MINUTES;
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
