<script>
  import { onMount, onDestroy } from "svelte";
  import { GetAllLoggings } from "../bindings/mwlog/app.js";
  import Map from "ol/Map.js";
  import View from "ol/View.js";
  import Feature from "ol/Feature.js";
  import Point from "ol/geom/Point.js";
  import TileLayer from "ol/layer/Tile.js";
  import VectorLayer from "ol/layer/Vector.js";
  import VectorSource from "ol/source/Vector.js";
  import OSM from "ol/source/OSM.js";
  import GeoJSON from "ol/format/GeoJSON.js";
  import { Fill, Stroke, Style, Circle as CircleStyle } from "ol/style.js";
  import { transform, fromLonLat } from "ol/proj.js";

  let loggings = $state([]);

  let map = $state.raw(null);
  let countriesLayer = $state.raw(null);
  let statesLayer = $state.raw(null);
  let stationsLayer = $state.raw(null);
  let stationTooltip = $state(null);

  const CENTER = transform([-100, 40], "EPSG:4326", "EPSG:3857");

  // States and provinces keep the original green; whole countries are red.
  const LOGGED_FILL = new Fill({
    color: "rgba(34, 139, 34, 0.6)",
  });
  const LOGGED_STROKE = new Stroke({
    color: "rgba(0, 100, 0, 0.8)",
    width: 1,
  });
  const LOGGED_STYLE = new Style({ fill: LOGGED_FILL, stroke: LOGGED_STROKE });

  const LOGGED_COUNTRY_FILL = new Fill({
    color: "rgba(255, 0, 0, 0.6)",
  });
  const LOGGED_COUNTRY_STROKE = new Stroke({
    color: "rgba(139, 0, 0, 0.8)",
    width: 1,
  });
  const LOGGED_COUNTRY_STYLE = new Style({
    fill: LOGGED_COUNTRY_FILL,
    stroke: LOGGED_COUNTRY_STROKE,
  });

  const UNLOGGED_FILL = new Fill({
    color: "rgba(200, 200, 200, 0.15)",
  });
  const UNLOGGED_STROKE = new Stroke({
    color: "rgba(120, 120, 120, 0.4)",
    width: 0.5,
  });
  const UNLOGGED_STYLE = new Style({ fill: UNLOGGED_FILL, stroke: UNLOGGED_STROKE });

  // Logged-station markers: a small point with the station name and frequency.
  const STATION_POINT_FILL = new Fill({ color: "rgba(255, 213, 79, 0.95)" });
  const STATION_POINT_STROKE = new Stroke({
    color: "rgba(0, 0, 0, 0.85)",
    width: 2,
  });
  const STATION_STYLE = new Style({
    image: new CircleStyle({
      radius: 5,
      fill: STATION_POINT_FILL,
      stroke: STATION_POINT_STROKE,
    }),
  });

  function stationLabel(callSign, frequency, city) {
    const stationLine = [callSign, frequency].filter(Boolean).join(" ");
    return [stationLine, city].filter(Boolean).join("\n");
  }

  function stationFeatures(loggings) {
    const features = [];
    for (const logging of loggings) {
      const rawLatitude = String(logging.latitude ?? "").trim();
      const rawLongitude = String(logging.longitude ?? "").trim();
      if (!rawLatitude || !rawLongitude) continue;

      const latitude = Number(rawLatitude);
      const longitude = Number(rawLongitude);
      if (
        !Number.isFinite(latitude) ||
        !Number.isFinite(longitude) ||
        latitude === 0 ||
        longitude === 0 ||
        latitude < -90 ||
        latitude > 90 ||
        longitude < -180 ||
        longitude > 180
      ) {
        continue;
      }

      const callSign = String(logging.callSign ?? "").trim();
      const frequency = String(logging.frequency ?? "").trim();
      const city = String(logging.city ?? "").trim();
      if (!callSign && !frequency) continue;

      const feature = new Feature({
        geometry: new Point(fromLonLat([longitude, latitude])),
      });
      const label = stationLabel(callSign, frequency, city);
      feature.set("stationLabel", label);
      features.push(feature);
    }
    return features;
  }

  function clearStationHover() {
    stationTooltip = null;
    if (map) {
      map.getTargetElement().style.cursor = "";
    }
  }

  function handleStationPointerMove(event) {
    if (!map || !stationsLayer) return;
    const feature = map.forEachFeatureAtPixel(
      event.pixel,
      (candidate) => candidate,
      { layerFilter: (layer) => layer === stationsLayer, hitTolerance: 4 }
    );

    if (!feature) {
      clearStationHover();
      return;
    }

    const pointer = event.originalEvent;
    stationTooltip = {
      text: feature.get("stationLabel") || "",
      x: pointer.clientX,
      y: pointer.clientY,
    };
    map.getTargetElement().style.cursor = "pointer";
  }

  function updateStations() {
    if (!stationsLayer) return;
    clearStationHover();
    const source = stationsLayer.getSource();
    source.clear();
    source.addFeatures(stationFeatures(loggings));
  }

  // Full state name -> USPS 2-letter code (matches the codes stored in
  // loggings). Keys are normalised (lowercase, no accents/punctuation).
  const US_STATE_CODES = {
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
  };

  // Full province/territory name -> 2-letter code used in loggings.
  const CA_PROVINCE_CODES = {
    "alberta": "AB", "british columbia": "BC", "manitoba": "MB",
    "new brunswick": "NB", "newfoundland and labrador": "NL",
    "newfoundland": "NL", "labrador": "NL",
    "northwest territories": "NT", "nova scotia": "NS", "nunavut": "NU",
    "ontario": "ON", "prince edward island": "PE", "quebec": "QC",
    "saskatchewan": "SK", "yukon": "YT", "yukon territory": "YT",
  };

  // Older FCC data and saved loggings still use these abbreviations.
  const CA_PROVINCE_ALIASES = {
    NF: "NL",
    PQ: "QC",
    YK: "YT",
    PEI: "PE",
  };

  function canadianProvinceCode(value) {
    const upper = String(value ?? "").trim().toUpperCase();
    return CA_PROVINCE_ALIASES[upper] || CA_PROVINCE_CODES[normalize(value)] || upper;
  }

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

  function normalize(text) {
    return String(text ?? "")
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, " ")
      .trim();
  }

  function canonicalCountry(name) {
    const n = normalize(name);
    return COUNTRY_ALIASES[n] || n;
  }

  // Build the logged lookups from database rows:
  //   countries - canonical country names with any logging
  //   whole     - countries logged with no state (whole-country logging)
  //   states    - "country|CODE" and "country|fullname" for state loggings
  function buildLogged(loggings) {
    const countries = new Set();
    const whole = new Set();
    const states = new Set();
    for (const l of loggings) {
      const country = canonicalCountry(l.country);
      if (!country) continue;
      countries.add(country);
      const rawState = String(l.state ?? "").trim();
      if (!rawState) {
        whole.add(country);
        continue;
      }
      const state =
        country === "canada" ? canadianProvinceCode(rawState) : rawState.toUpperCase();
      states.add(`${country}|${state}`);
      states.add(`${country}|${normalize(state)}`);
      // Keep the spelling that was actually saved too, so full province names
      // and legacy codes still match their feature names.
      states.add(`${country}|${rawState.toUpperCase()}`);
      states.add(`${country}|${normalize(rawState)}`);
    }
    return { countries, whole, states };
  }

  function getFeatureName(feature) {
    return (
      feature.get("name") ??
      feature.get("NAME") ??
      feature.get("name_en") ??
      ""
    );
  }

  function featureStateCode(feature) {
    const raw = normalize(getFeatureName(feature));
    if (feature.get("layer") === "us-states") {
      return US_STATE_CODES[raw] || raw.toUpperCase();
    }
    if (feature.get("layer") === "ca-provinces") {
      return CA_PROVINCE_CODES[raw] || raw.toUpperCase();
    }
    return "";
  }

  function styleFunction(feature, logged) {
    const name = normalize(getFeatureName(feature));

    let isLogged = false;

    if (feature.get("layer")) {
      // A US state or Canadian province: colour it when that specific
      // state/province was logged, or when the whole country was logged.
      const country =
        feature.get("layer") === "us-states" ? "united states of america" : "canada";
      const code = featureStateCode(feature);
      isLogged =
        logged.whole.has(country) ||
        logged.states.has(`${country}|${code}`) ||
        logged.states.has(`${country}|${name}`);
    } else {
      // A country polygon. The US and Canada have state/province layers, so
      // their country polygon is only coloured for a whole-country logging
      // (a logging with no state); individual states are coloured instead.
      const country = canonicalCountry(name);
      const hasSubdivisions = country === "united states of america" || country === "canada";
      isLogged = hasSubdivisions
        ? logged.whole.has(country)
        : logged.countries.has(country);
    }

    if (isLogged) {
      return feature.get("layer") ? LOGGED_STYLE : LOGGED_COUNTRY_STYLE;
    }
    return UNLOGGED_STYLE;
  }

  let logged = $state.raw(buildLogged([]));

  // Note: this effect writes `logged`, which it does not read back, so it
  // cannot retrigger itself. Keep it that way if more styling state is added.
  $effect(() => {
    if (loggings && countriesLayer && statesLayer) {
      logged = buildLogged(loggings);
      countriesLayer.setStyle((f) => styleFunction(f, logged));
      statesLayer.setStyle((f) => styleFunction(f, logged));
      countriesLayer.getSource().changed();
      statesLayer.getSource().changed();
    }
  });

  // Interval ID for refreshing loggings
 let refreshInterval = null;
 let mapClosing = false;

  // stopRefresh ends the polling loop. It runs from onDestroy and from the
  // window's beforeunload/pagehide events: closing the Map window natively
  // does not always unmount the component first, and a timer that survives
  // the window makes the runtime log "Window ID not found" errors for every
  // call it sends.
  function stopRefresh() {
    mapClosing = true;
    if (refreshInterval) {
      clearInterval(refreshInterval);
      refreshInterval = null;
    }
  }

 onMount(async () => {
   window.addEventListener("beforeunload", stopRefresh);
   window.addEventListener("pagehide", stopRefresh);
   // Load loggings from the database so the map can color logged entities.
   // Rebuild `logged` explicitly here: the reactive statement above cannot
   // run yet because the layers do not exist until just below.
   try {
     loggings = await GetAllLoggings();
     logged = buildLogged(loggings);
     console.log(
       `✅ Map: loaded ${loggings.length} loggings ` +
         `(${logged.countries.size} countries, ${logged.states.size} state keys)`
     );
   } catch (err) {
     console.warn("Map: failed to load loggings:", err);
   }

   // Refresh loggings every 5 seconds so the map updates when new loggings are added
   refreshInterval = setInterval(async () => {
     if (mapClosing) return;
     try {
       loggings = await GetAllLoggings();
       logged = buildLogged(loggings);
       // The reactive statement below will pick up the change and update styles
       updateStations();
     } catch (err) {
       console.warn("Map: failed to refresh loggings:", err);
     }
   }, 5000);

   countriesLayer = new VectorLayer({
      source: new VectorSource({ wrapX: false }),
      style: (f) => styleFunction(f, logged),
    });
    statesLayer = new VectorLayer({
      source: new VectorSource({ wrapX: false }),
      style: (f) => styleFunction(f, logged),
    });
    stationsLayer = new VectorLayer({
      source: new VectorSource({ wrapX: false }),
      style: STATION_STYLE,
    });
    updateStations();

    map = new Map({
      target: "map",
      layers: [
        new TileLayer({
          source: new OSM(),
        }),
        countriesLayer,
        statesLayer,
        stationsLayer,
      ],
      view: new View({
        center: CENTER,
        zoom: 3,
        minZoom: 2,
        maxZoom: 6,
      }),
    });

    map.on("pointermove", handleStationPointerMove);
    map
      .getTargetElement()
      .addEventListener("mouseleave", clearStationHover);

    // Load world countries GeoJSON
    try {
      const countryResp = await fetch(
        "https://raw.githubusercontent.com/johan/world.geo.json/master/countries.geo.json"
      );
      const countryGeo = await countryResp.json();
      const format = new GeoJSON();
      const countryFeatures = format.readFeatures(countryGeo, {
        featureProjection: "EPSG:3857",
      });
      countriesLayer.getSource().addFeatures(countryFeatures);
    } catch (err) {
      console.warn("Map: failed to load world countries GeoJSON:", err);
    }

    // Load US states GeoJSON (PublicaMundi us-states.json: has full state
    // names in `properties.name`).
    try {
      const usResp = await fetch(
        "https://raw.githubusercontent.com/PublicaMundi/MappingAPI/master/data/geojson/us-states.json"
      );
      if (!usResp.ok) throw new Error(`HTTP ${usResp.status}`);
      const usGeo = await usResp.json();
      const format = new GeoJSON();
      const usFeatures = format.readFeatures(usGeo, {
        featureProjection: "EPSG:3857",
      });
      usFeatures.forEach((f) => f.set("layer", "us-states"));
      statesLayer.getSource().addFeatures(usFeatures);
    } catch (err) {
      console.warn("Map: failed to load US states GeoJSON:", err);
    }

    // Load Canadian provinces GeoJSON (codeforamerica click_that_hood:
    // canada.geojson with full province names in `properties.name`).
    try {
      const caResp = await fetch(
        "https://raw.githubusercontent.com/codeforamerica/click_that_hood/master/public/data/canada.geojson"
      );
      if (!caResp.ok) throw new Error(`HTTP ${caResp.status}`);
      const caGeo = await caResp.json();
      const format = new GeoJSON();
      const caFeatures = format.readFeatures(caGeo, {
        featureProjection: "EPSG:3857",
      });
      caFeatures.forEach((f) => f.set("layer", "ca-provinces"));
      statesLayer.getSource().addFeatures(caFeatures);
    } catch (err) {
      console.warn("Map: failed to load Canadian provinces GeoJSON:", err);
    }
  });

  onDestroy(() => {
    window.removeEventListener("beforeunload", stopRefresh);
    window.removeEventListener("pagehide", stopRefresh);
    if (map) {
      map
        .getTargetElement()
        ?.removeEventListener("mouseleave", clearStationHover);
      map.setTarget(null);
      map = null;
    }
    // Clear the refresh interval to prevent memory leaks
    stopRefresh();
  });

  function resize() {
    if (map) {
      map.updateSize();
    }
  }
</script>

<svelte:window onresize={resize} />

<div id="map" class="map"></div>

{#if stationTooltip}
  <div
    class="station-tooltip"
    style={`left: ${stationTooltip.x}px; top: ${stationTooltip.y}px;`}
  >{stationTooltip.text}</div>
{/if}

<style>
  #map {
    width: 100%;
    height: 100%;
    flex: 1;
    min-height: 400px;
    border: 1px solid var(--fg-muted);
    border-radius: 4px;
    overflow: hidden;
    background: var(--bg);
  }

  .station-tooltip {
    position: fixed;
    z-index: 30;
    max-width: 260px;
    padding: 4px 8px;
    background: var(--bg-panel);
    color: var(--fg);
    border: 1px solid var(--border-strong);
    border-radius: 8px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.45);
    font-size: 9pt;
    line-height: 1.25;
    white-space: pre-line;
    pointer-events: none;
    transform: translate(-50%, calc(-100% - 16px));
  }

  :global(.ol-zoom) {
    background: var(--bg);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
  }

  :global(.ol-zoom button) {
    color: var(--fg);
    background: var(--bg);
    border: 1px solid var(--border-strong);
  }
</style>
