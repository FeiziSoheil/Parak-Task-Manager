import type { Task, TaskDetail, TaskStatusCounts } from "@/types";

const emptyStats: TaskStatusCounts = {
  todo: 0,
  in_progress: 0,
  done: 0,
  total: 0,
};

/** Ensures nested detail fields exist (supports legacy flat task responses). */
export function normalizeTaskDetail(raw: Task & Partial<TaskDetail>): TaskDetail {
  return {
    ...raw,
    project: raw.project ?? {
      id: raw.project_id,
      title: raw.project_id,
      description: "",
      member_count: 0,
    },
    assignee: raw.assignee ?? {
      id: raw.assigned_to,
      full_name: raw.assigned_to,
      email: "",
      role: "",
      province: "",
      city: "",
    },
    creator: raw.creator ?? {
      id: raw.created_by,
      full_name: raw.created_by,
      email: "",
      role: "",
      province: "",
      city: "",
    },
    project_task_stats: raw.project_task_stats ?? emptyStats,
  };
}
