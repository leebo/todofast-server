# Project: TodoFast Server

## Overview
A Go-based RESTful API server for a task management application (TodoFast). Provides user authentication, task CRUD operations, and category management with JWT-based auth.

## Tech Stack
- Language: Go 1.18+
- Framework: Gin (HTTP router)
- Database: PostgreSQL with sqlx
- Authentication: JWT (golang-jwt/jwt/v5)
- WebSocket: gorilla/websocket (infrastructure ready)

## Architecture
Three-layer architecture:
- **API Layer** (`internal/api/`): Gin handlers, middleware, router
- **Repository Layer** (`internal/repository/`): Database operations
- **Models Layer** (`internal/models/`): Data structures and request/response types

```
cmd/server/main.go
    └── internal/api/router.go
            ├── handlers/ (AuthHandler, TaskHandler, CategoryHandler)
            └── middleware/ (Auth, CORS)
internal/
    ├── models/ (Task, User, Category, etc.)
    ├── repository/ (UserRepository, TaskRepository, CategoryRepository)
    └── database/ (db connection, config)
pkg/
    └── auth/ (JWT generation, validation)
```

## Directory Structure
- `cmd/server/` - Application entry point
- `internal/api/` - HTTP layer (router, handlers, middleware)
- `internal/models/` - Domain models and DTOs
- `internal/repository/` - Database access layer
- `internal/database/` - DB connection and configuration
- `pkg/auth/` - JWT token utilities (shared package)
- `pkg/websocket/` - WebSocket hub (infrastructure ready)

## Patterns & Conventions

### Repository Pattern
- Each model has a dedicated repository (`*Repository`)
- Constructor takes `*sqlx.DB` dependency
- Methods return domain models, never raw rows

### Handler Pattern
- Each handler receives its repository via constructor
- Context extraction for user ID: `c.Get("user_id")`
- Ownership check pattern for protected resources

### Error Handling
- Repository: wrap errors with `fmt.Errorf("failed to [action]: %w", err)`
- Handlers: return JSON with appropriate HTTP status codes
- Nil checks for "not found" responses

### JWT Auth
- Access token: 24-hour expiry, contains user_id and email
- Refresh token: 7-day expiry, contains only user_id in subject
- Middleware extracts claims into Gin context

## API Routes

### Public
- `POST /api/v1/auth/register` - Register user
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/refresh` - Refresh token

### Protected (requires JWT)
- `GET /api/v1/profile` - Get current user
- `GET /api/v1/tasks` - List tasks (?completed=true for all)
- `POST /api/v1/tasks` - Create task
- `GET /api/v1/tasks/:id` - Get task
- `PUT /api/v1/tasks/:id` - Update task
- `DELETE /api/v1/tasks/:id` - Delete task
- `POST /api/v1/tasks/:id/toggle` - Toggle completion
- `GET /api/v1/categories` - List categories
- `POST /api/v1/categories` - Create category
- `GET /api/v1/categories/:id` - Get category
- `PUT /api/v1/categories/:id` - Update category
- `DELETE /api/v1/categories/:id` - Delete category

### Health
- `GET /health` - Service health check

## Key Components
- `internal/api/router.go` - Route setup and handler wiring
- `internal/api/middleware/auth.go` - JWT validation middleware
- `internal/repository/task_repository.go` - Task DB operations
- `pkg/auth/jwt.go` - JWT token generation/validation

## Environment Variables
- `DATABASE_URL` - PostgreSQL connection string (default: postgres://postgres:postgres@localhost:5432/todofast?sslmode=disable)
- `JWT_SECRET` - JWT signing secret (default: dev-secret-change-in-production)
- `PORT` - Server port (default: 8080)
- `GIN_MODE` - Gin mode: debug/release

## Build & Test
- Build: `go build ./...`
- Test: `go test ./...`
- Run: `go run ./cmd/server`
- Lint: `golangci-lint run`

## Change Log
### 2026-03-19
- Initialized project memory
