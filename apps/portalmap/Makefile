GO ?= go
BUILD_DIR ?= /tmp/portalmap-build
BINARY_NAME ?= portalmap

.PHONY: test test-race build smoke-help release-check

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

build:
	mkdir -p "$(BUILD_DIR)"
	CGO_ENABLED=0 $(GO) build -trimpath -o "$(BUILD_DIR)/$(BINARY_NAME)" ./cmd/portalmap

smoke-help:
	$(GO) run ./cmd/portalmap --help

release-check: test test-race build smoke-help
