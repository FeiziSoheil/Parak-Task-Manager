"use client";

import dynamic from "next/dynamic";
import { useCallback, useEffect, useRef, useState } from "react";
import { Loader2, MapPinned, Navigation, Search } from "lucide-react";
import { toast } from "sonner";
import { DEFAULT_LOCATION } from "@/constants/location";
import { isWithinIran } from "@/lib/geocoding/parse-address";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useGeocoding } from "@/features/users/hooks/use-geocoding";
import type { UserLocationValue } from "@/features/users/types/location";
import { cn } from "@/lib/utils";

const LocationPickerMap = dynamic(
  () =>
    import("./location-picker-map").then((m) => m.LocationPickerMap),
  {
    ssr: false,
    loading: () => (
      <Skeleton className="location-map-container w-full rounded-xl" />
    ),
  }
);

type LocationPickerProps = {
  value: UserLocationValue;
  onChange: (value: UserLocationValue) => void;
};

export function LocationPicker({ value, onChange }: LocationPickerProps) {
  const [query, setQuery] = useState("");
  const [showSuggestions, setShowSuggestions] = useState(false);
  const [locating, setLocating] = useState(false);
  const {
    searching,
    resolving,
    suggestions,
    searchPlaces,
    reverseGeocode,
    clearSuggestions,
  } = useGeocoding();
  const reverseDebounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const lastReverseWarnRef = useRef(0);

  useEffect(() => {
    const t = setTimeout(() => {
      if (query.trim().length >= 2) {
        searchPlaces(query).catch((err) => {
          if ((err as Error).message) toast.error((err as Error).message);
        });
      }
    }, 500);
    return () => clearTimeout(t);
  }, [query, searchPlaces]);

  const updateCoordinates = useCallback(
    (lat: number, lng: number, province: string, city: string) => {
      onChange({
        province,
        city,
        latitude: lat,
        longitude: lng,
      });
    },
    [onChange]
  );

  const resolveAddress = useCallback(
    async (lat: number, lng: number, base: UserLocationValue) => {
      const { result, error } = await reverseGeocode(lat, lng);
      if (result) {
        updateCoordinates(
          lat,
          lng,
          result.province || base.province,
          result.city || base.city
        );
        return;
      }
      updateCoordinates(lat, lng, base.province, base.city);
      if (error) {
        const now = Date.now();
        if (now - lastReverseWarnRef.current > 4000) {
          lastReverseWarnRef.current = now;
          toast.warning(
            `${error} — coordinates saved; enter province and city manually.`
          );
        }
      }
    },
    [reverseGeocode, updateCoordinates]
  );

  const scheduleReverse = useCallback(
    (lat: number, lng: number) => {
      if (!isWithinIran(lat, lng)) {
        toast.warning("Coordinates are outside Iran");
      }

      const snapshot = { ...value, latitude: lat, longitude: lng };
      updateCoordinates(lat, lng, snapshot.province, snapshot.city);

      if (reverseDebounceRef.current) clearTimeout(reverseDebounceRef.current);
      reverseDebounceRef.current = setTimeout(() => {
        void resolveAddress(lat, lng, snapshot);
      }, 900);
    },
    [value, updateCoordinates, resolveAddress]
  );

  useEffect(() => {
    return () => {
      if (reverseDebounceRef.current) clearTimeout(reverseDebounceRef.current);
    };
  }, []);

  function handleMapChange(lat: number, lng: number) {
    scheduleReverse(lat, lng);
  }

  function handleSelectSuggestion(item: (typeof suggestions)[0]) {
    setQuery(item.displayName);
    setShowSuggestions(false);
    clearSuggestions();

    const province =
      item.province.trim() ||
      item.displayName.split(",")[0]?.trim() ||
      value.province;
    const city =
      item.city.trim() ||
      item.displayName.split(",")[0]?.trim() ||
      value.city;

    onChange({
      province,
      city,
      latitude: item.latitude,
      longitude: item.longitude,
    });

    if (!item.province.trim() || !item.city.trim()) {
      void resolveAddress(item.latitude, item.longitude, {
        ...value,
        province,
        city,
        latitude: item.latitude,
        longitude: item.longitude,
      });
    }
  }

  function handleUseCurrentLocation() {
    if (!navigator.geolocation) {
      toast.error("Geolocation is not supported by this browser");
      return;
    }
    setLocating(true);
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setLocating(false);
        scheduleReverse(pos.coords.latitude, pos.coords.longitude);
        toast.success("Current location applied");
      },
      () => {
        setLocating(false);
        toast.error("Location access denied");
      },
      { enableHighAccuracy: true, timeout: 12000 }
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-2 text-sm font-medium text-foreground">
        <MapPinned className="h-4 w-4 text-primary" />
        Location
      </div>

      <div className="relative">
        <Label htmlFor="location-search" className="sr-only">
          Search location
        </Label>
        <div className="relative">
          <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            id="location-search"
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setShowSuggestions(true);
            }}
            onFocus={() => setShowSuggestions(true)}
            onBlur={() => setTimeout(() => setShowSuggestions(false), 200)}
            placeholder="Search city or address…"
            className="pl-10"
            autoComplete="off"
          />
          {(searching || resolving) && (
            <Loader2 className="absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 animate-spin text-muted-foreground" />
          )}
        </div>

        {showSuggestions && suggestions.length > 0 && (
          <ul
            className="surface-dropdown absolute z-50 mt-1 max-h-48 w-full overflow-auto py-1"
            role="listbox"
          >
            {suggestions.map((item) => (
              <li key={item.placeId}>
                <button
                  type="button"
                  role="option"
                  aria-selected={false}
                  className="w-full px-3 py-2 text-left text-sm hover:bg-accent"
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => handleSelectSuggestion(item)}
                >
                  <span className="line-clamp-2">{item.displayName}</span>
                  {(item.city || item.province) && (
                    <span className="mt-0.5 block text-xs text-muted-foreground">
                      {[item.city, item.province].filter(Boolean).join(", ")}
                    </span>
                  )}
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={handleUseCurrentLocation}
          disabled={locating}
        >
          {locating ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <Navigation className="h-4 w-4" />
          )}
          Use my location
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={() => onChange({ ...DEFAULT_LOCATION })}
        >
          Reset (Tehran)
        </Button>
      </div>

      <LocationPickerMap
        latitude={value.latitude}
        longitude={value.longitude}
        onLocationChange={handleMapChange}
      />

      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor="province">Province</Label>
          <Input
            id="province"
            value={value.province}
            onChange={(e) =>
              onChange({ ...value, province: e.target.value })
            }
            required
            placeholder="e.g. Tehran"
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="city">City</Label>
          <Input
            id="city"
            value={value.city}
            onChange={(e) => onChange({ ...value, city: e.target.value })}
            required
            placeholder="e.g. Tehran"
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="latitude">Latitude</Label>
          <Input
            id="latitude"
            type="number"
            step="any"
            dir="ltr"
            className={cn("font-mono text-sm")}
            value={value.latitude}
            onChange={(e) => {
              const lat = parseFloat(e.target.value);
              if (!Number.isNaN(lat)) {
                onChange({ ...value, latitude: lat });
              }
            }}
            onBlur={() => scheduleReverse(value.latitude, value.longitude)}
            required
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="longitude">Longitude</Label>
          <Input
            id="longitude"
            type="number"
            step="any"
            dir="ltr"
            className={cn("font-mono text-sm")}
            value={value.longitude}
            onChange={(e) => {
              const lng = parseFloat(e.target.value);
              if (!Number.isNaN(lng)) {
                onChange({ ...value, longitude: lng });
              }
            }}
            onBlur={() => scheduleReverse(value.latitude, value.longitude)}
            required
          />
        </div>
      </div>
      <p className="text-xs text-muted-foreground">
        Province and city are filled when you search or click the map. You can
        edit them manually if needed.
      </p>
    </div>
  );
}
