import type { MapTilerFeature } from "@/lib/geocoding/maptiler-client";

const PROVINCE_CONTEXT_PREFIXES = [
  "region.",
  "subregion.",
  "county.",
] as const;

const CITY_CONTEXT_PREFIXES = ["place.", "locality.", "neighbourhood."] as const;

const REGION_PLACE_TYPES = new Set([
  "region",
  "subregion",
  "county",
  "major_landform",
]);

const CITY_PLACE_TYPES = new Set(["place", "locality", "neighbourhood"]);

const COUNTRY_LABELS = new Set([
  "iran",
  "ایران",
  "ir",
  "islamic republic of iran",
]);

function contextTextByIdPrefix(
  context: MapTilerFeature["context"],
  prefix: string
): string {
  const item = context?.find((c) => c.id?.startsWith(prefix));
  return item?.text?.trim() ?? "";
}

function provinceFromPlaceName(placeName: string): string {
  const first = placeName.split(",")[0]?.trim() ?? "";
  if (!first) return "";
  const normalized = first.toLowerCase();
  if (COUNTRY_LABELS.has(normalized)) return "";
  return first;
}

function extractProvinceFromMapTilerFeature(
  feature: MapTilerFeature
): string {
  for (const prefix of PROVINCE_CONTEXT_PREFIXES) {
    const fromContext = contextTextByIdPrefix(feature.context, prefix);
    if (fromContext) return fromContext;
  }

  const placeTypes = feature.place_type ?? [];
  if (placeTypes.some((t) => REGION_PLACE_TYPES.has(t))) {
    const fromFeature = feature.text?.trim() ?? "";
    if (fromFeature) return fromFeature;
  }

  const fromPlaceName = provinceFromPlaceName(feature.place_name?.trim() ?? "");
  if (fromPlaceName) return fromPlaceName;

  return "";
}

function extractCityFromMapTilerFeature(feature: MapTilerFeature): string {
  for (const prefix of CITY_CONTEXT_PREFIXES) {
    const fromContext = contextTextByIdPrefix(feature.context, prefix);
    if (fromContext) return fromContext;
  }

  const placeTypes = feature.place_type ?? [];
  if (placeTypes.some((t) => CITY_PLACE_TYPES.has(t))) {
    const fromFeature = feature.text?.trim() ?? "";
    if (fromFeature) return fromFeature;
  }

  const parts = (feature.place_name ?? "")
    .split(",")
    .map((p) => p.trim())
    .filter(Boolean);
  if (parts.length >= 2 && !COUNTRY_LABELS.has(parts[0].toLowerCase())) {
    return parts[0];
  }

  return "";
}

/** Extract province, city, and display label from MapTiler feature. */
export function parseMapTilerFeature(feature: MapTilerFeature): {
  province: string;
  city: string;
  displayName: string;
} {
  const province = extractProvinceFromMapTilerFeature(feature);
  const city = extractCityFromMapTilerFeature(feature);
  const displayName = feature.place_name?.trim() || feature.text?.trim() || "";

  return { province, city, displayName };
}

export function featureCoordinates(
  feature: MapTilerFeature
): { latitude: number; longitude: number } | null {
  const coords = feature.center ?? feature.geometry?.coordinates;
  if (!coords || coords.length < 2) return null;
  const [longitude, latitude] = coords;
  if (Number.isNaN(longitude) || Number.isNaN(latitude)) return null;
  return { latitude, longitude };
}
