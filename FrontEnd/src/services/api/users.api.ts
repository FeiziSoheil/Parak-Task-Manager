import type { QueryParams, User } from "@/types";
import { apiRequest } from "./client";

export const usersApi = {
  getMe(token: string) {
    return apiRequest<User>("/users/me", { token });
  },

  updateMe(token: string, body: Record<string, unknown>) {
    return apiRequest<User>("/users/me", { method: "PUT", body, token });
  },

  list(token: string, params?: QueryParams) {
    return apiRequest<User[]>("/users", { token, params });
  },

  create(token: string, body: Record<string, unknown>) {
    return apiRequest<User>("/users", { method: "POST", body, token });
  },

  remove(token: string, id: string) {
    return apiRequest<void>(`/users/${id}`, { method: "DELETE", token });
  },
};
