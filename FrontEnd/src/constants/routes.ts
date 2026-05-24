export const ROUTES = {
  home: "/",
  login: "/login",
  dashboard: "/dashboard",
  tasks: "/tasks",
  task: (id: string) => `/tasks/${id}`,
  projects: "/projects",
  project: (id: string) => `/projects/${id}`,
  users: "/users",
  search: "/search",
  analytics: "/analytics",
  analyticsLocation: (province: string, city: string) => {
    const params = new URLSearchParams({
      province,
      city,
    });
    return `/analytics/location?${params.toString()}`;
  },
  profile: "/profile",
} as const;

export const PUBLIC_ROUTES = [ROUTES.login] as const;

export const PROTECTED_ROUTE_PREFIXES = [
  ROUTES.dashboard,
  ROUTES.tasks,
  ROUTES.projects,
  ROUTES.users,
  ROUTES.search,
  ROUTES.analytics,
  ROUTES.profile,
] as const;
