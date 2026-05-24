import type { Project, QueryParams } from "@/types";
import { apiRequest } from "./client";

export const projectsApi = {
  list(token: string, params?: QueryParams) {
    return apiRequest<Project[]>("/projects", { token, params });
  },

  getById(token: string, id: string) {
    return apiRequest<Project>(`/projects/${id}`, { token });
  },

  create(token: string, body: { title: string; description?: string }) {
    return apiRequest<Project>("/projects", { method: "POST", body, token });
  },

  remove(token: string, id: string) {
    return apiRequest<void>(`/projects/${id}`, { method: "DELETE", token });
  },

  addMember(token: string, projectId: string, userId: string) {
    return apiRequest<void>(`/projects/${projectId}/members`, {
      method: "POST",
      body: { user_id: userId },
      token,
    });
  },

  removeMember(token: string, projectId: string, userId: string) {
    return apiRequest<void>(`/projects/${projectId}/members/${userId}`, {
      method: "DELETE",
      token,
    });
  },
};
