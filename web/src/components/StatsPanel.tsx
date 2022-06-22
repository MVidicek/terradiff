import React from "react";
import type { DiffSummary } from "../types/diff";

interface StatsPanelProps {
  summary: DiffSummary;
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    display: "flex",
    gap: 20,
    alignItems: "center",
    fontSize: 13,
  },
  stat: {
    display: "flex",
    alignItems: "center",
    gap: 6,
  },
  dot: {
    width: 8,
    height: 8,
    borderRadius: "50%",
    display: "inline-block",
  },
  count: {
    fontWeight: 600,
    fontVariantNumeric: "tabular-nums",
  },
};

export const StatsPanel: React.FC<StatsPanelProps> = ({ summary }) => {
  return (
    <div style={styles.container}>
      <div style={styles.stat}>
        <span style={{ ...styles.dot, backgroundColor: "#22c55e" }} />
        <span style={styles.count}>{summary.added}</span> added
      </div>
      <div style={styles.stat}>
        <span style={{ ...styles.dot, backgroundColor: "#ef4444" }} />
        <span style={styles.count}>{summary.removed}</span> removed
      </div>
      <div style={styles.stat}>
        <span style={{ ...styles.dot, backgroundColor: "#eab308" }} />
        <span style={styles.count}>{summary.modified}</span> modified
      </div>
      <div style={styles.stat}>
        <span style={styles.count}>{summary.unchanged}</span> unchanged
      </div>
    </div>
  );
};
