# ToDo Task Manager API

A production-style Go backend for managing ToDo tasks. The service uses Gin for HTTP routing, Cobra for the command entrypoint, PostgreSQL for persistence, Prometheus for metrics, Swaggo for generated API documentation, and standard Go tooling for tests, profiling, and quality checks.

## Features

- Clean architecture package layout with domain, use case, HTTP adapter, PostgreSQL adapter, config, and observability boundaries.
- REST endpoints for creating, listing, reading, updating, and deleting tasks.
- Standard response envelope for success and error responses.
- PostgreSQL migrations and repository implementation.
- Pagination plus filtering by task status and assignee.
- Swagger UI and generated Swagger/OpenAPI artifacts from handler annotations.
- Prometheus metrics for request count, request latency, and task count.
- Optional pprof endpoints for local profiling.
- Built-in load-test tool and pprof report workflow.
- Docker Compose environment for API and PostgreSQL.
- Local quality gates for formatting, vetting, generated docs, and coverage.

## Architecture

```mermaid
flowchart TD
    Client[API Client] --> Router[Gin Router]
    Router --> Middleware[Middleware]
    Middleware --> Handler[HTTP Handlers]
    Handler --> UseCase[Task Use Cases]
    UseCase --> RepositoryInterface[Repository Interface]
    RepositoryInterface --> PostgresRepository[PostgreSQL Repository]
    PostgresRepository --> Postgres[(PostgreSQL)]
    Router --> Metrics[Prometheus Metrics]
    Router --> Swagger[Swagger UI]
    Router --> Pprof[pprof Optional]
```

## Project Layout

```text
cmd/                         Cobra command setup
docs/                        Generated Swagger docs and Postman assets
internal/adapter/httpapi/     Gin routes, handlers, DTOs, responses
internal/adapter/postgres/    PostgreSQL repository and migration runner
internal/config/              Environment configuration
internal/domain/              Task entity, status, validation, errors
internal/observability/       Prometheus metrics and request IDs
internal/usecase/             Application service and repository contracts
migrations/                   SQL schema migrations
scripts/                      Local helper scripts
tools/loadtest/               Built-in load-test runner
```

## Requirements

- Go 1.26.0
- Docker and Docker Compose
- PostgreSQL for non-Docker local runs
- Graphviz for pprof SVG/PDF exports: `brew install graphviz`

## Configuration

Copy `.env.example` when you want a local environment file:

```sh
cp .env.example .env
```

| Variable | Default | Purpose |
| --- | --- | --- |
| `HTTP_PORT` | `8080` | API port |
| `APP_ENV` | `development` | Runtime environment label |
| `POSTGRES_PASSWORD` | `todo` | Local Compose PostgreSQL password |
| `DATABASE_DSN` | `postgres://todo:todo@localhost:5432/todo?sslmode=disable` | PostgreSQL connection string |
| `AUTO_MIGRATE` | `false` | Run SQL migrations during startup |
| `ENABLE_PPROF` | `false` | Enable `/debug/pprof/*` diagnostic endpoints |

Keep `ENABLE_PPROF=false` outside local profiling sessions.

## Developer Commands

List all available commands:

```sh
make help
```

Common checks:

```sh
make fmt
make test
make check
```

`make check` verifies formatting, `go vet`, generated Swagger docs, and at least 90% coverage for `internal/...` packages.

## Run Locally

Start PostgreSQL first, then run the API:

```sh
go mod download
AUTO_MIGRATE=true ENABLE_PPROF=true go run . serve
```

Health check:

```sh
curl http://localhost:8080/healthz
```

## Run With Docker Compose

Build and start the stack:

```sh
docker compose up --build
```

The API is available at `http://localhost:8080`.

After code or dependency changes, rebuild the API image instead of only restarting the existing container:

```sh
make docker-rebuild
```

`docker compose restart` only restarts the already-built container, so new routes or code changes do not appear until the image is rebuilt.

Stop the stack and remove the local database volume:

```sh
make docker-down
```

Enable pprof only when you need profiling:

```sh
ENABLE_PPROF=true docker compose up --build -d
```

## API Documentation

Swagger docs are generated from Go handler annotations:

```sh
make docs
```

Generated artifacts:

- `docs/docs.go`
- `docs/swagger.json`
- `docs/swagger.yaml`

When the API is running, Swagger UI is available at:

```text
http://localhost:8080/swagger/index.html
```

To render the generated Swagger file without starting the API:

```sh
make docs-serve
```

Then open:

```text
http://localhost:8081
```

## Postman

Postman assets live in `docs/postman/`:

- `todo-api.postman_collection.json`
- `todo-api.local.postman_environment.json`

Import both files into Postman, select the `ToDo API Local` environment, and run the `Tasks Happy Path` folder in order. The collection includes variables, pre-request scripts, response-envelope checks, happy-path requests, validation examples, and metrics checks.

## Response Format

Success responses:

```json
{
  "success": true,
  "data": {},
  "error": null,
  "meta": {}
}
```

Error responses:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "invalid_task",
    "message": "invalid task"
  },
  "meta": null
}
```

## API Examples

Create a task:

```sh
curl -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write README","description":"Document the service","assignee":"emad"}'
```

List tasks:

```sh
curl 'http://localhost:8080/tasks?page=1&page_size=20&status=pending'
```

Get a task:

```sh
curl http://localhost:8080/tasks/{id}
```

Update a task:

```sh
curl -X PATCH http://localhost:8080/tasks/{id} \
  -H 'Content-Type: application/json' \
  -d '{"status":"completed"}'
```

Delete a task:

```sh
curl -X DELETE http://localhost:8080/tasks/{id}
```

Metrics:

```sh
curl http://localhost:8080/metrics
```

## Observability And Profiling

Prometheus metrics are exposed at:

```text
GET /metrics
```

Local pprof endpoints are exposed only when `ENABLE_PPROF=true`:

- `GET /debug/pprof/`
- `GET /debug/pprof/profile?seconds=15`
- `GET /debug/pprof/heap`
- `GET /debug/pprof/goroutine`

Run the built-in load scenario against a running API:

```sh
make load-test
```

Useful overrides:

```sh
make load-test LOAD_BASE_URL=http://localhost:8080 LOAD_DURATION=60s LOAD_CONCURRENCY=16
```

Capture CPU and heap pprof reports while the load scenario is running:

```sh
make pprof-report
```

Generated runtime reports are ignored by git and written under:

- `reports/loadtest/summary.json`
- `reports/pprof/cpu.pprof`
- `reports/pprof/cpu-top.txt`
- `reports/pprof/heap.pprof`
- `reports/pprof/heap-top.txt`

Render profiles in the browser:

```sh
make pprof-cpu-web
make pprof-heap-web
```

Export static SVG and PDF reports:

```sh
make pprof-export
```

## Quality Gates

Run all checks:

```sh
make check
```

Run only tests:

```sh
make test
```

Run the coverage gate:

```sh
make coverage
```

Install pre-commit hooks:

```sh
pre-commit install
```

The pre-commit configuration checks formatting, `go vet`, and coverage.