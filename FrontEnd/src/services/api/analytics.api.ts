import type { AdminDashboard, GeoLocationDetail, ProvinceStats } from "@/types";
import { apiRequest } from "./client";

export const analyticsApi = {
  getGeoStats(token: string, params?: { province?: string; city?: string }) {
    return apiRequest<ProvinceStats[]>("/analytics/geo", { token, params });
  },

  getLocationDetail(
    token: string,
    params: { province: string; city: string; page?: number; limit?: number }
  ) {
    return apiRequest<GeoLocationDetail>("/analytics/geo/location", {
      token,
      params: {
        province: params.province,
        city: params.city,
        page: params.page,
        limit: params.limit,
      },
    });
  },

  getDashboard(token: string) {
    return apiRequest<AdminDashboard>("/analytics/dashboard", { token });
  },
};
