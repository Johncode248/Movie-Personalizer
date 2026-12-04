.PHONY: build run worker migrate ingest lint tidy

build:
	go build -o bin/api .
	go build -o bin/worker ./cmd/worker
	go build -o bin/ingest ./cmd/ingest
	go build -o bin/migrate ./cmd/migrate

run:
	go run .

worker:
	go run ./cmd/worker

migrate:
	go run ./cmd/migrate

ingest:
	go run ./cmd/ingest $(ARGS)

lint:
	gofmt -l .
	go vet ./...

tidy:
	go mod tidy
