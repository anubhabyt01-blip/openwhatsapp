# FAQ - Frequently Asked Questions

Answers to common questions about Evolution GO.

## Overview

### What is Evolution GO?

A WhatsApp API gateway built in Go that provides a RESTful interface for communicating with the WhatsApp Web protocol. It supports message automation, multi-instance management, and integration through standardized APIs.

### What is the difference between Evolution GO and Evolution API (Node.js)?

- **Evolution GO**: Go implementation focused on performance and low resource use
- **Evolution API V2**: Node.js/TypeScript implementation with greater maturity and a broader feature set

Both use the whatsmeow library to connect to WhatsApp.

### Does it support multiple instances?

Yes. You can manage as many instances as needed. Each instance represents an independent WhatsApp account with an isolated session.

---

## Installation

### SQLite vs. PostgreSQL

**PostgreSQL** is strongly recommended for production because it offers:
- Better performance in multi-user environments
- Support for concurrent connections
- Enterprise features such as replication and incremental backups

SQLite is suitable only for development and testing.

### Generating an API Key

```bash
# UUID v4 (recommended)
uuidgen

# OpenSSL
openssl rand -hex 32

# Python
python3 -c "import uuid; print(uuid.uuid4())"
```

---

## Operations

### Connection Process

1. Create an instance: `POST /instance/create`
2. Start the connection: `POST /instance/connect`
3. Get the QR code: `GET /instance/qr?instanceName=NAME`
4. Scan the QR code in WhatsApp (Linked Devices)
5. Wait for the connection to be established

### QR Code Validity

About 40 seconds. After it expires, a new QR code is generated automatically until `QRCODE_MAX_COUNT` is reached (5 attempts by default).

### Sending to Multiple Recipients

Send a separate request to each recipient. For high volumes:
- Implement a sending queue
- Add a delay between requests (2-5 seconds is recommended)
- Use a worker pool for controlled parallelism

### Sending Limits

WhatsApp does not publish official limits, but observed guidance includes:
- About 1,000 messages per day to numbers that are not saved
- A risk of being blocked when activity is identified as spam
- Recommendations:
  - Start with a low volume (about 100 per day)
  - Scale gradually
  - Personalize messages
  - Avoid sending identical content in bulk
  - Respect user opt-outs

### Receiving Messages

Configure a webhook when creating an instance or by updating it:

```json
{
  "instanceName": "nome-instancia",
  "webhook": "https://seu-servidor.com/webhook"
}
```

Events are sent to the configured endpoint using HTTP POST.

---

## Troubleshooting

### QR Code Is Not Displayed

**Diagnosis:**
```bash
docker-compose logs -f evolution-go
```

**Solutions:**
- Check database connectivity
- Delete and recreate the instance
- Check the logs for specific errors

### Message Sending Fails

**Checks:**
1. Connection status: `GET /instance/status?instanceName=NAME`
2. Number format: country code + area code + number (for example, `5511999999999`)
3. Recipient validation: `CHECK_USER_EXISTS=true`

### Unexpected Disconnection

**Common causes:**
- WhatsApp Web is active on another device
- WhatsApp applied a preventive block
- Network instability
- The protocol version is outdated

**Resolution:** Reconnect using `POST /instance/reconnect`.

### Webhook Does Not Receive Events

**Checks:**
- The URL is publicly accessible (not localhost)
- The endpoint returns status 200
- The firewall or proxy is not blocking requests
- Logs: `docker-compose logs -f evolution-go | grep webhook`

---

## Performance

### Capacity per Server

Estimates based on typical usage:

| RAM | CPU | Estimated Instances |
|-----|-----|---------------------|
| 1GB | 1 core | 5-10 |
| 2GB | 2 cores | 20-30 |
| 4GB | 4 cores | 50-100 |
| 8GB | 8 cores | 200+ |

**Factors that affect capacity:**
- Message volume
- Use of webhooks vs. queues
- Whether `DATABASE_SAVE_MESSAGES` is enabled
- Media processing

### Optimization

**Configuration:**
```env
# Disable message saving
DATABASE_SAVE_MESSAGES=false

# Ignore unnecessary events
EVENT_IGNORE_STATUS=true
EVENT_IGNORE_GROUP=false  # as needed

# Use PostgreSQL
POSTGRES_AUTH_DB=postgresql://...
POSTGRES_USERS_DB=postgresql://...
```

**Infrastructure:**
- Configure connection pooling appropriately
- Optimize database indexes
- Scale horizontally across multiple servers
- Use a load balancer to distribute traffic

---

## Security

### Protecting the API Key

- Do not commit it to source control
- Use environment variables
- Rotate it periodically (90 days is recommended)
- Require HTTPS in production
- Apply rate limits per key

### Message Storage

Set `DATABASE_SAVE_MESSAGES=false` if message history is not needed:
- Reduces storage use
- Improves privacy
- Increases performance

### Secure Backup

```bash
# Encrypted backup
docker exec postgres pg_dumpall -U postgres | \
  gzip | \
  gpg --encrypt --recipient seu@email.com \
  > backup-$(date +%Y%m%d).sql.gz.gpg

# Restore
gpg --decrypt backup-20250111.sql.gz.gpg | \
  gunzip | \
  docker exec -i postgres psql -U postgres
```

---

## WhatsApp Limitations

### Sending to Unsaved Numbers

WhatsApp limits messages sent to numbers that are not saved in your contacts. Recommended practices:
- Prioritize saved numbers
- Wait for a reply before sending more messages
- Avoid high volumes to unknown numbers

### Preventing Bans

**Recommended practices:**
- Do not send spam
- Respect user opt-outs
- Use verified WhatsApp Business accounts
- Add a delay between messages
- Personalize content

**If an account is blocked:**
- Use a different number
- Consider the official WhatsApp Business API
- Review your sending practices

---

## Development

### Contributing

See the [Contribution Guide](../desenvolvimento/contributing.md) for the project's contribution process.

### Reporting Bugs

Use [GitLab Issues](https://git.evoai.app/Evolution/evolution-go/issues) and include:
- Evolution GO version
- Environment (Docker/local, operating system)
- Steps to reproduce
- Relevant logs
- Expected and observed behavior

---

## Resources

### Documentation
- [Installation Guide](../fundamentos/installation.md)
- [Configuration](../fundamentos/configuration.md)
- [API Reference](./api-reference.md)
- [Swagger UI](http://localhost:4000/swagger/index.html)

### Support
- [GitLab Issues](https://git.evoai.app/Evolution/evolution-go/issues)
- [Full Documentation](https://git.evoai.app/Evolution/evolution-go/-/wikis)

---

**Did not find an answer?** Open an [issue](https://git.evoai.app/Evolution/evolution-go/issues) with your question.

**Evolution GO Documentation v1.0**
