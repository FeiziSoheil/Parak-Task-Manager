import type { ProvinceStats } from "@/types";
import { locationStatsLabel } from "@/features/analytics/lib/normalize-city-stats";
import {
  buildBubbleScaleContext,
  computeBubbleRadius,
  type BubbleScaleOptions,
} from "@/features/analytics/lib/bubble-scale";
import {
  computeTaskVolumeColor,
  type TaskVolumeColorOptions,
} from "@/features/analytics/lib/task-volume-scale";

export type ProvinceStatsFeatureProps = ProvinceStats & {
  key: string;
  label: string;
  /** Set on GeoJSON features; optional on popup/selection objects. */
  circleRadius?: number;
  circleColor?: string;
};

export function provinceStatsKey(
  row: Pick<ProvinceStats, "province" | "city" | "latitude" | "longitude">
): string {
  const province = row.province?.trim() ?? "";
  const city = row.city?.trim() ?? "";

  if (province && city) return `${province}::${city}`;
  if (province) return province;
  if (city) return `::${city}`;

  const lat = Number(row.latitude);
  const lng = Number(row.longitude);
  if (
    Number.isFinite(lat) &&
    Number.isFinite(lng) &&
    !(lat === 0 && lng === 0)
  ) {
    return `@${lat.toFixed(5)},${lng.toFixed(5)}`;
  }

  return "";
}

/** Stable unique key for React lists — appends index when location key is empty. */
export function provinceStatsListKey(
  row: Pick<ProvinceStats, "province" | "city" | "latitude" | "longitude">,
  index: number
): string {
  const base = provinceStatsKey(row);
  return base ? `${base}#${index}` : `geo-row-${index}`;
}

export function hasMapCoordinates(row: ProvinceStats): boolean {
  return (
    Number.isFinite(row.latitude) &&
    Number.isFinite(row.longitude) &&
    !(row.latitude === 0 && row.longitude === 0)
  );
}

export type ProvinceStatsGeoJSON = GeoJSON.FeatureCollection<
  GeoJSON.Point,
  ProvinceStatsFeatureProps
>;

export function statsToGeoJSON(
  stats: ProvinceStats[],
  options?: BubbleScaleOptions & TaskVolumeColorOptions
): ProvinceStatsGeoJSON {
  const scaleContext = buildBubbleScaleContext(stats, options);
  const maxTasks = maxMetric(stats, "tasks");
  const taskColors = options?.taskVolumeColors;
  const features: GeoJSON.Feature<GeoJSON.Point, ProvinceStatsFeatureProps>[] =
    [];

  for (const row of stats) {
    if (!hasMapCoordinates(row)) continue;
    const key = provinceStatsKey(row);
    const tasks = row.tasks ?? 0;
    features.push({
      type: "Feature",
      geometry: {
        type: "Point",
        coordinates: [row.longitude, row.latitude],
      },
      properties: {
        ...row,
        key,
        label: locationStatsLabel(row),
        circleRadius: computeBubbleRadius(row.users ?? 0, scaleContext),
        circleColor:
          taskColors != null
            ? computeTaskVolumeColor(tasks, maxTasks, taskColors)
            : undefined,
      },
    });
  }

  return { type: "FeatureCollection", features };
}

export function maxMetric(
  stats: ProvinceStats[],
  key: "users" | "tasks"
): number {
  return stats.reduce((max, row) => Math.max(max, row[key] ?? 0), 0);
}

/** MapLibre interpolate stops — avoids zero-range when max is 0. */
export function interpolateInputStops(
  floor: number,
  max: number
): [number, number] {
  const high = max > floor ? max : floor + 1;
  return [floor, high];
}
