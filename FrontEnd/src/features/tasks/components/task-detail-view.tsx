"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { ArrowLeft, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { useAuth } from "@/features/auth";
import { api } from "@/services/api";
import type { TaskDetail, TaskStatus } from "@/types";
import { ROUTES } from "@/constants/routes";
import { PageHeader } from "@/components/common/page-header";
import { TaskStatusBadge } from "@/features/tasks/components/task-status-badge";
import { TaskPriorityBadge } from "@/features/tasks/components/task-priority-badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { formatDate } from "@/lib/utils";
import { STATUS_LABELS } from "@/constants/labels";
import { Skeleton } from "@/components/ui/skeleton";

export function TaskDetailView() {
  const { id } = useParams<{ id: string }>();
  const { token, isAdmin } = useAuth();
  const router = useRouter();
  const [task, setTask] = useState<TaskDetail | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!token || !id) return;
    api
      .getTask(token, id)
      .then((r) => setTask(r.data))
      .catch(() => {
        toast.error("Task not found");
        router.push("/tasks");
      })
      .finally(() => setLoading(false));
  }, [token, id, router]);

  async function updateStatus(status: TaskStatus) {
    if (!token || !id) return;
    try {
      await api.updateTaskStatus(token, id, status);
      const { data } = await api.getTask(token, id);
      setTask(data);
      toast.success("Status updated");
    } catch {
      toast.error("Update failed");
    }
  }

  async function handleDelete() {
    if (!token || !id || !confirm("Delete this task?")) return;
    try {
      await api.deleteTask(token, id);
      toast.success("Task deleted");
      router.push("/tasks");
    } catch {
      toast.error("Delete failed");
    }
  }

  if (loading) return <Skeleton className="h-48 w-full rounded-xl" />;
  if (!task) return null;

  return (
    <div>
      <Link
        href="/tasks"
        className="mb-4 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="h-4 w-4" />
        Back to tasks
      </Link>
      <PageHeader
        title={task.title}
        action={
          isAdmin ? (
            <Button variant="destructive" size="sm" onClick={handleDelete}>
              <Trash2 className="h-4 w-4" />
              Delete
            </Button>
          ) : undefined
        }
      />
      <Card>
        <CardContent className="space-y-4 pt-6">
          <div className="flex flex-wrap gap-2">
            <TaskStatusBadge status={task.status} />
            <TaskPriorityBadge priority={task.priority} />
          </div>
          {task.description && (
            <p className="text-sm leading-relaxed text-muted-foreground">
              {task.description}
            </p>
          )}
          <dl className="grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-muted-foreground">Project</dt>
              <dd>
                <Link
                  href={ROUTES.project(task.project.id)}
                  className="font-medium hover:underline"
                >
                  {task.project.title}
                </Link>
                {task.project.description && (
                  <p className="mt-1 text-xs text-muted-foreground">
                    {task.project.description}
                  </p>
                )}
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Assignee</dt>
              <dd>
                <p className="font-medium">{task.assignee.full_name}</p>
                <p className="text-xs text-muted-foreground">{task.assignee.email}</p>
                <p className="text-xs text-muted-foreground">
                  {[task.assignee.city, task.assignee.province]
                    .filter(Boolean)
                    .join(", ")}
                </p>
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Created by</dt>
              <dd>
                <p className="font-medium">{task.creator.full_name}</p>
                <p className="text-xs text-muted-foreground">{task.creator.email}</p>
              </dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Due date</dt>
              <dd>{formatDate(task.due_date)}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Created</dt>
              <dd>{formatDate(task.created_at)}</dd>
            </div>
            <div>
              <dt className="text-muted-foreground">Updated</dt>
              <dd>{formatDate(task.updated_at)}</dd>
            </div>
          </dl>
          <div className="rounded-lg border bg-muted/30 p-4">
            <p className="mb-2 text-sm font-medium">Project task breakdown</p>
            <div className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
              <div>
                <p className="text-muted-foreground">Todo</p>
                <p className="font-semibold">{task.project_task_stats.todo}</p>
              </div>
              <div>
                <p className="text-muted-foreground">In progress</p>
                <p className="font-semibold">{task.project_task_stats.in_progress}</p>
              </div>
              <div>
                <p className="text-muted-foreground">Done</p>
                <p className="font-semibold">{task.project_task_stats.done}</p>
              </div>
              <div>
                <p className="text-muted-foreground">Total</p>
                <p className="font-semibold">{task.project_task_stats.total}</p>
              </div>
            </div>
            <p className="mt-2 text-xs text-muted-foreground">
              {task.project.member_count} project member
              {task.project.member_count === 1 ? "" : "s"}
            </p>
          </div>
          <div className="max-w-xs">
            <p className="mb-2 text-sm font-medium">Change status</p>
            <Select value={task.status} onValueChange={(v) => updateStatus(v as TaskStatus)}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="TODO">{STATUS_LABELS.TODO}</SelectItem>
                <SelectItem value="IN_PROGRESS">{STATUS_LABELS.IN_PROGRESS}</SelectItem>
                <SelectItem value="DONE">{STATUS_LABELS.DONE}</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
