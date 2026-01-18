.PHONY: generate run build lint fmt setup-hooks setup bin/admin-cli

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
	@if ! grep -q 'go env GOPATH' ~/.bash_profile 2>/dev/null; then \
		echo 'export PATH=$$PATH:$$(go env GOPATH)/bin' >> ~/.bash_profile; \
		echo "Added GOPATH/bin to ~/.bash_profile - run 'source ~/.bash_profile' to apply"; \
	fi
	go install ./cmd/admin-cli

bin/admin-cli:
	go install ./cmd/admin-cli
