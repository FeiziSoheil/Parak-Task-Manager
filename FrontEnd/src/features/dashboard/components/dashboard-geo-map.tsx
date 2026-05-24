"use client";

import dynamic from "next/dynamic";
import type { ProvinceStats } from "@/types";
import { Skeleton } from "@/components/ui/skeleton";

const GeoAnalyticsMap = dynamic(
  () =>
    import("@/features/analytics/components/geo-analytics-map").then(
      (m) => m.GeoAnalyticsMap
    ),
  {
    ssr: false,
    loading: () => (
      <Skeleton className="dashboard-map-container w-full rounded-xl" />
    ),
  }
);

type DashboardGeoMapProps = {
  stats: ProvinceStats[];
  selectedKey?: string | null;
  onSelect?: (key: string | null) => void;
};

export function DashboardGeoMap({
  stats,
  selectedKey,
  onSelect,
}: DashboardGeoMapProps) {
  return (
    <GeoAnalyticsMap
      stats={stats}
      selectedKey={selectedKey}
      onSelect={onSelect}
      containerClassName="dashboard-map-container h-full min-h-0 flex-1 rounded-none border-0 shadow-none"
    />
  );
}
