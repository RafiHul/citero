.PHONY: run build test migrate-up migrate-down migrate-status migrate-reset seed

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server
	go build -o bin/migrate ./cmd/migrate
	go build -o bin/seed ./cmd/seed

test:
	go test -v ./...

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

migrate-reset:
	go run ./cmd/migrate reset

seed:
	go run ./cmd/seed
