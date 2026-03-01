# Go-Blog API

A RESTful blogging platform API built with Go, featuring JWT authentication, role-based access control, full-text search, and AI-powered SEO metadata generation.

## Tech Stack

- **Language:** Go 1.23
- **Framework:** Gin
- **Database:** PostgreSQL 16
- **Auth:** JWT (access + refresh tokens)
- **Migrations:** golang-migrate
- **AI:** OpenAI GPT-4o Mini (SEO generation)
- **Logging:** zerolog

## Prerequisites

- [Go 1.23+](https://go.dev/dl/)
- [PostgreSQL 16+](https://www.postgresql.org/download/) (or Docker)
- [Docker & Docker Compose](https://docs.docker.com/get-docker/) (optional)
- (Optional) [OpenAI API key](https://platform.openai.com/api-keys) for SEO generation

## Getting Started

### 1. Clone the repository

```bash
git clone <repository-url>
cd go-blog
```

### 2. Configure environment variables

```bash
cp .env.example .env
```

Edit `.env` and update values as needed:

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | API server port |
| `GIN_MODE` | `debug` | Gin mode (`debug`, `release`, `test`) |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `bloguser` | Database user |
| `DB_PASSWORD` | `blogpass` | Database password |
| `DB_NAME` | `goblog` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode |
| `DB_MAX_CONNS` | `25` | Max connection pool size |
| `DB_MIN_CONNS` | `5` | Min connection pool size |
| `JWT_SECRET` | — | JWT signing secret (change in production) |
| `JWT_EXPIRY_HOURS` | `24` | Access token lifetime |
| `JWT_REFRESH_EXPIRY_HOURS` | `168` | Refresh token lifetime (7 days) |
| `OPENAI_API_KEY` | — | OpenAI key for SEO generation (optional) |
| `LOG_LEVEL` | `debug` | Log level (`debug`, `info`, `warn`, `error`) |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000` | Allowed CORS origins (comma-separated) |

### 3. Run the application

#### Option A — Docker Compose (recommended)

```bash
make docker-up
```

This starts both PostgreSQL and the API. The server will be available at `http://localhost:8080`.

```bash
# View logs
make docker-logs

# Stop services
make docker-down
```

#### Option B — Local development

Make sure PostgreSQL is running with the credentials from your `.env`, then:

```bash
go mod tidy
make run
```

Or without Make:

```bash
go run ./cmd/api
```

#### Option C — Build and run binary

```bash
make build
./tmp/server
```

Database migrations run automatically on startup.

## Default Admin Account

A seed migration creates an admin user:

| Field | Value |
|---|---|
| Email | `admin@goblog.com` |
| Username | `admin` |
| Password | `admin123` |

Change this immediately in production.

## Makefile Commands

| Command | Description |
|---|---|
| `make run` | Run the app with `go run` |
| `make build` | Build binary to `tmp/server` |
| `make test` | Run tests |
| `make tidy` | Clean up `go.mod` |
| `make docker-up` | Start services with Docker Compose |
| `make docker-down` | Stop Docker services |
| `make docker-logs` | Tail API container logs |
| `make migrate-up` | Apply all pending migrations |
| `make migrate-down` | Rollback one migration |
| `make migrate-create` | Create a new migration file |

## API Endpoints

Base URL: `http://localhost:8080/api/v1`

### Health

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/health` | No | Health check |

### Authentication

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| POST | `/auth/register` | No | Register a new user |
| POST | `/auth/login` | No | Login and receive tokens |
| POST | `/auth/refresh` | No | Refresh access token |
| POST | `/auth/forgot-password` | No | Request password reset |
| POST | `/auth/reset-password` | No | Reset password with token |

### Users

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/users/me` | User | Get own profile |
| PUT | `/users/me` | User | Update own profile |
| GET | `/users` | Admin | List all users |
| GET | `/users/:id` | Admin | Get user by ID |
| PUT | `/users/:id/role` | Admin | Change user role |
| PUT | `/users/:id/deactivate` | Admin | Deactivate user |
| PUT | `/users/:id/activate` | Admin | Activate user |

### Categories

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/categories` | No | List all categories |
| GET | `/categories/:id` | No | Get category by ID |
| POST | `/categories` | Admin | Create category |
| PUT | `/categories/:id` | Admin | Update category |
| DELETE | `/categories/:id` | Admin | Delete category |

### Posts

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/posts` | No | List published posts (paginated) |
| GET | `/posts/:id` | No | Get post by ID |
| GET | `/posts/slug/:slug` | No | Get post by slug |
| POST | `/posts` | Author/Admin | Create post |
| PUT | `/posts/:id` | Author/Admin | Update post |
| DELETE | `/posts/:id` | Author/Admin | Delete post |
| PUT | `/posts/:id/publish` | Author/Admin | Publish a draft |
| PUT | `/posts/:id/archive` | Author/Admin | Archive a post |
| GET | `/posts/my/posts` | Author/Admin | List own posts |

Query parameters: `category_id`, `page`, `page_size`

### Comments

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/comments/post/:postId` | No | List post comments (paginated) |
| POST | `/comments` | User | Create comment |
| PUT | `/comments/:id` | Owner/Admin | Update comment |
| DELETE | `/comments/:id` | Owner/Admin | Delete comment |
| PUT | `/comments/:id/hide` | Admin | Hide comment |
| PUT | `/comments/:id/unhide` | Admin | Unhide comment |

### Search

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/search?q=query` | No | Full-text search posts |

Query parameters: `q`, `category_id`, `author_id`, `date_from`, `date_to`, `page`, `page_size`

### SEO Metadata

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/seo/:postId` | User | Get SEO metadata |
| POST | `/seo/:postId/generate` | Author/Admin | Generate SEO via AI |
| PUT | `/seo/:postId` | Author/Admin | Update SEO metadata |

## Authentication

Include the JWT token in the `Authorization` header:

```
Authorization: Bearer <access_token>
```

**Token lifetimes:** access token — 24 hours, refresh token — 7 days.

## User Roles

| Role | Permissions |
|---|---|
| `admin` | Full access to all resources |
| `author` | Create/edit/delete own posts and comments |
| `reader` | View posts and create comments |

## Project Structure

```
go-blog/
├── cmd/api/              # Application entry point
├── internal/
│   ├── apperror/         # Error types and responses
│   ├── config/           # Configuration loading
│   ├── database/         # PostgreSQL connection
│   ├── dto/              # Request/response data transfer objects
│   ├── handler/          # HTTP handlers
│   ├── middleware/        # Auth, CORS, rate limiting, logging
│   ├── model/            # Database models
│   ├── repository/       # Data access layer
│   ├── router/           # Route definitions
│   └── service/          # Business logic
├── migrations/           # SQL migration files
├── .env.example          # Environment variable template
├── Dockerfile            # Multi-stage Docker build
├── docker-compose.yml    # PostgreSQL + API services
├── Makefile              # Build and run commands
└── go.mod                # Go module dependencies
```

## Rate Limiting

All endpoints are rate-limited to **100 requests per minute** per IP address.
