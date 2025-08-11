.PHONY: run dev tidy migrate-up migrate-down seed test

ENV ?= .env

tidy:
	go mod tidy

dev:
	@echo ">> starting db"
	docker compose up -d db
	@echo ">> waiting db to be healthy..."
	sleep 3
	@echo ">> running app"
	go run ./cmd/api

run:
	go run ./cmd/api

# usa a lib migrate do app (sem instalar CLI)
migrate-up:
	go run ./cmd/api --migrate=up

migrate-down:
	go run ./cmd/api --migrate=down

seed:
	psql "host=$${DB_HOST} port=$${DB_PORT} dbname=$${DB_NAME} user=$${DB_USER} password=$${DB_PASS} sslmode=$${DB_SSLMODE}" -f sql/seed_users.sql

test:
	go test ./...
