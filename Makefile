.PHONY: build run ingest lint tidy

build:
	go build -o bin/api .
	go build -o bin/ingest ./cmd/ingest

run:
	go run .

ingest:
	go run ./cmd/ingest $(ARGS)

lint:
	gofmt -l .
	go vet ./...

tidy:
	go mod tidy
