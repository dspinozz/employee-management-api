.PHONY: build run test clean docker-build docker-up docker-down

# Build the application
build:
	go build -o bin/api ./cmd/api

# Run the application
run:
	go run ./cmd/api

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f *.db *.sqlite *.sqlite3

# Docker commands
docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Run with Docker Compose
docker-run: docker-build docker-up

# Database migrations (if needed)
migrate:
	go run ./cmd/api migrate
