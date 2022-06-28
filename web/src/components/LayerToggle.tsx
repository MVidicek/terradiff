import React from "react";

interface VisibleLayers {
  added: boolean;
  removed: boolean;
  modified: boolean;
}

interface LayerToggleProps {
  visibleLayers: VisibleLayers;
  onChange: (layers: VisibleLayers) => void;
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    width: 200,
    backgroundColor: "#16213e",
    border: "1px solid #0f3460",
    borderRadius: 8,
    padding: 12,
    fontSize: 13,
  },
  title: {
    fontSize: 12,
    fontWeight: 600,
    color: "#9ca3af",
    textTransform: "uppercase" as const,
    marginBottom: 8,
  },
  row: {
    display: "flex",
    alignItems: "center",
    gap: 8,
    padding: "4px 0",
    cursor: "pointer",
  },
  checkbox: {
    width: 14,
    height: 14,
    cursor: "pointer",
    accentColor: "#6366f1",
  },
  dot: {
    width: 8,
    height: 8,
    borderRadius: "50%",
    display: "inline-block",
  },
  label: {
    flex: 1,
  },
};

const LAYER_CONFIG: Array<{
  key: keyof VisibleLayers;
  label: string;
  color: string;
}> = [
  { key: "added", label: "Added", color: "#22c55e" },
  { key: "removed", label: "Removed", color: "#ef4444" },
  { key: "modified", label: "Modified", color: "#eab308" },
];

export const LayerToggle: React.FC<LayerToggleProps> = ({
  visibleLayers,
  onChange,
}) => {
  const toggle = (key: keyof VisibleLayers) => {
    onChange({ ...visibleLayers, [key]: !visibleLayers[key] });
  };

  return (
    <div style={styles.container}>
      <div style={styles.title}>Layers</div>
      {LAYER_CONFIG.map(({ key, label, color }) => (
        <div key={key} style={styles.row} onClick={() => toggle(key)}>
          <input
            type="checkbox"
            checked={visibleLayers[key]}
            onChange={() => toggle(key)}
            style={styles.checkbox}
          />
          <span style={{ ...styles.dot, backgroundColor: color }} />
          <span style={styles.label}>{label}</span>
        </div>
      ))}
    </div>
  );
};
