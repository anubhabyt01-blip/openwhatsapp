# Development Guide

A complete guide to developing and contributing to Evolution GO.

## Contents

- [Overview](#overview)
- [Requirements](#requirements)
- [Initial Setup](#initial-setup)
- [Project Structure](#project-structure)
- [Running Locally](#running-locally)
- [Makefile and Commands](#makefile-and-commands)
- [IDE Configuration](#ide-configuration)
- [Code Conventions](#code-conventions)
- [Development Workflow](#development-workflow)
- [Next Steps](#next-steps)

---

## Overview

Evolution GO is a **WhatsApp API gateway** written in Go. It uses:

- **Language**: Go 1.24+
- **Web framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL / SQLite
- **WhatsApp library**: whatsmeow
- **API documentation**: Swagger

---

## Requirements

### Required

- **Go 1.24+** ([Download](https://go.dev/dl/))
- **Git** ([Download](https://git-scm.com/downloads))
- **PostgreSQL 12+** ([Download](https://www.postgresql.org/download/))
  - Or use Docker: `docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=postgres postgres:15-alpine`

### Optional

- **Make** (included on Linux/Mac; on Windows: `choco install make`)
- **Docker** and **Docker Compose** (for container-based development)
- **RabbitMQ** (to test the events system)
- **MinIO** (to test media storage)

### Recommended Tools

- **IDE**: VS Code, GoLand, or Vim/Neovim
- **Postman** or **Insomnia** (to test the API)
- **PostgreSQL client**: pgAdmin, DBeaver, or psql
- **Git GUI**: GitKraken, Sourcetree (optional)

---

## Initial Setup

### 1. Clone the Repository

```bash
# HTTPS
git clone https://git.evoai.app/Evolution/evolution-go.git
cd evolution-go

# Or SSH (if configured)
git clone git@git.evochat.com:Evolution/evolution-go.git
cd evolution-go
```

### 2. Install Go Dependencies

```bash
# Download dependencies
go mod download

# Or use Make
make deps
```

### 3. Configure PostgreSQL

**Option A: Local PostgreSQL**

```bash
# Ubuntu/Debian
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql

# macOS
brew install postgresql@15
brew services start postgresql@15

# Create the databases
sudo -u postgres psql << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF
```

**Option B: PostgreSQL with Docker**

```bash
docker run -d \
  --name postgres \
  -p 5432:5432 \
  -e POSTGRES_PASSWORD=postgres \
  -v postgres_data:/var/lib/postgresql/data \
  postgres:15-alpine

# Create the databases
docker exec -i postgres psql -U postgres << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF
```

### 4. Configure Environment Variables

```bash
# Copy the example file
cp .env.example .env

# Edit the configuration
nano .env
```

**Minimum configuration (.env):**

```env
# Server
SERVER_PORT=4000
CLIENT_NAME=evolution-dev

# API key (generate a secure one)
GLOBAL_API_KEY=dev-key-12345

# PostgreSQL
POSTGRES_AUTH_DB=postgresql://postgres:postgres@localhost:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://postgres:postgres@localhost:5432/evogo_users?sslmode=disable
DATABASE_SAVE_MESSAGES=false

# Logs
WADEBUG=DEBUG
LOGTYPE=console

# Development settings
CONNECT_ON_STARTUP=false
WEBHOOK_FILES=true
OS_NAME=Linux
```

### 5. Verify the Installation

```bash
# Check the Go version
go version
# Expected: go version go1.24.x ...

# Verify dependencies
go mod verify

# Compile (smoke check)
go build ./cmd/evolution-go
```

---

## Project Structure

```
evolution-go/
├── cmd/
│   └── evolution-go/
│       └── main.go              # Application entry point
│
├── pkg/                         # Main packages
│   ├── config/                  # Configuration and environment variables
│   │   ├── config.go
│   │   └── env.go
│   ├── instance/                # Instance management
│   │   ├── handler.go           # HTTP handlers
│   │   ├── service.go           # Business logic
│   │   ├── repository.go        # Database access
│   │   └── model/
│   │       └── instance_model.go
│   ├── whatsmeow/               # WhatsApp client
│   │   ├── whatsmeow.go
│   │   └── events.go
│   ├── message/                 # Messages
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model/
│   ├── sendMessage/             # Message sending
│   │   ├── handler.go
│   │   └── service.go
│   ├── events/                  # Event producers
│   │   ├── webhook/
│   │   ├── rabbitmq/
│   │   ├── nats/
│   │   └── websocket/
│   ├── storage/                 # Media storage
│   │   ├── media_storage.go
│   │   └── minio/
│   └── utils/                   # Utilities
│       ├── logger/
│       └── validator/
│
├── docs/                        # Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── docker/                      # Docker configuration
│   └── examples/
│       ├── docker-compose.yml
│       ├── docker-compose.swarm.yml
│       └── .env.example
├── Dockerfile                   # Docker image
├── Makefile                     # Automation commands
├── go.mod                       # Go dependencies
├── go.sum                       # Dependency checksums
├── .env.example                 # Environment variable example
└── README.md                    # Main documentation
```

### Layered Architecture

Each module follows the **Handler → Service → Repository** pattern:

```
┌─────────────┐
│   Handler   │  ← Receives HTTP requests (Gin)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Service   │  ← Business logic
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Repository  │  ← Database access (GORM)
└─────────────┘
```

---

## Running Locally

### Development Mode (Hot Reload)

```bash
# Run in development mode
make dev

# Or run directly
go run cmd/evolution-go/main.go -dev
```

**Expected output:**

```
[GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
[GIN-debug] GET    /swagger/*any             --> github.com/swaggo/gin-swagger.CustomWrapHandler.func1 (3 handlers)
[GIN-debug] GET    /server/ok                --> main.main.func1 (3 handlers)
[GIN-debug] POST   /instance/create          --> evolution-go/pkg/instance.(*InstanceHandler).Create-fm (4 handlers)
...
[GIN-debug] Listening and serving HTTP on :4000
```

### Build and Run

```bash
# Build locally
make build-local

# Run the binary
./build/evolution-go
```

### With Docker Compose

```bash
# Copy the example
cp docker/examples/docker-compose.yml ./

# Edit GLOBAL_API_KEY
nano docker-compose.yml

# Start
docker-compose up -d

# View logs
docker-compose logs -f evolution-go
```

### Access the Application

- **API base**: http://localhost:4000
- **Health check**: http://localhost:4000/server/ok
- **Swagger UI**: http://localhost:4000/swagger/index.html

---

## Makefile and Commands

### Development Commands

```bash
# Run in development mode (hot reload)
make dev

# Build for production (Linux)
make build

# Build locally (your OS)
make build-local

# Build and run
make run
```

### Quality Commands

```bash
# Install dependencies
make deps

# Update dependencies
make deps-update

# Format code
make fmt

# Lint (fmt + vet)
make lint

# Check everything (deps + lint)
make check
```

### Documentation Commands

```bash
# Generate Swagger documentation
make swagger

# Requires: go install github.com/swaggo/swag/cmd/swag@latest
```

### Docker Commands

```bash
# Build Docker image
make docker-build

# Run container
make docker-run

# Run in development mode
make docker-run-dev

# Remove images
make docker-clean
```

### Utility Commands

```bash
# View logs
make logs

# Clean build artifacts
make clean

# Full setup (dependencies + tools)
make setup

# Quick start
make quick-start
```

---

## IDE Configuration

### Visual Studio Code

#### Recommended Extensions

```json
{
  "recommendations": [
    "golang.go",                    // Go support
    "ms-vscode.makefile-tools",     // Makefile support
    "humao.rest-client",            // REST client
    "42crunch.vscode-openapi",      // Swagger/OpenAPI
    "streetsidesoftware.code-spell-checker"
  ]
}
```

Save as `.vscode/extensions.json`.

#### Settings

```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "package",
  "go.formatTool": "goimports",
  "editor.formatOnSave": true,
  "go.testFlags": ["-v"],
  "go.coverOnSave": false,
  "[go]": {
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    }
  }
}
```

Save as `.vscode/settings.json`.

#### Tasks

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "Run Dev",
      "type": "shell",
      "command": "make dev",
      "group": { "kind": "build", "isDefault": true }
    },
    {
      "label": "Build",
      "type": "shell",
      "command": "make build-local"
    },
    {
      "label": "Lint",
      "type": "shell",
      "command": "make lint"
    }
  ]
}
```

Save as `.vscode/tasks.json`.

#### Launch (Debug)

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Launch Evolution GO",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/evolution-go",
      "args": ["-dev"],
      "env": { "WADEBUG": "DEBUG" },
      "showLog": true
    }
  ]
}
```

Save as `.vscode/launch.json`.

### GoLand / IntelliJ IDEA

#### Run Configuration

1. **Run → Edit Configurations**
2. **Add New Configuration → Go Build**
3. Set:
   - **Name**: Evolution GO Dev
   - **Run kind**: Directory
   - **Directory**: `cmd/evolution-go`
   - **Program arguments**: `-dev`
   - **Environment**: `WADEBUG=DEBUG`
   - **Working directory**: Project root

#### File Watchers (optional)

1. **Settings → Tools → File Watchers**
2. **Add → go fmt**
3. **Add → goimports**

---

## Code Conventions

### Package Structure

```go
// Each module should have:
package instance

// handler.go - HTTP handlers
type InstanceHandler struct {
    service InstanceService
}

func (h *InstanceHandler) Create(c *gin.Context) { }

// service.go - Business logic
type InstanceService interface {
    Create(data CreateInstanceDTO) (*Instance, error)
}

// repository.go - Database access
type InstanceRepository interface {
    Save(instance *Instance) error
    FindByID(id string) (*Instance, error)
}

// model/instance_model.go - Structs
type Instance struct {
    Id   string
    Name string
}
```

### Naming

```go
// Variables: camelCase
var instanceName string

// Constants: PascalCase or UPPER_CASE
const MaxRetries = 5
const DEFAULT_TIMEOUT = 30

// Structs: PascalCase
type InstanceConfig struct { }

// Interfaces: PascalCase with an "er" suffix or a descriptive name
type InstanceRepository interface { }
type MessageSender interface { }

// Methods: PascalCase
func (h *Handler) CreateInstance() { }

// Private functions: camelCase
func parseConfig() { }

// Public functions: PascalCase
func NewInstanceHandler() { }
```

### Comments

```go
// Package comments (in <package>_doc.go or the main file)
// Package instance provides WhatsApp instance management.
package instance

// Comments for exported functions (required for Swagger)
// CreateInstance creates a new WhatsApp instance.
//
// @Summary Create instance
// @Description Creates a new WhatsApp instance
// @Tags instance
// @Accept json
// @Produce json
// @Param data body CreateInstanceDTO true "Instance data"
// @Success 201 {object} Instance
// @Failure 400 {object} ErrorResponse
// @Router /instance/create [post]
func (h *InstanceHandler) CreateInstance(c *gin.Context) {
    // Implementation...
}

// Inline comments for complex logic
// Generate a UUID v4 for unique identification
instanceID := uuid.New().String()
```

### Error Handling

```go
// Always return errors; do not panic
func CreateInstance(name string) (*Instance, error) {
    if name == "" {
        return nil, fmt.Errorf("name cannot be empty")
    }

    instance := &Instance{Name: name}
    if err := repository.Save(instance); err != nil {
        return nil, fmt.Errorf("failed to save instance: %w", err)
    }

    return instance, nil
}

// In HTTP handlers
func (h *Handler) Create(c *gin.Context) {
    var dto CreateDTO
    if err := c.ShouldBindJSON(&dto); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    instance, err := h.service.Create(dto)
    if err != nil {
        logger.LogError("Failed to create instance: %v", err)
        c.JSON(500, gin.H{"error": "Internal server error"})
        return
    }

    c.JSON(201, instance)
}
```

### Logging

```go
import "evolution-go/pkg/utils/logger"

// Log levels
logger.LogInfo("Instance %s created successfully", instanceName)
logger.LogWarn("Webhook URL not configured for instance %s", instanceName)
logger.LogError("Failed to connect to database: %v", err)
logger.LogDebug("Processing message: %+v", message)
```

---

## Development Workflow

### 1. Create a Branch

```bash
# Update main
git checkout main
git pull origin main

# Create a feature branch
git checkout -b feature/nome-da-feature

# Or a bug fix branch
git checkout -b fix/nome-do-bug
```

### 2. Develop

```bash
# Run in development mode
make dev

# In another terminal, make code changes
# The server restarts automatically with hot reload
```

### 3. Test Manually

```bash
# Test the health check
curl http://localhost:4000/server/ok

# Create an instance
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: dev-key-12345" \
  -d '{"instanceName": "teste"}'

# Check Swagger
open http://localhost:4000/swagger/index.html
```

### 4. Format and Lint

```bash
# Format code
make fmt

# Lint
make lint
```

### 5. Update Swagger (if endpoints changed)

```bash
# Generate documentation
make swagger

# Check whether docs/ was updated
git status
```

### 6. Commit

```bash
# Stage changes
git add .

# Commit with a descriptive message
git commit -m "feat: add instance listing endpoint

- Implement GET /instance/list
- Add pagination
- Update Swagger documentation"

# Commit types:
# feat: new feature
# fix: bug fix
# docs: documentation
# refactor: refactoring
# chore: maintenance tasks
```

### 7. Push and Open a Pull Request

```bash
# Push to origin
git push origin feature/feature-name

# Open a PR on GitLab/GitHub
# Fill in a detailed description
# Wait for code review
```

---

## Next Steps

After completing setup:

1. **[Contributing](./contributing.md)** - Contribution and PR process
2. **[Debugging](./debugging.md)** - Troubleshooting and problem solving
3. **[Architecture](../conceitos-core/architecture.md)** - Learn about the architecture
4. **[API Overview](../guias-api/api-overview.md)** - Start developing with the API

---

## Additional Resources

- **Go documentation**: https://go.dev/doc/
- **GORM**: https://gorm.io/docs/
- **Gin Framework**: https://gin-gonic.com/docs/
- **Whatsmeow**: https://github.com/tulir/whatsmeow
- **Swagger**: https://swagger.io/docs/

---

**Tip**: Run `make help` to see all available commands!

**Maintained by**: EvoAI Services Team
**Version**: 1.0.0
