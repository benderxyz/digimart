.PHONY: build run test clean docker-build docker-run docker-stop lint fmt help

# Variables
APP_NAME := digimart
BUILD_DIR := bin
MAIN_FILE := cmd/api/main.go
DOCKER_IMAGE := $(APP_NAME):latest

# Build binary
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_FILE)
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

# Run application
run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(APP_NAME)

# Run tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "Test coverage:"
	go tool cover -func=coverage.out

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out
	@echo "Clean complete"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built: $(DOCKER_IMAGE)"

# Run Docker container
docker-run:
	@echo "Running Docker container..."
	docker-compose up -d
	@echo "Container started"

# Stop Docker container
docker-stop:
	@echo "Stopping Docker container..."
	docker-compose down
	@echo "Container stopped"

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run ./...

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .

# Show help
help:
	@echo "Available commands:"
	@echo "  make build        - Build binary"
	@echo "  make run          - Run application"
	@echo "  make test         - Run tests with coverage"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker container"
	@echo "  make docker-stop  - Stop Docker container"
	@echo "  make lint         - Run linter"
	@echo "  make fmt          - Format code"
