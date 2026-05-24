# Geo Task Manager — System Documentation

**Product name:** Geo Task Manager  
**Frontend package:** `geo-task-manager-web`  
**Backend module:** `geo-task-manager`  
**Version:** 0.1.0  
**Last updated:** May 2026

---

## Table of Contents

1. [Executive Summary](#1-executive-summary)
2. [System Architecture](#2-system-architecture)
3. [Backend](#3-backend)
4. [Frontend](#4-frontend)
5. [Core Features](#5-core-features)
6. [Authentication & Authorization](#6-authentication--authorization)
7. [Data Model](#7-data-model)
8. [API Reference](#8-api-reference)
9. [Configuration & Deployment](#9-configuration--deployment)
10. [Technology Stack](#10-technology-stack)

---

## 1. Executive Summary

**Geo Task Manager** is a full-stack task and project management platform inspired by Jira-style workflows, extended with geographic intelligence. The system lets organizations manage users, projects, and tasks while visualizing workload distribution across provinces and cities on an interactive map.

The application is split into two independently deployable services:

| Layer | Stack | Default URL |
|-------|-------|-------------|
| **Backend API** | Go 1.25, Gin, MongoDB, Redis | `http://localhost:8080` |
| **Frontend Web App** | Next.js 15, React 19, TypeScript | `http://localhost:3000` |

### Key Differentiators

- **Role-based access control** with two roles: `ADMIN` and `USER`
- **Geographic user profiles** — each user stores province, city, and GeoJSON coordinates
- **Geo analytics dashboard** — aggregate task and user statistics by location with map visualization
- **Advanced task search** — filter tasks by assignee location, project, status, and priority
- **Clean architecture** on the backend with domain-driven authorization rules

---

## 2. System Architecture

### High-Level Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Client Browser                           │
│              Next.js 15 App (React 19 + TypeScript)             │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │
│   │ Dashboard│  │  Tasks   │  │ Geo Map  │  │ User Mgmt    │  │
│   └────┬─────┘  └────┬─────┘  └────┬─────┘  └──────┬───────┘  │
│        └─────────────┴─────────────┴───────────────┘            │
│                          │ fetch (REST + JWT)                   │
└──────────────────────────┼──────────────────────────────────────┘
                           ▼
┌──────────────────────────────────────────────────────────────────────────────────┐
│                     Go API Server (Gin)                                          │
│   ┌────────┐ ┌────────┐ ┌─────────┐ ┌──────┐ ┌────────┐ ┌───────────────┐        │
│   │  Auth  │ │ Users  │ │Projects │ │Tasks │ │ Search │ │ Geo Analytics │        │
│   └───┬────┘ └───┬────┘ └────┬────┘ └──┬───┘ └───┬────┘ └───────┬───────┘        │
│       └──────────┴───────────┴─────────┴─────────┴──────────────┘              │
│                          │ MongoDB Driver                                        │
└──────────────────────────┼───────────────────────────────────────────────────────┘
                           ▼
              ┌────────────────────────┐
              │   MongoDB 7            │
              │   (geo_task_manager)   │
              │   users · projects ·   │
              │   tasks                │
              └────────────────────────┘
                           │
              ┌────────────────────────┐
              │   Redis 7 (health only)│
              └────────────────────────┘
```

### Backend Architecture Pattern

The backend follows **Clean / Hexagonal Architecture**:

```
internal/
├── domain/          # Pure entities, enums, repository interfaces, Actor auth rules
├── {module}/
│   ├── delivery/    # HTTP handlers (Gin)
│   ├── usecase/     # Business logic
│   ├── repository/  # MongoDB persistence
│   ├── dto/         # Request/response shapes
│   └── mapper/      # Entity ↔ DTO conversion
├── middleware/      # Auth, AdminOnly, rate limit, logging, recovery
└── shared/          # Constants, pagination, filters, response envelope
```

### Frontend Architecture Pattern

The frontend uses a **feature-based module structure** on top of the Next.js App Router:

```
src/
├── app/             # Route definitions (thin page wrappers)
├── features/        # Domain modules (auth, tasks, projects, analytics, …)
├── components/      # Shared UI primitives (shadcn/ui)
├── layouts/         # Dashboard shell and sidebar
├── services/api/    # HTTP client and API facade
├── providers/       # Auth and theme context
└── lib/             # Utilities, geocoding, auth token management
```

---

## 3. Backend

### 3.1 Entry Point & Server Setup

The application starts at `BackEnd/cmd/api/main.go`. It loads configuration, connects to MongoDB (with index creation), optionally connects to Redis, wires all modules, and starts the Gin HTTP server with graceful shutdown.

Key middleware applied globally (`internal/app/server.go`):

| Middleware | Purpose |
|------------|---------|
| Recovery | Panic recovery with structured logging |
| Logger | Request/response logging via Zap |
| Rate Limit | 200 requests/minute per IP (in-memory) |
| CORS | Configurable allowed origins |

### 3.2 Modules

| Module | Path | Responsibility |
|--------|------|----------------|
| **Auth** | `internal/auth/` | Email/password login, JWT issuance |
| **Users** | `internal/user/` | Profile management, admin CRUD, geo fields |
| **Projects** | `internal/project/` | Workspace management, member assignment |
| **Tasks** | `internal/task/` | Task CRUD, status updates, enriched detail |
| **Search** | `internal/search/` | Advanced task search with location filters |
| **Geo Analytics** | `internal/geoanalytics/` | Province/city aggregations, radius search |
| **Dashboard** | `internal/dashboard/` | Admin KPIs and status breakdown |

### 3.3 Domain Rules

**Task lifecycle:** `TODO` → `IN_PROGRESS` → `DONE`

**Priorities:** `LOW`, `MEDIUM`, `HIGH`

**Authorization** is enforced at two levels:

1. **Route level** — middleware (`Auth`, `AdminOnly`)
2. **Domain level** — `domain.Actor` methods in use cases

```go
// domain/actor.go
CanViewTask(task)      → admin OR assignee
CanUpdateTaskStatus()  → admin OR assignee
CanViewProject()       → admin OR project member
RequireAdmin()         → admin only
```

### 3.4 Geo Analytics Engine

Geo analytics uses MongoDB aggregation pipelines (`internal/geoanalytics/repository/mongo.go`):

- Groups users and tasks by `province` and `city`
- Supports optional `$geoNear` radius queries (`lat`, `lng`, `radius_km`)
- Returns per-location counts: users, total tasks, done, in progress, to do
- Coordinates stored as GeoJSON Point: `{ type: "Point", coordinates: [longitude, latitude] }`

### 3.5 Database Indexes

Created automatically on startup (`pkg/database/mongodb.go`):

| Collection | Indexes |
|------------|---------|
| `users` | Unique `email`; `province`, `city`, `role`; **2dsphere** on `location` |
| `projects` | `created_by`, `members` |
| `tasks` | `project_id`, `assigned_to`, `status`, `priority`, `created_at` (desc); compound `(project_id, assigned_to, status)`; **text** on `title` + `description` |

### 3.6 API Response Envelope

All endpoints return a consistent JSON structure:

```json
// Success
{
  "success": true,
  "data": { ... },
  "meta": { "page": 1, "limit": 20, "total": 42, "total_pages": 3 }
}

// Error
{
  "success": false,
  "error": { "code": "FORBIDDEN", "message": "Access denied" }
}
```

---

## 4. Frontend

### 4.1 Routing

Next.js App Router with route groups (group names are omitted from URLs):

| Route | Page | Access |
|-------|------|--------|
| `/login` | Login form with WebGL Plasma background | Public |
| `/dashboard` | Admin overview with KPIs, chart, and geo map | Admin only |
| `/tasks` | Paginated task list with filters | All authenticated |
| `/tasks/[id]` | Task detail, status update, delete | Assignee or Admin |
| `/projects` | Project list and creation | All authenticated |
| `/projects/[id]` | Project detail and member management | Member or Admin |
| `/search` | Advanced task search by location and filters | All authenticated |
| `/users` | User management (create, list, delete) | Admin only |
| `/analytics` | Geo analytics map with province/city filters | Admin only |
| `/analytics/location` | Location drill-down detail view | Admin only |
| `/profile` | Current user profile and location edit | All authenticated |

**Post-login redirects:**
- `ADMIN` → `/dashboard`
- `USER` → `/tasks`

**Route protection** is handled by `src/middleware.ts`, which checks for the `gtm_token` cookie. Role-based UI restrictions are enforced client-side via `useRequireAdmin()` and sidebar filtering.

### 4.2 State Management

The frontend does not use Redux or Zustand. State is managed through:

| Layer | Implementation |
|-------|----------------|
| Global auth | `AuthProvider` — token, user, login/logout |
| Theme | `ThemeProvider` — light/dark/system, persisted as `geo-task-theme` |
| Feature data | Local `useState` + `useEffect` per view |
| Geo enrichment | `useEnrichedGeoStats` — client-side geocoding via MapTiler |

### 4.3 API Integration

All HTTP calls go through a unified facade at `src/services/api/index.ts`:

```typescript
// Example usage in feature views
const data = await api.listTasks(token, { page: 1, limit: 20 });
```

The client (`src/services/api/client.ts`) uses native `fetch`, attaches `Authorization: Bearer` headers, and expects the backend's `{ success, data, meta? }` envelope.

### 4.4 Map & Visualization Stack

| Component | Library | Purpose |
|-----------|---------|---------|
| `GeoAnalyticsMap` | MapLibre GL + react-map-gl | Bubble map of task volume by city |
| `DashboardGeoMap` | MapLibre GL | Compact geo overview on admin dashboard |
| `LocationPickerMap` | MapLibre GL | Interactive location selection for users |
| `TasksByStatusChart` | Recharts | Donut chart of task status distribution |

Map basemaps use CARTO Voyager (light) and Dark Matter (dark). Iran geographic bounds constrain the default viewport. Circle size on maps represents user count; color intensity represents task volume.

### 4.5 UI Design System

- **Tailwind CSS v4** with OKLCH design tokens for light and dark themes
- **shadcn/ui** (new-york style) built on Radix UI primitives
- **Inter** font family
- **Lucide React** icons throughout navigation and actions
- **Sonner** toast notifications for success and error feedback

---

## 5. Core Features

### 5.1 Admin Dashboard

The admin dashboard provides a system-wide overview with KPI cards, a task status chart, and a geographic summary map.

![Admin Dashboard — KPI cards, task status chart, and geo overview map](./images/dashboard-screenshot.png)

**Capabilities:**
- Total counts for users, projects, and tasks
- Donut chart breaking down tasks by status (To do, In progress, Done)
- Interactive geo map showing user distribution across provinces
- Recent users and recent tasks lists

**API endpoint:** `GET /api/v1/analytics/dashboard`

---

### 5.2 Geo Analytics

The geo analytics module is the flagship feature, combining map visualization with tabular statistics filtered by province and city.

![Geo Analytics — Interactive map with province/city filters and statistics table](./images/analytics-map-screenshot.png)

**Capabilities:**
- Filter statistics by province and city
- Bubble map with zoom-aware circle sizing
- Click a map marker to highlight the corresponding table row
- Statistics table: users, total tasks, done, in progress, to do per location
- Location drill-down page at `/analytics/location?province=...&city=...`
- Optional radius search via backend `$geoNear` aggregation

**API endpoints:**
- `GET /api/v1/analytics/geo?province=&city=&lat=&lng=&radius_km=`
- `GET /api/v1/analytics/geo/location?province=&city=`

---

### 5.3 Task Management

| Action | Admin | User (Assignee) |
|--------|-------|-----------------|
| List all tasks | Yes (with filters) | Assigned tasks only |
| Create task | Yes | No |
| View task detail | Yes | Yes (if assigned) |
| Update task fields | Yes | No |
| Update task status | Yes | Yes (if assigned) |
| Delete task | Yes | No |

Task detail responses are enriched with project info, assignee profile, creator info, and per-project status counts.

---

### 5.4 Project Management

Projects act as workspaces with a title, description, creator, and member list.

- Admins create, update, and delete projects
- Admins add/remove members via dedicated endpoints
- Regular users see only projects where they are listed as members
- Tasks belong to a single project

---

### 5.5 User Management

Admins manage the user directory. Each user profile includes:

| Field | Description |
|-------|-------------|
| `full_name` | Display name |
| `email` | Unique login identifier |
| `role` | `ADMIN` or `USER` |
| `province` | Geographic province |
| `city` | Geographic city |
| `location` | GeoJSON Point coordinates |

Users can update their own profile (name, location, password) via `/profile`. New users are created exclusively by admins — there is no public registration endpoint.

---

### 5.6 Advanced Search

The search module (`GET /api/v1/search/tasks`) supports filtering tasks by:

- Text query (title/description full-text search)
- Assignee province and city
- Project ID
- Status and priority
- Pagination

Results respect role scoping: regular users only see their assigned tasks in search results.

---

## 6. Authentication & Authorization

### 6.1 Authentication Flow

```
User → POST /api/v1/auth/login { email, password }
     → Backend validates credentials (bcrypt)
     → JWT issued with claims: user_id, email, role
     → Frontend stores token in localStorage + cookie (gtm_token)
     → Subsequent requests include Authorization: Bearer <token>
```

**Token configuration:**
- Algorithm: HS256
- Default expiry: 24 hours
- Secret: `JWT_SECRET` environment variable

There are no refresh tokens or OAuth providers. Users are bootstrapped via the seed script or created by an admin.

### 6.2 Authorization Matrix

| Resource | Admin | User |
|----------|-------|------|
| Login | Yes | Yes |
| View/edit own profile | Yes | Yes |
| Manage users | Yes | No |
| Create/edit/delete projects | Yes | No |
| View projects | All | Member projects only |
| Create/edit/delete tasks | Yes | No |
| View tasks | All | Assigned only |
| Update task status | All | Assigned only |
| Search tasks | All (scoped) | Assigned only |
| Geo analytics | Yes | No |
| Admin dashboard | Yes | No |

---

## 7. Data Model

### 7.1 Entity Relationship

```
┌──────────┐       members[]      ┌──────────┐
│   User   │◄─────────────────────│ Project  │
│          │                      │          │
│ province │                      │  title   │
│ city     │                      │  desc    │
│ location │                      └────┬─────┘
└────┬─────┘                           │
     │ assigned_to                     │ project_id
     │ created_by                      │
     ▼                                 ▼
┌──────────────────────────────────────────┐
│                  Task                     │
│  title · description · status · priority  │
│  due_date · created_by · assigned_to      │
└──────────────────────────────────────────┘
```

### 7.2 MongoDB Collections

**`users`**
```json
{
  "_id": "ObjectId",
  "full_name": "string",
  "email": "string (unique)",
  "password_hash": "string",
  "role": "ADMIN | USER",
  "province": "string",
  "city": "string",
  "location": { "type": "Point", "coordinates": [lng, lat] },
  "created_at": "ISODate",
  "updated_at": "ISODate"
}
```

**`projects`**
```json
{
  "_id": "ObjectId",
  "title": "string",
  "description": "string",
  "created_by": "userId",
  "members": ["userId", "..."],
  "created_at": "ISODate",
  "updated_at": "ISODate"
}
```

**`tasks`**
```json
{
  "_id": "ObjectId",
  "title": "string",
  "description": "string",
  "project_id": "projectId",
  "assigned_to": "userId",
  "status": "TODO | IN_PROGRESS | DONE",
  "priority": "LOW | MEDIUM | HIGH",
  "due_date": "ISODate | null",
  "created_by": "userId",
  "created_at": "ISODate",
  "updated_at": "ISODate"
}
```

---

## 8. API Reference

**Base URL:** `http://localhost:8080/api/v1`

### Public Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Health check (MongoDB + Redis) |
| `POST` | `/auth/login` | Authenticate and receive JWT |

### Protected Endpoints (Bearer JWT required)

| Method | Path | Role | Description |
|--------|------|------|-------------|
| `GET` | `/users/me` | Any | Get current user profile |
| `PUT` | `/users/me` | Any | Update current user profile |
| `GET` | `/users` | Admin | List all users |
| `POST` | `/users` | Admin | Create user |
| `GET` | `/users/:id` | Admin | Get user by ID |
| `PUT` | `/users/:id` | Admin | Update user |
| `DELETE` | `/users/:id` | Admin | Delete user |
| `GET` | `/projects` | Any | List projects (scoped) |
| `POST` | `/projects` | Admin | Create project |
| `GET` | `/projects/:id` | Member/Admin | Get project detail |
| `PUT` | `/projects/:id` | Admin | Update project |
| `DELETE` | `/projects/:id` | Admin | Delete project |
| `POST` | `/projects/:id/members` | Admin | Add project member |
| `DELETE` | `/projects/:id/members/:userId` | Admin | Remove member |
| `GET` | `/tasks` | Any | List tasks (scoped) |
| `POST` | `/tasks` | Admin | Create task |
| `GET` | `/tasks/:id` | Assignee/Admin | Get enriched task detail |
| `PUT` | `/tasks/:id` | Admin | Update task |
| `DELETE` | `/tasks/:id` | Admin | Delete task |
| `PATCH` | `/tasks/:id/status` | Assignee/Admin | Update task status |
| `GET` | `/search/tasks` | Any | Search tasks with filters |
| `GET` | `/analytics/geo` | Admin | Geo statistics by location |
| `GET` | `/analytics/geo/location` | Admin | Location drill-down |
| `GET` | `/analytics/dashboard` | Admin | Dashboard KPIs |

For detailed cURL examples, see `BackEnd/docs/API_CURL.md`. A Postman collection is available at `BackEnd/docs/postman/Geo-Task-Manager.postman_collection.json`.

---

## 9. Configuration & Deployment

### 9.1 Backend Environment Variables

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `APP_NAME` | `geo-task-manager` | No | Application name |
| `APP_ENV` | `development` | No | `production` enables Gin release mode |
| `SERVER_HOST` | `0.0.0.0` | No | HTTP bind host |
| `SERVER_PORT` | `8080` | No | HTTP bind port |
| `MONGO_URI` | `mongodb://localhost:27017` | Yes | MongoDB connection string |
| `MONGO_DATABASE` | `geo_task_manager` | Yes | Database name |
| `MONGO_TIMEOUT` | `10s` | No | Connection timeout |
| `REDIS_ADDR` | `localhost:6379` | No | Redis address |
| `REDIS_PASSWORD` | (empty) | No | Redis password |
| `REDIS_DB` | `0` | No | Redis database index |
| `JWT_SECRET` | dev default | Yes | HMAC signing secret |
| `JWT_EXPIRY` | `24h` | No | Token lifetime |
| `CORS_ALLOWED_ORIGINS` | `*` | No | Allowed CORS origins |

**Seed script variables:** `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, `SEED_ADMIN_NAME`, `SEED_ADMIN_PROVINCE`, `SEED_ADMIN_CITY`

### 9.2 Frontend Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080/api/v1` | Backend API base URL |
| `NEXT_PUBLIC_APP_NAME` | `Parak` | Application display name |
| `NEXT_PUBLIC_MAPTILER_API_KEY` | — | MapTiler geocoding API key |

### 9.3 Local Development

**Backend:**
```bash
cd BackEnd
cp .env.example .env
make docker-up    # Start MongoDB + Redis
make seed         # Create admin user
make run          # Start API server on :8080
```

**Frontend:**
```bash
cd FrontEnd
npm install
npm run dev       # Start dev server on :3000
```

**Default admin credentials** (after seeding):
- Email: `admin@example.com`
- Password: `admin12345`

### 9.4 Docker Deployment

The backend includes a multi-stage Dockerfile and Docker Compose stack (`BackEnd/deployments/docker/`):

| Service | Image | Port |
|---------|-------|------|
| `api` | Custom Go build | 8080 |
| `mongo` | mongo:7 | 27017 |
| `redis` | redis:7-alpine | 6379 |

```bash
cd BackEnd
make docker-up
```

---

## 10. Technology Stack

### Backend

| Category | Technology |
|----------|------------|
| Language | Go 1.25 |
| HTTP framework | Gin v1.12 |
| Database | MongoDB 7 |
| Cache (infrastructure) | Redis 7 |
| Authentication | JWT (HS256) |
| Password hashing | bcrypt |
| Configuration | Viper |
| Logging | Zap |
| Validation | go-playground/validator |
| Testing | testify |
| Containerization | Docker, Docker Compose |

### Frontend

| Category | Technology |
|----------|------------|
| Framework | Next.js 15.2 (App Router) |
| UI library | React 19 |
| Language | TypeScript 5.7 |
| Styling | Tailwind CSS v4 |
| Components | Radix UI + shadcn/ui (new-york) |
| Maps | MapLibre GL, react-map-gl |
| Charts | Recharts |
| Icons | lucide-react |
| Notifications | sonner |
| Geocoding | MapTiler API (client-side) |
| Login effects | OGL (WebGL Plasma background) |

---

## Appendix A — Project Structure

```
Jira App/
├── BackEnd/
│   ├── cmd/api/                 # Application entry point
│   ├── internal/                # Domain modules (auth, user, project, task, …)
│   ├── pkg/                     # Shared packages (config, database, token, logger)
│   ├── scripts/seed/            # Admin bootstrap script
│   ├── docs/                    # API cURL and Postman collection
│   └── deployments/docker/      # Dockerfile and docker-compose
├── FrontEnd/
│   ├── src/
│   │   ├── app/                 # Next.js routes
│   │   ├── features/            # Feature modules
│   │   ├── components/          # Shared UI
│   │   ├── layouts/             # Dashboard shell
│   │   ├── services/api/        # HTTP client and API modules
│   │   └── lib/                 # Utilities, geocoding, auth token
│   └── public/images/           # Application screenshots
└── docs/
    ├── PROJECT_DOCUMENTATION.md # This document
    └── images/                  # Documentation screenshots
```

---

## Appendix B — Related Documentation

| Document | Location |
|----------|----------|
| API cURL examples | `BackEnd/docs/API_CURL.md` |
| Postman collection | `BackEnd/docs/postman/Geo-Task-Manager.postman_collection.json` |
| Postman guide | `BackEnd/docs/API_POSTMAN.md` |
| Architecture spec (Persian) | `BackEnd/معماری نهایی.md` |

---

*This document reflects the codebase as of May 2026. For API testing, import the Postman collection and use the seed admin credentials (`admin@example.com` / `admin12345`) after running `make seed`.*