# Makeworkflow

**Makeworkflow** is a robust, high-performance Task and Project Management REST API built with Go. It features a clean, layered architecture, JWT-based authentication, and seamless PostgreSQL integration, designed for scalability, testability, and maintainability.

## Architecture & Design

Makeworkflow follows a strict **Layered Architecture** to ensure separation of concerns:
`HTTP Handlers` ➔ `Services (Business Logic)` ➔ `Repositories (Data Access)` ➔ `Database`

**Key Design Decisions:**
* **Dependency Injection:** Explicit constructor injection in `main.go`. No heavy DI frameworks required.
* **Interface-Driven:** Repositories are defined as interfaces, making unit testing and mocking trivial.
* **Compiler-Enforced Privacy:** All application code resides in the `internal/` directory, preventing external modules from importing internal logic.
* **Chi Router:** A lightweight, idiomatic, and `net/http` compatible router with clean route grouping.
* **Graceful Shutdown:** Drains in-flight requests before exiting to ensure zero-downtime deployments.
* **pgx via `database/sql`:** Combines the raw performance of `pgx` with the familiar standard library API.

## Tech Stack

* **Language:** Go 1.22+
* **Router:** [go-chi/chi](https://github.com/go-chi/chi)
* **Database:** PostgreSQL 16 (via `jackc/pgx`)
* **Authentication:** JWT (`golang-jwt/jwt`) & Bcrypt
* **Containerization:** Docker & Docker Compose

## Project Structure

```text
.
├── cmd/api/main.go           # Application entrypoint & DI wiring
├── internal/
│   ├── config/               # Environment & configuration loading
│   ├── handlers/             # HTTP request/response handling
│   ├── middleware/           # Auth, Logging, CORS
│   ├── models/               # Domain structs (User, Project, Task)
│   ├── repositories/         # Database access layer (Interfaces & SQL)
│   ├── routes/               # Chi router setup & route definitions
│   └── services/             # Core business logic
├── migrations/               # PostgreSQL schema initialization
├── docker-compose.yml        # Local development environment
├── Dockerfile                # Multi-stage production build
└── .env.example              # Environment variables template
```

## Quick Start

### Prerequisites
* [Go 1.22+](https://go.dev/dl/)
* [Docker & Docker Compose](https://docs.docker.com/get-docker/)

### 1. Clone the Repository
```bash
git clone https://github.com/34codezak/makeworkflow.git
cd makeworkflow
```

### 2. Configure Environment Variables
Copy the example environment file and adjust it if necessary:
```bash
cp .env.example .env
```
*(The default `.env` uses `postgres://taskflow:taskflow@localhost:5432/taskflow?sslmode=disable`)*

### 3. Run with Docker Compose
This will spin up the PostgreSQL database, run the initial migrations automatically via the `docker-entrypoint-initdb.d` volume, and start the API server.
```bash
docker compose up -d
```

The API will be available at `http://localhost:8080`.
Check the health endpoint:
```bash
curl http://localhost:8080/health
```

## API Endpoints

### Authentication (Public)
| Method | Path | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Register a new user |
| `POST` | `/api/v1/auth/login` | Login and receive a JWT |

### Projects (Protected)
| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/api/v1/projects` | List all projects |
| `POST` | `/api/v1/projects` | Create a new project |
| `GET` | `/api/v1/projects/:id` | Get a specific project |
| `DELETE` | `/api/v1/projects/:id` | Delete a project (cascades to tasks) |

### Tasks (Protected)
| Method |                  Path |                                 Description |
| :--- |                        :--- |                                  :--- |
| `GET` |                   `/api/v1/projects/:project_id/tasks` |        List tasks in a specific project |
| `POST` |                  `/api/v1/tasks` |                             Create a new task |
| `GET` |                   `/api/v1/tasks/:id` |                         Get a specific task |
| `PATCH` |                  `/api/v1/tasks/:id/status` |                 Update task status (`pending`, `in_progress`, `done`) |

| `DELETE` |                `/api/v1/tasks/:id` |                         Delete a task |

*Note: Protected routes require an `Authorization: Bearer <token>` header.*

## Local Development

If you prefer to run the API locally without Docker (assuming you have a local PostgreSQL instance running):

```bash
# Install dependencies
go mod tidy

# Run database migrations manually
psql -U your_user -d your_db -f migrations/001_init.sql

# Start the server
go run cmd/api/main.go
```

## Extending the API

Adding a new resource (e.g., `comments`) is straightforward and requires touching only a few places:
1. **Models:** Define the struct in `internal/models/comment.go`.
2. **Repositories:** Create the interface and SQL implementation in `internal/repositories/comment_repository.go`.
3. **Services:** Add business logic in `internal/services/comment_service.go`.
4. **Handlers:** Handle HTTP parsing/responses in `internal/handlers/comment_handler.go`.
5. **Routes:** Register the new routes in `internal/routes/routes.go`.
6. **Wiring:** Inject the new dependencies in `cmd/api/main.go`.

## 🐳 Production Deployment

Build the optimized, multi-stage Docker image:
```bash
docker build -t makeworkflow:latest .
```

Run the container:
```bash
docker run -d -p 8080:8080 --env-file .env makeworkflow:latest
```