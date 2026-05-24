import type { LoginResponse } from "@/types";
import { apiRequest } from "./client";

export const authApi = {
  login(email: string, password: string) {
    return apiRequest<LoginResponse>("/auth/login", {
      method: "POST",
      body: { email, password },
    });
  },
};
