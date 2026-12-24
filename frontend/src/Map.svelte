<script>
  import { onMount, onDestroy } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { GetAllLoggings } from "../bindings/mwlog/app.js";
  import { applyTheme } from "./theme.js";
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
  // OpenLayers' own control styling: without it `.ol-control` has no
  // `position: absolute`, so the zoom control loses its placement and any
  // background applied to `.ol-zoom` stretches it into a full-width band across
  // the top of the map. The Map component's <style> block then re-themes it.
  import "ol/ol.css";
  import {
    CA_PROVINCE_CODES,
    CATEGORY_COLORS,
    CATEGORY_MARKER_FILLS,
    FILTER_OPTIONS,
    US_STATE_CODES,
    buildLogged,
    categoryForFlags,
    loggingFlags,
    normalize,
    shapeCategory,
    HIDDEN_SHAPE,
  } from "./mapfilter.js";

  let loggings = $state([]);

  let map = $state.raw(null);
  let countriesLayer = $state.raw(null);
  let statesLayer = $state.raw(null);
  let stationsLayer = $state.raw(null);
  let stationTooltip = $state(null);

  const CENTER = transform([-100, 40], "EPSG:4326", "EPSG:3857");

  // One colour per category; countries and state/province shapes now share the
  // same palette (there is no separate colour for subdivisions any more).
  // The same paint values feed the Legend, so swatches never drift from the map.
  const CATEGORY_STYLES = Object.fromEntries(
    Object.entries(CATEGORY_COLORS).map(([category, colors]) => [
      category,
      new Style({
        fill: new Fill({ color: colors.fill }),
        stroke: new Stroke({ color: colors.stroke, width: 1 }),
      }),
    ])
  );

  const UNLOGGED_FILL = new Fill({
    color: "rgba(200, 200, 200, 0.15)",
  });
  const UNLOGGED_STROKE = new Stroke({
    color: "rgba(120, 120, 120, 0.4)",
    width: 0.5,
  });
  const UNLOGGED_STYLE = new Style({ fill: UNLOGGED_FILL, stroke: UNLOGGED_STROKE });

  // Logged-station markers: a small point with the station name and frequency.
  // The fill uses the category colour of that logging; the black outline is
  // unchanged from before, so the dots stay legible over the map tiles.
  const STATION_POINT_STROKE = new Stroke({
    color: "rgba(0, 0, 0, 0.85)",
    width: 2,
  });
  const STATION_STYLES = Object.fromEntries(
    Object.entries(CATEGORY_MARKER_FILLS).map(([category, color]) => [
      category,
      new Style({
        image: new CircleStyle({
          radius: 5,
          fill: new Fill({ color }),
          stroke: STATION_POINT_STROKE,
        }),
      }),
    ])
  );
  // A station whose category the filter hides is not drawn at all.
  const HIDDEN_STATION_STYLE = new Style({});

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
      // The marker colour follows the same category rules as the shapes.
      feature.set("categoryFlags", loggingFlags(logging));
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

  // styleFunction paints one shape for the current filter selection. The
  // category and Domestic logic lives in mapfilter.js so it stays testable.
  // With "Countries" unticked no shape is coloured at all, leaving each
  // country/state in its normal neutral world-map look.
  function styleFunction(feature, logged, enabled, domestic, showCountries) {
    if (!showCountries) return UNLOGGED_STYLE;
    const category = shapeCategory(
      logged,
      {
        layer: feature.get("layer") || "",
        name: normalize(getFeatureName(feature)),
        state: featureStateCode(feature),
      },
      enabled,
      domestic
    );
    if (category === HIDDEN_SHAPE) return null;
    return category ? CATEGORY_STYLES[category] : UNLOGGED_STYLE;
  }

  // Station markers take the colour of their own logging, and disappear when
  // their category is unticked in the Filter (matching the shapes). The
  // "Stations" tick box hides or shows them independently of the shapes.
  function stationStyle(feature, enabled, showStations) {
    if (!showStations) return HIDDEN_STATION_STYLE;
    const category = categoryForFlags(feature.get("categoryFlags") || 0, enabled);
    return category ? STATION_STYLES[category] : HIDDEN_STATION_STYLE;
  }

  let logged = $state.raw(buildLogged([]));

  // Filter state: which categories are shown, whether US states and Canadian
  // provinces are highlighted individually, and independent switches for the
  // country/state shading and the station markers. Everything is ticked by
  // default, so the map opens showing all loggings and their stations.
  let enabledCategories = $state(new Set(FILTER_OPTIONS.map((o) => o.key)));
  let domestic = $state(true);
  let showStations = $state(true);
  let showCountries = $state(true);

  function isCategoryEnabled(key) {
    return enabledCategories.has(key);
  }

  function setCategoryEnabled(key, enabled) {
    const next = new Set(enabledCategories);
    if (enabled) {
      next.add(key);
    } else {
      next.delete(key);
    }
    enabledCategories = next;
  }

  // Each upper-right box expands in place to hold its own list. The two are
  // independent, so the Filter list and the Legend can be open together; each
  // stays open until its own triangle is clicked again. Escape closes both.
  let filterOpen = $state(false);
  let legendOpen = $state(false);

  function toggleFilterMenu() {
    filterOpen = !filterOpen;
  }

  function toggleLegendMenu() {
    legendOpen = !legendOpen;
  }

  function handleWindowKeydown(event) {
    if (event.key !== "Escape") return;
    if (filterOpen || legendOpen) {
      event.preventDefault();
      filterOpen = false;
      legendOpen = false;
    }
  }

  // Note: this effect reads the loggings and the filter state, and writes
  // `logged`, which it never reads back, so it cannot retrigger itself. Keep it
  // that way if more styling state is added.
  $effect(() => {
    if (loggings && countriesLayer && statesLayer) {
      const enabled = new Set(enabledCategories);
      const showDomestic = domestic;
      const withCountries = showCountries;
      const withStations = showStations;
      logged = buildLogged(loggings);
      const paint = (f) =>
        styleFunction(f, logged, enabled, showDomestic, withCountries);
      countriesLayer.setStyle(paint);
      statesLayer.setStyle(paint);
      countriesLayer.getSource().changed();
      statesLayer.getSource().changed();
      // Markers recolour (and hide/show) with the same tick boxes.
      if (stationsLayer) {
        stationsLayer.setStyle((f) => stationStyle(f, enabled, withStations));
        stationsLayer.getSource().changed();
      }
    }
  });

  // Interval ID for refreshing loggings
 let refreshInterval = null;
 let mapClosing = false;

  // Theme subscription: like every other window, follow the theme the Settings
  // window saves. Without this the Filter/Legend boxes (and the zoom control)
  // kept the palette that was in place when the map window opened.
  let unsubscribeTheme = null;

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
   unsubscribeTheme = Events.On("themeChanged", (event) => {
     applyTheme(event.data);
   });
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
      style: (f) =>
        styleFunction(f, logged, enabledCategories, domestic, showCountries),
    });
    statesLayer = new VectorLayer({
      source: new VectorSource({ wrapX: false }),
      style: (f) =>
        styleFunction(f, logged, enabledCategories, domestic, showCountries),
    });
    stationsLayer = new VectorLayer({
      source: new VectorSource({ wrapX: false }),
      style: (f) => stationStyle(f, enabledCategories, showStations),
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
    if (unsubscribeTheme) {
      unsubscribeTheme();
      unsubscribeTheme = null;
    }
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

<svelte:window onresize={resize} onkeydown={handleWindowKeydown} />

<div class="map-shell">
  <div id="map" class="map"></div>

  <!-- Upper-right overlay: the Filter box with its checkbox list, and the
       Legend box below it. Each box expands in place to show its own rows, and
       the two can be open at the same time. -->
  <div class="map-controls">
    <div class="map-control">
      <button
        type="button"
        class="control-toggle"
        aria-haspopup="true"
        aria-expanded={filterOpen}
        title="Show or hide logged categories"
        onclick={toggleFilterMenu}
      >
        Filter
      </button>
      {#each FILTER_OPTIONS as option (option.key)}
        <label class="control-option" class:revealed={filterOpen}>
          <input
            type="checkbox"
            tabindex="-1"
            checked={isCategoryEnabled(option.key)}
            onchange={(event) =>
              setCategoryEnabled(option.key, event.currentTarget.checked)}
          />
          <span>{option.label}</span>
        </label>
      {/each}
      <label class="control-option" class:revealed={filterOpen}>
        <input
          type="checkbox"
          tabindex="-1"
          bind:checked={domestic}
        />
        <span>Domestic</span>
      </label>
      <label class="control-option" class:revealed={filterOpen}>
        <input
          type="checkbox"
          tabindex="-1"
          bind:checked={showStations}
        />
        <span>Stations</span>
      </label>
      <label class="control-option" class:revealed={filterOpen}>
        <input
          type="checkbox"
          tabindex="-1"
          bind:checked={showCountries}
        />
        <span>Countries</span>
      </label>
    </div>

    <div class="map-control">
      <button
        type="button"
        class="control-toggle"
        aria-haspopup="true"
        aria-expanded={legendOpen}
        title="Show the colour key"
        onclick={toggleLegendMenu}
      >
        Legend
      </button>
      {#each FILTER_OPTIONS as option (option.key)}
        <span class="legend-entry" class:revealed={legendOpen}>
          <span
            class="legend-swatch"
            style={`background: ${CATEGORY_COLORS[option.key].fill}; border-color: ${
              CATEGORY_COLORS[option.key].stroke
            };`}
          ></span>
          <span>{option.label}</span>
        </span>
      {/each}
    </div>
  </div>
</div>

{#if stationTooltip}
  <div
    class="station-tooltip"
    style={`left: ${stationTooltip.x}px; top: ${stationTooltip.y}px;`}
  >{stationTooltip.text}</div>
{/if}

<style>
  .map-shell {
    position: relative;
    display: flex;
    width: 100%;
    height: 100%;
    min-height: 400px;
    box-sizing: border-box;
    background: var(--bg);
  }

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

  /* Filter and Legend sit over the top-right corner of the map, stacked in one
     column. Each is a single box: the header row (a combobox-style toggle) and,
     when open, its rows live inside the same box, so there is no second panel.
     The two boxes are independent and can be open at the same time. */
  .map-controls {
    position: absolute;
    top: 10px;
    right: 10px;
    z-index: 20;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 6px;
    width: 170px;
  }

  .map-control {
    position: relative;
    display: flex;
    flex-direction: column;
    box-sizing: border-box;
    padding: 3px;
    background: var(--bg-panel);
    color: var(--fg);
    border: 1px solid var(--border-strong);
    border-radius: 6px;
    box-shadow: 0 8px 18px rgba(0, 0, 0, 0.45);
  }

  /* Looks like a closed combobox: field background, border and the shared
     dropdown triangle drawn as a background image. The box around it supplies
     the panel background, so the toggle keeps its own field colour. */
  .control-toggle {
    box-sizing: border-box;
    width: 100%;
    height: 1.6rem;
    padding: 2px 28px 2px 8px;
    font-size: 0.85rem;
    font-weight: 400;
    text-align: left;
    color: var(--fg);
    background-color: var(--bg-header);
    border: 1px solid var(--border);
    border-radius: 4px;
    background-image: var(--select-arrow);
    background-repeat: no-repeat;
    background-position: right 9px center;
    white-space: nowrap;
  }

  .control-toggle:hover:not(:disabled) {
    background-color: var(--bg-hover);
  }

  /* Rows sit inside the box below the header. While collapsed they are not
     rendered at all (display: none also keeps them out of the tab order), so a
     closed box is just the header row. */
  .control-option,
  .legend-entry {
    display: none;
  }

  .control-option.revealed,
  .legend-entry.revealed {
    display: flex;
  }

  .control-option {
    align-items: center;
    gap: 6px;
    margin-top: 4px;
    padding: 0 5px;
    font-size: 0.8rem;
    font-weight: 400;
    white-space: nowrap;
    cursor: pointer;
  }

  .legend-entry {
    align-items: center;
    gap: 7px;
    margin-top: 4px;
    padding: 0 5px;
    font-size: 0.8rem;
    font-weight: 400;
    white-space: nowrap;
  }

  .control-option input[type="checkbox"] {
    width: 15px;
    height: 15px;
    min-width: 0;
    padding: 0;
    margin: 0;
    accent-color: var(--accent);
  }

  /* Swatches reuse the exact fill and stroke colours painted on the map. */
  .legend-swatch {
    width: 16px;
    height: 12px;
    flex: 0 0 auto;
    border: 1px solid;
    border-radius: 2px;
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

  /* OpenLayers' control styling comes from ol/ol.css. These rules re-theme the
     zoom control with the app palette; because `.ol-zoom` is absolutely
     positioned by ol.css, the background and border apply to just the small
     button group in the top-left corner instead of stretching across the map. */
  :global(.ol-zoom) {
    background: var(--bg-panel);
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    overflow: hidden;
  }

  :global(.ol-zoom .ol-zoom-in),
  :global(.ol-zoom .ol-zoom-out) {
    color: var(--fg);
    background-color: var(--bg-panel);
    border: none;
  }

  :global(.ol-zoom .ol-zoom-in:hover),
  :global(.ol-zoom .ol-zoom-out:hover) {
    background-color: var(--bg-hover);
  }
</style>
