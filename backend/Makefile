.PHONY: generate run build lint fmt setup-hooks setup

generate:
	go run github.com/ogen-go/ogen/cmd/ogen@latest --target internal/gen --package gen api/openapi.yaml

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server
	go build -o bin/admin-cli ./cmd/admin-cli

lint:
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@latest run ./...

fmt:
	@files=$$(gofmt -l .); \
	if [ -n "$$files" ]; then \
		echo "Formatting files:"; \
		echo "$$files"; \
		gofmt -w .; \
		exit 1; \
	fi

setup-hooks:
	git config core.hooksPath .githooks

setup: setup-hooks
	go install ./cmd/admin-cli
