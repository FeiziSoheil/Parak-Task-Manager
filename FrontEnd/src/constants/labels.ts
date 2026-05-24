import type { Role, TaskPriority, TaskStatus } from "@/types";

export const STATUS_LABELS: Record<TaskStatus, string> = {
  TODO: "To do",
  IN_PROGRESS: "In progress",
  DONE: "Done",
};

export const PRIORITY_LABELS: Record<TaskPriority, string> = {
  LOW: "Low",
  MEDIUM: "Medium",
  HIGH: "High",
};

export const ROLE_LABELS: Record<Role, string> = {
  ADMIN: "Admin",
  USER: "User",
};
