import type { QueryParams, Task, TaskDetail, TaskStatus } from "@/types";
import { apiRequest } from "./client";
import { normalizeTaskDetail } from "./normalize-task-detail";

export const tasksApi = {
  list(token: string, params?: QueryParams) {
    return apiRequest<Task[]>("/tasks", { token, params });
  },

  async getById(token: string, id: string) {
    const result = await apiRequest<TaskDetail>(`/tasks/${id}`, { token });
    return { ...result, data: normalizeTaskDetail(result.data) };
  },

  create(token: string, body: Record<string, unknown>) {
    return apiRequest<Task>("/tasks", { method: "POST", body, token });
  },

  updateStatus(token: string, id: string, status: TaskStatus) {
    return apiRequest<Task>(`/tasks/${id}/status`, {
      method: "PATCH",
      body: { status },
      token,
    });
  },

  remove(token: string, id: string) {
    return apiRequest<void>(`/tasks/${id}`, { method: "DELETE", token });
  },
};
