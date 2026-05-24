import { env } from "@/config/env";
import type { ApiError, ApiSuccess, PaginationMeta, QueryParams } from "@/types";

export class ApiClientError extends Error {
  code: string;
  status: number;

  constructor(code: string, message: string, status: number) {
    super(message);
    this.name = "ApiClientError";
    this.code = code;
    this.status = status;
  }
}

export type RequestOptions = {
  method?: string;
  body?: unknown;
  token?: string | null;
  params?: QueryParams;
};

export type ApiResult<T> = { data: T; meta?: PaginationMeta };

export async function apiRequest<T>(
  path: string,
  { method = "GET", body, token, params }: RequestOptions = {}
): Promise<ApiResult<T>> {
  const url = new URL(`${env.apiUrl}${path}`);
  if (params) {
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== "") url.searchParams.set(k, String(v));
    });
  }

  const headers: Record<string, string> = {
    "Content-Type": "application/json",
  };
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(url.toString(), {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });

  if (res.status === 204) {
    return { data: undefined as T };
  }

  const json = await res.json();
  if (!res.ok || json.success === false) {
    const err = json as ApiError;
    throw new ApiClientError(
      err.error?.code ?? "UNKNOWN",
      err.error?.message ?? "Unknown error",
      res.status
    );
  }

  const ok = json as ApiSuccess<T>;
  return { data: ok.data, meta: ok.meta };
}
