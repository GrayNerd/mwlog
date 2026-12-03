// Date display formats shared by the main window and Settings. Logging dates
// are stored as ISO (YYYY-MM-DD); this only controls how they are shown and
// how dates typed into the logging form are parsed.
import { writable } from "svelte/store";
import { GetSettings } from "../bindings/mwlog/app.js";

export const DATE_FORMAT_ISO = "YYYY-MM-DD";
export const DATE_FORMAT_US = "MM-DD-YYYY";
export const DATE_FORMAT_EU = "DD-MM-YYYY";
export const DEFAULT_DATE_FORMAT = DATE_FORMAT_ISO;

export const DATE_FORMAT_OPTIONS = [
  { value: DATE_FORMAT_ISO, label: DATE_FORMAT_ISO },
  { value: DATE_FORMAT_US, label: DATE_FORMAT_US },
  { value: DATE_FORMAT_EU, label: DATE_FORMAT_EU },
];

const validFormats = new Set(DATE_FORMAT_OPTIONS.map((option) => option.value));

export function normalizeDateFormat(value) {
  return validFormats.has(value) ? value : DEFAULT_DATE_FORMAT;
}

// dateFormat holds the current display format so the form and table react to
// a changed setting without threading it through props.
export const dateFormat = writable(DEFAULT_DATE_FORMAT);

export function setDateFormat(value) {
  dateFormat.set(normalizeDateFormat(value));
}

// loadDateFormat reads the persisted format. It is called once by each window
// on startup; a failed read leaves the default.
export async function loadDateFormat() {
  try {
    const settings = await GetSettings();
    setDateFormat(settings?.dateFormat);
  } catch (err) {
    setDateFormat(DEFAULT_DATE_FORMAT);
  }
}

const pad2 = (value) => String(value).padStart(2, "0");

function isoParts(value) {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(String(value ?? "").trim());
  if (!match) return null;

  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  if (!isValidDate(year, month, day)) return null;

  return { year, month, day };
}

function isValidDate(year, month, day) {
  if (month < 1 || month > 12 || day < 1 || day > 31) return false;
  const date = new Date(Date.UTC(year, month - 1, day));
  return (
    date.getUTCFullYear() === year &&
    date.getUTCMonth() === month - 1 &&
    date.getUTCDate() === day
  );
}

// datePlaceholder returns an example matching the selected format.
export function datePlaceholder(format) {
  const normalized = normalizeDateFormat(format);
  if (normalized === DATE_FORMAT_US) return "MM-DD-YYYY";
  if (normalized === DATE_FORMAT_EU) return "DD-MM-YYYY";
  return DATE_FORMAT_ISO;
}

// formatDate renders a stored ISO date in the selected display format.
export function formatDate(value, format = DEFAULT_DATE_FORMAT) {
  const parts = isoParts(value);
  if (!parts) return value ?? "";

  const { year, month, day } = parts;
  const normalized = normalizeDateFormat(format);
  if (normalized === DATE_FORMAT_US) {
    return `${pad2(month)}-${pad2(day)}-${year}`;
  }
  if (normalized === DATE_FORMAT_EU) {
    return `${pad2(day)}-${pad2(month)}-${year}`;
  }
  return `${year}-${pad2(month)}-${pad2(day)}`;
}

// parseDateInput converts a date typed in the selected display format to the
// ISO form the form and database use. Returns null for an invalid date.
export function parseDateInput(value, format = DEFAULT_DATE_FORMAT) {
  const text = String(value ?? "").trim();
  const normalized = normalizeDateFormat(format);

  let match;
  let year;
  let month;
  let day;

  if (normalized === DATE_FORMAT_US) {
    match = /^(\d{1,2})-(\d{1,2})-(\d{4})$/.exec(text);
    if (match) {
      month = Number(match[1]);
      day = Number(match[2]);
      year = Number(match[3]);
    }
  } else if (normalized === DATE_FORMAT_EU) {
    match = /^(\d{1,2})-(\d{1,2})-(\d{4})$/.exec(text);
    if (match) {
      day = Number(match[1]);
      month = Number(match[2]);
      year = Number(match[3]);
    }
  } else {
    match = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(text);
    if (match) {
      year = Number(match[1]);
      month = Number(match[2]);
      day = Number(match[3]);
    }
  }

  if (!match || !isValidDate(year, month, day)) return null;
  return `${year}-${pad2(month)}-${pad2(day)}`;
}
