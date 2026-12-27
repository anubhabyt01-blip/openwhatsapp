# Configuration

Complete reference for Evolution GO environment variables.

For practical examples, see: `docker/examples/.env.example`

## Environment-Based Configuration

Settings can be provided through:
- **Environment variables** (Docker, Kubernetes)
- **`.env` file** (local installation)

---

## Required Variables

### GLOBAL_API_KEY

Authentication key for API access.

- **Type**: String (UUID recommended)
- **Required**: Yes

```env
GLOBAL_API_KEY=df16caad-d0d2-41b2-bec5-75b90048a0db
```

**Generate a key:**
```bash
# UUID v4
uuidgen

# Or with Python
python3 -c "import uuid; print(uuid.uuid4())"
```

### DATABASE_SAVE_MESSAGES

Enables message persistence in the database.

- **Type**: Boolean
- **Required**: Yes
- **Default**: `false`

```env
DATABASE_SAVE_MESSAGES=false
```

**Note**: `true` significantly increases storage usage. Enable it only when you need to retain the complete history.

---

## Server

### SERVER_PORT

HTTP port for the API server.

- **Type**: Integer
- **Default**: `4000`

```env
SERVER_PORT=4000
```

### CLIENT_NAME

Client/installation identifier.

- **Type**: String

```env
CLIENT_NAME=evolution-production
```

### OS_NAME

Operating system of the environment.

- **Type**: String
- **Values**: `Linux`, `Windows`, `macOS`

```env
OS_NAME=Linux
```

---

## PostgreSQL Database

### POSTGRES_AUTH_DB

Connection string for the authentication database.

- **Format**: `postgresql://user:pass@host:port/database?sslmode=disable`

```env
POSTGRES_AUTH_DB=postgresql://postgres:senha@postgres:5432/evogo_auth?sslmode=disable
```

### POSTGRES_USERS_DB

Connection string for the user database.

```env
POSTGRES_USERS_DB=postgresql://postgres:senha@postgres:5432/evogo_users?sslmode=disable
```

**URL components:**
- `postgres` - username
- `senha` - password (replace this value)
- `postgres` - hostname (or `localhost`)
- `5432` - port
- `evogo_auth` / `evogo_users` - database name

---

## Logs and Debugging

### WADEBUG

WhatsApp logging level.

- **Values**: `ERROR`, `INFO`, `DEBUG`
- **Default**: `INFO`

```env
WADEBUG=INFO
```

- `ERROR` - Critical errors only
- `INFO` - Important information
- `DEBUG` - Detailed output (for development)

### LOGTYPE

Log output destination.

- **Values**: `console`, `file`
- **Default**: `console`

```env
LOGTYPE=console
```

### LOG_DIRECTORY

Directory for log files (when `LOGTYPE=file`).

- **Default**: `./logs`

```env
LOG_DIRECTORY=/app/logs
```

### LOG_MAX_SIZE

Maximum size of each log file in MB.

- **Default**: `100`

```env
LOG_MAX_SIZE=100
```

### LOG_MAX_BACKUPS

Number of rotated log files to retain.

- **Default**: `5`

```env
LOG_MAX_BACKUPS=5
```

### LOG_MAX_AGE

Number of days to retain log files.

- **Default**: `30`

```env
LOG_MAX_AGE=30
```

### LOG_COMPRESS

Compress rotated logs.

- **Type**: Boolean
- **Default**: `true`

```env
LOG_COMPRESS=true
```

---

## Connection and Behavior

### CONNECT_ON_STARTUP

Automatically connects all instances when the server starts.

- **Type**: Boolean
- **Default**: `false`

```env
CONNECT_ON_STARTUP=false
```

**Recommendation**: Use `false` for more control over the instance lifecycle.

### WEBHOOK_FILES

Includes media URLs in webhook payloads.

- **Type**: Boolean
- **Default**: `true`

```env
WEBHOOK_FILES=true
```

### QRCODE_MAX_COUNT

Maximum number of QR code generation attempts before manual reconnection is required.

- **Type**: Integer
- **Default**: `5`

```env
QRCODE_MAX_COUNT=5
```

### CHECK_USER_EXISTS

Checks whether the recipient exists on WhatsApp before sending a message.

- **Type**: Boolean
- **Default**: `true`

```env
CHECK_USER_EXISTS=true
```

**Note**: `false` can cause sending errors for invalid numbers.

### EVENT_IGNORE_GROUP

Ignores events originating from groups.

- **Type**: Boolean
- **Default**: `false`

```env
EVENT_IGNORE_GROUP=false
```

### EVENT_IGNORE_STATUS

Ignores status/story events.

- **Type**: Boolean
- **Default**: `true`

```env
EVENT_IGNORE_STATUS=true
```

---

## Webhooks

### WEBHOOK_URL

Destination URL for HTTP event callbacks.

```env
WEBHOOK_URL=https://api.seudominio.com/webhook
```

Events are sent via POST with a JSON payload:

```json
{
  "event": "messages.upsert",
  "instanceName": "nome-instancia",
  "data": { ... }
}
```

---

## RabbitMQ (AMQP)

Queue system for asynchronous event processing.

### AMQP_URL

RabbitMQ connection URL.

- **Format**: `amqp://user:pass@host:port/vhost`

```env
AMQP_URL=amqp://admin:admin@rabbitmq:5672/default
```

### AMQP_GLOBAL_ENABLED

Enables global event publishing through RabbitMQ.

- **Type**: Boolean
- **Default**: `false`

```env
AMQP_GLOBAL_ENABLED=true
```

### AMQP_GLOBAL_EVENTS

Comma-separated list of events to publish.

```env
AMQP_GLOBAL_EVENTS=messages.upsert,messages.update,connection.update
```

**Available events:**
- `messages.upsert` - New message received
- `messages.update` - Message update (read, delivered)
- `connection.update` - Connection status change
- And others

---

## NATS

Messaging system for distributed events.

### NATS_URL

NATS server URL.

```env
NATS_URL=nats://localhost:4222
```

### NATS_GLOBAL_ENABLED

Enables event publishing through NATS.

- **Type**: Boolean
- **Default**: `false`

```env
NATS_GLOBAL_ENABLED=true
```

---

## MinIO/S3

Object storage for media.

### MINIO_ENABLED

Enables MinIO/S3 integration.

- **Type**: Boolean
- **Default**: `false`

```env
MINIO_ENABLED=true
```

### MINIO_ENDPOINT

Object storage server endpoint.

```env
# Local MinIO
MINIO_ENDPOINT=localhost:9000

# AWS S3
MINIO_ENDPOINT=s3.amazonaws.com
```

### MINIO_ACCESS_KEY

Access key for authentication.

```env
MINIO_ACCESS_KEY=minioadmin
```

### MINIO_SECRET_KEY

Secret key for authentication.

```env
MINIO_SECRET_KEY=minioadmin
```

### MINIO_BUCKET

Bucket name for media storage.

```env
MINIO_BUCKET=evolution-media
```

**Note**: The bucket must exist before you enable the integration.

### MINIO_USE_SSL

Uses HTTPS for S3/MinIO connections.

- **Type**: Boolean
- **Default**: `false`

```env
MINIO_USE_SSL=true
```

### MINIO_REGION

S3 bucket region (AWS).

- **Default**: `us-east-1`

```env
MINIO_REGION=us-east-1
```

---

## Proxy

HTTP proxy configuration for WhatsApp instances.

### PROXY_HOST

Proxy server hostname.

```env
PROXY_HOST=proxy.empresa.com
```

### PROXY_PORT

Proxy port.

```env
PROXY_PORT=8080
```

### PROXY_USERNAME

Username for authentication (if required).

```env
PROXY_USERNAME=usuario
```

### PROXY_PASSWORD

Password for authentication (if required).

```env
PROXY_PASSWORD=senha
```

---

## Additional Features

### API_AUDIO_CONVERTER

URL of an external audio conversion service.

```env
API_AUDIO_CONVERTER=https://converter.seudominio.com
```

### API_AUDIO_CONVERTER_KEY

Authentication key for the conversion service.

```env
API_AUDIO_CONVERTER_KEY=chave-do-servico
```

---

## WhatsApp Version (Advanced)

**⚠️ Warning**: Changing the WhatsApp version may result in an account ban. Change it only when strictly necessary.

### WHATSAPP_VERSION_MAJOR

```env
WHATSAPP_VERSION_MAJOR=2
```

### WHATSAPP_VERSION_MINOR

```env
WHATSAPP_VERSION_MINOR=2412
```

### WHATSAPP_VERSION_PATCH

```env
WHATSAPP_VERSION_PATCH=54
```

**Recommendation**: Leave these unset to use the version provided automatically by the whatsmeow library.

---

## Minimal Configuration Example

```env
# Required
GLOBAL_API_KEY=df16caad-d0d2-41b2-bec5-75b90048a0db
DATABASE_SAVE_MESSAGES=false

# Server
SERVER_PORT=4000
CLIENT_NAME=evolution
OS_NAME=Linux

# Database
POSTGRES_AUTH_DB=postgresql://postgres:senha@postgres:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://postgres:senha@postgres:5432/evogo_users?sslmode=disable

# Logs
WADEBUG=INFO
LOGTYPE=console

# Behavior
CONNECT_ON_STARTUP=false
WEBHOOK_FILES=true
CHECK_USER_EXISTS=true
EVENT_IGNORE_STATUS=true
```

---

## References

- **[Installation](./installation.md)** - Installation guide
- **[Quickstart](./quickstart.md)** - First use
- **[.env.example](../../../docker/examples/.env.example)** - Complete example with all variables

---

**Evolution GO Documentation v1.0**
