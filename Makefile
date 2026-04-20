.PHONY: build build-cli build-server build-demo test check clean tidy

CGO_ENABLED ?= 0
BIN_DIR ?= bin

build: build-cli build-server build-demo

build-cli:
	CGO_ENABLED=$(CGO_ENABLED) go build -o $(BIN_DIR)/tus-cli ./cmd/tus-cli

build-server:
	CGO_ENABLED=$(CGO_ENABLED) go build -o $(BIN_DIR)/tus-server ./cmd/tus-server

build-demo:
	CGO_ENABLED=$(CGO_ENABLED) go build -o $(BIN_DIR)/tus-demo ./cmd/tus-demo

test:
	CGO_ENABLED=$(CGO_ENABLED) go test ./...

check:
	gofmt -w cmd internal
	CGO_ENABLED=$(CGO_ENABLED) go test ./...
	$(MAKE) build

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR)
