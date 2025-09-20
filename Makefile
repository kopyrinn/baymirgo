.PHONY: build run test clean docker-up docker-down migrate-up migrate-down migrate-create

# Build the application
build:
	go build -o bin/server cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Start Docker services
docker-up:
	docker-compose up -d

# Stop Docker services
docker-down:
	docker-compose down

# Database commands
.PHONY: db-up db-down db-reset db-migrate-up db-migrate-down db-migrate-create
db-up:
	docker-compose up -d postgres mongodb

db-down:
	docker-compose down

db-reset: db-down db-up

# Migration commands
db-migrate-up:
	@echo "Running database migrations..."
	@for file in migrations/*.up.sql; do \
		echo "Applying $$file..."; \
		cat "$$file" | docker-compose exec -T postgres psql -U postgres -d baimir; \
	done
	@echo "All migrations applied successfully!"

db-migrate-down:
	@echo "Rolling back database migrations..."
	@for file in $$(ls migrations/*.down.sql | sort -r); do \
		echo "Rolling back $$file..."; \
		cat "$$file" | docker-compose exec -T postgres psql -U postgres -d baimir; \
	done
	@echo "All migrations rolled back!"

db-migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

# Database utilities
.PHONY: db-psql db-mongo db-status
db-psql:
	docker-compose exec postgres psql -U postgres -d baimir

db-mongo:
	docker-compose exec mongodb mongosh --username admin --password admin123

db-status:
	@echo "=== Database Status ==="
	@echo "PostgreSQL:"
	@docker-compose exec postgres pg_isready -U postgres || echo "PostgreSQL not ready"
	@echo "MongoDB:"
	@docker-compose exec mongodb mongosh --username admin --password admin123 --eval "db.adminCommand('ping')" --quiet || echo "MongoDB not ready"

# Install dependencies
deps:
	go mod tidy
	go mod download

# Run migrations up
migrate-up:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/baimir?sslmode=disable" up

# Run migrations down
migrate-down:
	migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/baimir?sslmode=disable" down

# Create new migration
migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Generate swagger docs
swagger:
	swag init -g cmd/server/main.go -o docs/swagger

# Development setup
dev-setup: deps docker-up
	@echo "Waiting for databases to be ready..."
	@sleep 5
	make migrate-up
	@echo "Development environment is ready!"

# Help
help:
	@echo "Available commands:"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-up     - Start Docker services"
	@echo "  docker-down   - Stop Docker services"
	@echo "  deps          - Install dependencies"
	@echo "  migrate-up    - Run database migrations"
	@echo "  migrate-down  - Rollback database migrations"
	@echo "  migrate-create- Create new migration"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code"
	@echo "  swagger       - Generate swagger docs"
	@echo "  dev-setup     - Setup development environment"
	@echo "  help          - Show this help"
