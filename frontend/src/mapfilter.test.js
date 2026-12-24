// Unit tests for the Map window filter/colour helpers.
// Run with: npm test  (node --test src/)
import test from "node:test";
import assert from "node:assert/strict";
import {
  ALL_CATEGORIES,
  CA_PROVINCE_CODES,
  CATEGORY_BITS,
  CATEGORY_MARKER_FILLS,
  FILTER_OPTIONS,
  HIDDEN_SHAPE,
  US_STATE_CODES,
  buildLogged,
  canadianProvinceCode,
  canonicalCountry,
  categoryForFlags,
  loggingFlags,
  normalize,
  shapeCategory,
} from "./mapfilter.js";

const ALL = ALL_CATEGORIES;

function only(...keys) {
  return new Set(keys);
}

const state = (layer, name, code) => ({ layer, name, state: code });
const country = (name) => ({ layer: "", name, state: "" });

test("loggingFlags marks qualities without losing Heard Only", () => {
  const has = (flags, key) => (flags & CATEGORY_BITS[key]) !== 0;
  const plain = loggingFlags({});
  assert.equal(has(plain, "heard"), true);
  assert.equal(has(plain, "audio"), false);
  assert.equal(has(plain, "eqsl"), false);
  assert.equal(has(plain, "paper"), false);

  assert.equal(has(loggingFlags({ hasAudioAttach: true }), "audio"), true);
  assert.equal(has(loggingFlags({ qslEmail: 1 }), "eqsl"), true);
  assert.equal(has(loggingFlags({ qslPaper: 1 }), "paper"), true);
  // A paper QSL is still a heard logging.
  assert.equal(has(loggingFlags({ qslPaper: 1 }), "heard"), true);
});

test("country aliases match the world GeoJSON names", () => {
  assert.equal(canonicalCountry("United States"), "united states of america");
  assert.equal(canonicalCountry("USA"), "united states of america");
  assert.equal(canonicalCountry("Canada"), "canada");
});

test("Canadian province codes accept names, codes and legacy aliases", () => {
  assert.equal(canadianProvinceCode("Ontario"), "ON");
  assert.equal(canadianProvinceCode("on"), "ON");
  assert.equal(canadianProvinceCode("PQ"), "QC");
  assert.equal(canadianProvinceCode("Newfoundland"), "NL");
});

test("an entity is painted with its strongest logged quality", () => {
  const logged = buildLogged([{ country: "Mexico", qslPaper: 1, hasAudioAttach: true }]);
  assert.equal(shapeCategory(logged, country("Mexico"), ALL, true), "paper");
});

test("hiding a strong category falls back to a weaker visible one", () => {
  const logged = buildLogged([{ country: "Mexico", qslPaper: 1 }]);
  assert.equal(shapeCategory(logged, country("Mexico"), only("paper"), true), "paper");
  assert.equal(shapeCategory(logged, country("Mexico"), only("heard"), true), "heard");
  assert.equal(shapeCategory(logged, country("Mexico"), only("audio"), true), null);
});

test("filtering every category hides all loggings", () => {
  const logged = buildLogged([{ country: "Mexico", qslPaper: 1 }]);
  assert.equal(shapeCategory(logged, country("Mexico"), new Set(), true), null);
});

test("Domestic off highlights the US and Canada as one country each", () => {
  const logged = buildLogged([
    { country: "United States", state: "New York", qslPaper: 1 },
    { country: "Canada", state: "Ontario", hasAudioAttach: true },
    { country: "Canada", state: "Quebec", qslPaper: 1 },
  ]);

  // Country polygons carry the highlight, at the strongest quality logged.
  assert.equal(shapeCategory(logged, country("united states of america"), ALL, false), "paper");
  assert.equal(shapeCategory(logged, country("canada"), ALL, false), "paper");

  // Subdivision shapes are not drawn, so only the country is coloured.
  assert.equal(
    shapeCategory(logged, state("us-states", "new york", "NY"), ALL, false),
    HIDDEN_SHAPE
  );
  assert.equal(
    shapeCategory(logged, state("ca-provinces", "ontario", "ON"), ALL, false),
    HIDDEN_SHAPE
  );
});

test("Domestic on highlights US states and Canadian provinces individually", () => {
  const logged = buildLogged([
    { country: "United States", state: "New York", qslPaper: 1 },
    { country: "United States", state: "Texas" },
    { country: "Canada", state: "Ontario", hasAudioAttach: true },
  ]);

  assert.equal(shapeCategory(logged, state("us-states", "new york", "NY"), ALL, true), "paper");
  assert.equal(shapeCategory(logged, state("us-states", "texas", "TX"), ALL, true), "heard");
  assert.equal(shapeCategory(logged, state("us-states", "nevada", "NV"), ALL, true), null);
  assert.equal(shapeCategory(logged, state("ca-provinces", "ontario", "ON"), ALL, true), "audio");
  assert.equal(shapeCategory(logged, state("ca-provinces", "quebec", "QC"), ALL, true), null);

  // The country polygon stays plain unless the whole country was logged.
  assert.equal(shapeCategory(logged, country("united states of america"), ALL, true), null);
  assert.equal(shapeCategory(logged, country("canada"), ALL, true), null);
});

test("a whole-country logging still colours every subdivision", () => {
  const logged = buildLogged([{ country: "Canada", qslEmail: 1 }]);
  assert.equal(shapeCategory(logged, state("ca-provinces", "ontario", "ON"), ALL, true), "eqsl");
  assert.equal(shapeCategory(logged, country("canada"), ALL, true), "eqsl");
});

test("a logging saved with a full province name matches the province shape", () => {
  const logged = buildLogged([{ country: "Canada", state: "Newfoundland and Labrador" }]);
  assert.equal(
    shapeCategory(logged, state("ca-provinces", "newfoundland and labrador", "NL"), ALL, true),
    "heard"
  );
});

test("non-subdivided countries are always coloured as one shape", () => {
  const logged = buildLogged([{ country: "Australia", state: "" }]);
  assert.equal(shapeCategory(logged, country("Australia"), ALL, true), "heard");
  assert.equal(shapeCategory(logged, country("Australia"), ALL, false), "heard");
});

test("station markers take the colour of their own logging", () => {
  const marker = (logging) => categoryForFlags(loggingFlags(logging), ALL);
  assert.equal(marker({}), "heard");
  assert.equal(marker({ hasAudioAttach: true }), "audio");
  assert.equal(marker({ qslEmail: 1 }), "eqsl");
  assert.equal(marker({ qslPaper: 1 }), "paper");
  // Strongest proof wins, and a paper QSL also counts as heard.
  assert.equal(marker({ qslPaper: 1, hasAudioAttach: true, qslEmail: 1 }), "paper");
  assert.equal(categoryForFlags(loggingFlags({ qslPaper: 1 }), only("heard")), "heard");
});

test("station markers are hidden when their category is filtered out", () => {
  assert.equal(categoryForFlags(loggingFlags({ qslPaper: 1 }), only("heard")), "heard");
  assert.equal(categoryForFlags(loggingFlags({ qslPaper: 1 }), only("audio")), null);
  assert.equal(categoryForFlags(loggingFlags({}), new Set()), null);
});

test("every category has a marker fill", () => {
  for (const { key } of FILTER_OPTIONS) {
    assert.equal(typeof CATEGORY_MARKER_FILLS[key], "string");
  }
});

test("HIDDEN_SHAPE is distinct from 'not logged'", () => {
  // A missing logging returns null (neutral shape); a suppressed subdivision
  // returns HIDDEN_SHAPE (nothing drawn at all).
  assert.notEqual(HIDDEN_SHAPE, null);
  assert.equal(typeof HIDDEN_SHAPE, "string");
});

// The Filter's "Countries" and "Stations" boxes switch the two kinds of paint
// independently. These mirror the two style functions in Map.svelte so the
// combinations are pinned down without a browser.
function shapePaint(logged, shape, enabled, domestic, showCountries) {
  if (!showCountries) return "neutral";
  const category = shapeCategory(logged, shape, enabled, domestic);
  if (category === HIDDEN_SHAPE) return "hidden";
  return category || "neutral";
}

function stationPaint(logging, enabled, showStations) {
  if (!showStations) return "hidden";
  return categoryForFlags(loggingFlags(logging), enabled) || "hidden";
}

test("Countries and Stations switch the shading and the markers independently", () => {
  const loggings = [
    { country: "Mexico", qslPaper: 1 },
    { country: "Australia", qslEmail: 1 },
  ];
  const logged = buildLogged(loggings);

  // Both on (the default): shading plus markers.
  assert.equal(shapePaint(logged, country("Mexico"), ALL, true, true), "paper");
  assert.equal(stationPaint(loggings[0], ALL, true), "paper");

  // Countries off, Stations on: uncoloured shapes, coloured markers.
  assert.equal(shapePaint(logged, country("Mexico"), ALL, true, false), "neutral");
  assert.equal(stationPaint(loggings[0], ALL, true), "paper");

  // Stations off, Countries on: coloured shapes, no markers.
  assert.equal(shapePaint(logged, country("Australia"), ALL, true, true), "eqsl");
  assert.equal(stationPaint(loggings[1], ALL, false), "hidden");

  // Neither: nothing coloured and no markers.
  assert.equal(shapePaint(logged, country("Mexico"), ALL, true, false), "neutral");
  assert.equal(stationPaint(loggings[0], ALL, false), "hidden");
});

test("Countries off also leaves logged states and provinces uncoloured", () => {
  const logged = buildLogged([{ country: "United States", state: "Texas" }]);
  assert.equal(shapePaint(logged, state("us-states", "texas", "TX"), ALL, true, true), "heard");
  assert.equal(shapePaint(logged, state("us-states", "texas", "TX"), ALL, true, false), "neutral");
  // Non-domestic still hides subdivision shapes entirely while Countries is on.
  assert.equal(shapePaint(logged, state("us-states", "texas", "TX"), ALL, false, true), "hidden");
});

// Every shape in the map's two subdivision GeoJSONs must resolve to the code
// the loggings store. Puerto Rico was missing from US_STATE_CODES, so its code
// fell back to the upper-cased name ("PUERTO RICO") and never matched "PR",
// leaving PR loggings uncoloured. These lists come from
//   PublicaMundi/MappingAPI .../us-states.json
//   codeforamerica/click_that_hood .../canada.geojson
const US_STATE_SHAPES = [
  "Alabama", "Alaska", "Arizona", "Arkansas", "California", "Colorado",
  "Connecticut", "Delaware", "District of Columbia", "Florida", "Georgia",
  "Hawaii", "Idaho", "Illinois", "Indiana", "Iowa", "Kansas", "Kentucky",
  "Louisiana", "Maine", "Maryland", "Massachusetts", "Michigan", "Minnesota",
  "Mississippi", "Missouri", "Montana", "Nebraska", "Nevada", "New Hampshire",
  "New Jersey", "New Mexico", "New York", "North Carolina", "North Dakota",
  "Ohio", "Oklahoma", "Oregon", "Pennsylvania", "Puerto Rico", "Rhode Island",
  "South Carolina", "South Dakota", "Tennessee", "Texas", "Utah", "Vermont",
  "Virginia", "Washington", "West Virginia", "Wisconsin", "Wyoming",
];

const CA_PROVINCE_SHAPES = [
  "Alberta", "British Columbia", "Manitoba", "New Brunswick",
  "Newfoundland and Labrador", "Northwest Territories", "Nova Scotia",
  "Nunavut", "Ontario", "Prince Edward Island", "Quebec", "Saskatchewan",
  "Yukon Territory",
];

test("every US state shape maps to a saved state code", () => {
  for (const label of US_STATE_SHAPES) {
    assert.ok(
      US_STATE_CODES[normalize(label)],
      `${label} has no US_STATE_CODES entry`
    );
  }
  // The one that used to be missing.
  assert.equal(US_STATE_CODES["puerto rico"], "PR");
});

test("every Canadian province shape maps to a saved province code", () => {
  for (const label of CA_PROVINCE_SHAPES) {
    assert.ok(
      CA_PROVINCE_CODES[normalize(label)],
      `${label} has no CA_PROVINCE_CODES entry`
    );
  }
});

test("a Puerto Rico logging colours the Puerto Rico shape", () => {
  const logged = buildLogged([{ country: "United States", state: "PR", qslPaper: 1 }]);
  // Reproduce Map.svelte's featureStateCode() for the PR feature.
  const name = normalize("Puerto Rico");
  const code = US_STATE_CODES[name] || name.toUpperCase();
  assert.equal(code, "PR");
  assert.equal(shapeCategory(logged, state("us-states", name, code), ALL, true), "paper");
  // With Domestic off the whole US polygon carries it instead.
  assert.equal(shapeCategory(logged, country("united states of america"), ALL, false), "paper");
});
