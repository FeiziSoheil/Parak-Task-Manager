import { IRAN_BOUNDS } from "@/constants/location";
import {
  fetchMapTiler,
  type MapTilerFetchResult,
  type MapTilerFeature,
} from "@/lib/geocoding/maptiler-client";
import {
  featureCoordinates,
  parseMapTilerFeature,
} from "@/lib/geocoding/parse-maptiler-feature";
import type { GeocodingResult, GeocodingSearchItem } from "@/lib/geocoding/types";

const COMMON_PARAMS = {
  language: "fa,en",
} as const;

/** Iran bounding box for MapTiler: west,south,east,north */
const IRAN_BBOX = `${IRAN_BOUNDS.minLng},${IRAN_BOUNDS.minLat},${IRAN_BOUNDS.maxLng},${IRAN_BOUNDS.maxLat}`;

const TEHRAN_PROXIMITY = "51.389,35.6892";

function firstFeature(
  data: MapTilerFetchResult
): MapTilerFeature | null {
  if (!data.ok) return null;
  return data.data.features?.[0] ?? null;
}

export async function mapTilerReverseGeocode(
  latitude: number,
  longitude: number,
  options: { apiKey?: string; signal?: AbortSignal } = {}
): Promise<
  | { ok: true; result: GeocodingResult }
  | { ok: false; status: number; message: string }
> {
  const path = `${longitude},${latitude}.json`;
  const fetched = await fetchMapTiler(
    path,
    { ...COMMON_PARAMS, limit: 1 },
    options
  );

  if (!fetched.ok) {
    return {
      ok: false,
      status: fetched.status,
      message: fetched.message,
    };
  }

  const feature = firstFeature(fetched);
  if (!feature) {
    return {
      ok: false,
      status: 404,
      message: "No address found for this location",
    };
  }

  const { province, city, displayName } = parseMapTilerFeature(feature);
  return {
    ok: true,
    result: {
      latitude,
      longitude,
      province,
      city,
      displayName,
    },
  };
}

export async function mapTilerSearchPlaces(
  query: string,
  options: { apiKey?: string; signal?: AbortSignal } = {}
): Promise<
  | { ok: true; results: GeocodingSearchItem[] }
  | { ok: false; status: number; message: string }
> {
  const path = `${encodeURIComponent(query)}.json`;
  const fetched = await fetchMapTiler(
    path,
    {
      ...COMMON_PARAMS,
      limit: 8,
      country: "ir",
      bbox: IRAN_BBOX,
      proximity: TEHRAN_PROXIMITY,
      fuzzyMatch: "true",
      autocomplete: "true",
    },
    options
  );

  if (!fetched.ok) {
    return {
      ok: false,
      status: fetched.status,
      message: fetched.message,
    };
  }

  const features = fetched.data.features ?? [];
  const results: GeocodingSearchItem[] = [];

  for (const feature of features) {
    const coords = featureCoordinates(feature);
    if (!coords) continue;

    const { province, city, displayName } = parseMapTilerFeature(feature);
    results.push({
      placeId: feature.id ?? `${coords.latitude},${coords.longitude}`,
      latitude: coords.latitude,
      longitude: coords.longitude,
      province,
      city,
      displayName,
    });
  }

  return { ok: true, results };
}
