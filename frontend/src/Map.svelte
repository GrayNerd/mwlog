// frontend/src/Map.svelte
<script>
import { onMount } from 'svelte';
import * as ol from 'ol';

let map = null;
let markers = [];

onMount(() => {
    // Initialize map
    const vectorSource = new VectorSource({
      useSpatialIndex: true,
    });

    const mapView = new View({
      center: [0, 0],
      zoom: 2
    });

    map = new Map({
      target: 'map',
      layers: [
        new TileLayer({
          source: new OSMTileSource()
        }),
        new VectorLayer({
          source: vectorSource,
          style: new Style({
            image: new Icon({
              src: 'https://openlayers.org/en/v6.4.1/doc/img/marker-icon.png',
              scale: 0.5,
              anchor: [12, 41]
            })
          })
        })
      ],
      view: mapView
    });

    // Add sample markers (replace with your actual data)
    const sampleStations = [
      { lat: 37.7749, lng: -122.4194, name: 'San Francisco' },
      { lat: 40.7128, lng: -74.0060, name: 'New York' }
    ];

    updateMarkers(sampleStations);
  });

  function updateMarkers(stations) {
    if (map) {
      // Clear existing markers
      markers.forEach(marker => marker.setMap(null));
      markers = [];

      // Add new markers
      stations.forEach(station => {
        const lat = station.lat;
        const lng = station.lng;
        
        const coordinate = [lng, lat];
        const point = new Point(coordinate);
        const feature = new Feature(point);
        
        feature.set('name', station.name);
        
        const style = new Style({
          image: new Icon({
            src: 'https://openlayers.org/en/v6.4.1/doc/img/marker-icon.png',
            scale: 0.5,
            anchor: [12, 41]
          })
        });
        
        feature.setStyle(style);
        
        const marker = new ol.Overlay({
          position: coordinate,
          element: document.createElement('div'),
          stopEvent: false
        });
        
        marker.element.innerHTML = `
          <div style="background: white; padding: 5px; border-radius: 50%; width: 20px; height: 20px; line-height: 20px; text-align: center; box-shadow: 0 0 5px rgba(0,0,0,0.5);">${station.name.substring(0, 1)}</div>
        `;
        
        map.addOverlay(marker);
        markers.push(marker);
      });
    }
  }
</script>

<!-- Map container -->
<div id="map" style="width: 100%; height: 500px;"></div>

<style>
  #map {
    border: 1px solid var(--fg-muted);
    border-radius: 4px;
    overflow: hidden;
  }
</style>
