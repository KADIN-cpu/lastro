.PHONY: help up down seed logs dev-db api web test test-api test-web lint setup

help: ## Lista os comandos
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[1m%-10s\033[0m %s\n", $$1, $$2}'

setup: ## Instala dependências e gera go.sum / package-lock.json
	cd backend && go mod tidy
	cd frontend && npm install

up: ## Sobe banco, API e web com Docker (http://localhost:3000)
	docker compose up -d --build

seed: ## Popula o banco com dados de demonstração
	docker compose run --rm --entrypoint /app/seed api

down: ## Derruba os containers
	docker compose down

logs: ## Acompanha os logs da API
	docker compose logs -f api

dev-db: ## Sobe só o Postgres para desenvolvimento local
	docker compose up -d db

api: ## Roda a API local (precisa do dev-db)
	cd backend && go run ./cmd/api

web: ## Roda o frontend com hot reload (http://localhost:5173)
	cd frontend && npm run dev

test: test-api test-web ## Roda todos os testes

test-api:
	cd backend && go test -race ./...

test-web:
	cd frontend && npm test

lint: ## Lint e checagem de tipos
	cd backend && go vet ./...
	cd frontend && npm run lint && npm run typecheck
