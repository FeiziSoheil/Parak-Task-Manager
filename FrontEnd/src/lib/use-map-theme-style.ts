"use client";

import { useCallback, useEffect, useRef } from "react";
import type { MapRef } from "react-map-gl/maplibre";
import { MAP_STYLE_URL, MAP_STYLE_URL_DARK } from "@/constants/location";
import { useTheme } from "@/providers/theme-provider";

export function useMapThemeStyleUrl() {
  const { resolvedTheme } = useTheme();
  return resolvedTheme === "dark" ? MAP_STYLE_URL_DARK : MAP_STYLE_URL;
}

/** Swap basemap when theme changes without remounting the map (preserves layers). */
export function useSyncMapThemeStyle(
  mapRef: React.RefObject<MapRef | null>,
  onStyleReady?: () => void
) {
  const mapStyle = useMapThemeStyleUrl();
  const readyCb = useRef(onStyleReady);
  readyCb.current = onStyleReady;
  const mapLoaded = useRef(false);
  const appliedStyle = useRef<string | null>(null);

  const handleMapLoad = useCallback(() => {
    mapLoaded.current = true;
    appliedStyle.current = mapStyle;
    const map = mapRef.current?.getMap();
    map?.resize();
    map?.triggerRepaint();
    readyCb.current?.();
  }, [mapRef, mapStyle]);

  useEffect(() => {
    if (!mapLoaded.current) return;
    if (appliedStyle.current === mapStyle) return;

    const map = mapRef.current?.getMap();
    if (!map) return;

    appliedStyle.current = mapStyle;
    map.setStyle(mapStyle);
    map.once("style.load", () => {
      map.resize();
      map.triggerRepaint();
      readyCb.current?.();
    });
  }, [mapStyle, mapRef]);

  return { mapStyle, handleMapLoad };
}
