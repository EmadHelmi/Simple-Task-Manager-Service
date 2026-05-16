.PHONY: docs docs-serve fmt test coverage check docker-up docker-rebuild docker-down

docs:
	go run github.com/swaggo/swag/cmd/swag init --parseInternal --output docs

docs-serve: docs
	docker run --rm -p 8081:8080 -e SWAGGER_JSON=/docs/swagger.yaml -v "$$(pwd)/docs:/docs:ro" swaggerapi/swagger-ui

fmt:
	gofmt -w .

test:
	go test ./...

coverage:
	go test -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out
	./scripts/check-coverage.sh coverage.out 90

check:
	test -z "$$(gofmt -l .)"
	go vet ./...
	$(MAKE) docs
	$(MAKE) coverage

docker-up:
	docker compose up --build

docker-rebuild:
	docker compose up --build -d api

docker-down:
	docker compose down -v
