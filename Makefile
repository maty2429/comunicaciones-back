include .env
export

GOOSE=go run github.com/pressly/goose/v3/cmd/goose@latest
SQLC=go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest

.PHONY: migrate-up migrate-down migrate-status generate run build test test-cover

migrate-up:
	$(GOOSE) -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	$(GOOSE) -dir migrations postgres "$(DATABASE_URL)" down

migrate-status:
	$(GOOSE) -dir migrations postgres "$(DATABASE_URL)" status

generate:
	$(SQLC) generate

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -count=1

test-cover:
	go test ./... -count=1 -cover
