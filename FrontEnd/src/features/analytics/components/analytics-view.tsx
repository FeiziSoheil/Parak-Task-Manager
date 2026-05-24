"use client";

import dynamic from "next/dynamic";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { useAuth, useRequireAdmin } from "@/features/auth";
import { api } from "@/services/api";
import type { ProvinceStats } from "@/types";
import { ROUTES } from "@/constants/routes";
import { useEnrichedGeoStats } from "@/features/analytics/hooks/use-enriched-geo-stats";
import {
  locationStatsLabel,
  normalizeProvinceStatsList,
} from "@/features/analytics/lib/normalize-city-stats";
import { provinceStatsKey, provinceStatsListKey } from "@/features/analytics/lib/stats-to-geojson";
import { PageHeader } from "@/components/common/page-header";
import { EmptyState } from "@/components/common/empty-state";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";

const GeoAnalyticsMap = dynamic(
  () =>
    import("./geo-analytics-map").then((m) => m.GeoAnalyticsMap),
  {
    ssr: false,
    loading: () => <Skeleton className="analytics-map-container w-full rounded-xl" />,
  }
);

export function AnalyticsView() {
  const router = useRouter();
  const { token } = useAuth();
  const { loading: authLoading } = useRequireAdmin();
  const [stats, setStats] = useState<ProvinceStats[]>([]);
  const [loading, setLoading] = useState(true);
  const [province, setProvince] = useState("");
  const [city, setCity] = useState("");
  const filtersRef = useRef({ province, city });
  filtersRef.current = { province, city };

  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    try {
      const { province: p, city: c } = filtersRef.current;
      const res = await api.geoAnalytics(token, {
        province: p || undefined,
        city: c || undefined,
      });
      setStats(normalizeProvinceStatsList(res.data));
    } catch {
      toast.error("Failed to load analytics");
    } finally {
      setLoading(false);
    }
  }, [token]);

  const handleLocationSelect = useCallback(
    (row: ProvinceStats) => {
      if (row.city) {
        router.push(ROUTES.analyticsLocation(row.province, row.city));
        return;
      }
      setProvince(row.province);
      setCity("");
      filtersRef.current = { province: row.province, city: "" };
      void load();
    },
    [router, load]
  );

  useEffect(() => {
    if (!authLoading && token) load();
  }, [authLoading, token, load]);

  function applyFilters() {
    filtersRef.current = { province, city };
    void load();
  }

  const { enriched: displayStats } = useEnrichedGeoStats(stats);

  return (
    <div>
      <PageHeader
        title="Geo analytics"
        description="Map and stats by province and city"
      />

      <div className="mb-6 flex flex-wrap items-end gap-3">
        <div className="space-y-2">
          <Label>Province</Label>
          <Input value={province} onChange={(e) => setProvince(e.target.value)} />
        </div>
        <div className="space-y-2">
          <Label>City</Label>
          <Input value={city} onChange={(e) => setCity(e.target.value)} />
        </div>
        <Button onClick={applyFilters}>Apply filters</Button>
      </div>

      {loading ? (
        <div className="space-y-6">
          <Skeleton className="analytics-map-container w-full rounded-xl" />
          <Skeleton className="h-64 w-full rounded-xl" />
        </div>
      ) : stats.length === 0 ? (
        <EmptyState message="No data found" />
      ) : (
        <div className="space-y-6">
          <GeoAnalyticsMap
            stats={displayStats}
            onSelect={(key) => {
              if (!key) return;
              const row = displayStats.find((r) => provinceStatsKey(r) === key);
              if (row) handleLocationSelect(row);
            }}
          />

          <div className="overflow-hidden rounded-xl border border-border">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Location</th>
                  <th>Users</th>
                  <th>Tasks</th>
                  <th>Done</th>
                  <th>In progress</th>
                  <th>To do</th>
                </tr>
              </thead>
              <tbody>
                {displayStats.map((row, index) => (
                    <tr
                      key={provinceStatsListKey(row, index)}
                      className="cursor-pointer hover:bg-accent/60"
                      onClick={() => handleLocationSelect(row)}
                    >
                      <td>{locationStatsLabel(row)}</td>
                      <td>{row.users}</td>
                      <td>{row.tasks}</td>
                      <td className="text-status-done">{row.done}</td>
                      <td className="text-status-progress">{row.in_progress}</td>
                      <td>{row.todo}</td>
                    </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
