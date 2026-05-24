/** Tehran — default map center for new users */
export const DEFAULT_LOCATION = {
  latitude: 35.6892,
  longitude: 51.389,
  province: "Tehran",
  city: "Tehran",
} as const;

export const MAP_STYLE_URL =
  "https://basemaps.cartocdn.com/gl/voyager-gl-style/style.json";

export const MAP_STYLE_URL_DARK =
  "https://basemaps.cartocdn.com/gl/dark-matter-gl-style/style.json";

export const IRAN_BOUNDS = {
  minLat: 25,
  maxLat: 40,
  minLng: 44,
  maxLng: 64,
} as const;
