# 🚀 Quick Command Guide

Most commonly used commands for day-to-day Evolution GO development.

## 📋 Essential Commands

### Development

```bash
# View all available commands
make help

# Run in development mode
make dev

# Run with hot reload (automatically reloads on save)
make watch
```

### Build and Installation

```bash
# Compile the application
make build

# Compile for all platforms (Linux, Windows, macOS)
make build-all

# Install to GOPATH
make install
```

### Tests

```bash
# Run all tests
make test

# Run tests with a coverage report
make test-coverage

# Run tests with race condition detection
make test-race

# Run benchmarks
make bench
```

### Code Quality

```bash
# Format code
make fmt

# Run the linter
make lint

# Run go vet
make vet

# Run all checks (fmt + vet + lint + test)
make check
```

### Docker

```bash
# Build the Docker image
make docker-build

# Run the Docker container
make docker-run

# Start all services with docker-compose
make docker-compose-up

# Stop all services
make docker-compose-down

# View docker-compose logs
make docker-compose-logs
```

### Database

```bash
# Run migrations
make migrate-up

# Roll back migrations
make migrate-down
```

### Documentation

```bash
# Generate Swagger documentation
make swagger

# Open local documentation
make docs
```

### Dependencies

```bash
# Install dependencies
make deps

# Update dependencies
make deps-update

# Clean unused dependencies
make deps-clean
```

### Cleanup

```bash
# Remove build files
make clean

# Full cleanup (including the Go cache)
make clean-all
```

## 🎯 Common Workflows

### Initial Setup

```bash
# 1. Clone the repository
git clone https://git.evoai.app/Evolution/evolution-go.git
cd evolution-go

# 2. Set up the complete environment
make setup

# 3. Configure .env
cp .env.example .env
# Edit .env with your settings

# 4. Run in development mode
make dev
```

### Daily Development

```bash
# Run with hot reload
make watch

# In another terminal, run tests in watch mode
# (requires: go install github.com/cespare/reflex@latest)
reflex -r '\.go$' -s -- make test
```

### Before Committing

```bash
# Run all checks
make check

# If everything passes, commit and push
git add .
git commit -m "feat: your feature"
git push
```

### Preparing for Deployment

```bash
# 1. Run all tests
make test

# 2. Build the Docker image
make docker-build

# 3. Test locally
make docker-run

# 4. If everything looks good, tag and push
docker tag evolution-go:latest your-registry/evolution-go:v1.0.0
docker push your-registry/evolution-go:v1.0.0
```

### Debugging and Profiling

```bash
# View application status
make status

# View live logs
make logs

# Profile CPU (application must be running)
make profile-cpu

# Profile memory (application must be running)
make profile-mem

# View version information
make version
```

## 🔧 Optional Tools

Install these tools to enable additional features:

```bash
# Hot reload
go install github.com/cosmtrek/air@latest

# Linter
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Swagger generator
go install github.com/swaggo/swag/cmd/swag@latest

# Watch mode for tests
go install github.com/cespare/reflex@latest
```

## 💡 Tips

1. **Use `make help`** whenever you forget a command
2. **Use `make watch`** during development for automatic hot reload
3. **Use `make check`** before committing
4. **Use `make setup`** on a new machine to configure everything at once
5. **Configure your IDE** to run `make fmt` when saving files

## 📚 Complete Documentation

For complete API documentation and detailed guides:

- **[Official Documentation](./docs/wiki/README.md)** - Guides, tutorials, and reference
- **[Swagger API](http://localhost:4000/swagger/index.html)** - Interactive documentation (when the server is running)

## ❓ Common Issues

### "make: command not found"
- **macOS**: `xcode-select --install`
- **Ubuntu/Debian**: `sudo apt-get install build-essential`
- **Windows**: Use WSL or install Make for Windows

### "air: command not found" when using `make watch`
```bash
go install github.com/cosmtrek/air@latest
```

### "golangci-lint: command not found" when using `make lint`
```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Port 4000 is already in use
```bash
# Change the port in .env
SERVER_PORT=8080
```

---

**Final tip**: Run `make help` to see the complete, up-to-date list of commands!
