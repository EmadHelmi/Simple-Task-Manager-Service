.PHONY: fmt test coverage check docker-up docker-down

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
	$(MAKE) coverage

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
