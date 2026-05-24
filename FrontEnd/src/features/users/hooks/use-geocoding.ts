"use client";

import { useCallback, useRef, useState } from "react";
import {
  browserReverseGeocode,
  browserSearchPlaces,
} from "@/lib/geocoding/maptiler-geocode-browser";
import type { GeocodingSearchItem } from "@/lib/geocoding/types";

export function useGeocoding() {
  const [searching, setSearching] = useState(false);
  const [resolving, setResolving] = useState(false);
  const [suggestions, setSuggestions] = useState<GeocodingSearchItem[]>([]);
  const searchAbortRef = useRef<AbortController | null>(null);
  const reverseAbortRef = useRef<AbortController | null>(null);

  const searchPlaces = useCallback(async (query: string) => {
    if (query.trim().length < 2) {
      setSuggestions([]);
      return;
    }

    searchAbortRef.current?.abort();
    const controller = new AbortController();
    searchAbortRef.current = controller;

    setSearching(true);
    try {
      const { results, error } = await browserSearchPlaces(
        query.trim(),
        controller.signal
      );
      if (error) {
        setSuggestions(results);
        throw new Error(error);
      }
      setSuggestions(results);
    } catch (err) {
      if ((err as Error).name !== "AbortError") setSuggestions([]);
      throw err;
    } finally {
      setSearching(false);
    }
  }, []);

  const reverseGeocode = useCallback(
    async (latitude: number, longitude: number) => {
      reverseAbortRef.current?.abort();
      const controller = new AbortController();
      reverseAbortRef.current = controller;

      setResolving(true);
      try {
        return await browserReverseGeocode(
          latitude,
          longitude,
          controller.signal
        );
      } catch (err) {
        if ((err as Error).name === "AbortError") {
          return { result: null };
        }
        return { result: null, error: "Could not reach geocoding service" };
      } finally {
        setResolving(false);
      }
    },
    []
  );

  const clearSuggestions = useCallback(() => setSuggestions([]), []);

  return {
    searching,
    resolving,
    suggestions,
    searchPlaces,
    reverseGeocode,
    clearSuggestions,
  };
}
