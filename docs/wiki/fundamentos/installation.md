# Installation Guide

Installation methods for Evolution GO in different environments.

## Contents

- [Requirements](#requirements)
- [Docker Installation (Recommended)](#docker-installation-recommended)
- [Local Installation](#local-installation)
- [Docker Swarm Installation](#docker-swarm-installation)
- [Full Stack](#full-stack)
- [Verification](#verification)
- [Troubleshooting](#troubleshooting)

---

## Requirements

### Docker (Recommended)

- Docker 20.10+
- Docker Compose 2.0+
- PostgreSQL 12+ (containerized)
- At least 1 GB RAM
- At least 2 GB disk space

### Local Installation

- Go 1.24+
- PostgreSQL 12+
- Git
- At least 1 GB RAM
- At least 2 GB disk space

### Optional

- RabbitMQ - Message queue system
- NATS - Distributed messaging
- MinIO - S3-compatible storage

---

## Docker Installation (Recommended)

The simplest method and suitable for production.

### 1. Get the Files

**Option A: Clone the repository**

```bash
git clone https://git.evoai.app/Evolution/evolution-go.git
cd evolution-go
```

**Option B: Download directly**

```bash
mkdir evolution-go-deploy && cd evolution-go-deploy

curl -o docker-compose.yml https://raw.githubusercontent.com/EvolutionAPI/evolution-go/main/docker/examples/docker-compose.yml
curl -o init-db.sql https://raw.githubusercontent.com/EvolutionAPI/evolution-go/main/docker/examples/init-db.sql
```

### 2. Configure the API Key

Generate a secure key:

```bash
# Linux/Mac
uuidgen

# Python
python3 -c "import uuid; print(uuid.uuid4())"

# Example result: df16caad-d0d2-41b2-bec5-75b90048a0db
```

Edit `docker-compose.yml`:

```bash
nano docker-compose.yml
```

Find and replace:
```yaml
GLOBAL_API_KEY: "YOUR-SECURE-API-KEY-HERE"
```

With:
```yaml
GLOBAL_API_KEY: "df16caad-d0d2-41b2-bec5-75b90048a0db"
```

### 3. Start the Services

```bash
docker-compose up -d
```

Wait about 30 seconds for startup to finish.

### 4. Check the Logs

```bash
# Evolution GO
docker-compose logs -f evolution-go

# PostgreSQL
docker-compose logs -f postgres
```

### 5. Open the Application

- **API**: http://localhost:4000
- **Swagger**: http://localhost:4000/swagger/index.html
- **Health check**: http://localhost:4000/server/ok

---

## Local Installation

For development environments.

### 1. Install PostgreSQL

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install postgresql postgresql-contrib
```

**macOS:**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Windows:**  
Download: https://www.postgresql.org/download/windows/

### 2. Configure the Database

```bash
sudo -u postgres psql
```

```sql
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
\q
```

### 3. Install Go

Download: https://go.dev/dl/

Verify:
```bash
go version
```

### 4. Clone the Repository

```bash
git clone https://git.evoai.app/Evolution/evolution-go.git
cd evolution-go
```

### 5. Install Dependencies

```bash
go mod download
```

Or:
```bash
make deps
```

### 6. Configure the Environment

```bash
cp .env.example .env
nano .env
```

Minimum configuration:

```env
SERVER_PORT=4000
GLOBAL_API_KEY=your-generated-key

POSTGRES_AUTH_DB=postgresql://postgres:postgres@localhost:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://postgres:postgres@localhost:5432/evogo_users?sslmode=disable
DATABASE_SAVE_MESSAGES=false

WADEBUG=DEBUG
LOGTYPE=console
CONNECT_ON_STARTUP=false
WEBHOOK_FILES=true
OS_NAME=Linux
```

### 7. Run

**Development mode:**
```bash
make dev
```

Or:
```bash
go run cmd/evolution-go/main.go -dev
```

**Production build:**
```bash
make build-local
./build/evolution-go
```

---

## Docker Swarm Installation

For high-availability environments.

### 1. Initialize Swarm

```bash
docker swarm init
```

### 2. Create Resources

```bash
docker volume create evolution_go_data
docker volume create evolution_go_logs
docker network create --driver overlay network_public
```

### 3. Configure the Stack

```bash
cp docker/examples/docker-compose.swarm.yml ./docker-compose.swarm.yml
nano docker-compose.swarm.yml
```

Configure:
- `GLOBAL_API_KEY`
- `POSTGRES_AUTH_DB`
- `POSTGRES_USERS_DB`
- Traefik labels (if applicable)

### 4. Deploy

```bash
docker stack deploy -c docker-compose.swarm.yml evolution
```

### 5. Verify

```bash
docker service ls
docker service logs evolution_evolution_go -f
```

---

## Full Stack

Including RabbitMQ, MinIO, and NATS.

```bash
curl -o docker-compose-full.yml https://raw.githubusercontent.com/EvolutionAPI/evolution-go/main/docker/examples/docker-compose.full.yml

nano docker-compose-full.yml  # Configure the API key

docker-compose -f docker-compose-full.yml up -d
```

**Included services:**

| Service | Port | Purpose |
|---------|-------|---------|
| Evolution GO | 4000 | Main API |
| PostgreSQL | 5432 | Database |
| RabbitMQ | 5672, 15672 | Message queues |
| MinIO | 9000, 9001 | Object storage |
| NATS | 4222 | Messaging (optional) |

**Access:**

- Evolution GO: http://localhost:4000
- Swagger: http://localhost:4000/swagger/index.html
- RabbitMQ: http://localhost:15672 (admin/admin)
- MinIO: http://localhost:9001 (minioadmin/minioadmin)

**MinIO setup (first time):**

1. Open http://localhost:9001
2. Log in: minioadmin / minioadmin
3. Create bucket: `evolution-media`
4. Configure the access policy

---

## Verification

### Health Check

```bash
curl http://localhost:4000/server/ok
```

Expected response:
```json
{
  "status": "ok"
}
```

### Swagger UI

Open: http://localhost:4000/swagger/index.html

### Create a Test Instance

```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: your-global-api-key" \
  -d '{
    "name": "teste",
    "token": "token-unico-para-esta-instancia"
  }'
```

> **Note:** Use the `GLOBAL_API_KEY` in the header and provide `name` + `token` in the body.

### Check Logs

**Docker:**
```bash
docker-compose logs -f evolution-go
```

**Local:**
```bash
tail -f logs/evolution-go.log
```

---

## Troubleshooting

### Connection Refused (PostgreSQL)

**Diagnosis:**
```bash
docker-compose ps postgres
# Or locally:
sudo systemctl status postgresql
```

**Check databases:**
```bash
docker-compose exec postgres psql -U postgres -c "\l"
```

### Port Already in Use

Change the port in `docker-compose.yml`:
```yaml
ports:
  - "4001:4000"
```

Access it at: http://localhost:4001

### Container Restarting

**Check logs:**
```bash
docker-compose logs evolution-go
```

**Common causes:**
- `GLOBAL_API_KEY` is not set
- PostgreSQL is unreachable
- Invalid credentials

### Volume Permissions

```bash
mkdir -p logs dbdata
chmod 777 logs dbdata
```

Or use bind mounts:
```yaml
volumes:
  - ./logs:/app/logs
  - ./dbdata:/app/dbdata
```

### MinIO Bucket Does Not Exist

1. Open the console: http://localhost:9001
2. Log in: minioadmin / minioadmin
3. Create bucket: `evolution-media`

Or use the CLI:
```bash
docker-compose exec minio mc mb /data/evolution-media
```

---

## Useful Commands

### Docker Compose

```bash
# Start
docker-compose up -d

# Stop
docker-compose stop

# Restart
docker-compose restart

# Status
docker-compose ps

# Logs
docker-compose logs -f

# Remove
docker-compose down

# Update
docker-compose pull
docker-compose up -d
```

### Docker Swarm

```bash
# List services
docker service ls

# Logs
docker service logs evolution_evolution_go -f

# Scale
docker service scale evolution_evolution_go=3

# Update
docker service update --image evoapicloud/evolution-go:latest evolution_evolution_go

# Remove
docker stack rm evolution
```

---

## Next Steps

- **[Configuration](./configuration.md)** - Environment variables
- **[Quickstart](./quickstart.md)** - Create your first instance
- **[API Overview](../guias-api/api-overview.md)** - API structure
- **[Docker Deployment](../deploy-producao/docker-deployment.md)** - Advanced deployment

---

## Example Files

Available in `docker/examples/`:

- [docker-compose.yml](../../../docker/examples/docker-compose.yml)
- [docker-compose.swarm.yml](../../../docker/examples/docker-compose.swarm.yml)
- [docker-compose.full.yml](../../../docker/examples/docker-compose.full.yml)
- [init-db.sql](../../../docker/examples/init-db.sql)
- [.env.example](../../../docker/examples/.env.example)

---

**Evolution GO Documentation v1.0**
