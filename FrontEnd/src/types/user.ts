import type { GeoLocation } from "./common";

export type Role = "ADMIN" | "USER";

export interface User {
  id: string;
  full_name: string;
  email: string;
  role: Role;
  province: string;
  city: string;
  location: GeoLocation;
  created_at: string;
  updated_at: string;
}
