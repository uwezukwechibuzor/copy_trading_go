# Copy Trading Bot Makefile

.PHONY: help build run test clean docker-build docker-run docker-stop install-frontend

# Default target
help:
	@echo "Available targets:"
	@echo "  build              - Build the Go application"
	@echo "  run                - Run the application locally"
	@echo "  test               - Run tests"
	@echo "  clean              - Clean build artifacts"
	@echo "  docker-build       - Build Docker images"
	@echo "  docker-run         - Run with Docker Compose"
	@echo "  docker-stop        - Stop Docker containers"
	@echo "  install-frontend   - Install frontend dependencies"
	@echo "  dev                - Start development environment"
	@echo "  prod               - Start production environment"

# Build the Go application
build:
	@echo "Building Go application..."
	go build -o bin/copy-trading-bot cmd/main.go

# Run the application locally
run: build
	@echo "Starting application..."
	./bin/copy-trading-bot

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf frontend/build/
	rm -rf frontend/node_modules/

# Build Docker images
docker-build:
	@echo "Building Docker images..."
	docker-compose build

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop Docker containers
docker-stop:
	@echo "Stopping Docker containers..."
	docker-compose down

# Install frontend dependencies
install-frontend:
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

# Development environment
dev: install-frontend
	@echo "Starting development environment..."
	docker-compose up postgres redis -d
	@echo "Database services started. Run 'make run' in another terminal to start the backend."

# Production environment
prod: docker-build docker-run
	@echo "Production environment started!"

# Database migration (if needed)
migrate:
	@echo "Running database migrations..."
	# Add migration commands here if needed

# Format code
fmt:
	@echo "Formatting Go code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting Go code..."
	golangci-lint run

# Security scan
security:
	@echo "Running security scan..."
	gosec ./...

# Generate API documentation
docs:
	@echo "Generating API documentation..."
	swag init -g cmd/main.go

# Full clean and rebuild
rebuild: clean docker-build
	@echo "Full rebuild completed!"

# Show logs
logs:
	@echo "Showing application logs..."
	docker-compose logs -f

# Show status
status:
	@echo "Checking service status..."
	docker-compose ps
