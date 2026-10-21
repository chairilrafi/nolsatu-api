.PHONY: run build tidy sqlc migrate-up migrate-down migrate-status vet test fmt seed import-content verify

ifneq (,$(wildcard ./.env))
include .env
export
endif

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

tidy:
	go mod tidy

fmt:
	gofmt -w cmd internal

vet:
	go vet ./...

test:
	go test ./...

sqlc:
	sqlc generate

migrate-up:
	goose -dir db/migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir db/migrations postgres "$(DATABASE_URL)" down

migrate-status:
	goose -dir db/migrations postgres "$(DATABASE_URL)" status

seed:
	go run ./cmd/contentseed -dir "$(CONTENT_DIR)" -seed-users

import-content:
	go run ./cmd/contentseed -dir "$(CONTENT_DIR)"

verify: sqlc vet test build fmt
