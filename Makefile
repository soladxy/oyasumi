.PHONY: build run gen tidy test up down

up:
	docker compose up -d --build

down:
	docker compose down

build:
	go build -o bin/oyasumi ./cmd/server

run:
	DB_HOST=127.0.0.1 go run ./cmd/server

gen:
	DB_HOST=127.0.0.1 go run ./cmd/gormgen

tidy:
	go mod tidy

test:
	go test ./...
