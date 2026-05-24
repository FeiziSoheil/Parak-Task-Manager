import { Suspense } from "react";
import { LocationDetailView } from "@/features/analytics/components/location-detail-view";
import { Skeleton } from "@/components/ui/skeleton";

export default function AnalyticsLocationPage() {
  return (
    <Suspense
      fallback={
        <div className="space-y-6">
          <Skeleton className="h-8 w-48" />
          <Skeleton className="h-64 w-full rounded-xl" />
        </div>
      }
    >
      <LocationDetailView />
    </Suspense>
  );
}
