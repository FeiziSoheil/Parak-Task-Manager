"use client";

import { useCallback, useEffect, useRef } from "react";
import Map, {
  Marker,
  NavigationControl,
  type MapMouseEvent,
  type MapRef,
} from "react-map-gl/maplibre";
import { MapPin } from "lucide-react";
import { MAP_STYLE_URL, MAP_STYLE_URL_DARK } from "@/constants/location";
import { useTheme } from "@/providers/theme-provider";
import "maplibre-gl/dist/maplibre-gl.css";

type LocationPickerMapProps = {
  latitude: number;
  longitude: number;
  onLocationChange: (lat: number, lng: number) => void;
  interactive?: boolean;
};

export function LocationPickerMap({
  latitude,
  longitude,
  onLocationChange,
  interactive = true,
}: LocationPickerMapProps) {
  const mapRef = useRef<MapRef>(null);
  const { resolvedTheme } = useTheme();
  const mapStyle =
    resolvedTheme === "dark" ? MAP_STYLE_URL_DARK : MAP_STYLE_URL;

  const flyTo = useCallback(
    (lat: number, lng: number) => {
      mapRef.current?.flyTo({
        center: [lng, lat],
        zoom: Math.max(mapRef.current.getZoom(), 12),
        duration: 800,
      });
    },
    []
  );

  useEffect(() => {
    flyTo(latitude, longitude);
  }, [latitude, longitude, flyTo]);

  useEffect(() => {
    const t = setTimeout(() => mapRef.current?.resize(), 300);
    return () => clearTimeout(t);
  }, []);

  function handleMapClick(e: MapMouseEvent) {
    if (!interactive) return;
    onLocationChange(e.lngLat.lat, e.lngLat.lng);
  }

  function handleMarkerDrag(e: { lngLat: { lat: number; lng: number } }) {
    onLocationChange(e.lngLat.lat, e.lngLat.lng);
  }

  return (
    <div className="location-map-container relative w-full overflow-hidden rounded-xl border border-border shadow-inner">
      <Map
        ref={mapRef}
        mapStyle={mapStyle}
        key={mapStyle}
        initialViewState={{
          longitude,
          latitude,
          zoom: 11,
        }}
        style={{ width: "100%", height: "100%" }}
        onClick={handleMapClick}
        cursor={interactive ? "crosshair" : "default"}
        attributionControl={{ compact: true }}
      >
        <NavigationControl position="top-left" showCompass={false} />
        <Marker
          longitude={longitude}
          latitude={latitude}
          anchor="bottom"
          draggable={interactive}
          onDragEnd={handleMarkerDrag}
        >
          <div className="flex flex-col items-center">
            <div className="flex h-9 w-9 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-lg ring-4 ring-primary/20">
              <MapPin className="h-5 w-5" />
            </div>
            <div className="mt-0.5 h-2 w-2 rotate-45 rounded-sm bg-primary" />
          </div>
        </Marker>
      </Map>
      {interactive && (
        <p className="pointer-events-none absolute bottom-2 right-2 rounded-md bg-card/90 px-2 py-1 text-[10px] text-muted-foreground shadow-sm backdrop-blur-sm">
          Click the map or drag the marker
        </p>
      )}
    </div>
  );
}
