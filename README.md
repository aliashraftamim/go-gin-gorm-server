# Go Gin GORM Server

A small REST API server in Go, built with the Gin web framework and GORM on PostgreSQL. It is structured in clean layers — handler → service → repository — with one module per resource, so it reads as a compact reference for how a Go backend can be organized.

## Features

- **Layered modules** — `user` and `post` modules, each split into DTO, handler, service, and repository files.
- **User sign-up** — request validation (name, valid email, password of at least 6 characters), duplicate-email check, and bcrypt password hashing before storage.
- **List users** — fetch all registered users.
- **Create post** — validated post creation (title + body).
- **Generic query builder** — a reusable, type-safe `QueryBuilder[T]` utility supporting search (`ILIKE` across fields), filtering, sorting, pagination with metadata, and field selection.
- **Auto-migration** — GORM `AutoMigrate` creates/updates the `users` and `posts` tables on startup.
- **Soft deletes & status** — models carry `DeletedAt`; users have an `active` / `inactive` / `banned` status with a database check constraint.
- **Live reload in development** — an Air configuration (`.air.toml`) is included.

## Tech stack

| Area | Choice |
| --- | --- |
| Language | Go 1.25 |
| Web framework | Gin |
| ORM | GORM |
| Database | PostgreSQL |
| Password hashing | bcrypt (`golang.org/x/crypto`) |
| Configuration | godotenv (`.env`) |
| Live reload | Air |

## API endpoints

All routes are grouped under `/api/v1`.

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/v1/users/sign-up` | Register a new user |
| `GET` | `/api/v1/users/get-all-users` | List all users |
| `POST` | `/api/v1/posts/create` | Create a post |

Example sign-up request:

```bash
curl -X POST http://localhost:8080/api/v1/users/sign-up \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali","email":"ali@example.com","password":"secret123","profileImage":"https://example.com/avatar.png"}'
```

Responses follow a consistent shape: `{ "success": true, "message": "...", "data": ... }`.

## Getting started

### Prerequisites

- Go 1.25 or newer
- A running PostgreSQL database

### Setup

```bash
git clone https://github.com/aliashraftamim/go-gin-gorm-server.git
cd go-gin-gorm-server
go mod download
```

Create a `.env` file in the project root with your database settings:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-password
DB_NAME=your-database
```

### Run

```bash
go run ./cmd/server
```

The server starts on `http://localhost:8080` and auto-migrates the tables.

For live reload during development (requires [Air](https://github.com/air-verse/air)):

```bash
air
```

## Project structure

```text
.
├── cmd/
│   └── server/
│       └── main.go            # entry point: env, DB, wiring, router
├── internal/
│   ├── configs/
│   │   └── database.go        # PostgreSQL connection via GORM
│   ├── middlewares/
│   │   └── auth.go            # placeholder for auth middleware
│   ├── models/
│   │   ├── user.model.go      # User model + status enum
│   │   └── post.model.go      # Post model
│   ├── modules/
│   │   ├── user/              # dto · handler · service · repo
│   │   └── post/              # dto · handler · service · repo
│   ├── routes/
│   │   └── routes.go          # /api/v1 route registration
│   └── utils/
│       └── QueryBuilder.go    # generic search/filter/sort/paginate helper
├── .air.toml                  # Air live-reload config
├── go.mod
└── go.sum
```

## Author

Ali Ashraf — backend-heavy full-stack engineer.

Portfolio: [aliashraftamim.com](https://aliashraftamim.com)
