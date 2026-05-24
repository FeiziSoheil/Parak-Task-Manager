import type { QueryParams, Task } from "@/types";
import { apiRequest } from "./client";

export const searchApi = {
  tasks(token: string, params?: QueryParams) {
    return apiRequest<Task[]>("/search/tasks", { token, params });
  },
};
