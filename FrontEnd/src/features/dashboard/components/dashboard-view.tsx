"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { toast } from "sonner";
import { FolderKanban, ListTodo, Users } from "lucide-react";
import { useAuth, useRequireAdmin } from "@/features/auth";
import { api } from "@/services/api";
import { ROUTES } from "@/constants/routes";
import { ROLE_LABELS } from "@/constants/labels";
import { DashboardGeoMap } from "@/features/dashboard/components/dashboard-geo-map";
import { TasksByStatusChart } from "@/features/dashboard/components/tasks-by-status-chart";
import { normalizeProvinceStatsList } from "@/features/analytics/lib/normalize-city-stats";
import { TaskPriorityBadge } from "@/features/tasks/components/task-priority-badge";
import { TaskStatusBadge } from "@/features/tasks/components/task-status-badge";
import { formatDate } from "@/lib/utils";
import type { AdminDashboard, ProvinceStats, Task, User } from "@/types";
import { PageHeader } from "@/components/common/page-header";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";

const sectionCardHeaderClass = "pb-4";

export function DashboardView() {
  const { token } = useAuth();
  const { loading: authLoading } = useRequireAdmin();
  const [data, setData] = useState<AdminDashboard | null>(null);
  const [recentUsers, setRecentUsers] = useState<User[]>([]);
  const [recentTasks, setRecentTasks] = useState<Task[]>([]);
  const [geoStats, setGeoStats] = useState<ProvinceStats[]>([]);
  const [selectedProvinceKey, setSelectedProvinceKey] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (authLoading || !token) return;
    Promise.all([
      api.adminDashboard(token),
      api.listUsers(token, { page: 1, limit: 5 }),
      api.listTasks(token, { page: 1, limit: 5 }),
      api.geoAnalytics(token),
    ])
      .then(([dashboard, users, tasks, geo]) => {
        setData(dashboard.data);
        setRecentUsers(users.data);
        setRecentTasks(tasks.data);
        setGeoStats(normalizeProvinceStatsList(geo.data));
      })
      .catch(() => toast.error("Failed to load dashboard"))
      .finally(() => setLoading(false));
  }, [token, authLoading]);

  const stats = [
    {
      label: "Users",
      value: data?.total_users ?? 0,
      icon: Users,
    },
    {
      label: "Projects",
      value: data?.total_projects ?? 0,
      icon: FolderKanban,
    },
    {
      label: "Tasks",
      value: data?.total_tasks ?? 0,
      icon: ListTodo,
    },
  ];

  return (
    <div>
      <PageHeader
        title="Dashboard"
        description="System overview — admin only"
      />
      {loading ? (
        <>
          <div className="grid gap-4 sm:grid-cols-3">
            {[1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-28 rounded-xl" />
            ))}
          </div>
          <div className="mt-6 grid gap-6 lg:grid-cols-2">
            <Skeleton className="h-80 rounded-xl" />
            <Skeleton className="dashboard-map-container rounded-xl" />
          </div>
        </>
      ) : (
        <>
          <div className="grid gap-4 sm:grid-cols-3">
            {stats.map((s) => (
              <Card key={s.label}>
                <CardHeader className="flex flex-row items-center justify-between pb-4">
                  <CardTitle className="text-sm font-medium text-muted-foreground">
                    {s.label}
                  </CardTitle>
                  <s.icon className="h-4 w-4 text-muted-foreground" />
                </CardHeader>
                <CardContent>
                  <p className="text-3xl font-semibold">{s.value}</p>
                </CardContent>
              </Card>
            ))}
          </div>
          <div className="mt-6 grid items-stretch gap-6 lg:grid-cols-2">
            <Card className="flex flex-col">
              <CardHeader className={sectionCardHeaderClass}>
                <CardTitle className="text-base">Tasks by status</CardTitle>
              </CardHeader>
              <CardContent className="pt-0">
                {data?.tasks_by_status ? (
                  <TasksByStatusChart tasksByStatus={data.tasks_by_status} />
                ) : (
                  <p className="py-12 text-center text-sm text-muted-foreground">
                    No task data
                  </p>
                )}
              </CardContent>
            </Card>

            <Card className="flex flex-col overflow-hidden">
              <CardHeader
                className={`shrink-0 flex flex-row items-center justify-between ${sectionCardHeaderClass}`}
              >
                <CardTitle className="text-base">Geo overview</CardTitle>
                <Link
                  href={ROUTES.analytics}
                  className="text-sm text-muted-foreground hover:text-foreground"
                >
                  View all
                </Link>
              </CardHeader>
              <CardContent className="flex min-h-0 flex-1 flex-col p-0">
                {geoStats.length === 0 ? (
                  <p className="px-6 pb-6 text-sm text-muted-foreground">
                    No geo data yet
                  </p>
                ) : (
                  <DashboardGeoMap
                    stats={geoStats}
                    selectedKey={selectedProvinceKey}
                    onSelect={setSelectedProvinceKey}
                  />
                )}
              </CardContent>
            </Card>
          </div>
          <div className="mt-6 grid gap-6 lg:grid-cols-2">
            <Card>
              <CardHeader
                className={`flex flex-row items-center justify-between ${sectionCardHeaderClass}`}
              >
                <CardTitle className="text-base">Recent users</CardTitle>
                <Link
                  href={ROUTES.users}
                  className="text-sm text-muted-foreground hover:text-foreground"
                >
                  View all
                </Link>
              </CardHeader>
              <CardContent className="p-0">
                {recentUsers.length === 0 ? (
                  <p className="px-6 pb-6 text-sm text-muted-foreground">
                    No users yet
                  </p>
                ) : (
                  <div className="overflow-x-auto rounded-b-xl border-t border-border">
                    <table className="data-table">
                      <thead>
                        <tr>
                          <th>Name</th>
                          <th>Role</th>
                          <th>Joined</th>
                        </tr>
                      </thead>
                      <tbody>
                        {recentUsers.map((u) => (
                          <tr key={u.id}>
                            <td>
                              <p className="font-medium">{u.full_name}</p>
                              <p className="font-mono text-xs text-muted-foreground" dir="ltr">
                                {u.email}
                              </p>
                            </td>
                            <td>
                              <Badge
                                variant={u.role === "ADMIN" ? "default" : "secondary"}
                              >
                                {ROLE_LABELS[u.role]}
                              </Badge>
                            </td>
                            <td className="whitespace-nowrap text-muted-foreground">
                              {formatDate(u.created_at)}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader
                className={`flex flex-row items-center justify-between ${sectionCardHeaderClass}`}
              >
                <CardTitle className="text-base">Recent tasks</CardTitle>
                <Link
                  href={ROUTES.tasks}
                  className="text-sm text-muted-foreground hover:text-foreground"
                >
                  View all
                </Link>
              </CardHeader>
              <CardContent className="p-0">
                {recentTasks.length === 0 ? (
                  <p className="px-6 pb-6 text-sm text-muted-foreground">
                    No tasks yet
                  </p>
                ) : (
                  <div className="overflow-x-auto rounded-b-xl border-t border-border">
                    <table className="data-table">
                      <thead>
                        <tr>
                          <th>Title</th>
                          <th>Status</th>
                          <th>Priority</th>
                          <th>Created</th>
                        </tr>
                      </thead>
                      <tbody>
                        {recentTasks.map((t) => (
                          <tr key={t.id}>
                            <td className="max-w-48">
                              <Link
                                href={ROUTES.task(t.id)}
                                className="font-medium hover:underline line-clamp-2"
                              >
                                {t.title}
                              </Link>
                            </td>
                            <td>
                              <TaskStatusBadge status={t.status} />
                            </td>
                            <td>
                              <TaskPriorityBadge priority={t.priority} />
                            </td>
                            <td className="whitespace-nowrap text-muted-foreground">
                              {formatDate(t.created_at)}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </CardContent>
            </Card>
          </div>
        </>
      )}
    </div>
  );
}
