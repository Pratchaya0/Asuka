.PHONY: help infra-up infra-down services-up services-down clean

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

infra-up: ## Start infrastructure services (PostgreSQL, Redis, MinIO, NATS)
	@echo "Starting infrastructure services..."
	cd infrastructure/docker-compose && docker-compose up -d
	@echo "Infrastructure is up!"
	@echo "PostgreSQL: localhost:5432"
	@echo "Redis: localhost:6379"
	@echo "MinIO Console: http://localhost:9001 (minioadmin/minioadmin)"
	@echo "NATS: localhost:4222"

infra-down: ## Stop infrastructure services
	@echo "Stopping infrastructure services..."
	cd infrastructure/docker-compose && docker-compose down
	@echo "Infrastructure is down!"

infra-logs: ## Show infrastructure logs
	cd infrastructure/docker-compose && docker-compose logs -f

clean: ## Stop all services and clean up
	@echo "Cleaning up..."
	cd infrastructure/docker-compose && docker-compose down -v
	@echo "Cleanup complete!"

build-go: ## Build all Go services
	@echo "Building Go services..."
	cd services/api-gateway && go build -o bin/api-gateway .
	cd services/auth-service && go build -o bin/auth-service .
	cd services/upload-service && go build -o bin/upload-service .
	cd services/analytics-service && go build -o bin/analytics-service .

build-rust: ## Build all Rust services
	@echo "Building Rust services..."
	cd services/video-service && cargo build --release
	cd services/transcoding-worker && cargo build --release

build-all: build-go build-rust ## Build all services

run-api-gateway: ## Run API Gateway
	@echo "Starting API Gateway..."
	cd services/api-gateway && go run main.go

run-auth: ## Run Auth Service
	@echo "Starting Auth Service..."
	cd services/auth-service && go run main.go

run-video: ## Run Video Service
	@echo "Starting Video Service..."
	cd services/video-service && cargo run

run-upload: ## Run Upload Service
	@echo "Starting Upload Service..."
	cd services/upload-service && go run main.go

run-analytics: ## Run Analytics Service
	@echo "Starting Analytics Service..."
	cd services/analytics-service && go run main.go

run-frontend: ## Run Frontend
	@echo "Starting Frontend..."
	cd frontend && npm run dev

install-go-deps: ## Install Go dependencies
	@echo "Installing Go dependencies..."
	cd services/api-gateway && go mod download
	cd services/auth-service && go mod download
	cd services/upload-service && go mod download
	cd services/analytics-service && go mod download

install-rust-deps: ## Install Rust dependencies
	@echo "Installing Rust dependencies..."
	cd services/video-service && cargo fetch
	cd services/transcoding-worker && cargo fetch

install-frontend-deps: ## Install Frontend dependencies
	@echo "Installing Frontend dependencies..."
	cd frontend && npm install

install-all: install-go-deps install-rust-deps install-frontend-deps ## Install all dependencies

test-go: ## Run Go tests
	@echo "Running Go tests..."
	cd services/api-gateway && go test ./...
	cd services/auth-service && go test ./...
	cd services/upload-service && go test ./...
	cd services/analytics-service && go test ./...

test-rust: ## Run Rust tests
	@echo "Running Rust tests..."
	cd services/video-service && cargo test
	cd services/transcoding-worker && cargo test

test-all: test-go test-rust ## Run all tests

setup: ## Initial setup (install dependencies, setup infrastructure)
	@echo "Setting up the project..."
	@make install-all
	@make infra-up
	@echo "Setup complete! Run 'make run-*' to start services."

lint-go: ## Lint Go code
	@echo "Linting Go code..."
	golangci-lint run ./services/...

lint-rust: ## Lint Rust code
	@echo "Linting Rust code..."
	cd services/video-service && cargo clippy
	cd services/transcoding-worker && cargo clippy

lint-all: lint-go lint-rust ## Lint all code

format-go: ## Format Go code
	@echo "Formatting Go code..."
	gofmt -s -w ./services/

format-rust: ## Format Rust code
	@echo "Formatting Rust code..."
	cd services/video-service && cargo fmt
	cd services/transcoding-worker && cargo fmt

format-all: format-go format-rust ## Format all code
