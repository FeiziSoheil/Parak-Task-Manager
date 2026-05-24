"use client";

import type { ProvinceStats } from "@/types";
import { hasMapCoordinates } from "@/features/analytics/lib/stats-to-geojson";
import {
  browserReverseGeocode,
  browserSearchPlaces,
} from "@/lib/geocoding/maptiler-geocode-browser";

/** Province centers — fast fallback before MapTiler */
const IRAN_PROVINCE_LOOKUP: Record<string, { latitude: number; longitude: number }> = {
  تهران: { latitude: 35.6892, longitude: 51.389 },
  tehran: { latitude: 35.6892, longitude: 51.389 },
  "استان تهران": { latitude: 35.6892, longitude: 51.389 },
  قزوین: { latitude: 36.2688, longitude: 50.0041 },
  qazvin: { latitude: 36.2688, longitude: 50.0041 },
  اردبیل: { latitude: 38.2498, longitude: 48.2933 },
  ardabil: { latitude: 38.2498, longitude: 48.2933 },
  اصفهان: { latitude: 32.6546, longitude: 51.668 },
  isfahan: { latitude: 32.6546, longitude: 51.668 },
  فارس: { latitude: 29.5918, longitude: 52.5837 },
  fars: { latitude: 29.5918, longitude: 52.5837 },
  شیراز: { latitude: 29.5918, longitude: 52.5837 },
  shiraz: { latitude: 29.5918, longitude: 52.5837 },
  خراسان: { latitude: 36.297, longitude: 59.6067 },
  مشهد: { latitude: 36.297, longitude: 59.6067 },
  mashhad: { latitude: 36.297, longitude: 59.6067 },
  آذربایجان: { latitude: 38.08, longitude: 46.2919 },
  tabriz: { latitude: 38.08, longitude: 46.2919 },
  البرز: { latitude: 35.84, longitude: 50.9391 },
  karaj: { latitude: 35.84, longitude: 50.9391 },
  کرج: { latitude: 35.84, longitude: 50.9391 },
  خوزستان: { latitude: 31.3183, longitude: 48.6706 },
  ahvaz: { latitude: 31.3183, longitude: 48.6706 },
};

const geocodeCache = new Map<string, { latitude: number; longitude: number } | null>();
const reverseLabelCache = new Map<
  string,
  { province: string; city: string } | null
>();

function normalizeKey(value: string) {
  return value.trim().toLowerCase().replace(/\s+/g, " ");
}

function lookupStaticCoordinates(province: string) {
  const key = normalizeKey(province);
  return IRAN_PROVINCE_LOOKUP[key];
}

async function geocodeLocation(
  province: string,
  city?: string
): Promise<{ latitude: number; longitude: number } | null> {
  const cacheKey = city
    ? `${normalizeKey(province)}::${normalizeKey(city)}`
    : normalizeKey(province);
  if (geocodeCache.has(cacheKey)) {
    return geocodeCache.get(cacheKey) ?? null;
  }

  if (!city) {
    const staticHit = lookupStaticCoordinates(province);
    if (staticHit) {
      geocodeCache.set(cacheKey, staticHit);
      return staticHit;
    }
  }

  const query = [city, province, "Iran"].filter(Boolean).join(", ");
  const { results } = await browserSearchPlaces(query);
  const hit = results[0];
  const coords = hit
    ? { latitude: hit.latitude, longitude: hit.longitude }
    : null;
  geocodeCache.set(cacheKey, coords);
  return coords;
}

async function reverseGeocodeLabels(
  latitude: number,
  longitude: number
): Promise<{ province: string; city: string } | null> {
  const cacheKey = `@${latitude.toFixed(5)},${longitude.toFixed(5)}`;
  if (reverseLabelCache.has(cacheKey)) {
    return reverseLabelCache.get(cacheKey) ?? null;
  }

  const { result } = await browserReverseGeocode(latitude, longitude);
  const labels = result
    ? {
        province: result.province.trim(),
        city: result.city.trim(),
      }
    : null;
  reverseLabelCache.set(cacheKey, labels);
  return labels;
}

export function statsNeedGeoEnrichment(stats: ProvinceStats[]): boolean {
  return stats.some((row) => {
    const hasLabels = Boolean(row.province?.trim() || row.city?.trim());
    const missingCoords = !hasMapCoordinates(row) && hasLabels;
    const missingLabels =
      hasMapCoordinates(row) && !row.province?.trim() && !row.city?.trim();
    return missingCoords || missingLabels;
  });
}

export async function enrichProvinceStats(
  stats: ProvinceStats[]
): Promise<ProvinceStats[]> {
  const enriched = await Promise.all(
    stats.map(async (row) => {
      let next = { ...row };

      if (
        !hasMapCoordinates(next) &&
        (next.province?.trim() || next.city?.trim())
      ) {
        const coords = await geocodeLocation(next.province, next.city);
        if (coords) {
          next = {
            ...next,
            latitude: coords.latitude,
            longitude: coords.longitude,
          };
        }
      }

      if (
        hasMapCoordinates(next) &&
        !next.province?.trim() &&
        !next.city?.trim()
      ) {
        const labels = await reverseGeocodeLabels(next.latitude, next.longitude);
        if (labels && (labels.province || labels.city)) {
          next = {
            ...next,
            province: labels.province,
            city: labels.city,
          };
        }
      }

      return next;
    })
  );

  return enriched;
}

/** @deprecated Use enrichProvinceStats */
export async function enrichProvinceStatsCoordinates(
  stats: ProvinceStats[]
): Promise<ProvinceStats[]> {
  return enrichProvinceStats(stats);
}
