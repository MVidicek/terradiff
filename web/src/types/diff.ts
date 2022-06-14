export type ChangeType = "added" | "removed" | "modified" | "unchanged";

export interface AttributeChange {
  field: string;
  old_value: unknown;
  new_value: unknown;
}

export interface DiffFeatureProperties {
  _change_type: ChangeType;
  _feature_id: string;
  _geometry_changed: boolean;
  _centroid_distance?: number;
  _attribute_changes?: AttributeChange[];
  [key: string]: unknown;
}

export interface DiffGeometry {
  type: string;
  coordinates: unknown;
}

export interface DiffGeoJSONFeature {
  type: "Feature";
  geometry: DiffGeometry;
  properties: DiffFeatureProperties;
}

export interface DiffGeoJSON {
  type: "FeatureCollection";
  features: DiffGeoJSONFeature[];
}

export interface DiffSummary {
  total_a: number;
  total_b: number;
  added: number;
  removed: number;
  modified: number;
  unchanged: number;
}
