SHELL := /bin/bash

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/investinsight?sslmode=disable

.PHONY: dev backend frontend test lint migrate-up migrate-down

dev:
	docker compose --env-file backend/.env up -d postgres
	@trap 'kill 0' EXIT INT TERM; \
	(cd backend && go run github.com/air-verse/air@latest) & \
	(cd frontend && npm run dev) & \
	wait

backend:
	cd backend && go run github.com/air-verse/air@latest

frontend:
	cd frontend && npm run dev

test:
	cd backend && go test ./...
	cd frontend && npm run test

lint:
	cd backend && golangci-lint run
	cd frontend && npm run lint

migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-path backend/migrations -database "$(DATABASE_URL)" up

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
		-path backend/migrations -database "$(DATABASE_URL)" down 1
