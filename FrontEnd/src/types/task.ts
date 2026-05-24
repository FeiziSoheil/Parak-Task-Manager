export type TaskStatus = "TODO" | "IN_PROGRESS" | "DONE";
export type TaskPriority = "LOW" | "MEDIUM" | "HIGH";

export interface TaskUserSummary {
  id: string;
  full_name: string;
  email: string;
  role: string;
  province: string;
  city: string;
}

export interface TaskProjectSummary {
  id: string;
  title: string;
  description: string;
  member_count: number;
}

export interface TaskStatusCounts {
  todo: number;
  in_progress: number;
  done: number;
  total: number;
}

export interface Task {
  id: string;
  title: string;
  description: string;
  project_id: string;
  assigned_to: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date?: string;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface TaskDetail extends Task {
  project: TaskProjectSummary;
  assignee: TaskUserSummary;
  creator: TaskUserSummary;
  project_task_stats: TaskStatusCounts;
}
