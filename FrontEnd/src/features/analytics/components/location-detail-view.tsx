"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { ArrowLeft } from "lucide-react";
import { toast } from "sonner";
import { useAuth, useRequireAdmin } from "@/features/auth";
import { api } from "@/services/api";
import type { GeoLocationDetail } from "@/types";
import { ROUTES } from "@/constants/routes";
import { locationStatsLabel } from "@/features/analytics/lib/normalize-city-stats";
import { PageHeader } from "@/components/common/page-header";
import { EmptyState } from "@/components/common/empty-state";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";

export function LocationDetailView() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const province = searchParams.get("province")?.trim() ?? "";
  const city = searchParams.get("city")?.trim() ?? "";
  const { token } = useAuth();
  const { loading: authLoading } = useRequireAdmin();

  const [detail, setDetail] = useState<GeoLocationDetail | null>(null);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    if (!token || !province || !city) return;
    setLoading(true);
    try {
      const res = await api.geoLocationDetail(token, {
        province,
        city,
        page: 1,
        limit: 50,
      });
      setDetail(res.data);
    } catch {
      toast.error("Failed to load location details");
      setDetail(null);
    } finally {
      setLoading(false);
    }
  }, [token, province, city]);

  useEffect(() => {
    if (!authLoading && token && province && city) load();
  }, [authLoading, token, province, city, load]);

  if (!province || !city) {
    return (
      <div>
        <BackLink />
        <EmptyState message="Province and city are required" />
        <Button className="mt-4" variant="outline" asChild>
          <Link href={ROUTES.analytics}>Back to Geo analytics</Link>
        </Button>
      </div>
    );
  }

  const title = locationStatsLabel({ province, city });

  return (
    <div>
      <BackLink />

      <PageHeader
        title={title}
        description="Users and tasks in this location"
      />

      {loading ? (
        <div className="space-y-6">
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {Array.from({ length: 4 }).map((_, i) => (
              <Skeleton key={i} className="h-16 rounded-lg" />
            ))}
          </div>
          <Skeleton className="h-48 w-full rounded-xl" />
          <Skeleton className="h-64 w-full rounded-xl" />
        </div>
      ) : !detail ? (
        <EmptyState message="No details available for this location" />
      ) : (
        <div className="space-y-8">
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <Stat label="Users" value={detail.summary.users} />
            <Stat label="Tasks" value={detail.summary.tasks} />
            <Stat label="Done" value={detail.summary.done} className="text-status-done" />
            <Stat
              label="In progress"
              value={detail.summary.in_progress}
              className="text-status-progress"
            />
          </div>

          <section>
            <h2 className="mb-3 text-lg font-semibold">
              Users ({detail.users.length})
            </h2>
            {detail.users.length === 0 ? (
              <p className="text-sm text-muted-foreground">No users in this location</p>
            ) : (
              <div className="overflow-hidden rounded-xl border border-border">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Name</th>
                      <th>Email</th>
                      <th>Role</th>
                      <th>City</th>
                    </tr>
                  </thead>
                  <tbody>
                    {detail.users.map((user) => (
                      <tr key={user.id}>
                        <td className="font-medium">{user.full_name}</td>
                        <td className="text-muted-foreground">{user.email}</td>
                        <td>{user.role}</td>
                        <td className="text-muted-foreground">{user.city}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          <section>
            <h2 className="mb-3 text-lg font-semibold">
              Tasks ({detail.summary.tasks})
            </h2>
            {detail.tasks.length === 0 ? (
              <p className="text-sm text-muted-foreground">No tasks in this location</p>
            ) : (
              <div className="overflow-hidden rounded-xl border border-border">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Title</th>
                      <th>Status</th>
                      <th>Priority</th>
                      <th className="w-28 text-right">Details</th>
                    </tr>
                  </thead>
                  <tbody>
                    {detail.tasks.map((task) => (
                      <tr
                        key={task.id}
                        className="cursor-pointer hover:bg-accent/60"
                        onClick={() => router.push(ROUTES.task(task.id))}
                      >
                        <td className="font-medium">{task.title}</td>
                        <td>{task.status}</td>
                        <td>{task.priority}</td>
                        <td className="text-right">
                          <Link
                            href={ROUTES.task(task.id)}
                            className="text-sm font-medium text-primary hover:underline"
                            onClick={(e) => e.stopPropagation()}
                          >
                            View task
                          </Link>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        </div>
      )}
    </div>
  );
}

function BackLink() {
  return (
    <Button
      variant="ghost"
      size="sm"
      className="mb-4 -ml-2 gap-1 text-muted-foreground"
      asChild
    >
      <Link href={ROUTES.analytics}>
        <ArrowLeft className="h-4 w-4" />
        Geo analytics
      </Link>
    </Button>
  );
}

function Stat({
  label,
  value,
  className,
}: {
  label: string;
  value: number;
  className?: string;
}) {
  return (
    <div className="rounded-lg border border-border bg-card px-4 py-3">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className={cn("text-2xl font-semibold", className)}>{value}</p>
    </div>
  );
}
