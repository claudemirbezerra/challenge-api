.PHONY: deps/up deps/down deps/clean run/api run/worker build/api build/worker test clean migrate/up migrate/down

# Docker Compose commands
deps/up:
	docker compose up -d
	@echo "Waiting for services to be ready..."
	@timeout=30; \
	while [ $$timeout -gt 0 ]; do \
		if docker exec challenge-api-postgres pg_isready -U postgres > /dev/null 2>&1; then \
			echo "PostgreSQL is ready!"; \
			break; \
		fi; \
		echo "Waiting for PostgreSQL... ($$timeout seconds remaining)"; \
		sleep 2; \
		timeout=$$((timeout - 2)); \
	done; \
	if [ $$timeout -le 0 ]; then \
		echo "Timeout waiting for PostgreSQL"; \
		exit 1; \
	fi
	@make migrate/up

deps/down:
	docker compose down

deps/clean:
	docker compose down -v
	rm -rf postgres_data

# Run commands
run/api:
	go run cmd/api/main.go

run/worker:
	go run cmd/worker/main.go

# Build commands
build/api:
	go build -o bin/api cmd/api/main.go

build/worker:
	go build -o bin/worker cmd/worker/main.go

# Test
test:
	go test ./...

# Clean
clean:
	rm -rf bin/

# Get the directory where Makefile is located
MAKEFILE_DIR := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))

# Database migrations
migrate/up:
	@echo "Creating database tables..."
	@if [ ! -f "$(MAKEFILE_DIR)migrations/001_create_users_table.sql" ]; then \
		echo "Error: Migration file not found at $(MAKEFILE_DIR)migrations/001_create_users_table.sql"; \
		exit 1; \
	fi
	@docker exec -i challenge-api-postgres psql -U postgres -d challenge_api < $(MAKEFILE_DIR)migrations/001_create_users_table.sql
	@if [ $$? -eq 0 ]; then \
		echo "✓ Migration applied successfully!"; \
		docker exec challenge-api-postgres psql -U postgres -d challenge_api -c "\dt"; \
	else \
		echo "✗ Error: Migration failed. Check if the database is running and accessible."; \
		exit 1; \
	fi

migrate/down:
	@echo "Dropping database tables..."
	@if [ ! -f "$(MAKEFILE_DIR)migrations/001_drop_users_table.sql" ]; then \
		echo "Error: Migration file not found at $(MAKEFILE_DIR)migrations/001_drop_users_table.sql"; \
		exit 1; \
	fi
	@docker exec -i challenge-api-postgres psql -U postgres -d challenge_api < $(MAKEFILE_DIR)migrations/001_drop_users_table.sql
	@if [ $$? -eq 0 ]; then \
		echo "✓ Migration reverted successfully!"; \
	else \
		echo "✗ Error: Migration failed. Check if the database is running and accessible."; \
		exit 1; \
	fi

# Install dependencies
deps:
	go mod download
	go mod tidy
