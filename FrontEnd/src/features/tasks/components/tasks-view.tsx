"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { Plus } from "lucide-react";
import { toast } from "sonner";
import { useAuth } from "@/features/auth";
import { api } from "@/services/api";
import type { PaginationMeta, Task, TaskStatus } from "@/types";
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
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { NativeSelect } from "@/components/ui/native-select";
import { Textarea } from "@/components/ui/textarea";
import { formatDate } from "@/lib/utils";
import { PRIORITY_LABELS, STATUS_LABELS } from "@/constants/labels";
import type { Project, User } from "@/types";

export function TasksView() {
  const { token, isAdmin } = useAuth();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>();
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<string>("");
  const [priority, setPriority] = useState<string>("");
  const [projectId, setProjectId] = useState<string>("");
  const [loading, setLoading] = useState(true);
  const [projects, setProjects] = useState<Project[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [dialogOpen, setDialogOpen] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    try {
      const res = await api.listTasks(token, {
        page,
        limit: 20,
        status: status || undefined,
        priority: priority || undefined,
        project_id: projectId || undefined,
      });
      setTasks(res.data);
      setMeta(res.meta);
    } catch {
      toast.error("Failed to load tasks");
    } finally {
      setLoading(false);
    }
  }, [token, page, status, priority, projectId]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    if (!token) return;
    api.listProjects(token, { limit: 100 }).then((p) => setProjects(p.data));
  }, [token]);

  useEffect(() => {
    if (!token || !isAdmin) return;
    api.listUsers(token, { limit: 100 }).then((u) => setUsers(u.data));
  }, [token, isAdmin]);

  async function handleCreate(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!token) return;
    const fd = new FormData(e.currentTarget);
    try {
      const dueRaw = fd.get("due_date");
      await api.createTask(token, {
        title: fd.get("title"),
        description: fd.get("description") || "",
        project_id: fd.get("project_id"),
        assigned_to: fd.get("assigned_to"),
        priority: fd.get("priority"),
        due_date: dueRaw
          ? new Date(String(dueRaw)).toISOString()
          : undefined,
      });
      toast.success("Task created");
      setDialogOpen(false);
      load();
    } catch {
      toast.error("Failed to create task");
    }
  }

  async function handleStatusChange(taskId: string, newStatus: TaskStatus) {
    if (!token) return;
    try {
      await api.updateTaskStatus(token, taskId, newStatus);
      toast.success("Status updated");
      load();
    } catch {
      toast.error("Failed to update status");
    }
  }

  const projectById = useMemo(
    () => Object.fromEntries(projects.map((p) => [p.id, p.title])),
    [projects],
  );

  const userById = useMemo(
    () => Object.fromEntries(users.map((u) => [u.id, u.full_name])),
    [users],
  );

  return (
    <div>
      <PageHeader
        title="Tasks"
        description={isAdmin ? "Manage all tasks" : "Tasks assigned to you"}
        action={
          isAdmin ? (
            <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
              <DialogTrigger asChild>
                <Button>
                  <Plus className="h-4 w-4" />
                  New task
                </Button>
              </DialogTrigger>
              <DialogContent>
                <DialogHeader>
                  <DialogTitle>Create task</DialogTitle>
                </DialogHeader>
                <form onSubmit={handleCreate} className="space-y-4">
                  <div className="space-y-2">
                    <Label>Title</Label>
                    <Input name="title" required />
                  </div>
                  <div className="space-y-2">
                    <Label>Description</Label>
                    <Textarea name="description" />
                  </div>
                  <div className="space-y-2">
                    <Label>Project</Label>
                    <NativeSelect name="project_id" required defaultValue="">
                      <option value="">Select project</option>
                      {projects.map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.title}
                        </option>
                      ))}
                    </NativeSelect>
                  </div>
                  <div className="space-y-2">
                    <Label>Assignee</Label>
                    <NativeSelect name="assigned_to" required defaultValue="">
                      <option value="">Select user</option>
                      {users.map((u) => (
                        <option key={u.id} value={u.id}>
                          {u.full_name}
                        </option>
                      ))}
                    </NativeSelect>
                  </div>
                  <div className="space-y-2">
                    <Label>Priority</Label>
                    <NativeSelect name="priority" required defaultValue="LOW">
                      <option value="LOW">{PRIORITY_LABELS.LOW}</option>
                      <option value="MEDIUM">{PRIORITY_LABELS.MEDIUM}</option>
                      <option value="HIGH">{PRIORITY_LABELS.HIGH}</option>
                    </NativeSelect>
                  </div>
                  <div className="space-y-2">
                    <Label>Due date (optional)</Label>
                    <Input name="due_date" type="datetime-local" dir="ltr" />
                  </div>
                  <Button type="submit" className="w-full">
                    Save
                  </Button>
                </form>
              </DialogContent>
            </Dialog>
          ) : undefined
        }
      />

      <div className="mb-6 flex flex-wrap gap-3">
        <Select
          value={projectId || "all"}
          onValueChange={(v) => {
            setProjectId(v === "all" ? "" : v);
            setPage(1);
          }}
        >
          <SelectTrigger className="w-48">
            <SelectValue placeholder="Project" />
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
        <Select value={status || "all"} onValueChange={(v) => { setStatus(v === "all" ? "" : v); setPage(1); }}>
          <SelectTrigger className="w-40">
            <SelectValue placeholder="Status" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All statuses</SelectItem>
            <SelectItem value="TODO">{STATUS_LABELS.TODO}</SelectItem>
            <SelectItem value="IN_PROGRESS">{STATUS_LABELS.IN_PROGRESS}</SelectItem>
            <SelectItem value="DONE">{STATUS_LABELS.DONE}</SelectItem>
          </SelectContent>
        </Select>
        <Select value={priority || "all"} onValueChange={(v) => { setPriority(v === "all" ? "" : v); setPage(1); }}>
          <SelectTrigger className="w-40">
            <SelectValue placeholder="Priority" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All priorities</SelectItem>
            <SelectItem value="LOW">{PRIORITY_LABELS.LOW}</SelectItem>
            <SelectItem value="MEDIUM">{PRIORITY_LABELS.MEDIUM}</SelectItem>
            <SelectItem value="HIGH">{PRIORITY_LABELS.HIGH}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {loading ? (
        <p className="text-sm text-muted-foreground">Loading...</p>
      ) : tasks.length === 0 ? (
        <EmptyState message="No tasks found" />
      ) : (
        <div className="overflow-x-auto rounded-xl border border-border">
          <table className="data-table">
            <thead>
              <tr>
                <th>Title</th>
                <th>Project</th>
                {isAdmin && <th>Assignee</th>}
                <th>Status</th>
                <th>Priority</th>
                <th>Due date</th>
                <th>Change status</th>
              </tr>
            </thead>
            <tbody>
              {tasks.map((task) => (
                <tr key={task.id}>
                  <td className="max-w-xs">
                    <Link
                      href={`/tasks/${task.id}`}
                      className="font-medium hover:underline line-clamp-2"
                    >
                      {task.title}
                    </Link>
                    {task.description && (
                      <p className="mt-1 line-clamp-1 text-xs text-muted-foreground">
                        {task.description}
                      </p>
                    )}
                  </td>
                  <td className="whitespace-nowrap text-muted-foreground">
                    {projectById[task.project_id] ?? "—"}
                  </td>
                  {isAdmin && (
                    <td className="whitespace-nowrap">
                      {userById[task.assigned_to] ?? "—"}
                    </td>
                  )}
                  <td>
                    <TaskStatusBadge status={task.status} />
                  </td>
                  <td>
                    <TaskPriorityBadge priority={task.priority} />
                  </td>
                  <td className="whitespace-nowrap text-muted-foreground">
                    {formatDate(task.due_date)}
                  </td>
                  <td>
                    <Select
                      value={task.status}
                      onValueChange={(v) =>
                        handleStatusChange(task.id, v as TaskStatus)
                      }
                    >
                      <SelectTrigger className="h-8 w-36 text-xs">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="TODO">{STATUS_LABELS.TODO}</SelectItem>
                        <SelectItem value="IN_PROGRESS">
                          {STATUS_LABELS.IN_PROGRESS}
                        </SelectItem>
                        <SelectItem value="DONE">{STATUS_LABELS.DONE}</SelectItem>
                      </SelectContent>
                    </Select>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <Pagination meta={meta} onPageChange={setPage} />
    </div>
  );
}
