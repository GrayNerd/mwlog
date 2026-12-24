// Map window helpers: category colours, the Filter/Legend option lists, and the
// lookup builders that decide which colour a logged country, US state or
// Canadian province is painted with.
//
// A logging carries a set of qualities: every logging counts as "heard", and an
// attached recording, a ticked eQSL or a ticked paper QSL add to that. Qualities
// for all the loggings of an entity are OR-ed together so the style can fall
// back to a weaker visible quality when a stronger one is filtered out.

// Full state name -> USPS 2-letter code (matches the codes stored in loggings).
// Keys are normalised (lowercase, no accents/punctuation).
export const US_STATE_CODES = {
  "alabama": "AL", "alaska": "AK", "arizona": "AZ", "arkansas": "AR",
  "california": "CA", "colorado": "CO", "connecticut": "CT",
  "delaware": "DE", "district of columbia": "DC", "florida": "FL",
  "georgia": "GA", "hawaii": "HI", "idaho": "ID", "illinois": "IL",
  "indiana": "IN", "iowa": "IA", "kansas": "KS", "kentucky": "KY",
  "louisiana": "LA", "maine": "ME", "maryland": "MD",
  "massachusetts": "MA", "michigan": "MI", "minnesota": "MN",
  "mississippi": "MS", "missouri": "MO", "montana": "MT",
  "nebraska": "NE", "nevada": "NV", "new hampshire": "NH",
  "new jersey": "NJ", "new mexico": "NM", "new york": "NY",
  "north carolina": "NC", "north dakota": "ND", "ohio": "OH",
  "oklahoma": "OK", "oregon": "OR", "pennsylvania": "PA",
  "rhode island": "RI", "south carolina": "SC", "south dakota": "SD",
  "tennessee": "TN", "texas": "TX", "utah": "UT", "vermont": "VT",
  "virginia": "VA", "washington": "WA", "west virginia": "WV",
  "wisconsin": "WI", "wyoming": "WY",
  // The US-states GeoJSON also has a Puerto Rico shape, and loggings store PR
  // as a US state. Without this entry the shape's code falls back to the
  // upper-cased name ("PUERTO RICO"), which never matches the stored "PR", so
  // Puerto Rico loggings were never coloured on the map.
  "puerto rico": "PR",
};

// Full province/territory name -> 2-letter code used in loggings.
export const CA_PROVINCE_CODES = {
  "alberta": "AB", "british columbia": "BC", "manitoba": "MB",
  "new brunswick": "NB", "newfoundland and labrador": "NL",
  "newfoundland": "NL", "labrador": "NL",
  "northwest territories": "NT", "nova scotia": "NS", "nunavut": "NU",
  "ontario": "ON", "prince edward island": "PE", "quebec": "QC",
  "saskatchewan": "SK", "yukon": "YT", "yukon territory": "YT",
};

// Older FCC data and saved loggings still use these abbreviations.
export const CA_PROVINCE_ALIASES = {
  NF: "NL",
  PQ: "QC",
  YK: "YT",
  PEI: "PE",
};

// Country name aliases so a logging's country matches the world GeoJSON
// "name" value (e.g. "United States" vs "United States of America").
const COUNTRY_ALIASES = {
  "united states": "united states of america",
  "united states of america": "united states of america",
  "usa": "united states of america", "us": "united states of america",
  "u s": "united states of america", "u s a": "united states of america",
  "united kingdom": "united kingdom", "uk": "united kingdom",
  "great britain": "united kingdom",
  "russia": "russia", "russian federation": "russia",
  "south korea": "south korea", "republic of korea": "south korea",
  "korea republic of": "south korea",
  "north korea": "north korea",
  "czech republic": "czech republic", "czechia": "czech republic",
  "mexico": "mexico", "united mexican states": "mexico",
};

// Countries drawn with their own state/province layer.
export const SUBDIVIDED_COUNTRIES = {
  "united states of america": "us-states",
  "canada": "ca-provinces",
};

export function normalize(text) {
  return String(text ?? "")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, " ")
    .trim();
}

export function canonicalCountry(name) {
  const n = normalize(name);
  return COUNTRY_ALIASES[n] || n;
}

export function canadianProvinceCode(value) {
  const upper = String(value ?? "").trim().toUpperCase();
  return CA_PROVINCE_ALIASES[upper] || CA_PROVINCE_CODES[normalize(value)] || upper;
}

// Map colour per category. The Legend reuses these exact values so its swatches
// always match the painted shapes.
export const CATEGORY_COLORS = {
  heard: { fill: "rgba(34, 139, 34, 0.6)", stroke: "rgba(0, 100, 0, 0.8)" },
  audio: { fill: "rgba(30, 90, 255, 0.6)", stroke: "rgba(0, 30, 135, 0.85)" },
  eqsl: { fill: "rgba(255, 235, 59, 0.7)", stroke: "rgba(163, 130, 0, 0.95)" },
  paper: { fill: "rgba(255, 0, 0, 0.6)", stroke: "rgba(139, 0, 0, 0.8)" },
};

// Station markers use the same hues as the shapes, but nearly opaque so the
// small dots stay readable over the map tiles (the old marker was solid yellow).
export const CATEGORY_MARKER_FILLS = {
  heard: "rgba(34, 139, 34, 0.95)",
  audio: "rgba(30, 90, 255, 0.95)",
  eqsl: "rgba(255, 235, 59, 0.95)",
  paper: "rgba(255, 0, 0, 0.95)",
};

// Filter and Legend entries, in display order. "key" is the category.
export const FILTER_OPTIONS = [
  { key: "heard", label: "Heard Only" },
  { key: "audio", label: "Audio Recording" },
  { key: "eqsl", label: "eQSL" },
  { key: "paper", label: "Paper QSL" },
];

export const CATEGORY_BITS = { heard: 1, audio: 2, eqsl: 4, paper: 8 };

// Every category, the default filter selection (everything shown).
export const ALL_CATEGORIES = new Set(FILTER_OPTIONS.map((option) => option.key));

// Strongest category first: an entity with several loggings is painted with the
// best quality the current filter is showing.
export const CATEGORY_ORDER = ["paper", "eqsl", "audio", "heard"];

export function loggingFlags(logging) {
  let flags = CATEGORY_BITS.heard;
  if (logging?.hasAudioAttach) flags |= CATEGORY_BITS.audio;
  if (Number(logging?.qslEmail) > 0) flags |= CATEGORY_BITS.eqsl;
  if (Number(logging?.qslPaper) > 0) flags |= CATEGORY_BITS.paper;
  return flags;
}

export function addFlags(map, key, flags) {
  map.set(key, (map.get(key) || 0) | flags);
}

// Build the logged lookups from database rows. Each lookup maps an entity key to
// the OR of the qualities logged for it:
//   countries - canonical country names with any logging
//   whole     - countries logged with no state (whole-country logging)
//   states    - "country|CODE" and "country|fullname" for state loggings
export function buildLogged(loggings) {
  const countries = new Map();
  const whole = new Map();
  const states = new Map();
  for (const l of loggings || []) {
    const country = canonicalCountry(l.country);
    if (!country) continue;
    const flags = loggingFlags(l);
    addFlags(countries, country, flags);
    const rawState = String(l.state ?? "").trim();
    if (!rawState) {
      addFlags(whole, country, flags);
      continue;
    }
    const state =
      country === "canada" ? canadianProvinceCode(rawState) : rawState.toUpperCase();
    addFlags(states, `${country}|${state}`, flags);
    addFlags(states, `${country}|${normalize(state)}`, flags);
    // Keep the spelling that was actually saved too, so full province names and
    // legacy codes still match their feature names.
    addFlags(states, `${country}|${rawState.toUpperCase()}`, flags);
    addFlags(states, `${country}|${normalize(rawState)}`, flags);
  }
  return { countries, whole, states };
}

// OR together the qualities stored under one key of a lookup.
export function lookupFlags(map, key) {
  return map.get(key) || 0;
}

// Strongest quality among the OR-ed flags, restricted to the categories the
// filter is showing. Returns null when nothing visible was logged.
export function visibleCategory(flags, enabled) {
  for (const category of CATEGORY_ORDER) {
    if (enabled.has(category) && (flags & CATEGORY_BITS[category]) !== 0) {
      return category;
    }
  }
  return null;
}

// Colour category for a single logging's own flags (used by the station
// markers, which belong to one logging rather than a whole country/state).
export function categoryForFlags(flags, enabled) {
  return visibleCategory(flags, enabled);
}

// Returned by shapeCategory for a shape that must not be drawn at all (a
// state/province shape while the US and Canada are highlighted as whole
// countries). Distinct from null, which means "logged but nothing visible" and
// paints the neutral unlogged style.
export const HIDDEN_SHAPE = "hidden";

// Which quality (and therefore colour) applies to one shape.
//   layer    - "" for a country polygon, "us-states" or "ca-provinces"
//   name     - the shape's normalised feature name
//   state    - the state/province code (ignored for country polygons)
//   enabled  - Set of category keys the filter is showing
//   domestic - true highlights US states and Canadian provinces individually;
//              false treats the US and Canada as a single country each
// Returns a category key, HIDDEN_SHAPE, or null for "not logged".
export function shapeCategory(logged, { layer, name, state }, enabled, domestic) {
  if (layer) {
    // A US state or Canadian province. With Domestic unticked the country
    // polygon carries the highlight, so the subdivisions are not drawn.
    if (!domestic) return HIDDEN_SHAPE;
    const country = layer === "us-states" ? "united states of america" : "canada";
    const flags =
      lookupFlags(logged.whole, country) |
      lookupFlags(logged.states, `${country}|${state}`) |
      lookupFlags(logged.states, `${country}|${name}`);
    return visibleCategory(flags, enabled);
  }

  const country = canonicalCountry(name);
  const subdivided = Boolean(SUBDIVIDED_COUNTRIES[country]);
  const flags =
    subdivided && domestic
      ? lookupFlags(logged.whole, country)
      : lookupFlags(logged.countries, country);
  return visibleCategory(flags, enabled);
}

