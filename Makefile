.PHONY: build test lint install clean

build:
	go build -o bin/hostaway-pp-cli ./cmd/hostaway-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/hostaway-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/hostaway-pp-mcp ./cmd/hostaway-pp-mcp

install-mcp:
	go install ./cmd/hostaway-pp-mcp

build-all: build build-mcp
