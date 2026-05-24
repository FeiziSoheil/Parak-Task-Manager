import { authApi } from "./auth.api";
import { usersApi } from "./users.api";
import { projectsApi } from "./projects.api";
import { tasksApi } from "./tasks.api";
import { searchApi } from "./search.api";
import { analyticsApi } from "./analytics.api";

/** Unified API facade — keeps feature code decoupled from individual modules */
export const api = {
  login: authApi.login,
  getMe: usersApi.getMe,
  updateMe: usersApi.updateMe,
  listUsers: usersApi.list,
  createUser: usersApi.create,
  deleteUser: usersApi.remove,
  listProjects: projectsApi.list,
  getProject: projectsApi.getById,
  createProject: projectsApi.create,
  deleteProject: projectsApi.remove,
  addMember: projectsApi.addMember,
  removeMember: projectsApi.removeMember,
  listTasks: tasksApi.list,
  getTask: tasksApi.getById,
  createTask: tasksApi.create,
  updateTaskStatus: tasksApi.updateStatus,
  deleteTask: tasksApi.remove,
  searchTasks: searchApi.tasks,
  geoAnalytics: analyticsApi.getGeoStats,
  geoLocationDetail: analyticsApi.getLocationDetail,
  adminDashboard: analyticsApi.getDashboard,
};

export { ApiClientError } from "./client";
