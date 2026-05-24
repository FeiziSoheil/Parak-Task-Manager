export interface AdminDashboard {
  total_users: number;
  total_projects: number;
  total_tasks: number;
  tasks_by_status: Record<string, number>;
}

import type { Task } from "./task";
import type { User } from "./user";

export interface ProvinceStats {
  province: string;
  city?: string;
  latitude: number;
  longitude: number;
  users: number;
  tasks: number;
  done: number;
  in_progress: number;
  todo: number;
}

export interface GeoLocationDetail {
  province: string;
  city: string;
  latitude: number;
  longitude: number;
  summary: ProvinceStats;
  users: User[];
  tasks: Task[];
}
