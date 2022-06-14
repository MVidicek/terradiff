import { useState, useEffect } from "react";
import type { DiffGeoJSON, DiffSummary } from "../types/diff";

interface DiffData {
  geojson: DiffGeoJSON | null;
  summary: DiffSummary | null;
  loading: boolean;
  error: string | null;
}

export function useDiffData(): DiffData {
  const [geojson, setGeojson] = useState<DiffGeoJSON | null>(null);
  const [summary, setSummary] = useState<DiffSummary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const controller = new AbortController();

    async function fetchData() {
      try {
        const [geoRes, sumRes] = await Promise.all([
          fetch("/api/diff/geojson", { signal: controller.signal }),
          fetch("/api/diff/summary", { signal: controller.signal }),
        ]);

        if (!geoRes.ok) {
          throw new Error(`Failed to fetch diff GeoJSON: ${geoRes.status}`);
        }
        if (!sumRes.ok) {
          throw new Error(`Failed to fetch diff summary: ${sumRes.status}`);
        }

        const geoData = (await geoRes.json()) as DiffGeoJSON;
        const sumData = (await sumRes.json()) as DiffSummary;

        setGeojson(geoData);
        setSummary(sumData);
      } catch (err) {
        if (err instanceof Error && err.name !== "AbortError") {
          setError(err.message);
        }
      } finally {
        setLoading(false);
      }
    }

    fetchData();
    return () => controller.abort();
  }, []);

  return { geojson, summary, loading, error };
}
