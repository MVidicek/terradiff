import React, { useState } from "react";
import { useDiffData } from "../hooks/useDiffData";
import { DiffMap } from "./DiffMap";
import { FeatureInspector } from "./FeatureInspector";
import { StatsPanel } from "./StatsPanel";
import { LayerToggle } from "./LayerToggle";
import type { DiffFeatureProperties } from "../types/diff";

import "maplibre-gl/dist/maplibre-gl.css";

const styles: Record<string, React.CSSProperties> = {
  container: {
    display: "flex",
    flexDirection: "column",
    height: "100vh",
    fontFamily:
      '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace',
    backgroundColor: "#1a1a2e",
    color: "#e0e0e0",
    margin: 0,
  },
  header: {
    display: "flex",
    alignItems: "center",
    justifyContent: "space-between",
    padding: "12px 20px",
    backgroundColor: "#16213e",
    borderBottom: "1px solid #0f3460",
  },
  title: {
    fontSize: 18,
    fontWeight: 600,
    margin: 0,
  },
  body: {
    display: "flex",
    flex: 1,
    position: "relative",
    overflow: "hidden",
  },
  mapArea: {
    flex: 1,
    position: "relative",
  },
  sidebar: {
    position: "absolute",
    top: 12,
    right: 12,
    display: "flex",
    flexDirection: "column",
    gap: 12,
    zIndex: 10,
    maxHeight: "calc(100% - 24px)",
    overflowY: "auto",
  },
  loading: {
    display: "flex",
    alignItems: "center",
    justifyContent: "center",
    height: "100vh",
    fontSize: 16,
    color: "#999",
  },
  error: {
    display: "flex",
    alignItems: "center",
    justifyContent: "center",
    height: "100vh",
    fontSize: 16,
    color: "#ef4444",
  },
};

export const App: React.FC = () => {
  const { geojson, summary, loading, error } = useDiffData();
  const [selectedFeature, setSelectedFeature] =
    useState<DiffFeatureProperties | null>(null);
  const [visibleLayers, setVisibleLayers] = useState({
    added: true,
    removed: true,
    modified: true,
  });

  if (loading) {
    return <div style={styles.loading}>Loading diff data...</div>;
  }

  if (error) {
    return <div style={styles.error}>Error: {error}</div>;
  }

  if (!geojson || !summary) {
    return <div style={styles.loading}>No diff data available.</div>;
  }

  return (
    <div style={styles.container}>
      <header style={styles.header}>
        <h1 style={styles.title}>terradiff</h1>
        <StatsPanel summary={summary} />
      </header>
      <div style={styles.body}>
        <div style={styles.mapArea}>
          <DiffMap
            geojson={geojson}
            visibleLayers={visibleLayers}
            onFeatureClick={setSelectedFeature}
          />
        </div>
        <div style={styles.sidebar}>
          <LayerToggle
            visibleLayers={visibleLayers}
            onChange={setVisibleLayers}
          />
          {selectedFeature && (
            <FeatureInspector
              properties={selectedFeature}
              onClose={() => setSelectedFeature(null)}
            />
          )}
        </div>
      </div>
    </div>
  );
};
