"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import Map, {
  Layer,
  NavigationControl,
  Popup,
  ScaleControl,
  Source,
  type MapLayerMouseEvent,
  type MapRef,
} from "react-map-gl/maplibre";
import { Loader2, Users } from "lucide-react";
import type { ProvinceStats } from "@/types";
import {
  DEFAULT_LOCATION,
  IRAN_BOUNDS,
  MAP_STYLE_URL,
  MAP_STYLE_URL_DARK,
} from "@/constants/location";
import { useTheme } from "@/providers/theme-provider";
import { useEnrichedGeoStats } from "@/features/analytics/hooks/use-enriched-geo-stats";
import { locationStatsLabel } from "@/features/analytics/lib/normalize-city-stats";
import { circleRadiusZoomExpression } from "@/features/analytics/lib/bubble-scale";
import {
  provinceStatsKey,
  hasMapCoordinates,
  maxMetric,
  statsToGeoJSON,
  type ProvinceStatsFeatureProps,
} from "@/features/analytics/lib/stats-to-geojson";
import {
  NO_SELECTION_KEY,
  TASK_VOLUME_COLORS_DARK,
  TASK_VOLUME_COLORS_LIGHT,
  taskVolumeGradientCss,
} from "@/features/analytics/lib/task-volume-scale";
import type {
  CircleLayerSpecification,
  SymbolLayerSpecification,
} from "maplibre-gl";
import { cn } from "@/lib/utils";
import "maplibre-gl/dist/maplibre-gl.css";

type GeoAnalyticsMapProps = {
  stats: ProvinceStats[];
  selectedKey?: string | null;
  onSelect?: (key: string | null) => void;
  containerClassName?: string;
};

const SOURCE_ID = "city-stats";
const CIRCLE_LAYER_ID = "city-stats-circles";
const LABEL_LAYER_ID = "city-stats-labels";

/** MapLibre paint only accepts hex/rgb/hsl — not oklch(). */
const MAP_COLORS_LIGHT = {
  circleSelected: "#f59e0b",
  label: "#1e293b",
  labelHalo: "#ffffff",
  stroke: "#ffffff",
} as const;

const MAP_COLORS_DARK = {
  circleSelected: "#fbbf24",
  label: "#ececec",
  labelHalo: "#000000",
  stroke: "#373737",
} as const;

function propsFromFeature(raw: GeoJSON.GeoJsonProperties): ProvinceStatsFeatureProps | null {
  if (!raw || typeof raw !== "object") return null;
  const p = raw as Record<string, unknown>;
  const latitude = Number(p.latitude);
  const longitude = Number(p.longitude);
  if (!hasMapCoordinates({ ...p, latitude, longitude } as ProvinceStats)) return null;

  const province = String(p.province ?? "");
  const city = String(p.city ?? "");
  const row = {
    province,
    city,
    latitude,
    longitude,
    users: Number(p.users) || 0,
    tasks: Number(p.tasks) || 0,
    done: Number(p.done) || 0,
    in_progress: Number(p.in_progress) || 0,
    todo: Number(p.todo) || 0,
  };

  return {
    ...row,
    key: String(p.key ?? provinceStatsKey(row)),
    label: String(p.label ?? (city ? `${city}, ${province}` : province)),
  };
}

export function GeoAnalyticsMap({
  stats,
  selectedKey = null,
  onSelect,
  containerClassName,
}: GeoAnalyticsMapProps) {
  const mapRef = useRef<MapRef>(null);
  const [popup, setPopup] = useState<ProvinceStatsFeatureProps | null>(null);
  const popupPinnedRef = useRef(false);
  const { resolvedTheme } = useTheme();
  const mapColors =
    resolvedTheme === "dark" ? MAP_COLORS_DARK : MAP_COLORS_LIGHT;
  const mapStyle =
    resolvedTheme === "dark" ? MAP_STYLE_URL_DARK : MAP_STYLE_URL;
  const { enriched, resolving } = useEnrichedGeoStats(stats);

  const isDashboard = Boolean(
    containerClassName?.includes("dashboard-map-container")
  );
  const taskVolumeColors =
    resolvedTheme === "dark"
      ? TASK_VOLUME_COLORS_DARK
      : TASK_VOLUME_COLORS_LIGHT;
  const maxTasks = useMemo(() => maxMetric(enriched, "tasks"), [enriched]);

  const geojson = useMemo(
    () =>
      statsToGeoJSON(enriched, {
        maxRadius: isDashboard ? 22 : 28,
        taskVolumeColors,
      }),
    [enriched, isDashboard, taskVolumeColors]
  );
  const taskVolumeGradient = useMemo(
    () => taskVolumeGradientCss(taskVolumeColors),
    [taskVolumeColors]
  );
  const mappableCount = enriched.filter(hasMapCoordinates).length;

  const fitBounds = useCallback(() => {
    const map = mapRef.current;
    if (!map || geojson.features.length === 0) return;

    if (geojson.features.length === 1) {
      const [lng, lat] = geojson.features[0].geometry.coordinates;
      map.flyTo({ center: [lng, lat], zoom: 10, duration: 900 });
      return;
    }

    let minLng = Infinity;
    let minLat = Infinity;
    let maxLng = -Infinity;
    let maxLat = -Infinity;

    for (const f of geojson.features) {
      const [lng, lat] = f.geometry.coordinates;
      minLng = Math.min(minLng, lng);
      minLat = Math.min(minLat, lat);
      maxLng = Math.max(maxLng, lng);
      maxLat = Math.max(maxLat, lat);
    }

    map.fitBounds(
      [
        [minLng, minLat],
        [maxLng, maxLat],
      ],
      { padding: 56, duration: 900, maxZoom: 11 }
    );
  }, [geojson]);

  useEffect(() => {
    fitBounds();
  }, [fitBounds]);

  useEffect(() => {
    const t = setTimeout(() => mapRef.current?.resize(), 300);
    return () => clearTimeout(t);
  }, []);

  const selectedPopup = useCallback((): ProvinceStatsFeatureProps | null => {
    if (!selectedKey) return null;
    const row = enriched.find(
      (r) => provinceStatsKey(r) === selectedKey && hasMapCoordinates(r)
    );
    if (!row) return null;
    return {
      ...row,
      key: selectedKey,
      label: locationStatsLabel(row),
    };
  }, [selectedKey, enriched]);

  useEffect(() => {
    if (!selectedKey) {
      popupPinnedRef.current = false;
      return;
    }
    const pinned = selectedPopup();
    if (!pinned) return;
    popupPinnedRef.current = true;
    setPopup(pinned);
    mapRef.current?.flyTo({
      center: [pinned.longitude, pinned.latitude],
      zoom: 10,
      duration: 700,
    });
  }, [selectedKey, selectedPopup]);

  const handleMouseMove = useCallback(
    (e: MapLayerMouseEvent) => {
      const map = mapRef.current?.getMap();
      if (!map) return;

      const props = propsFromFeature(e.features?.[0]?.properties ?? null);
      if (props) {
        map.getCanvas().style.cursor = "pointer";
        setPopup(props);
        return;
      }

      map.getCanvas().style.cursor = "";
      if (popupPinnedRef.current) {
        setPopup(selectedPopup());
      } else {
        setPopup(null);
      }
    },
    [selectedPopup]
  );

  const handleMapMouseLeave = useCallback(() => {
    const map = mapRef.current?.getMap();
    if (map) map.getCanvas().style.cursor = "";
    if (popupPinnedRef.current) {
      setPopup(selectedPopup());
    } else {
      setPopup(null);
    }
  }, [selectedPopup]);

  function handleClick(e: MapLayerMouseEvent) {
    const feature = e.features?.[0];
    const props = propsFromFeature(feature?.properties ?? null);
    if (!props) return;

    onSelect?.(props.key);
  }

  const circlePaint = useMemo((): CircleLayerSpecification["paint"] => {
    const selectionKey = selectedKey ?? NO_SELECTION_KEY;

    return {
      "circle-color": ["get", "circleColor"],
      "circle-radius": circleRadiusZoomExpression(),
      "circle-opacity": [
        "case",
        ["==", ["get", "key"], selectionKey],
        0.95,
        0.82,
      ],
      "circle-stroke-width": [
        "case",
        ["==", ["get", "key"], selectionKey],
        3.5,
        2,
      ],
      "circle-stroke-color": [
        "case",
        ["==", ["get", "key"], selectionKey],
        mapColors.circleSelected,
        mapColors.stroke,
      ],
    } as CircleLayerSpecification["paint"];
  }, [selectedKey, mapColors]);

  const labelLayout = useMemo(
    (): SymbolLayerSpecification["layout"] =>
      ({
        "text-field": ["get", "label"],
        "text-size": 11,
        "text-offset": [0, 1.6],
        "text-anchor": "top",
      }) as SymbolLayerSpecification["layout"],
    []
  );

  const labelPaint = useMemo(
    (): SymbolLayerSpecification["paint"] => ({
      "text-color": mapColors.label,
      "text-halo-color": mapColors.labelHalo,
      "text-halo-width": 1.5,
    }),
    [mapColors]
  );

  return (
    <div
      className={cn(
        "relative w-full overflow-hidden shadow-inner",
        isDashboard
          ? "dashboard-map-container"
          : "analytics-map-container rounded-xl border border-border",
        containerClassName
      )}
    >
      {resolving && (
        <div className="absolute inset-0 z-10 flex items-center justify-center bg-background/60 backdrop-blur-[1px]">
          <div className="flex items-center gap-2 rounded-lg bg-card px-4 py-2 text-sm text-muted-foreground shadow-md">
            <Loader2 className="h-4 w-4 animate-spin" />
            Placing provinces on the map…
          </div>
        </div>
      )}

      <Map
        ref={mapRef}
        mapStyle={mapStyle}
        key={mapStyle}
        initialViewState={{
          longitude: DEFAULT_LOCATION.longitude,
          latitude: DEFAULT_LOCATION.latitude,
          zoom: 5,
        }}
        maxBounds={[
          [IRAN_BOUNDS.minLng, IRAN_BOUNDS.minLat],
          [IRAN_BOUNDS.maxLng, IRAN_BOUNDS.maxLat],
        ]}
        style={{ width: "100%", height: "100%" }}
        interactiveLayerIds={[CIRCLE_LAYER_ID, LABEL_LAYER_ID]}
        onClick={handleClick}
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMapMouseLeave}
        attributionControl={{ compact: true }}
      >
        <NavigationControl position="top-left" showCompass={false} />
        <ScaleControl position="bottom-left" maxWidth={120} unit="metric" />

        {geojson.features.length > 0 && (
          <Source id={SOURCE_ID} type="geojson" data={geojson}>
            <Layer id={CIRCLE_LAYER_ID} type="circle" paint={circlePaint} />
            <Layer
              id={LABEL_LAYER_ID}
              type="symbol"
              layout={labelLayout}
              paint={labelPaint}
            />
          </Source>
        )}

        {popup && (
          <Popup
            longitude={popup.longitude}
            latitude={popup.latitude}
            anchor="bottom"
            offset={12}
            closeButton={false}
            closeOnClick={false}
            className="geo-analytics-popup"
          >
            <div className="space-y-2 text-left text-sm">
              <div>
                <p className="font-semibold text-foreground">{popup.label}</p>
              </div>
              <dl className="grid grid-cols-2 gap-x-4 gap-y-1 text-xs">
                <dt className="text-muted-foreground">Users</dt>
                <dd className="font-medium">{popup.users}</dd>
                <dt className="text-muted-foreground">Tasks</dt>
                <dd className="font-medium">{popup.tasks}</dd>
                <dt className="text-status-done">Done</dt>
                <dd>{popup.done}</dd>
                <dt className="text-status-progress">In progress</dt>
                <dd>{popup.in_progress}</dd>
                <dt className="text-muted-foreground">To do</dt>
                <dd>{popup.todo}</dd>
              </dl>
            </div>
          </Popup>
        )}
      </Map>

      <div className="pointer-events-none absolute bottom-3 right-3 flex flex-col items-end gap-1">
        {mappableCount < enriched.length && !resolving && (
          <p className="rounded-lg bg-amber-50 px-2.5 py-1 text-[10px] text-amber-900 shadow-sm dark:bg-amber-950/80 dark:text-amber-200">
            {enriched.length - mappableCount} provinces without map coordinates
          </p>
        )}
        {mappableCount > 0 && (
          <p className="rounded-lg bg-card/92 px-2.5 py-1 text-[10px] text-muted-foreground shadow-sm">
            {mappableCount} provinces on map
          </p>
        )}
        <div className="w-52 rounded-lg bg-card/92 px-3 py-2.5 text-[11px] text-muted-foreground shadow-sm backdrop-blur-sm">
          <div className="flex items-center gap-2">
            <Users className="h-3.5 w-3.5 shrink-0" />
            <span>Circle size = users</span>
          </div>
          <div className="mt-2.5 space-y-1">
            <span className="text-[10px] font-medium text-foreground/80">
              Task volume
            </span>
            <div
              className="h-2 w-full rounded-full border border-border/60"
              style={{ background: taskVolumeGradient }}
              role="img"
              aria-label={`Task volume color scale from 0 to ${maxTasks} tasks`}
            />
            <div className="flex justify-between text-[9px] tabular-nums">
              <span>0</span>
              <span>{maxTasks > 0 ? maxTasks : "—"}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
