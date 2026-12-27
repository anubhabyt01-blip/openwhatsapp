# Environment Variables

Quick reference for Evolution GO environment variables.

For detailed documentation, see [Configuration](../fundamentos/configuration.md).

---

## Required

| Variable | Description | Example |
|----------|-------------|---------|
| `GLOBAL_API_KEY` | API authentication key | `df16caad-d0d2-41b2-bec5-75b90048a0db` |
| `DATABASE_SAVE_MESSAGES` | Save messages in the database | `false` |

---

## Server

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `4000` | HTTP port |
| `CLIENT_NAME` | `evolution` | Identifier name |
| `OS_NAME` | `Linux` | Operating system |

---

## Database

| Variable | Description |
|----------|-------------|
| `POSTGRES_AUTH_DB` | Authentication database connection string |
| `POSTGRES_USERS_DB` | User database connection string |

**Format:**
```env
POSTGRES_AUTH_DB=postgresql://user:pass@host:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://user:pass@host:5432/evogo_users?sslmode=disable
```

---

## Logs

| Variable | Default | Values | Description |
|----------|---------|--------|-------------|
| `WADEBUG` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` | Log level |
| `LOGTYPE` | `console` | `console`, `file` | Output destination |
| `LOG_DIRECTORY` | `/app/logs` | - | Log file directory |
| `LOG_MAX_SIZE` | `100` | - | Maximum size per file (MB) |
| `LOG_MAX_BACKUPS` | `5` | - | Number of backup files to keep |
| `LOG_MAX_AGE` | `30` | - | Retention in days |
| `LOG_COMPRESS` | `true` | `true`/`false` | Compress old logs |

---

## Connection and Behavior

| Variable | Default | Description |
|----------|---------|-------------|
| `CONNECT_ON_STARTUP` | `false` | Connect instances when the server starts |
| `WEBHOOK_FILES` | `true` | Send media URLs in webhooks |
| `QRCODE_MAX_COUNT` | `5` | Maximum QR code attempts |
| `CHECK_USER_EXISTS` | `true` | Validate the recipient before sending |

---

## Events

| Variable | Default | Description |
|----------|---------|-------------|
| `EVENT_IGNORE_GROUP` | `false` | Ignore group events |
| `EVENT_IGNORE_STATUS` | `true` | Ignore status/story events |
| `WEBHOOK_URL` | - | URL for HTTP callbacks |

---

## RabbitMQ (AMQP)

| Variable | Description |
|----------|-------------|
| `AMQP_URL` | RabbitMQ connection URL |
| `AMQP_GLOBAL_ENABLED` | Enable global queues |
| `AMQP_GLOBAL_EVENTS` | Events to publish (comma-separated) |
| `AMQP_SPECIFIC_EVENTS` | Instance-specific events |

**Example:**
```env
AMQP_URL=amqp://user:pass@rabbitmq:5672/vhost
AMQP_GLOBAL_ENABLED=true
AMQP_GLOBAL_EVENTS=messages.upsert,messages.update,connection.update
```

---

## NATS

| Variable | Description |
|----------|-------------|
| `NATS_URL` | NATS connection URL |
| `NATS_GLOBAL_ENABLED` | Enable global publishing |
| `NATS_GLOBAL_EVENTS` | Events to publish |

**Example:**
```env
NATS_URL=nats://nats:4222
NATS_GLOBAL_ENABLED=true
NATS_GLOBAL_EVENTS=messages.upsert,connection.update
```

---

## MinIO/S3

| Variable | Description |
|----------|-------------|
| `MINIO_ENABLED` | Enable S3-compatible storage |
| `MINIO_ENDPOINT` | Server endpoint |
| `MINIO_ACCESS_KEY` | Access key for authentication |
| `MINIO_SECRET_KEY` | Secret key for authentication |
| `MINIO_BUCKET` | Bucket name |
| `MINIO_USE_SSL` | Use HTTPS |
| `MINIO_REGION` | Bucket region (AWS) |

**Example:**
```env
MINIO_ENABLED=true
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=evolution-media
MINIO_USE_SSL=false
MINIO_REGION=us-east-1
```

---

## HTTP Proxy

| Variable | Description |
|----------|-------------|
| `PROXY_HOST` | Proxy hostname |
| `PROXY_PORT` | Proxy port |
| `PROXY_USERNAME` | Username (optional) |
| `PROXY_PASSWORD` | Password (optional) |

**Example:**
```env
PROXY_HOST=proxy.empresa.com
PROXY_PORT=8080
PROXY_USERNAME=usuario
PROXY_PASSWORD=senha
```

---

## Additional Resources

| Variable | Description |
|----------|-------------|
| `API_AUDIO_CONVERTER` | Audio conversion service URL |
| `API_AUDIO_CONVERTER_KEY` | Converter authentication key |

---

## WhatsApp Version (Advanced)

| Variable | Description |
|----------|-------------|
| `WHATSAPP_VERSION_MAJOR` | WhatsApp Web major version |
| `WHATSAPP_VERSION_MINOR` | WhatsApp Web minor version |
| `WHATSAPP_VERSION_PATCH` | WhatsApp Web patch version |

**Warning:** Changing the WhatsApp version may result in a ban. Leave these values empty to use the automatically selected version.

---

## Complete Example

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

# Webhook
WEBHOOK_URL=https://seu-servidor.com/webhook

# RabbitMQ (optional)
AMQP_URL=amqp://admin:admin@rabbitmq:5672/default
AMQP_GLOBAL_ENABLED=true
AMQP_GLOBAL_EVENTS=messages.upsert,connection.update

# MinIO (optional)
MINIO_ENABLED=true
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=evolution-media
MINIO_USE_SSL=false
```

---

## Resources

- **[Detailed Configuration](../fundamentos/configuration.md)** - Full documentation for each variable
- **[.env.example](https://git.evoai.app/Evolution/evolution-go/blob/main/docker/examples/.env.example)** - Example file with all variables

---

**Evolution GO Documentation v1.0**
