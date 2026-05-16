LOAD_BASE_URL ?= http://localhost:8080
LOAD_DURATION ?= 30s
LOAD_CONCURRENCY ?= 8
LOAD_TIMEOUT ?= 5s
PPROF_SECONDS ?= 15
REPORT_DIR ?= reports/pprof
PPROF_CPU_PORT ?= 8082
PPROF_HEAP_PORT ?= 8083

STYLE_BOLD := \033[1m
STYLE_CYAN := \033[36m
STYLE_RESET := \033[0m

.DEFAULT_GOAL := help

.PHONY: help docs docs-serve fmt test coverage check load-test pprof-report pprof-cpu-web pprof-heap-web pprof-cpu-svg pprof-heap-svg pprof-cpu-pdf pprof-heap-pdf pprof-export docker-up docker-rebuild docker-down

help:
	@printf "$(STYLE_BOLD)ToDo Task Manager - developer commands$(STYLE_RESET)\n\n"
	@printf "$(STYLE_BOLD)Usage$(STYLE_RESET)\n"
	@printf "  make $(STYLE_CYAN)<target>$(STYLE_RESET) [VARIABLE=value]\n\n"
	@printf "$(STYLE_BOLD)Documentation$(STYLE_RESET)\n"
	@printf "  $(STYLE_CYAN)docs$(STYLE_RESET)             Generate Swagger/OpenAPI files from Go annotations.\n"
	@printf "                   Writes docs/docs.go, docs/swagger.json, and docs/swagger.yaml.\n"
	@printf "  $(STYLE_CYAN)docs-serve$(STYLE_RESET)       Serve generated Swagger docs in the official Swagger UI container.\n"
	@printf "                   Opens docs/swagger.yaml at http://localhost:8081 without starting the API.\n\n"
	@printf "$(STYLE_BOLD)Quality$(STYLE_RESET)\n"
	@printf "  $(STYLE_CYAN)fmt$(STYLE_RESET)              Format all Go files with gofmt.\n"
	@printf "                   Rewrites Go source files in place.\n"
	@printf "  $(STYLE_CYAN)test$(STYLE_RESET)             Run the full Go test suite.\n"
	@printf "                   Executes go test ./... across app, command, docs, and tool packages.\n"
	@printf "  $(STYLE_CYAN)coverage$(STYLE_RESET)         Run tests with coverage enforcement.\n"
	@printf "                   Creates coverage.out and fails if internal package coverage is below 90%%.\n"
	@printf "  $(STYLE_CYAN)check$(STYLE_RESET)            Run the complete local quality gate.\n"
	@printf "                   Verifies formatting, go vet, generated docs, and coverage threshold.\n\n"
	@printf "$(STYLE_BOLD)Load Testing And pprof$(STYLE_RESET)\n"
	@printf "  $(STYLE_CYAN)load-test$(STYLE_RESET)        Run the built-in task API load scenario.\n"
	@printf "                   Writes reports/loadtest/summary.json. Override LOAD_DURATION or LOAD_CONCURRENCY.\n"
	@printf "  $(STYLE_CYAN)pprof-report$(STYLE_RESET)     Capture CPU and heap pprof reports while load test runs.\n"
	@printf "                   Writes .pprof files and top text summaries under $(REPORT_DIR).\n"
	@printf "  $(STYLE_CYAN)pprof-cpu-web$(STYLE_RESET)    Render the CPU profile in the browser with go tool pprof.\n"
	@printf "                   Serves $(REPORT_DIR)/cpu.pprof at http://localhost:$(PPROF_CPU_PORT).\n"
	@printf "  $(STYLE_CYAN)pprof-heap-web$(STYLE_RESET)   Render the heap profile in the browser with go tool pprof.\n"
	@printf "                   Serves $(REPORT_DIR)/heap.pprof at http://localhost:$(PPROF_HEAP_PORT).\n"
	@printf "  $(STYLE_CYAN)pprof-cpu-svg$(STYLE_RESET)    Export the CPU profile as SVG.\n"
	@printf "                   Writes $(REPORT_DIR)/cpu.svg. Requires Graphviz dot.\n"
	@printf "  $(STYLE_CYAN)pprof-heap-svg$(STYLE_RESET)   Export the heap profile as SVG.\n"
	@printf "                   Writes $(REPORT_DIR)/heap.svg. Requires Graphviz dot.\n"
	@printf "  $(STYLE_CYAN)pprof-cpu-pdf$(STYLE_RESET)    Export the CPU profile as PDF.\n"
	@printf "                   Writes $(REPORT_DIR)/cpu.pdf. Requires Graphviz dot.\n"
	@printf "  $(STYLE_CYAN)pprof-heap-pdf$(STYLE_RESET)   Export the heap profile as PDF.\n"
	@printf "                   Writes $(REPORT_DIR)/heap.pdf. Requires Graphviz dot.\n"
	@printf "  $(STYLE_CYAN)pprof-export$(STYLE_RESET)     Export all CPU and heap SVG/PDF reports.\n"
	@printf "                   Runs pprof-cpu-svg, pprof-heap-svg, pprof-cpu-pdf, and pprof-heap-pdf.\n\n"
	@printf "$(STYLE_BOLD)Docker$(STYLE_RESET)\n"
	@printf "  $(STYLE_CYAN)docker-up$(STYLE_RESET)        Build and start the full Docker Compose stack.\n"
	@printf "                   Starts API and PostgreSQL services in the foreground.\n"
	@printf "  $(STYLE_CYAN)docker-rebuild$(STYLE_RESET)   Rebuild and recreate only the API container.\n"
	@printf "                   Use after code or dependency changes; docker compose restart is not enough.\n"
	@printf "  $(STYLE_CYAN)docker-down$(STYLE_RESET)      Stop Compose services and remove volumes.\n"
	@printf "                   Deletes the local PostgreSQL volume for a clean environment.\n\n"
	@printf "$(STYLE_BOLD)Common Variables$(STYLE_RESET)\n"
	@printf "  LOAD_BASE_URL=%s\n" "$(LOAD_BASE_URL)"
	@printf "  LOAD_DURATION=%s\n" "$(LOAD_DURATION)"
	@printf "  LOAD_CONCURRENCY=%s\n" "$(LOAD_CONCURRENCY)"
	@printf "  PPROF_SECONDS=%s\n" "$(PPROF_SECONDS)"
	@printf "  REPORT_DIR=%s\n" "$(REPORT_DIR)"
	@printf "\n"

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

load-test:
	mkdir -p reports/loadtest
	go run ./tools/loadtest \
		-base-url "$(LOAD_BASE_URL)" \
		-duration "$(LOAD_DURATION)" \
		-concurrency "$(LOAD_CONCURRENCY)" \
		-timeout "$(LOAD_TIMEOUT)" \
		-output reports/loadtest/summary.json

pprof-report:
	set -e; \
	mkdir -p "$(REPORT_DIR)" reports/loadtest; \
	go run ./tools/loadtest \
		-base-url "$(LOAD_BASE_URL)" \
		-duration "$(LOAD_DURATION)" \
		-concurrency "$(LOAD_CONCURRENCY)" \
		-timeout "$(LOAD_TIMEOUT)" \
		-output reports/loadtest/summary.json & \
	load_pid=$$!; \
	sleep 2; \
	curl -fsS "$(LOAD_BASE_URL)/debug/pprof/profile?seconds=$(PPROF_SECONDS)" -o "$(REPORT_DIR)/cpu.pprof"; \
	wait $$load_pid; \
	go tool pprof -top "$(REPORT_DIR)/cpu.pprof" | tee "$(REPORT_DIR)/cpu-top.txt"; \
	curl -fsS "$(LOAD_BASE_URL)/debug/pprof/heap" -o "$(REPORT_DIR)/heap.pprof"; \
	go tool pprof -top "$(REPORT_DIR)/heap.pprof" | tee "$(REPORT_DIR)/heap-top.txt"

pprof-cpu-web:
	go tool pprof -http=:$(PPROF_CPU_PORT) "$(REPORT_DIR)/cpu.pprof"

pprof-heap-web:
	go tool pprof -http=:$(PPROF_HEAP_PORT) -sample_index=inuse_space "$(REPORT_DIR)/heap.pprof"

pprof-cpu-svg:
	go tool pprof -svg "$(REPORT_DIR)/cpu.pprof" > "$(REPORT_DIR)/cpu.svg"

pprof-heap-svg:
	go tool pprof -svg -sample_index=inuse_space "$(REPORT_DIR)/heap.pprof" > "$(REPORT_DIR)/heap.svg"

pprof-cpu-pdf:
	go tool pprof -pdf "$(REPORT_DIR)/cpu.pprof" > "$(REPORT_DIR)/cpu.pdf"

pprof-heap-pdf:
	go tool pprof -pdf -sample_index=inuse_space "$(REPORT_DIR)/heap.pprof" > "$(REPORT_DIR)/heap.pdf"

pprof-export: pprof-cpu-svg pprof-heap-svg pprof-cpu-pdf pprof-heap-pdf

docker-up:
	docker compose up --build

docker-rebuild:
	docker compose up --build -d api

docker-down:
	docker compose down -v
