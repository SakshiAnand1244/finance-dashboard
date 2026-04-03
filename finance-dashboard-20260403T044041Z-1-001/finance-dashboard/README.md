# Finance Dashboard Backend

A production-ready REST API backend for a finance dashboard system built with **Go**, **MongoDB**, and **Redis**. Features JWT authentication, role-based access control (RBAC), financial records management, and aggregated dashboard analytics.

---

## Table of Contents

- [Tech Stack & Justification](#tech-stack--justification)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Setup & Installation](#setup--installation)
- [API Reference](#api-reference)
- [Access Control Matrix](#access-control-matrix)
- [Data Models](#data-models)
- [Assumptions & Tradeoffs](#assumptions--tradeoffs)

---

## Tech Stack & Justification

| Technology | Purpose | Why This Over Alternatives |
|---|---|---|
| **Go 1.23** | Backend language | Compiled, strongly typed, excellent concurrency. Faster than Node.js/Python for I/O-heavy APIs. Built-in testing, profiling, and `net/http` stdlib. |
| **Gin** | HTTP framework | 40x faster than Martini, minimal overhead over raw `net/http`. Middleware-chained architecture. Mature ecosystem vs Fiber/Echo. |
| **MongoDB 7** | Primary database | Document model fits flexible financial records with varying categories/tags. Aggregation pipeline is ideal for dashboard analytics (group-by, sum, trends). Schema-less evolution without migrations. Better than PostgreSQL here because the data is semi-structured and analytics are aggregation-heavy. |
| **Redis 7** | Rate limiting & token storage | In-memory store for sub-millisecond rate limit checks. TTL-based key expiry handles rate limit window resets automatically. More scalable than in-memory rate limiters in multi-instance deployments. |
| **JWT (HS256)** | Authentication | Stateless access tokens reduce DB lookups per request. Short-lived (15min) access + long-lived (7d) refresh token pattern balances security and UX. `golang-jwt/jwt` is the most maintained Go JWT library. |
| **bcrypt** | Password hashing | Industry standard adaptive hash. Cost factor auto-scales with hardware. Resistant to rainbow table and brute-force attacks. Preferred over argon2 for simplicity at this scale. |
| **go-playground/validator** | Input validation | Struct tag-based validation with custom rules. Declarative and consistent across all request DTOs. |
| **Docker Compose** | Local development | Single command (`docker-compose up`) brings up the entire stack (app + MongoDB + Redis) with health checks. No local dependency management needed. |

---

## Architecture

```
HTTP Request
  → Gin Router
    → Rate Limiter (Redis-backed)
      → JWT Auth Middleware (extracts user from Bearer token)
        → RBAC Middleware (checks role permissions)
          → Handler (parse, validate, delegate)
            → Service (business logic)
              → Repository Interface (data access contract)
                → Repository Implementation (MongoDB operations)
                  → MongoDB
```

### Design Principles

- **Handler → Service → Repository** layered architecture with strict separation of concerns
- **Dependency injection** via constructors — no global state for services/repos/handlers
- **Repository interfaces** — services depend on interfaces, not implementations (testable)
- **5-tier model hierarchy** — Request DTO → Internal Command → Entity → Domain Model → Response DTO
- **Centralized error handling** — `AppError` interface with typed error codes and HTTP status mapping
- **Soft deletes** — records are never physically deleted; `deleted_at` timestamp is set
- **Graceful shutdown** — OS signal handling with 30-second drain period

---

## Project Structure

```
finance-dashboard/
├── cmd/
│   └── server/
│       ├── main.go              # Entry point: .env auto-load, DB, Redis, server bootstrap, graceful shutdown
│       ├── indexes.go           # MongoDB index setup (unique, compound, text, TTL)
│       └── seed.go              # Auto-creates admin user from ADMIN_EMAIL/ADMIN_PASSWORD env vars
├── internal/
│   ├── api/
│   │   ├── server.go            # Server struct, dependency wiring, route registration
│   │   ├── handlers/            # HTTP handlers (one file per domain)
│   │   │   ├── auth.go          # Register, Login, Refresh, Logout, Change Password
│   │   │   ├── user.go          # CRUD + status/role management
│   │   │   ├── record.go        # Financial records CRUD + filtering
│   │   │   ├── dashboard.go     # Summary, trends, category, recent activity
│   │   │   └── health.go        # Health + readiness checks
│   │   └── middleware/
│   │       ├── auth.go          # JWT token extraction and validation
│   │       ├── rbac.go          # Role-based access control (RequireRole, RequireAdminOrSelf)
│   │       ├── rate_limiter.go  # Redis-backed sliding window rate limiter
│   │       ├── security.go      # CORS, security headers, request ID, request logging
│   │       └── timeout.go       # Request context timeout
│   ├── config/
│   │   └── config.go            # Environment-based configuration
│   ├── cache/
│   │   ├── cache_provider.go    # CacheProvider interface (Set, Get, Delete, Increment)
│   │   └── redis_cache_provider.go # Redis implementation with JSON serialization
│   ├── models/
│   │   ├── user.go              # User entity, domain, request/response DTOs
│   │   ├── record.go            # Record entity, domain, request/response DTOs
│   │   ├── token.go             # RefreshToken entity, JWTClaims, Dashboard aggregation types
│   │   └── password.go          # ChangePasswordRequest DTO
│   ├── repositories/
│   │   ├── user_repository.go        # Interface
│   │   ├── user_repository_impl.go   # MongoDB implementation
│   │   ├── record_repository.go      # Interface (includes aggregation methods)
│   │   ├── record_repository_impl.go # MongoDB implementation with aggregation pipelines
│   │   ├── token_repository.go       # Interface
│   │   └── token_repository_impl.go  # MongoDB implementation with TTL support
│   ├── services/
│   │   ├── auth_service.go      # Registration, login, JWT, token refresh, password change, token revocation
│   │   ├── user_service.go      # User CRUD, status/role management (revokes tokens on change)
│   │   ├── record_service.go    # Record CRUD with cache invalidation on every write
│   │   └── dashboard_service.go # Aggregated analytics with Redis read-through caching
│   └── utils/
│       ├── constants/
│       │   └── constants.go     # All enums (Role, Status, RecordType, RecordCategory), cache keys, constants
│       ├── errors/
│       │   └── errors.go        # Centralized AppError interface, error codes, factory functions
│       ├── validator/
│       │   └── validator.go     # Custom validation rules (record_type, record_category, user_role)
│       ├── logger/
│       │   └── logger.go        # Structured logging with slog (JSON in prod, text in dev)
│       ├── response.go          # Standardized API response helpers + pagination
│       └── enum_validators.go   # Shared validation functions (IsValidRole, EscapeRegex, NormalizeEmail)
├── pkg/
│   ├── database/
│   │   └── mongodb.go           # MongoDB connection wrapper (Connect, Close, IsHealthy, Collection)
│   ├── redis/
│   │   └── redis.go             # Redis connection wrapper
│   └── utility/
│       └── env_helper.go        # Typed env var readers (GetEnv, GetEnvInt, GetEnvDuration, etc.)
├── .env                         # Environment variables (not committed)
├── .gitignore
├── docker-compose.yml           # Full stack: app + MongoDB + Redis with health checks
├── Dockerfile                   # Multi-stage build (builder + alpine runtime)
├── Makefile                     # Build, run, test, docker commands
├── go.mod
├── go.sum
└── README.md
```

---

## Setup & Installation

### Prerequisites

- **Go 1.23+**
- **Docker & Docker Compose** (for MongoDB + Redis)
- **Make** (optional, for convenience commands)

### Quick Start (Docker Compose)

```bash
# Clone the repository
git clone <repository-url>
cd finance-dashboard

# Start all services (app + MongoDB + Redis)
docker-compose up -d

# The API is now available at http://localhost:8085
```

### Local Development

```bash

# 1. Copy and configure environment
cp .env.example .env  # or use the provided .env

# 2. Install dependencies
go mod tidy

# 3. Run the server
make run
# or: go run ./cmd/server
```

### Makefile Commands

| Command | Description |
|---|---|
| `make build` | Build binary to `bin/finance-dashboard` |
| `make run` | Run the server locally |
| `make test` | Run all tests |
| `make tidy` | Run `go mod tidy` |
| `make docker-up` | Start all Docker services |
| `make docker-down` | Stop all Docker services |
| `make lint` | Run golangci-lint |

### Environment Variables

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8085` | HTTP server port |
| `ENVIRONMENT` | `development` | `production`, `development`, or `local` |
| `MONGO_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `MONGO_DB_NAME` | `finance_dashboard` | MongoDB database name |
| `REDIS_ADDRESS` | `localhost:6383` | Redis address |
| `REDIS_PASSWORD` | (empty) | Redis password |
| `JWT_SECRET` | `change-me-in-production` | JWT signing secret |
| `ACCESS_TOKEN_EXPIRY` | `15m` | Access token lifetime |
| `REFRESH_TOKEN_EXPIRY` | `168h` | Refresh token lifetime (7 days) |
| `RATE_LIMIT_REQUESTS` | `100` | Max requests per window |
| `RATE_LIMIT_WINDOW` | `1m` | Rate limit window duration |
| `API_TIMEOUT` | `60s` | Request timeout |
| `CACHE_DASHBOARD_TTL` | `5m` | Dashboard cache lifetime |
| `CACHE_USER_TTL` | `10m` | User profile cache lifetime |
| `ADMIN_EMAIL` | (empty) | Admin user email for auto-seed on first boot |
| `ADMIN_PASSWORD` | (empty) | Admin user password for auto-seed on first boot |

---

## API Reference

### Authentication

| Method | Endpoint | Description | Auth |
|---|---|---|---|
| `POST` | `/api/v1/auth/register` | Register a new user (default role: viewer) | No |
| `POST` | `/api/v1/auth/login` | Login with email + password | No |
| `POST` | `/api/v1/auth/refresh` | Refresh access token | No |
| `POST` | `/api/v1/auth/logout` | Invalidate refresh token | No |
| `POST` | `/api/v1/auth/change-password` | Change password (revokes all tokens) | Yes |

### Users

| Method | Endpoint | Description | Roles |
|---|---|---|---|
| `GET` | `/api/v1/users` | List users (paginated, filterable) | Admin |
| `POST` | `/api/v1/users` | Create user with specific role | Admin |
| `GET` | `/api/v1/users/:id` | Get user by ID | Admin, Self |
| `PUT` | `/api/v1/users/:id` | Update user profile | Admin, Self |
| `PATCH` | `/api/v1/users/:id/status` | Activate/deactivate user | Admin |
| `PATCH` | `/api/v1/users/:id/role` | Change user role | Admin |

### Financial Records

| Method | Endpoint | Description | Roles |
|---|---|---|---|
| `POST` | `/api/v1/records` | Create financial record | Admin |
| `GET` | `/api/v1/records` | List records (filtered, sorted, paginated, searchable) | Analyst, Admin |
| `GET` | `/api/v1/records/:id` | Get record by ID | Analyst, Admin |
| `PUT` | `/api/v1/records/:id` | Update record | Admin |
| `DELETE` | `/api/v1/records/:id` | Soft delete record | Admin |

**Query Parameters for `GET /api/v1/records`:**

| Param | Type | Description |
|---|---|---|
| `page` | int | Page number (default: 1) |
| `per_page` | int | Items per page (default: 20, max: 100) |
| `type` | string | Filter by type: `income` or `expense` |
| `category` | string | Filter by category (e.g., `salary`, `food`) |
| `date_from` | string | Filter records from date (YYYY-MM-DD) |
| `date_to` | string | Filter records up to date (YYYY-MM-DD) |
| `search` | string | Full-text search on category and description |
| `sort_by` | string | Sort field: `date`, `amount`, `created_at` |
| `sort_dir` | string | Sort direction: `asc` or `desc` |

### Dashboard

| Method | Endpoint | Description | Roles |
|---|---|---|---|
| `GET` | `/api/v1/dashboard/summary` | Total income, expense, net balance, record count | All |
| `GET` | `/api/v1/dashboard/trends` | Monthly income/expense trends (last 12 months) | Analyst, Admin |
| `GET` | `/api/v1/dashboard/category` | Category-wise totals (optional `?type=income\|expense`) | Analyst, Admin |
| `GET` | `/api/v1/dashboard/recent` | Last 10 financial records | All |

### Health

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/public/health` | Basic health check |
| `GET` | `/public/health/ready` | Readiness check (MongoDB + Redis) |

### Response Format

**Success:**
```json
{
  "success": true,
  "message": "Records retrieved successfully",
  "data": [...],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 150,
    "total_pages": 8
  }
}
```

**Error:**
```json
{
  "error_code": "FD_VE_05",
  "error": "Invalid email or password"
}
```

---

## Access Control Matrix

| Action | Viewer | Analyst | Admin |
|---|---|---|---|
| Register / Login / Refresh / Logout | Yes | Yes | Yes |
| View own profile (`GET /users/:self`) | Yes | Yes | Yes |
| Update own profile (`PUT /users/:self`) | Yes | Yes | Yes |
| List all users | No | No | Yes |
| Create / manage users | No | No | Yes |
| Change user status or role | No | No | Yes |
| View dashboard summary | Yes | Yes | Yes |
| View recent activity | Yes | Yes | Yes |
| View records | No | Yes | Yes |
| View trends & category analytics | No | Yes | Yes |
| Create / update / delete records | No | No | Yes |

---

## Data Models

### Users Collection

| Field | Type | Description |
|---|---|---|
| `_id` | ObjectID | MongoDB auto-generated |
| `email` | string | Unique, indexed |
| `password_hash` | string | bcrypt hash |
| `first_name` | string | |
| `last_name` | string | |
| `role` | string | `admin`, `analyst`, `viewer` |
| `status` | string | `ACTIVE`, `INACTIVE` |
| `created_at` | datetime | UTC |
| `updated_at` | datetime | UTC |
| `created_by` | string | User ID of creator |
| `updated_by` | string | User ID of last updater |
| `deleted_at` | datetime | Soft delete timestamp (nullable) |

### Records Collection

| Field | Type | Description |
|---|---|---|
| `_id` | ObjectID | |
| `amount` | float64 | Must be > 0 |
| `type` | string | `income` or `expense` |
| `category` | string | One of 17 predefined categories |
| `date` | datetime | Transaction date |
| `description` | string | Max 500 chars |
| `tags` | []string | Optional, max 10 tags |
| `created_at` | datetime | UTC |
| `deleted_at` | datetime | Soft delete (nullable) |

**Indexes:** Compound `{type, category, date}`, text index on `{category, description}` for search, `date` descending for recent queries.

### Refresh Tokens Collection

| Field | Type | Description |
|---|---|---|
| `_id` | ObjectID | |
| `token` | string | Random 64-char hex, unique index |
| `user_id` | ObjectID | References users |
| `expires_at` | datetime | TTL index — auto-deleted by MongoDB |
| `created_at` | datetime | |

---

## Assumptions & Tradeoffs

### Assumptions

1. **Self-registration creates viewers** — New users via `/auth/register` get the `viewer` role. Only admins can assign `analyst` or `admin` roles.
2. **Single-tenant** — All users share the same data space. No multi-tenancy partitioning.
3. **17 predefined categories** — Categories are defined as an enum rather than user-defined. This enables consistent aggregation and prevents data fragmentation.
4. **Financial records are shared** — All authorized users see all records (no per-user record ownership for viewing). Only admins can create/modify.
5. **No email verification** — Registration does not require email confirmation. In production, an email verification flow would be added.

### Tradeoffs

| Decision | Benefit | Cost |
|---|---|---|
| **MongoDB over PostgreSQL** | Native aggregation pipeline for dashboard analytics, flexible schema for records with tags | No ACID transactions across collections (mitigated: each operation is single-document) |
| **JWT access + refresh tokens** | Stateless access verification, no DB lookup per request | Revocation requires waiting for access token expiry (mitigated: 15-minute expiry) |
| **Redis for rate limiting** | Distributed, works across multiple app instances | Additional infrastructure dependency |
| **Text index for search** | Simple, built-in MongoDB feature, no extra service | Less sophisticated than Elasticsearch full-text search (sufficient for this scale) |
| **Soft deletes** | Data recovery, audit trail | Queries must always filter `deleted_at` (handled in repository layer) |
| **bcrypt over argon2** | Widely supported, well-tested, simpler | argon2 is newer and theoretically more resistant to GPU attacks |
| **slog (stdlib)** | Zero dependencies, structured logging | Less feature-rich than zap/zerolog (sufficient for this project) |
| **Predefined categories** | Consistent aggregation, no category sprawl | Less flexible than user-defined categories |

### Error Code System

Error codes follow the format `FD_<CATEGORY>_<NUMBER>`:

| Prefix | Category | HTTP Status |
|---|---|---|
| `FD_IE_*` | Internal Error | 500 |
| `FD_NA_*` | Not Available / Not Found | 404 |
| `FD_VE_*` | Validation Error | 400 |
| `FD_AU_*` | Authentication Error | 401 |
| `FD_FB_*` | Forbidden | 403 |
| `FD_RL_*` | Rate Limit | 429 |
