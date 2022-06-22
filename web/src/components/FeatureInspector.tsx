import React from "react";
import type { DiffFeatureProperties } from "../types/diff";

interface FeatureInspectorProps {
  properties: DiffFeatureProperties;
  onClose: () => void;
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    width: 320,
    backgroundColor: "#16213e",
    border: "1px solid #0f3460",
    borderRadius: 8,
    padding: 16,
    fontSize: 13,
  },
  header: {
    display: "flex",
    justifyContent: "space-between",
    alignItems: "center",
    marginBottom: 12,
  },
  title: {
    margin: 0,
    fontSize: 14,
    fontWeight: 600,
  },
  closeBtn: {
    background: "none",
    border: "none",
    color: "#999",
    cursor: "pointer",
    fontSize: 18,
    padding: 0,
    lineHeight: 1,
  },
  badge: {
    display: "inline-block",
    padding: "2px 8px",
    borderRadius: 4,
    fontSize: 11,
    fontWeight: 600,
    textTransform: "uppercase" as const,
    marginBottom: 8,
  },
  table: {
    width: "100%",
    borderCollapse: "collapse" as const,
  },
  row: {
    borderBottom: "1px solid #0f3460",
  },
  cellKey: {
    padding: "4px 8px 4px 0",
    fontWeight: 600,
    color: "#9ca3af",
    verticalAlign: "top",
    whiteSpace: "nowrap" as const,
  },
  cellValue: {
    padding: "4px 0",
    wordBreak: "break-word" as const,
  },
  section: {
    marginTop: 12,
  },
  sectionTitle: {
    fontSize: 12,
    fontWeight: 600,
    color: "#9ca3af",
    textTransform: "uppercase" as const,
    marginBottom: 6,
  },
  changeRow: {
    display: "flex",
    gap: 8,
    padding: "3px 0",
    borderBottom: "1px solid #0f3460",
    fontSize: 12,
  },
  oldValue: {
    color: "#ef4444",
    textDecoration: "line-through",
  },
  newValue: {
    color: "#22c55e",
  },
};

const BADGE_COLORS: Record<string, string> = {
  added: "#22c55e",
  removed: "#ef4444",
  modified: "#eab308",
};

export const FeatureInspector: React.FC<FeatureInspectorProps> = ({
  properties,
  onClose,
}) => {
  const changeType = properties._change_type;
  const featureId = properties._feature_id;

  // Separate internal props from user props.
  const userProps: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(properties)) {
    if (!key.startsWith("_")) {
      userProps[key] = value;
    }
  }

  // Parse attribute changes if present (may be serialized as JSON string).
  let attrChanges: Array<{
    field: string;
    old_value: unknown;
    new_value: unknown;
  }> = [];
  if (properties._attribute_changes) {
    if (typeof properties._attribute_changes === "string") {
      try {
        attrChanges = JSON.parse(properties._attribute_changes);
      } catch {
        // ignore parse errors
      }
    } else if (Array.isArray(properties._attribute_changes)) {
      attrChanges = properties._attribute_changes;
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <h3 style={styles.title}>Feature Details</h3>
        <button style={styles.closeBtn} onClick={onClose} title="Close">
          &times;
        </button>
      </div>

      <span
        style={{
          ...styles.badge,
          backgroundColor: BADGE_COLORS[changeType] || "#888",
          color: changeType === "modified" ? "#000" : "#fff",
        }}
      >
        {changeType}
      </span>

      {featureId && (
        <div style={{ marginBottom: 8, fontSize: 12, color: "#9ca3af" }}>
          ID: {featureId}
        </div>
      )}

      {properties._geometry_changed && (
        <div style={{ marginBottom: 8, fontSize: 12, color: "#eab308" }}>
          Geometry changed
          {properties._centroid_distance
            ? ` (moved ${Number(properties._centroid_distance).toFixed(1)}m)`
            : ""}
        </div>
      )}

      <div style={styles.section}>
        <div style={styles.sectionTitle}>Properties</div>
        <table style={styles.table}>
          <tbody>
            {Object.entries(userProps).map(([key, value]) => (
              <tr key={key} style={styles.row}>
                <td style={styles.cellKey}>{key}</td>
                <td style={styles.cellValue}>{formatValue(value)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {attrChanges.length > 0 && (
        <div style={styles.section}>
          <div style={styles.sectionTitle}>Changes</div>
          {attrChanges.map((change) => (
            <div key={change.field} style={styles.changeRow}>
              <span style={{ fontWeight: 600, minWidth: 60 }}>
                {change.field}:
              </span>
              <span style={styles.oldValue}>
                {formatValue(change.old_value)}
              </span>
              <span style={styles.newValue}>
                {formatValue(change.new_value)}
              </span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};

function formatValue(v: unknown): string {
  if (v === null || v === undefined) return "(none)";
  if (typeof v === "object") return JSON.stringify(v);
  return String(v);
}
