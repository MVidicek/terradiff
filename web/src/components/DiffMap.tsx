import React, { useRef, useEffect } from "react";
import maplibregl from "maplibre-gl";
import type { DiffGeoJSON, DiffFeatureProperties } from "../types/diff";

interface VisibleLayers {
  added: boolean;
  removed: boolean;
  modified: boolean;
}

interface DiffMapProps {
  geojson: DiffGeoJSON;
  visibleLayers: VisibleLayers;
  onFeatureClick: (properties: DiffFeatureProperties) => void;
}

const COLORS: Record<string, string> = {
  added: "#22c55e",
  removed: "#ef4444",
  modified: "#eab308",
};

export const DiffMap: React.FC<DiffMapProps> = ({
  geojson,
  visibleLayers,
  onFeatureClick,
}) => {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<maplibregl.Map | null>(null);

  useEffect(() => {
    if (!containerRef.current) return;

    const map = new maplibregl.Map({
      container: containerRef.current,
      style: {
        version: 8,
        sources: {
          osm: {
            type: "raster",
            tiles: ["https://tile.openstreetmap.org/{z}/{x}/{y}.png"],
            tileSize: 256,
            attribution: "&copy; OpenStreetMap contributors",
          },
        },
        layers: [
          {
            id: "osm",
            type: "raster",
            source: "osm",
          },
        ],
      },
      center: [15.98, 45.82],
      zoom: 13,
    });

    map.addControl(new maplibregl.NavigationControl(), "top-left");

    map.on("load", () => {
      map.addSource("diff", {
        type: "geojson",
        data: geojson as unknown as GeoJSON.FeatureCollection,
      });

      // Fill layer for polygons.
      map.addLayer({
        id: "diff-fill-added",
        type: "fill",
        source: "diff",
        filter: [
          "all",
          ["==", ["get", "_change_type"], "added"],
          [
            "any",
            ["==", ["geometry-type"], "Polygon"],
            ["==", ["geometry-type"], "MultiPolygon"],
          ],
        ],
        paint: {
          "fill-color": COLORS.added,
          "fill-opacity": 0.35,
        },
      });

      map.addLayer({
        id: "diff-fill-removed",
        type: "fill",
        source: "diff",
        filter: [
          "all",
          ["==", ["get", "_change_type"], "removed"],
          [
            "any",
            ["==", ["geometry-type"], "Polygon"],
            ["==", ["geometry-type"], "MultiPolygon"],
          ],
        ],
        paint: {
          "fill-color": COLORS.removed,
          "fill-opacity": 0.35,
        },
      });

      map.addLayer({
        id: "diff-fill-modified",
        type: "fill",
        source: "diff",
        filter: [
          "all",
          ["==", ["get", "_change_type"], "modified"],
          [
            "any",
            ["==", ["geometry-type"], "Polygon"],
            ["==", ["geometry-type"], "MultiPolygon"],
          ],
        ],
        paint: {
          "fill-color": COLORS.modified,
          "fill-opacity": 0.35,
        },
      });

      // Outline layers.
      for (const changeType of ["added", "removed", "modified"] as const) {
        map.addLayer({
          id: `diff-line-${changeType}`,
          type: "line",
          source: "diff",
          filter: ["==", ["get", "_change_type"], changeType],
          paint: {
            "line-color": COLORS[changeType],
            "line-width": 2,
          },
        });
      }

      // Point layers.
      for (const changeType of ["added", "removed", "modified"] as const) {
        map.addLayer({
          id: `diff-point-${changeType}`,
          type: "circle",
          source: "diff",
          filter: [
            "all",
            ["==", ["get", "_change_type"], changeType],
            ["==", ["geometry-type"], "Point"],
          ],
          paint: {
            "circle-color": COLORS[changeType],
            "circle-radius": 6,
            "circle-stroke-color": "#fff",
            "circle-stroke-width": 1,
          },
        });
      }

      // Fit map to data bounds.
      const bounds = new maplibregl.LngLatBounds();
      let hasCoords = false;

      for (const feature of geojson.features) {
        if (!feature.geometry?.coordinates) continue;
        try {
          const flat = flattenCoordinates(feature.geometry);
          for (const coord of flat) {
            bounds.extend(coord as [number, number]);
            hasCoords = true;
          }
        } catch {
          // skip malformed features
        }
      }

      if (hasCoords) {
        map.fitBounds(bounds, { padding: 60, maxZoom: 16 });
      }

      // Click handlers.
      const clickLayers = [
        "diff-fill-added",
        "diff-fill-removed",
        "diff-fill-modified",
        "diff-point-added",
        "diff-point-removed",
        "diff-point-modified",
      ];

      for (const layerId of clickLayers) {
        map.on("click", layerId, (e) => {
          if (e.features && e.features.length > 0) {
            const props = e.features[0]
              .properties as unknown as DiffFeatureProperties;
            onFeatureClick(props);
          }
        });

        map.on("mouseenter", layerId, () => {
          map.getCanvas().style.cursor = "pointer";
        });

        map.on("mouseleave", layerId, () => {
          map.getCanvas().style.cursor = "";
        });
      }
    });

    mapRef.current = map;

    return () => {
      map.remove();
      mapRef.current = null;
    };
  }, [geojson, onFeatureClick]);

  // Update layer visibility when toggles change.
  useEffect(() => {
    const map = mapRef.current;
    if (!map || !map.isStyleLoaded()) return;

    for (const changeType of ["added", "removed", "modified"] as const) {
      const visible = visibleLayers[changeType];
      const visibility = visible ? "visible" : "none";

      const layerIds = [
        `diff-fill-${changeType}`,
        `diff-line-${changeType}`,
        `diff-point-${changeType}`,
      ];

      for (const id of layerIds) {
        if (map.getLayer(id)) {
          map.setLayoutProperty(id, "visibility", visibility);
        }
      }
    }
  }, [visibleLayers]);

  return (
    <div
      ref={containerRef}
      style={{ width: "100%", height: "100%", position: "absolute" }}
    />
  );
};

function flattenCoordinates(
  geometry: DiffGeoJSON["features"][0]["geometry"]
): number[][] {
  const coords = geometry.coordinates;

  switch (geometry.type) {
    case "Point":
      return [coords as number[]];
    case "LineString":
    case "MultiPoint":
      return coords as number[][];
    case "Polygon":
    case "MultiLineString":
      return (coords as number[][][]).flat();
    case "MultiPolygon":
      return (coords as number[][][][]).flat(2);
    default:
      return [];
  }
}
