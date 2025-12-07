SHELL := /bin/bash

.PHONY: dev build test lint migrate down

dev:
	docker compose --env-file .env up --build

build:
	docker compose --env-file .env build

test:
	cd backend && go test ./...
	cd frontend && npm run test -- --run --passWithNoTests

lint:
	cd backend && go vet ./...
	cd frontend && npm run lint

migrate:
	./scripts/migrate-local.sh

down:
	docker compose down -v
