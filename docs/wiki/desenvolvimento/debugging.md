# Debugging and Troubleshooting

A guide to solving common problems in Evolution GO.

## Contents

- [Logs and Debug Mode](#logs-and-debug-mode)
- [Common Problems](#common-problems)
- [Debugging with an IDE](#debugging-with-an-ide)
- [Performance Profiling](#performance-profiling)
- [Database Analysis](#database-analysis)
- [Network Debugging](#network-debugging)
- [Useful Tools](#useful-tools)

---

## Logs and Debug Mode

### Enable Debug Mode

```env
# .env
WADEBUG=DEBUG
LOGTYPE=console  # or 'file'
```

### View Logs

```bash
# Console logs
make dev

# File logs
tail -f logs/evolution-go.log

# Docker
docker-compose logs -f evolution-go

# Filter error logs
docker-compose logs evolution-go | grep ERROR
```

### Log Levels

- **DEBUG**: Execution details (development)
- **INFO**: General information (production)
- **WARN**: Warnings (production)
- **ERROR**: Errors (always)

---

## Common Problems

### 1. Error: "port 4000 already in use"

**Cause:** Another application is using port 4000.

**Solution:**

```bash
# Find the process using the port
lsof -i :4000

# Or
netstat -tuln | grep 4000

# Kill the process
kill -9 <PID>

# Or change the port in .env
SERVER_PORT=4001
```

### 2. Error: "connection refused" (PostgreSQL)

**Cause:** PostgreSQL is not running or cannot be reached.

**Solution:**

```bash
# Check whether PostgreSQL is running
sudo systemctl status postgresql

# Or use Docker
docker ps | grep postgres

# Start PostgreSQL
sudo systemctl start postgresql

# Or start the Docker container
docker start postgres

# Test the connection
psql -h localhost -U postgres -d evogo_auth
```

### 3. Error: "database does not exist"

**Cause:** The `evogo_auth` or `evogo_users` database has not been created.

**Solution:**

```bash
# Create the databases
sudo -u postgres psql << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF

# Or use Docker
docker exec -i postgres psql -U postgres << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF
```

### 4. Error: "invalid API key"

**Cause:** The API key is incorrect or has not been configured.

**Solution:**

```bash
# Check .env
cat .env | grep GLOBAL_API_KEY

# Test with the correct API key
curl -H "apikey: YOUR-API-KEY" http://localhost:4000/server/ok
```

### 5. QR Code Does Not Appear

**Cause:** The instance is already connected or there was an error creating it.

**Solution:**

```bash
# Check logs
docker-compose logs -f evolution-go | grep QR

# Delete and recreate the instance
curl -X DELETE http://localhost:4000/instance/delete/NOME \
  -H "apikey: YOUR-API-KEY"

curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"instanceName": "NOME"}'
```

### 6. Webhook Does Not Work

**Cause:** The URL is invalid or the endpoint is unavailable.

**Solution:**

```bash
# Test the webhook manually
curl -X POST https://seu-webhook.com/endpoint \
  -H "Content-Type: application/json" \
  -d '{"test": true}'

# Check logs
docker-compose logs evolution-go | grep webhook

# Check the configuration
curl http://localhost:4000/instance/connectionState/NOME \
  -H "apikey: YOUR-API-KEY"
```

### 7. Message Is Not Sent

**Cause:** The instance is disconnected, the number is invalid, or there is a network error.

**Solution:**

```bash
# Check the connection
curl http://localhost:4000/instance/connectionState/NOME \
  -H "apikey: YOUR-API-KEY"

# Check logs
docker-compose logs -f evolution-go

# Check the number format
# Correct: 5511999999999 (country code + area code + number)
# Incorrect: 11999999999, +55 11 99999-9999
```

---

## Debugging with an IDE

### VS Code

1. Open `Run and Debug` (Ctrl+Shift+D)
2. Select "Launch Evolution GO"
3. Add breakpoints (F9)
4. Start debugging (F5)

**launch.json**:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Evolution GO",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/evolution-go",
      "args": ["-dev"],
      "showLog": true
    }
  ]
}
```

### GoLand

1. **Run → Debug 'Evolution GO'**
2. Add breakpoints (Ctrl+F8)
3. Debug with F5

---

## Performance Profiling

### CPU Profiling

```bash
# Run with pprof
go run cmd/evolution-go/main.go -dev &
PID=$!

# Capture a CPU profile (30 seconds)
curl http://localhost:4000/debug/pprof/profile?seconds=30 > cpu.prof

# Analyze
go tool pprof cpu.prof

# pprof commands:
# top10 - Top 10 functions
# list <func> - Function source
# web - Graphical view (requires graphviz)
```

### Memory Profiling

```bash
# Heap snapshot
curl http://localhost:4000/debug/pprof/heap > heap.prof

# Analyze
go tool pprof heap.prof

# View in a browser
go tool pprof -http=:8081 heap.prof
```

### Goroutine Leaks

```bash
# View active goroutines
curl http://localhost:4000/debug/pprof/goroutine?debug=1

# Capture a goroutine profile
curl http://localhost:4000/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof
```

---

## Database Analysis

### Slow Queries

```sql
-- Enable slow query logging (PostgreSQL)
ALTER DATABASE evogo_users SET log_min_duration_statement = 1000;

-- View slow queries
SELECT query, calls, total_time, mean_time
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;
```

### View Active Connections

```sql
-- PostgreSQL
SELECT count(*) FROM pg_stat_activity;

SELECT datname, usename, state, query
FROM pg_stat_activity
WHERE datname IN ('evogo_auth', 'evogo_users');
```

### Missing Indexes

```sql
-- Check sequential scans (undesirable)
SELECT schemaname, tablename, seq_scan, seq_tup_read
FROM pg_stat_user_tables
WHERE seq_scan > 0
ORDER BY seq_tup_read DESC
LIMIT 10;
```

---

## Network Debugging

### Test Connectivity

```bash
# Check whether the port is open
nc -zv localhost 4000

# Test the endpoint
curl -v http://localhost:4000/server/ok

# Through a proxy
curl -x http://proxy:8080 http://localhost:4000/server/ok
```

### Capture HTTP Traffic

```bash
# tcpdump
sudo tcpdump -i any -A 'port 4000'

# Wireshark
# Filter: tcp.port == 4000
```

---

## Useful Tools

### 1. delve (Go Debugger)

```bash
# Install
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug
dlv debug cmd/evolution-go/main.go -- -dev

# Commands:
# break main.main - Set a breakpoint
# continue - Continue execution
# next - Next line
# print var - Print a variable
```

### 2. Postman/Insomnia

Import the Swagger collection:
- URL: http://localhost:4000/swagger/doc.json

### 3. pgAdmin / DBeaver

Connect to PostgreSQL:
- Host: localhost
- Port: 5432
- Database: evogo_users
- Username: postgres

### 4. Docker Stats

```bash
# View resource usage
docker stats evolution-go

# Inspect the container
docker inspect evolution-go
```

---

## Troubleshooting Checklist

When something does not work:

1. Check logs: `docker-compose logs -f`
2. Check .env: are the variables correct?
3. Check PostgreSQL: is it running?
4. Check the port: is 4000 available?
5. Check the API key: is it correct?
6. Test the health check: `/server/ok`
7. Check Swagger: is the documentation up to date?
8. Check the Go version: 1.24+?

---

## Additional Resources

- **Go Debugging**: https://go.dev/doc/gdb
- **GORM Debugging**: https://gorm.io/docs/logger.html
- **Gin Debugging**: https://gin-gonic.com/docs/examples/

---

**Maintained by**: EvoAI Services Team
