"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { Search as SearchIcon } from "lucide-react";
import { toast } from "sonner";
import { useAuth } from "@/features/auth";
import { api } from "@/services/api";
import type { PaginationMeta, Project, Task } from "@/types";
import { PageHeader } from "@/components/common/page-header";
import { EmptyState } from "@/components/common/empty-state";
import { Pagination } from "@/components/common/pagination";
import { TaskStatusBadge } from "@/features/tasks/components/task-status-badge";
import { TaskPriorityBadge } from "@/features/tasks/components/task-priority-badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { PRIORITY_LABELS, STATUS_LABELS } from "@/constants/labels";

export function SearchView() {
  const { token } = useAuth();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>();
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [searched, setSearched] = useState(false);
  const [projects, setProjects] = useState<Project[]>([]);
  const [filters, setFilters] = useState({
    province: "",
    city: "",
    projectId: "",
    status: "",
    priority: "",
  });

  const runSearch = useCallback(
    async (targetPage: number) => {
      if (!token) return;
      setLoading(true);
      try {
        const res = await api.searchTasks(token, {
          page: targetPage,
          limit: 20,
          province: filters.province || undefined,
          city: filters.city || undefined,
          project_id: filters.projectId || undefined,
          status: filters.status || undefined,
          priority: filters.priority || undefined,
        });
        setTasks(res.data);
        setMeta(res.meta);
        setSearched(true);
      } catch {
        toast.error("Search failed");
      } finally {
        setLoading(false);
      }
    },
    [token, filters]
  );

  useEffect(() => {
    if (!token) return;
    api.listProjects(token, { limit: 100 }).then((p) => setProjects(p.data));
  }, [token]);

  useEffect(() => {
    if (searched) runSearch(page);
  }, [page, searched, runSearch]);

  return (
    <div>
      <PageHeader
        title="Task search"
        description="Filter by location, project, status, and priority"
      />

      <form
        onSubmit={(e) => {
          e.preventDefault();
          setPage(1);
          runSearch(1);
        }}
        className="surface-card mb-8 grid gap-4 p-6 sm:grid-cols-2 lg:grid-cols-3"
      >
        <div className="space-y-2">
          <Label>Project</Label>
          <Select
            value={filters.projectId || "all"}
            onValueChange={(v) =>
              setFilters((f) => ({ ...f, projectId: v === "all" ? "" : v }))
            }
          >
            <SelectTrigger>
              <SelectValue placeholder="All projects" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All projects</SelectItem>
              {projects.map((p) => (
                <SelectItem key={p.id} value={p.id}>
                  {p.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-2">
          <Label>Province</Label>
          <Input
            value={filters.province}
            onChange={(e) =>
              setFilters((f) => ({ ...f, province: e.target.value }))
            }
            placeholder="Tehran"
          />
        </div>
        <div className="space-y-2">
          <Label>City</Label>
          <Input
            value={filters.city}
            onChange={(e) =>
              setFilters((f) => ({ ...f, city: e.target.value }))
            }
            placeholder="Tehran"
          />
        </div>
        <div className="space-y-2">
          <Label>Status</Label>
          <Select
            value={filters.status || "all"}
            onValueChange={(v) =>
              setFilters((f) => ({ ...f, status: v === "all" ? "" : v }))
            }
          >
            <SelectTrigger>
              <SelectValue placeholder="All" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All</SelectItem>
              <SelectItem value="TODO">{STATUS_LABELS.TODO}</SelectItem>
              <SelectItem value="IN_PROGRESS">{STATUS_LABELS.IN_PROGRESS}</SelectItem>
              <SelectItem value="DONE">{STATUS_LABELS.DONE}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div className="space-y-2">
          <Label>Priority</Label>
          <Select
            value={filters.priority || "all"}
            onValueChange={(v) =>
              setFilters((f) => ({ ...f, priority: v === "all" ? "" : v }))
            }
          >
            <SelectTrigger>
              <SelectValue placeholder="All" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">All</SelectItem>
              <SelectItem value="LOW">{PRIORITY_LABELS.LOW}</SelectItem>
              <SelectItem value="MEDIUM">{PRIORITY_LABELS.MEDIUM}</SelectItem>
              <SelectItem value="HIGH">{PRIORITY_LABELS.HIGH}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <Button type="submit" className="sm:col-span-2 lg:col-span-3" disabled={loading}>
          <SearchIcon className="h-4 w-4" />
          {loading ? "Searching..." : "Search"}
        </Button>
      </form>

      {tasks.length === 0 && !loading ? (
        <EmptyState message="No results yet — run a search" />
      ) : (
        <div className="space-y-3">
          {tasks.map((task) => (
            <Link
              key={task.id}
              href={`/tasks/${task.id}`}
              className="surface-card-interactive flex items-center justify-between p-4"
            >
              <span className="font-medium">{task.title}</span>
              <div className="flex gap-2">
                <TaskStatusBadge status={task.status} />
                <TaskPriorityBadge priority={task.priority} />
              </div>
            </Link>
          ))}
        </div>
      )}
      <Pagination meta={meta} onPageChange={setPage} />
    </div>
  );
}
