// Country reference list used by the logging form. Generated from the
// "name" field of
// https://raw.githubusercontent.com/johan/world.geo.json/master/countries.geo.json
// Do not hand-edit the list; regenerate it from the GeoJSON when needed.
// The one display exception is the United States, which is listed and saved
// as "United States"; the map maps it to the GeoJSON's full country name.

export const COUNTRIES = [
  "Afghanistan",
  "Albania",
  "Algeria",
  "Angola",
  "Antarctica",
  "Argentina",
  "Armenia",
  "Australia",
  "Austria",
  "Azerbaijan",
  "Bangladesh",
  "Belarus",
  "Belgium",
  "Belize",
  "Benin",
  "Bermuda",
  "Bhutan",
  "Bolivia",
  "Bosnia and Herzegovina",
  "Botswana",
  "Brazil",
  "Brunei",
  "Bulgaria",
  "Burkina Faso",
  "Burundi",
  "Cambodia",
  "Cameroon",
  "Canada",
  "Central African Republic",
  "Chad",
  "Chile",
  "China",
  "Colombia",
  "Costa Rica",
  "Croatia",
  "Cuba",
  "Cyprus",
  "Czech Republic",
  "Democratic Republic of the Congo",
  "Denmark",
  "Djibouti",
  "Dominican Republic",
  "East Timor",
  "Ecuador",
  "Egypt",
  "El Salvador",
  "Equatorial Guinea",
  "Eritrea",
  "Estonia",
  "Ethiopia",
  "Falkland Islands",
  "Fiji",
  "Finland",
  "France",
  "French Guiana",
  "French Southern and Antarctic Lands",
  "Gabon",
  "Gambia",
  "Georgia",
  "Germany",
  "Ghana",
  "Greece",
  "Greenland",
  "Guatemala",
  "Guinea",
  "Guinea Bissau",
  "Guyana",
  "Haiti",
  "Honduras",
  "Hungary",
  "Iceland",
  "India",
  "Indonesia",
  "Iran",
  "Iraq",
  "Ireland",
  "Israel",
  "Italy",
  "Ivory Coast",
  "Jamaica",
  "Japan",
  "Jordan",
  "Kazakhstan",
  "Kenya",
  "Kosovo",
  "Kuwait",
  "Kyrgyzstan",
  "Laos",
  "Latvia",
  "Lebanon",
  "Lesotho",
  "Liberia",
  "Libya",
  "Lithuania",
  "Luxembourg",
  "Macedonia",
  "Madagascar",
  "Malawi",
  "Malaysia",
  "Mali",
  "Malta",
  "Mauritania",
  "Mexico",
  "Moldova",
  "Mongolia",
  "Montenegro",
  "Morocco",
  "Mozambique",
  "Myanmar",
  "Namibia",
  "Nepal",
  "Netherlands",
  "New Caledonia",
  "New Zealand",
  "Nicaragua",
  "Niger",
  "Nigeria",
  "North Korea",
  "Northern Cyprus",
  "Norway",
  "Oman",
  "Pakistan",
  "Panama",
  "Papua New Guinea",
  "Paraguay",
  "Peru",
  "Philippines",
  "Poland",
  "Portugal",
  "Puerto Rico",
  "Qatar",
  "Republic of Serbia",
  "Republic of the Congo",
  "Romania",
  "Russia",
  "Rwanda",
  "Saudi Arabia",
  "Senegal",
  "Sierra Leone",
  "Slovakia",
  "Slovenia",
  "Solomon Islands",
  "Somalia",
  "Somaliland",
  "South Africa",
  "South Korea",
  "South Sudan",
  "Spain",
  "Sri Lanka",
  "Sudan",
  "Suriname",
  "Swaziland",
  "Sweden",
  "Switzerland",
  "Syria",
  "Taiwan",
  "Tajikistan",
  "Thailand",
  "The Bahamas",
  "Togo",
  "Trinidad and Tobago",
  "Tunisia",
  "Turkey",
  "Turkmenistan",
  "Uganda",
  "Ukraine",
  "United Arab Emirates",
  "United Kingdom",
  "United Republic of Tanzania",
  "United States",
  "Uruguay",
  "Uzbekistan",
  "Vanuatu",
  "Venezuela",
  "Vietnam",
  "West Bank",
  "Western Sahara",
  "Yemen",
  "Zambia",
  "Zimbabwe",
];

// Common spellings and abbreviations that should resolve to a name in
// COUNTRIES. The value is the canonical list entry.
const COUNTRY_ALIASES = {
  "Bahamas": "The Bahamas",
  "Cote d Ivoire": "Ivory Coast",
  "Czechia": "Czech Republic",
  "Côte d'Ivoire": "Ivory Coast",
  "Eswatini": "Swaziland",
  "Great Britain": "United Kingdom",
  "Korea, North": "North Korea",
  "Korea, Republic of": "South Korea",
  "North Macedonia": "Macedonia",
  "Republic of Korea": "South Korea",
  "Russian Federation": "Russia",
  "Serbia": "Republic of Serbia",
  "Tanzania": "United Republic of Tanzania",
  "Timor-Leste": "East Timor",
  "U.K.": "United Kingdom",
  "U.S.": "United States",
  "U.S.A.": "United States",
  "UK": "United Kingdom",
  "United States": "United States",
  "United States of America": "United States",
  "US": "United States",
  "USA": "United States",
};

// normalizeCountry folds accents, punctuation and case so searches and
// lookups ignore differences such as "Guinea-Bissau" vs "Guinea Bissau".
export function normalizeCountry(name) {
  return String(name ?? "")
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, " ")
    .trim();
}

const COUNTRIES_BY_NORMALIZED_NAME = new Map(
  COUNTRIES.map((country) => [normalizeCountry(country), country])
);

const ALIASES_BY_NORMALIZED_NAME = new Map(
  Object.entries(COUNTRY_ALIASES).map(([name, country]) => [
    normalizeCountry(name),
    country,
  ])
);

// canonicalCountry returns the matching list entry for a name, including
// the aliases above, or "" when the name is not in the reference list.
export function canonicalCountry(name) {
  const normalized = normalizeCountry(name);
  if (!normalized) return "";

  return (
    COUNTRIES_BY_NORMALIZED_NAME.get(normalized) ||
    ALIASES_BY_NORMALIZED_NAME.get(normalized) ||
    ""
  );
}

// countriesMatching returns every list entry that contains the typed text,
// in alphabetical order. An empty query returns the whole list.
export function countriesMatching(query) {
  const normalized = normalizeCountry(query);
  if (!normalized) return COUNTRIES;
  return COUNTRIES.filter((country) =>
    normalizeCountry(country).includes(normalized)
  );
}
