import { interpolateInputStops } from "@/features/analytics/lib/stats-to-geojson";

/** Five-stop blue palettes — MapLibre/CSS legend share these. */
export const TASK_VOLUME_COLORS_LIGHT = [
  "#e0f2fe",
  "#bae6fd",
  "#38bdf8",
  "#0284c7",
  "#075985",
] as const;

export const TASK_VOLUME_COLORS_DARK = [
  "#475569",
  "#0891b2",
  "#0ea5e9",
  "#0284c7",
  "#7dd3fc",
] as const;

export type TaskVolumeColorOptions = {
  taskVolumeColors?: readonly string[];
};

export function taskVolumeValueStops(maxTasks: number): number[] {
  const [min, max] = interpolateInputStops(0, maxTasks);
  const range = max - min;
  return [
    min,
    min + range * 0.25,
    min + range * 0.5,
    min + range * 0.75,
    max,
  ];
}

export function taskVolumeGradientCss(colors: readonly string[]): string {
  return `linear-gradient(to right, ${colors.join(", ")})`;
}

function hexToRgb(hex: string): [number, number, number] {
  const normalized = hex.replace("#", "");
  return [
    parseInt(normalized.slice(0, 2), 16),
    parseInt(normalized.slice(2, 4), 16),
    parseInt(normalized.slice(4, 6), 16),
  ];
}

function rgbToHex(r: number, g: number, b: number): string {
  return `#${[r, g, b]
    .map((channel) =>
      Math.min(255, Math.max(0, Math.round(channel)))
        .toString(16)
        .padStart(2, "0")
    )
    .join("")}`;
}

function lerpHex(from: string, to: string, t: number): string {
  const [r1, g1, b1] = hexToRgb(from);
  const [r2, g2, b2] = hexToRgb(to);
  return rgbToHex(r1 + (r2 - r1) * t, g1 + (g2 - g1) * t, b1 + (b2 - b1) * t);
}

/** Mirrors MapLibre linear RGB interpolation for the task-volume stops. */
export function computeTaskVolumeColor(
  tasks: number,
  maxTasks: number,
  colors: readonly string[]
): string {
  const stops = taskVolumeValueStops(maxTasks);
  const value = Math.max(0, tasks);

  if (value <= stops[0]) return colors[0];
  if (value >= stops[4]) return colors[4];

  for (let i = 0; i < stops.length - 1; i++) {
    const upper = stops[i + 1];
    if (value <= upper) {
      const lower = stops[i];
      const t = upper === lower ? 0 : (value - lower) / (upper - lower);
      return lerpHex(colors[i], colors[i + 1], t);
    }
  }

  return colors[4];
}

/** Sentinel for MapLibre comparisons — avoids matching empty keys. */
export const NO_SELECTION_KEY = "__none__";
