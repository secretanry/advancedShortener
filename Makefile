.PHONY: test test-unit test-integration test-coverage test-race test-benchmark clean build run

test: test-unit test-integration

test-unit:
	@echo "Running unit tests..."
	go test -v -race -short ./...

test-integration:
	@echo "Running integration tests..."
	go test -v -race ./integration_tests/...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race:
	@echo "Running tests with race detection..."
	go test -v -race ./...

test-benchmark:
	@echo "Running benchmarks..."
	go test -v -bench=. -benchmem ./...

build:
	@echo "Building application..."
	go build -o url-shortener .

run:
	@echo "Running application..."
	./url-shortener

clean:
	@echo "Cleaning up..."
	rm -f url-shortener
	rm -f coverage.out coverage.html
	go clean

docker-build:
	@echo "Building Docker image..."
	docker build -t url-shortener .

docker-run:
	@echo "Running Docker container..."
	docker-compose up -d

docker-stop:
	@echo "Stopping Docker containers..."
	docker-compose down

dev-setup:
	@echo "Setting up development environment..."
	go mod download
	go mod tidy

lint:
	@echo "Running linter..."
	golangci-lint run

fmt:
	@echo "Formatting code..."
	go fmt ./...

help:
	@echo "Available targets:"
	@echo "  test              - Run all tests"
	@echo "  test-unit         - Run unit tests only"
	@echo "  test-integration  - Run integration tests only"
	@echo "  test-coverage     - Run tests with coverage report"
	@echo "  test-race         - Run tests with race detection"
	@echo "  test-benchmark    - Run benchmarks"
	@echo "  build             - Build the application"
	@echo "  run               - Run the application"
	@echo "  clean             - Clean build artifacts"
	@echo "  docker-build      - Build Docker image"
	@echo "  docker-run        - Run Docker containers"
	@echo "  docker-stop       - Stop Docker containers"
	@echo "  dev-setup         - Setup development environment"
	@echo "  lint              - Run linter"
	@echo "  fmt               - Format code"
	@echo "  help              - Show this help"