"use client";

import { useEffect, useState } from "react";
import type { ProvinceStats } from "@/types";
import {
  enrichProvinceStats,
  statsNeedGeoEnrichment,
} from "@/features/analytics/lib/enrich-stats-coordinates";

export function useEnrichedGeoStats(stats: ProvinceStats[]) {
  const [enriched, setEnriched] = useState<ProvinceStats[]>(stats);
  const [resolving, setResolving] = useState(false);

  useEffect(() => {
    let cancelled = false;
    setEnriched(stats);

    const needsEnrichment = statsNeedGeoEnrichment(stats);

    if (!needsEnrichment || stats.length === 0) {
      setResolving(false);
      return;
    }

    setResolving(true);
    enrichProvinceStats(stats).then((result) => {
      if (!cancelled) {
        setEnriched(result);
        setResolving(false);
      }
    });

    return () => {
      cancelled = true;
    };
  }, [stats]);

  return { enriched, resolving };
}
