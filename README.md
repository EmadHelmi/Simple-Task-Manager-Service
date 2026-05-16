# ToDo Task Manager API

Backend service for managing ToDo tasks. It is written in Go with Gin, follows clean architecture boundaries, persists data in PostgreSQL, exposes Prometheus metrics, and ships with Docker Compose for local deployment.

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
```

## Requirements

- Go 1.26.0
- Docker and Docker Compose
- PostgreSQL for non-Docker local runs

## Configuration

Copy `.env.example` values into your environment as needed:

| Variable | Default | Purpose |
| --- | --- | --- |
| `HTTP_PORT` | `8080` | API port |
| `APP_ENV` | `development` | Runtime environment |
| `DATABASE_DSN` | `postgres://todo:todo@localhost:5432/todo?sslmode=disable` | PostgreSQL connection string |
| `AUTO_MIGRATE` | `false` | Run SQL migrations during startup |

## Run Locally

```sh
go mod download
AUTO_MIGRATE=true go run . serve
```

## Deploy With Docker Compose

```sh
docker compose up --build
```

The API will be available at `http://localhost:8080`.

After code or dependency changes, rebuild the API image instead of only restarting the existing container:

```sh
make docker-rebuild
```

`docker compose restart` only restarts the already-built container, so new routes such as Swagger UI will not appear until the image is rebuilt.

## API Documentation

OpenAPI documentation lives in `docs/openapi.yaml`.
Generated Swagger documentation is built from handler annotations:

```sh
make docs
```

When the API is running, Swagger UI is available at `http://localhost:8080/swagger/index.html`.

To render the generated Swagger file without starting the API, run:

```sh
make docs-serve
```

This starts the official Swagger UI container at `http://localhost:8081` and serves `docs/swagger.yaml`.

Postman assets live in `docs/postman/`:

- `todo-api.postman_collection.json`
- `todo-api.local.postman_environment.json`

Import both files into Postman, select the `ToDo API Local` environment, and run the `Tasks Happy Path` folder in order.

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

## Curl Examples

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

pprof index:

```sh
curl http://localhost:8080/debug/pprof/
```

## Load Testing And pprof

The API exposes standard Go pprof endpoints under `/debug/pprof/`. These endpoints are useful during local development and benchmark runs:

- `GET /debug/pprof/`
- `GET /debug/pprof/profile?seconds=15`
- `GET /debug/pprof/heap`
- `GET /debug/pprof/goroutine`

Run the built-in load scenario against a running API:

```sh
make load-test
```

The scenario is implemented in `tools/loadtest`. It repeatedly creates, lists, gets, completes, and deletes tasks with configurable concurrency and duration. The summary is written to `reports/loadtest/summary.json`.

Useful overrides:

```sh
make load-test LOAD_BASE_URL=http://localhost:8080 LOAD_DURATION=60s LOAD_CONCURRENCY=16
```

Capture a CPU and heap pprof report while the load scenario is running:

```sh
make pprof-report
```

This writes:

- `reports/loadtest/summary.json`
- `reports/pprof/cpu.pprof`
- `reports/pprof/cpu-top.txt`
- `reports/pprof/heap.pprof`
- `reports/pprof/heap-top.txt`

Example report workflow:

```sh
docker compose up --build -d
make pprof-report LOAD_DURATION=30s LOAD_CONCURRENCY=8 PPROF_SECONDS=15
```

The text reports show the hottest functions by CPU and heap usage. For interactive browser analysis, run:

```sh
make pprof-cpu-web
make pprof-heap-web
```

By default, CPU opens on `http://localhost:8082` and heap opens on `http://localhost:8083`. You can override the ports:

```sh
make pprof-cpu-web PPROF_CPU_PORT=9092
make pprof-heap-web PPROF_HEAP_PORT=9093
```

Export static SVG and PDF reports:

```sh
make pprof-export
```

Or generate one format at a time:

```sh
make pprof-cpu-svg
make pprof-heap-svg
make pprof-cpu-pdf
make pprof-heap-pdf
```

These commands write `cpu.svg`, `heap.svg`, `cpu.pdf`, and `heap.pdf` under `reports/pprof/`. SVG/PDF exports require Graphviz, which can be installed with `brew install graphviz`.

## Tests And Quality Gates

List all developer commands:

```sh
make help
```

```sh
make test
make coverage
make check
```

The coverage gate requires at least 90% coverage for application packages under `internal/...`. Pre-commit hooks can be installed with:

```sh
pre-commit install
```

The local pre-commit configuration checks formatting, `go vet`, and coverage.