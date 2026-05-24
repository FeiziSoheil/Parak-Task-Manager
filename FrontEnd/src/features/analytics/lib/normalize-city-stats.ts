import type { ProvinceStats } from "@/types";

/** Normalize geo analytics rows from API. */
export function normalizeProvinceStats(row: ProvinceStats): ProvinceStats {
  return {
    ...row,
    province: row.province?.trim() ?? "",
    city: row.city?.trim() ?? "",
    latitude: Number(row.latitude) || 0,
    longitude: Number(row.longitude) || 0,
    users: Number(row.users) || 0,
    tasks: Number(row.tasks) || 0,
    done: Number(row.done) || 0,
    in_progress: Number(row.in_progress) || 0,
    todo: Number(row.todo) || 0,
  };
}

export function normalizeProvinceStatsList(
  stats: ProvinceStats[]
): ProvinceStats[] {
  return stats.map(normalizeProvinceStats);
}

export function locationStatsLabel(
  row: Pick<ProvinceStats, "province" | "city" | "latitude" | "longitude">
) {
  const province = row.province?.trim() ?? "";
  const city = row.city?.trim() ?? "";

  if (city && province) return `${city}, ${province}`;
  if (province) return province;
  if (city) return city;

  const lat = Number(row.latitude);
  const lng = Number(row.longitude);
  if (
    Number.isFinite(lat) &&
    Number.isFinite(lng) &&
    !(lat === 0 && lng === 0)
  ) {
    return `${lat.toFixed(4)}, ${lng.toFixed(4)}`;
  }

  return "—";
}
