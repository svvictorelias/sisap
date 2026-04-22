.PHONY: help up down logs ps clean test lint fmt backend-test backend-lint frontend-test frontend-lint frontend-build

help: ## Show this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nTargets:\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

up: ## Start the full stack (db, migrate, backend, frontend).
	docker compose up -d --build
	@echo "Backend:   http://localhost:8080"
	@echo "Frontend:  http://localhost:8081 (prod nginx) / http://localhost:5173 (dev Vite)"

down: ## Stop and remove containers.
	docker compose down

logs: ## Tail logs from all services.
	docker compose logs -f --tail=100

ps: ## List running services.
	docker compose ps

clean: ## Stop stack and remove volumes (destructive).
	docker compose down -v

test: backend-test frontend-test ## Run all tests.

lint: backend-lint frontend-lint ## Run all linters.

fmt: ## Format Go and frontend code.
	cd backend && gofmt -w .
	cd frontend && pnpm format

backend-test:
	cd backend && go test ./... -race -cover

backend-lint:
	cd backend && gofmt -l . && go vet ./...

frontend-test:
	cd frontend && pnpm test -- --run

frontend-lint:
	cd frontend && pnpm lint && pnpm typecheck

frontend-build:
	cd frontend && pnpm build
