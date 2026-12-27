.PHONY: help dev run build test clean swagger deps docker-build docker-run install setup migrate-up migrate-down logs

# Settings
APP_NAME=evolution-go
MAIN_PATH=cmd/evolution-go/main.go
BUILD_DIR=build
GO=go
VERSION=$(shell grep -om1 "v[0-9].*" CHANGELOG.md)
LDFLAGS=-ldflags "-X main.version=$(VERSION)"
GOFLAGS=-v

# Output colors
GREEN=\033[0;32m
YELLOW=\033[0;33m
RED=\033[0;31m
NC=\033[0m # No Color

##@ Help

help: ## Display this help message
	@echo "$(GREEN)Evolution GO - Makefile$(NC)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make $(YELLOW)<target>$(NC)\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2 } /^##@/ { printf "\n$(YELLOW)%s$(NC)\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

dev: ## Run the application in development mode
	@echo "$(GREEN)🚀 Running Evolution GO in development mode...$(NC)"
	$(GO) run $(LDFLAGS) $(MAIN_PATH) -dev

run: ## Run the application in production mode
	@echo "$(GREEN)🚀 Running Evolution GO...$(NC)"
	$(GO) run $(MAIN_PATH)

watch: ## Run the application with hot reload (requires air)
	@if command -v air > /dev/null; then \
		echo "$(GREEN)🔥 Running with hot reload...$(NC)"; \
		air; \
	else \
		echo "$(RED)❌ Air is not installed. Install it with: go install github.com/cosmtrek/air@latest$(NC)"; \
		exit 1; \
	fi

##@ Build

build: ## Compile the application
	@echo "$(GREEN)🔨 Compiling $(APP_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "$(GREEN)✅ Build complete: $(BUILD_DIR)/$(APP_NAME)$(NC)"

build-linux: ## Compile for Linux
	@echo "$(GREEN)🔨 Compiling for Linux...$(NC)"
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 $(MAIN_PATH)
	@echo "$(GREEN)✅ Linux build complete$(NC)"

build-windows: ## Compile for Windows
	@echo "$(GREEN)🔨 Compiling for Windows...$(NC)"
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe $(MAIN_PATH)
	@echo "$(GREEN)✅ Windows build complete$(NC)"

build-all: build build-linux build-windows ## Compile for all platforms
	@echo "$(GREEN)✅ All builds complete$(NC)"

install: build ## Compile and install to GOPATH
	@echo "$(GREEN)📦 Installing $(APP_NAME)...$(NC)"
	$(GO) install $(MAIN_PATH)
	@echo "$(GREEN)✅ Successfully installed$(NC)"

##@ Tests

test: ## Run all tests
	@echo "$(GREEN)🧪 Running tests...$(NC)"
	$(GO) test -v ./...

test-coverage: ## Run tests with coverage
	@echo "$(GREEN)🧪 Running tests with coverage...$(NC)"
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✅ Coverage report generated: coverage.html$(NC)"

test-race: ## Run tests with race detection
	@echo "$(GREEN)🧪 Running tests with the race detector...$(NC)"
	$(GO) test -race -v ./...

bench: ## Run benchmarks
	@echo "$(GREEN)⚡ Running benchmarks...$(NC)"
	$(GO) test -bench=. -benchmem ./...

##@ Dependencies

deps: ## Install dependencies
	@echo "$(GREEN)📦 Installing dependencies...$(NC)"
	$(GO) mod download
	$(GO) mod verify
	@echo "$(GREEN)✅ Dependencies installed$(NC)"

deps-update: ## Update dependencies
	@echo "$(GREEN)📦 Updating dependencies...$(NC)"
	$(GO) get -u ./...
	$(GO) mod tidy
	@echo "$(GREEN)✅ Dependencies updated$(NC)"

deps-clean: ## Clean unused dependencies
	@echo "$(GREEN)🧹 Cleaning dependencies...$(NC)"
	$(GO) mod tidy
	@echo "$(GREEN)✅ Dependencies cleaned$(NC)"

deps-reset: ## Clear the cache and reinstall dependencies (force use of local code)
	@echo "$(GREEN)🔄 Resetting dependencies and cache...$(NC)"
	@echo "$(YELLOW)Clearing cache and modules...$(NC)"
	$(GO) clean -cache -modcache -i -r
	@echo "$(YELLOW)Downloading modules...$(NC)"
	$(GO) mod download
	@echo "$(YELLOW)Tidying modules...$(NC)"
	$(GO) mod tidy
	@echo "$(GREEN)✅ Dependencies reset and updated$(NC)"

##@ Documentation

swagger: ## Generate Swagger documentation
	@echo "$(GREEN)📚 Generating Swagger documentation...$(NC)"
	@if command -v swag > /dev/null; then \
		swag init -g $(MAIN_PATH) -o ./docs; \
		echo "$(GREEN)✅ Swagger generated successfully$(NC)"; \
	else \
		echo "$(RED)❌ Swag is not installed. Install it with: go install github.com/swaggo/swag/cmd/swag@latest$(NC)"; \
		exit 1; \
	fi

docs: ## Open the local documentation
	@echo "$(GREEN)📖 Opening documentation...$(NC)"
	@if [ -f "docs/wiki/README.md" ]; then \
		echo "Documentation available at: docs/wiki/README.md"; \
	else \
		echo "$(RED)❌ Documentation not found$(NC)"; \
	fi

##@ Database

migrate-up: ## Run database migrations
	@echo "$(GREEN)🗃️  Running migrations...$(NC)"
	@if [ -d "migrations" ]; then \
		$(GO) run $(MAIN_PATH) migrate up; \
	else \
		echo "$(YELLOW)⚠️  Migrations directory not found$(NC)"; \
	fi

migrate-down: ## Roll back database migrations
	@echo "$(YELLOW)⚠️  Rolling back migrations...$(NC)"
	@if [ -d "migrations" ]; then \
		$(GO) run $(MAIN_PATH) migrate down; \
	else \
		echo "$(YELLOW)⚠️  Migrations directory not found$(NC)"; \
	fi

##@ Docker

docker-build: ## Build the Docker image
	@echo "$(GREEN)🐳 Building Docker image...$(NC)"
	docker build --build-arg VERSION=$(VERSION) -t $(APP_NAME):latest .
	@echo "$(GREEN)✅ Docker image built$(NC)"

docker-run: ## Run the Docker container
	@echo "$(GREEN)🐳 Starting container...$(NC)"
	docker run -p 4000:4000 --env-file .env $(APP_NAME):latest

docker-compose-up: ## Start all services with docker-compose
	@echo "$(GREEN)🐳 Starting services with docker-compose...$(NC)"
	docker-compose up -d

docker-compose-down: ## Stop all docker-compose services
	@echo "$(YELLOW)🐳 Stopping services...$(NC)"
	docker-compose down

docker-compose-logs: ## Display docker-compose logs
	docker-compose logs -f

##@ Linting and Formatting

fmt: ## Format the code
	@echo "$(GREEN)✨ Formatting code...$(NC)"
	$(GO) fmt ./...
	@echo "$(GREEN)✅ Code formatted$(NC)"

lint: ## Run the linter (requires golangci-lint)
	@echo "$(GREEN)🔍 Running linter...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run ./...; \
		echo "$(GREEN)✅ Lint complete$(NC)"; \
	else \
		echo "$(RED)❌ golangci-lint is not installed. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest$(NC)"; \
		exit 1; \
	fi

vet: ## Run go vet
	@echo "$(GREEN)🔍 Running go vet...$(NC)"
	$(GO) vet ./...
	@echo "$(GREEN)✅ Vet complete$(NC)"

check: fmt vet lint test ## Run all checks

##@ Cleanup

clean: ## Remove build files
	@echo "$(YELLOW)🧹 Removing build files...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "$(GREEN)✅ Cleanup complete$(NC)"

clean-all: clean ## Remove build files and cache
	@echo "$(YELLOW)🧹 Full cleanup (including cache)...$(NC)"
	$(GO) clean -cache -testcache -modcache
	@echo "$(GREEN)✅ Cleanup complete$(NC)"

##@ Utilities

setup: deps swagger ## Set up the complete development environment
	@echo "$(GREEN)🎉 Setup complete!$(NC)"
	@echo ""
	@echo "To get started, run:"
	@echo "  $(YELLOW)make dev$(NC)"
	@echo ""
	@echo "Other useful commands:"
	@echo "  $(YELLOW)make help$(NC)       - View all commands"
	@echo "  $(YELLOW)make test$(NC)       - Run tests"
	@echo "  $(YELLOW)make build$(NC)      - Compile the application"

logs: ## Display application logs (if running)
	@echo "$(GREEN)📋 Displaying logs...$(NC)"
	@if [ -f "logs/app.log" ]; then \
		tail -f logs/app.log; \
	else \
		echo "$(YELLOW)⚠️  Log file not found$(NC)"; \
	fi

version: ## Display Go and dependency versions
	@echo "$(GREEN)📌 Versions:$(NC)"
	@$(GO) version
	@echo ""
	@echo "$(GREEN)Main dependencies:$(NC)"
	@$(GO) list -m all | grep -E '(whatsmeow|postgres|minio)'

status: ## Check application status
	@echo "$(GREEN)🔍 Checking status...$(NC)"
	@curl -s http://localhost:4000/health || echo "$(RED)❌ Application is not running$(NC)"

##@ Advanced Development

profile-cpu: ## Capture CPU profile (requires running application)
	@echo "$(GREEN)📊 Capturing CPU profile...$(NC)"
	curl http://localhost:4000/debug/pprof/profile?seconds=30 > cpu.prof
	$(GO) tool pprof -http=:8080 cpu.prof

profile-mem: ## Capture memory profile (requires running application)
	@echo "$(GREEN)📊 Capturing memory profile...$(NC)"
	curl http://localhost:4000/debug/pprof/heap > mem.prof
	$(GO) tool pprof -http=:8080 mem.prof

generate: ## Run go generate
	@echo "$(GREEN)⚙️  Running go generate...$(NC)"
	$(GO) generate ./...

mod-graph: ## Display dependency graph
	@echo "$(GREEN)📊 Dependency graph:$(NC)"
	$(GO) mod graph
