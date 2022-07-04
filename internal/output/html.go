package output

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"

	"github.com/MVidicek/terradiff/internal/diff"
)

// HTMLFormatter generates a self-contained HTML report with an embedded
// MapLibre GL JS map showing the diff results.
type HTMLFormatter struct{}

// NewHTMLFormatter creates an HTML output formatter.
func NewHTMLFormatter() *HTMLFormatter {
	return &HTMLFormatter{}
}

// Write renders the diff result as a self-contained HTML page with a map.
func (f *HTMLFormatter) Write(result *diff.DiffResult, w io.Writer) error {
	geojson := buildGeoJSON(result)

	geojsonBytes, err := json.Marshal(geojson)
	if err != nil {
		return fmt.Errorf("marshaling GeoJSON: %w", err)
	}

	data := struct {
		Title    string
		Summary  diff.DiffResult
		GeoJSON  template.JS
	}{
		Title:   "terradiff Report",
		Summary: *result,
		GeoJSON: template.JS(geojsonBytes),
	}

	tmpl, err := template.New("report").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("parsing HTML template: %w", err)
	}

	return tmpl.Execute(w, data)
}

// buildGeoJSON converts diff results into a GeoJSON FeatureCollection
// with a "change_type" property on each feature for styling.
func buildGeoJSON(result *diff.DiffResult) map[string]interface{} {
	features := make([]map[string]interface{}, 0, len(result.Changes))

	for _, ch := range result.Changes {
		var geomType string
		var coords interface{}
		var props map[string]interface{}

		switch ch.Type {
		case diff.Added:
			if ch.FeatureB == nil {
				continue
			}
			geomType = ch.FeatureB.GeometryType
			coords = ch.FeatureB.Coordinates
			props = copyProps(ch.FeatureB.Properties)
		case diff.Removed:
			if ch.FeatureA == nil {
				continue
			}
			geomType = ch.FeatureA.GeometryType
			coords = ch.FeatureA.Coordinates
			props = copyProps(ch.FeatureA.Properties)
		case diff.Modified:
			if ch.FeatureB == nil {
				continue
			}
			geomType = ch.FeatureB.GeometryType
			coords = ch.FeatureB.Coordinates
			props = copyProps(ch.FeatureB.Properties)
		default:
			continue
		}

		if geomType == "" {
			continue
		}

		props["_change_type"] = string(ch.Type)
		props["_feature_id"] = ch.ID
		props["_geometry_changed"] = ch.GeometryChanged

		if len(ch.AttributeChanges) > 0 {
			changedFields := make([]string, len(ch.AttributeChanges))
			for i, ac := range ch.AttributeChanges {
				changedFields[i] = ac.Field
			}
			props["_changed_fields"] = changedFields
		}

		feature := map[string]interface{}{
			"type": "Feature",
			"geometry": map[string]interface{}{
				"type":        geomType,
				"coordinates": coords,
			},
			"properties": props,
		}
		features = append(features, feature)
	}

	return map[string]interface{}{
		"type":     "FeatureCollection",
		"features": features,
	}
}

// copyProps creates a shallow copy of a properties map.
func copyProps(src map[string]interface{}) map[string]interface{} {
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}}</title>
  <script src="https://unpkg.com/maplibre-gl@2.4.0/dist/maplibre-gl.js"></script>
  <link href="https://unpkg.com/maplibre-gl@2.4.0/dist/maplibre-gl.css" rel="stylesheet">
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace; background: #1a1a2e; color: #e0e0e0; }
    #header { padding: 16px 24px; background: #16213e; border-bottom: 1px solid #0f3460; }
    #header h1 { font-size: 18px; font-weight: 600; }
    #stats { display: flex; gap: 24px; padding: 12px 24px; background: #16213e; border-bottom: 1px solid #0f3460; font-size: 14px; }
    .stat { display: flex; align-items: center; gap: 6px; }
    .dot { width: 10px; height: 10px; border-radius: 50%; display: inline-block; }
    .dot-added { background: #22c55e; }
    .dot-removed { background: #ef4444; }
    .dot-modified { background: #eab308; }
    #map { width: 100%; height: calc(100vh - 100px); }
    #inspector { position: absolute; top: 110px; right: 16px; width: 320px; background: #16213e; border: 1px solid #0f3460; border-radius: 8px; padding: 16px; display: none; max-height: 60vh; overflow-y: auto; font-size: 13px; }
    #inspector h3 { margin-bottom: 8px; }
    #inspector table { width: 100%; }
    #inspector td { padding: 2px 4px; border-bottom: 1px solid #0f3460; }
  </style>
</head>
<body>
  <div id="header"><h1>terradiff report</h1></div>
  <div id="stats">
    <div class="stat"><span class="dot dot-added"></span> {{.Summary.AddedN}} added</div>
    <div class="stat"><span class="dot dot-removed"></span> {{.Summary.RemovedN}} removed</div>
    <div class="stat"><span class="dot dot-modified"></span> {{.Summary.ModifiedN}} modified</div>
    <div class="stat">{{.Summary.UnchangedN}} unchanged</div>
  </div>
  <div id="map"></div>
  <div id="inspector"></div>
  <script>
    const diffData = {{.GeoJSON}};
    const map = new maplibregl.Map({
      container: 'map',
      style: { version: 8, sources: { osm: { type: 'raster', tiles: ['https://tile.openstreetmap.org/{z}/{x}/{y}.png'], tileSize: 256, attribution: '&copy; OpenStreetMap' } }, layers: [{ id: 'osm', type: 'raster', source: 'osm' }] },
      center: [15.98, 45.82],
      zoom: 13
    });
    map.on('load', function () {
      map.addSource('diff', { type: 'geojson', data: diffData });
      map.addLayer({ id: 'diff-fill', type: 'fill', source: 'diff', filter: ['any', ['==', ['geometry-type'], 'Polygon'], ['==', ['geometry-type'], 'MultiPolygon']], paint: { 'fill-color': ['match', ['get', '_change_type'], 'added', '#22c55e', 'removed', '#ef4444', 'modified', '#eab308', '#888'], 'fill-opacity': 0.35 }});
      map.addLayer({ id: 'diff-line', type: 'line', source: 'diff', paint: { 'line-color': ['match', ['get', '_change_type'], 'added', '#22c55e', 'removed', '#ef4444', 'modified', '#eab308', '#888'], 'line-width': 2 }});
      map.addLayer({ id: 'diff-point', type: 'circle', source: 'diff', filter: ['==', ['geometry-type'], 'Point'], paint: { 'circle-color': ['match', ['get', '_change_type'], 'added', '#22c55e', 'removed', '#ef4444', 'modified', '#eab308', '#888'], 'circle-radius': 6 }});
      const bounds = new maplibregl.LngLatBounds();
      diffData.features.forEach(f => { if (f.geometry && f.geometry.coordinates) { try { flatCoords(f.geometry).forEach(c => bounds.extend(c)); } catch(e){} }});
      if (!bounds.isEmpty()) map.fitBounds(bounds, { padding: 50 });
      map.on('click', 'diff-fill', showInspector);
      map.on('click', 'diff-line', showInspector);
      map.on('click', 'diff-point', showInspector);
    });
    function flatCoords(geom) {
      const c = geom.coordinates;
      if (geom.type === 'Point') return [c];
      if (geom.type === 'LineString' || geom.type === 'MultiPoint') return c;
      if (geom.type === 'Polygon' || geom.type === 'MultiLineString') return c.flat();
      if (geom.type === 'MultiPolygon') return c.flat(2);
      return [];
    }
    function showInspector(e) {
      const props = e.features[0].properties;
      const el = document.getElementById('inspector');
      let html = '<h3>' + (props._change_type || '') + ': ' + (props._feature_id || 'unknown') + '</h3><table>';
      for (const [k, v] of Object.entries(props)) { if (!k.startsWith('_')) html += '<tr><td><b>' + k + '</b></td><td>' + v + '</td></tr>'; }
      html += '</table>';
      el.innerHTML = html;
      el.style.display = 'block';
    }
  </script>
</body>
</html>`
