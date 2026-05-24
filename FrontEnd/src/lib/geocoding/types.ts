export interface GeocodingResult {
  latitude: number;
  longitude: number;
  province: string;
  city: string;
  displayName: string;
}

export interface GeocodingSearchItem {
  placeId: string;
  latitude: number;
  longitude: number;
  province: string;
  city: string;
  displayName: string;
}
