import type { ProvinceStats } from "@/types";
import type { CircleLayerSpecification } from "maplibre-gl";

function hasMapCoordinates(row: ProvinceStats): boolean {
  return (
    Number.isFinite(row.latitude) &&
    Number.isFinite(row.longitude) &&
    !(row.latitude === 0 && row.longitude === 0)
  );
}

export type BubbleScaleOptions = {
  minRadius?: number;
  maxRadius?: number;
  /** Upper domain bound; values above still render at maxRadius. Default 90. */
  percentile?: number;
};

export type BubbleScaleContext = {
  minUsers: number;
  domainMaxUsers: number;
  minRadius: number;
  maxRadius: number;
};

const DEFAULT_MIN_RADIUS = 6;
const DEFAULT_MAX_RADIUS = 22;
const DEFAULT_PERCENTILE = 90;

export function percentile(sortedAsc: number[], p: number): number {
  if (sortedAsc.length === 0) return 0;
  if (sortedAsc.length === 1) return sortedAsc[0];

  const clamped = Math.min(100, Math.max(0, p));
  const index = (clamped / 100) * (sortedAsc.length - 1);
  const lower = Math.floor(index);
  const upper = Math.ceil(index);
  const weight = index - lower;
  return sortedAsc[lower] * (1 - weight) + sortedAsc[upper] * weight;
}

export function buildBubbleScaleContext(
  stats: ProvinceStats[],
  options?: BubbleScaleOptions
): BubbleScaleContext {
  const minRadius = options?.minRadius ?? DEFAULT_MIN_RADIUS;
  const maxRadius = options?.maxRadius ?? DEFAULT_MAX_RADIUS;
  const percentileP = options?.percentile ?? DEFAULT_PERCENTILE;

  const userCounts = stats
    .filter(hasMapCoordinates)
    .map((row) => Math.max(0, row.users ?? 0));

  const positive = userCounts.filter((n) => n > 0);

  if (positive.length === 0) {
    return { minUsers: 0, domainMaxUsers: 1, minRadius, maxRadius };
  }

  const minUsers = Math.min(...positive);
  const sorted = [...positive].sort((a, b) => a - b);
  const domainFromPercentile = percentile(sorted, percentileP);
  const domainMaxUsers = Math.max(domainFromPercentile, minUsers + 1);

  return { minUsers, domainMaxUsers, minRadius, maxRadius };
}

/**
 * Sqrt-normalized bubble radius (area ∝ users). Values above domainMaxUsers clamp to maxRadius.
 */
export function computeBubbleRadius(
  users: number,
  ctx: BubbleScaleContext
): number {
  const { minUsers, domainMaxUsers, minRadius, maxRadius } = ctx;
  const value = Math.max(0, users);

  if (value <= 0) return minRadius;

  if (domainMaxUsers <= minUsers || value >= domainMaxUsers) {
    return maxRadius;
  }

  const range = domainMaxUsers - minUsers;
  const normalized = (value - minUsers) / range;
  const radius = minRadius + (maxRadius - minRadius) * Math.sqrt(normalized);
  return Math.round(radius * 10) / 10;
}

type CircleRadiusPaint = NonNullable<CircleLayerSpecification["paint"]>;

/** MapLibre circle-radius: base radius from GeoJSON × zoom factor. */
export function circleRadiusZoomExpression(): CircleRadiusPaint["circle-radius"] {
  return [
    "interpolate",
    ["linear"],
    ["zoom"],
    4,
    ["*", ["get", "circleRadius"], 0.55],
    6,
    ["get", "circleRadius"],
    9,
    ["*", ["get", "circleRadius"], 1.25],
    12,
    ["*", ["get", "circleRadius"], 1.6],
  ] as CircleRadiusPaint["circle-radius"];
}
