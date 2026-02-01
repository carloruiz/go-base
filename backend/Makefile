.PHONY: generate run build lint fmt setup-hooks setup migration test clean-test-db

generate:
	go run github.com/ogen-go/ogen/cmd/ogen@latest --target internal/gen --package gen api/openapi.yaml
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate -f db/sqlc.yaml

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server
	go build -o bin/admin-cli ./cmd/admin-cli

lint:
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@latest run ./...
	go run ./tools/txlint/cmd/txlint ./...

fmt:
	@files=$$(gofmt -l .); \
	if [ -n "$$files" ]; then \
		echo "Formatting files:"; \
		echo "$$files"; \
		gofmt -w .; \
		exit 1; \
	fi

setup: setup-hooks install cockroachdb setup-db
	@if ! grep -q 'go env GOPATH' ~/.bash_profile 2>/dev/null; then \
		echo 'export PATH=$$PATH:$$(go env GOPATH)/bin' >> ~/.bash_profile; \
		echo "Added GOPATH/bin to ~/.bash_profile - run 'source ~/.bash_profile' to apply"; \
	fi
	go install ./cmd/admin-cli
	git config core.hooksPath .githooks

setup-db:
	# Real local DB
	cockroach sql --insecure --host=localhost:26258 -e "CREATE USER IF NOT EXISTS webserver;"
	cockroach sql --insecure --host=localhost:26258 -e "ALTER USER webserver CREATEDB VIEWACTIVITY;"
	cockroach sql --insecure --host=localhost:26258 --user=webserver -e "CREATE DATABASE IF NOT EXISTS compliance_db;"
	cockroach sql --insecure --host=localhost:26258 --user=webserver -e "CREATE DATABASE IF NOT EXISTS compliance_db;"
	cockroach sql --insecure --host=localhost:26258 -e "GRANT ALL ON DATABASE compliance_db TO webserver;"
	# Testing local DB
	cockroach sql --insecure --host=localhost:26258 -e "CREATE USER IF NOT EXISTS test_webserver;"
	cockroach sql --insecure --host=localhost:26258 -e "ALTER USER test_webserver CREATEDB VIEWACTIVITY;"
	cockroach sql --insecure --host=localhost:26258 --user=test_webserver -e "CREATE DATABASE IF NOT EXISTS test_compliance_db;"
	cockroach sql --insecure --host=localhost:26258 -e "GRANT ALL ON DATABASE test_compliance_db TO test_webserver;"

install:
	brew install --cask orbstack
	brew install cockroachdb/tap/cockroach@25.4

cockroachdb:
	cockroach start-single-node --insecure --store=.cockroach-data --advertise-addr='localhost' --sql-addr='localhost:26258' --http-addr='localhost:26260' --background

localsql:
	cockroach sql --insecure --host=localhost:26258

migration:
	@if [ -z "$(name)" ]; then echo "Usage: make migration name=<migration_name>"; exit 1; fi
	@ts=$$(date +%Y%m%d%H%M%S); \
	touch "db/migrations/$${ts}_$(name).up.sql" "db/migrations/$${ts}_$(name).down.sql"; \
	echo "Created db/migrations/$${ts}_$(name).up.sql"; \
	echo "Created db/migrations/$${ts}_$(name).down.sql"

clean-test-db:
	cockroach sql --insecure --host=localhost:26258 -e "DROP DATABASE IF EXISTS test_compliance_db;"
	cockroach sql --insecure --host=localhost:26258 --user=test_webserver -e "CREATE DATABASE test_compliance_db;"

migrate-test-db:
	go run ./cmd/migrate-test

test: clean-test-db migrate-test-db
	go test ./...
