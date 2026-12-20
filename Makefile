-include .env
export

.PHONY: up down migrate run test

up:
	docker compose up -d --wait

down:
	docker compose down

migrate:
	go run . migrate

run:
	go run . server

test:
	go test ./...
