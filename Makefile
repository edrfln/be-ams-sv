-include .env
export

.PHONY: up down migrate run test

up:
	docker compose up -d --wait

down:
	docker compose down

migrate:
	go run ./cmd/migrate

run:
	go run ./cmd/api

test:
	go test ./...
