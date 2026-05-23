ifneq (,$(wildcard ./.env))
    include .env
    export
endif

.PHONY: up down sqlc migrate-up migrate-down build run

up:
	docker compose up -d --build

down:
	docker compose down

sqlc:
	sqlc generate

migrate-up:
	migrate -path db/migration -database "$(DB_SOURCE)" -verbose up

migrate-down:
	migrate -path db/migration -database "$(DB_SOURCE)" -verbose down

build:
	go build -o bin/api ./cmd/api/main.go

run: sqlc build
	./bin/api