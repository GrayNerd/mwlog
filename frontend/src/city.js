// City-name formatting for the logging form. This mirrors formatCityName in
// importFCC.go so a hand-typed city matches the names produced by an FCC
// import. Keep the special-case list in sync with the Go version.

const specialCases = {
  // Cities with "Saint" prefix
  "SAINT LOUIS": "St. Louis",
  "SAINT PAUL": "St. Paul",
  "SAINT PETERSBURG": "St. Petersburg",
  "SAINT CLOUD": "St. Cloud",

  // Cities with common prefixes/suffixes
  "FORT LAUDERDALE": "Fort Lauderdale",
  "FORT WORTH": "Fort Worth",
  "FORT WAYNE": "Fort Wayne",
  "EL PASO": "El Paso",
  "LAS VEGAS": "Las Vegas",
  "LOS ANGELES": "Los Angeles",
  "SAN FRANCISCO": "San Francisco",
  "SAN DIEGO": "San Diego",
  "SAN ANTONIO": "San Antonio",
  "SAN JOSE": "San Jose",
  "SANTA FE": "Santa Fe",
  "SANTA MONICA": "Santa Monica",
  "SANTA BARBARA": "Santa Barbara",

  // Cities with "Mc" or "Mac" prefixes
  MCALLEN: "McAllen",
  MACON: "Macon",

  // Cities with common conjunctions
  "PASO ROBLES": "Paso Robles",
  "RIO DE JANEIRO": "Rio de Janeiro",

  // Well-known cities that don't follow standard rules
  "NEW YORK": "New York",
  "NEW ORLEANS": "New Orleans",
  "NEW DELHI": "New Delhi",
  "KANSAS CITY": "Kansas City",
  "OKLAHOMA CITY": "Oklahoma City",
  "SALT LAKE CITY": "Salt Lake City",
  "IOWA CITY": "Iowa City",
  "JEFFERSON CITY": "Jefferson City",
  "CAPE TOWN": "Cape Town",
  "QUEBEC CITY": "Quebec City",
  DEKALB: "DeKalb",

  // Cities with hyphens
  "WINSTON-SALEM": "Winston-Salem",
  "COQUITLAM-LANGLEY": "Coquitlam-Langley",

  // Cities with apostrophes
  "COEUR D'ALENE": "Coeur d'Alene",
  "SIDI BOUZID": "Sidi Bouzid",
};

const LOWERCASE_PARTICLES = new Set([
  "DE",
  "DU",
  "LA",
  "LE",
  "VAN",
  "VON",
  "DI",
  "DA",
  "DEL",
  "DOS",
  "DER",
  "AL",
]);

const LOWERCASE_CONJUNCTIONS = new Set([
  "AND",
  "OR",
  "THE",
  "OF",
  "IN",
  "ON",
  "AT",
  "BY",
  "FOR",
  "WITH",
  "TO",
  "FROM",
]);

// formatCityName title-cases a city the way the FCC import does.
export function formatCityName(value) {
  const city = String(value ?? "").trim().toUpperCase();
  if (city === "") return "";

  if (specialCases[city]) {
    return specialCases[city];
  }

  const words = city.split(/\s+/);
  for (let i = 0; i < words.length; i++) {
    const word = words[i].toLowerCase();
    if (word === "") continue;

    if (word.includes("-")) {
      words[i] = word
        .split("-")
        .map((part) => (part ? part[0].toUpperCase() + part.slice(1) : part))
        .join("-");
      continue;
    }

    words[i] = word[0].toUpperCase() + word.slice(1);

    if (LOWERCASE_PARTICLES.has(word.toUpperCase()) && i > 0) {
      words[i] = word;
    } else if (
      LOWERCASE_CONJUNCTIONS.has(word.toUpperCase()) &&
      i > 0 &&
      i < words.length - 1
    ) {
      words[i] = word;
    }
  }

  return words.join(" ");
}
