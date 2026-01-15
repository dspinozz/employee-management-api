.PHONY: help build run test clean docker-build docker-run docker-stop migrate

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the application
	go build -o bin/api ./cmd/api

run: ## Run the application
	go run ./cmd/api/main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean: ## Clean build artifacts
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f *.db *.sqlite *.sqlite3

docker-build: ## Build Docker image
	docker build -t employee-management-api:latest .

docker-run: ## Run with docker-compose
	docker-compose up -d

docker-stop: ## Stop docker-compose
	docker-compose down

docker-logs: ## View docker logs
	docker-compose logs -f api

migrate: ## Run database migrations (if needed)
	@echo "Migrations run automatically on startup"

lint: ## Run linter
	golangci-lint run ./...

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

deps: ## Download dependencies
	go mod download
	go mod tidy

