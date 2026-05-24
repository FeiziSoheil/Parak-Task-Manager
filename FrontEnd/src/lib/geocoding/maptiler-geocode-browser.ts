"use client";

import { getPublicMapTilerApiKey } from "@/lib/geocoding/config";
import {
  mapTilerReverseGeocode,
  mapTilerSearchPlaces,
} from "@/lib/geocoding/maptiler-geocode";
import type { GeocodingResult, GeocodingSearchItem } from "@/lib/geocoding/types";

const MISSING_KEY_MESSAGE =
  "NEXT_PUBLIC_MAPTILER_API_KEY is not set — add it to .env.local and restart dev server";

function browserOptions(signal?: AbortSignal) {
  const apiKey = getPublicMapTilerApiKey();
  return { apiKey, signal } as const;
}

export async function browserReverseGeocode(
  latitude: number,
  longitude: number,
  signal?: AbortSignal
): Promise<{ result: GeocodingResult | null; error?: string }> {
  const { apiKey, signal: abortSignal } = browserOptions(signal);
  if (!apiKey) {
    return { result: null, error: MISSING_KEY_MESSAGE };
  }

  const geocoded = await mapTilerReverseGeocode(latitude, longitude, {
    apiKey,
    signal: abortSignal,
  });

  if (!geocoded.ok) {
    return { result: null, error: geocoded.message };
  }

  return { result: geocoded.result };
}

export async function browserSearchPlaces(
  query: string,
  signal?: AbortSignal
): Promise<{ results: GeocodingSearchItem[]; error?: string }> {
  const { apiKey, signal: abortSignal } = browserOptions(signal);
  if (!apiKey) {
    return { results: [], error: MISSING_KEY_MESSAGE };
  }

  const geocoded = await mapTilerSearchPlaces(query, {
    apiKey,
    signal: abortSignal,
  });

  if (!geocoded.ok) {
    return { results: [], error: geocoded.message };
  }

  return { results: geocoded.results };
}
