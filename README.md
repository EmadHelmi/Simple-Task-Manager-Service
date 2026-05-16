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

## Tests And Quality Gates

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

## Optional Performance Work

A future benchmark pass can add a load-test scenario and `pprof` report for list/create/update traffic and summarize the results here.
