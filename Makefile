.PHONY: run build test tidy up down

run:
	go run ./cmd/api

build:
	CGO_ENABLED=0 go build -o bin/api ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

up:
	docker compose up -d --build

down:
	docker compose down
