# Error Codes

Reference for HTTP error codes and application messages.

## HTTP Codes

| Code | Status | Description |
|------|--------|-------------|
| `200` | OK | Request processed successfully |
| `201` | Created | Resource created successfully |
| `400` | Bad Request | Invalid or malformed request |
| `401` | Unauthorized | Authentication is missing or invalid |
| `403` | Forbidden | Access to the resource was denied |
| `404` | Not Found | Resource not found |
| `409` | Conflict | Conflict with the resource's current state |
| `500` | Internal Server Error | Unhandled internal error |

---

## Authentication Errors

### 401 Unauthorized

```json
{
  "error": "Unauthorized"
}
```

**Cause:** The `apikey` header is missing or has an invalid value.

**Resolution:**
```bash
curl -H "apikey: YOUR-API-KEY" http://localhost:4000/endpoint
```

---

## Instance Errors

### 404 Instance Not Found

```json
{
  "error": "Instance not found"
}
```

**Cause:** No instance exists with the specified name.

**Resolution:** Check the instance name or create an instance using `POST /instance/create`.

### 409 Instance Already Exists

```json
{
  "error": "Instance already exists"
}
```

**Cause:** An attempt was made to create an instance with a duplicate name.

**Resolution:** Use a unique name or delete the existing instance.

### Instance Not Connected

```json
{
  "error": "Instance is not connected"
}
```

**Cause:** The operation requires an instance connected to WhatsApp.

**Resolution:** Connect the instance with a QR code (`POST /instance/connect`) or a pairing code.

---

## Validation Errors

### 400 Invalid Phone Number

```json
{
  "error": "Invalid phone number format"
}
```

**Cause:** The phone number is in an invalid format.

**Resolution:** Use the international format without symbols.
- Correct: `5511999999999` (country code + area code + number)
- Incorrect: `+55 (11) 99999-9999`, `11999999999`

### 400 Required Field Missing

```json
{
  "error": "Field 'instanceName' is required"
}
```

**Cause:** A required field is missing from the request body.

**Resolution:** Include the required field in the JSON payload.

### 400 Invalid JSON

```json
{
  "error": "Invalid JSON"
}
```

**Cause:** Invalid JSON syntax or an incorrect Content-Type header.

**Resolution:**
- Validate the JSON syntax
- Include the header `Content-Type: application/json`

---

## Infrastructure Errors

### 500 Database Connection Error

```json
{
  "error": "Database connection failed"
}
```

**Cause:** Failed to connect to PostgreSQL.

**Diagnosis:**
```bash
# Check PostgreSQL status
docker-compose ps postgres

# Check logs
docker-compose logs postgres

# Test connectivity
docker-compose exec evolution-go nc -zv postgres 5432
```

**Resolution:**
- Check the `POSTGRES_AUTH_DB` and `POSTGRES_USERS_DB` variables
- Confirm that PostgreSQL is running
- Verify the access credentials

### 500 Queue Connection Error

```json
{
  "error": "Failed to connect to message queue"
}
```

**Cause:** Failed to connect to RabbitMQ/NATS.

**Resolution:**
- Check the `AMQP_URL` or `NATS_URL` variable
- Confirm that the queue service is running
- Verify the credentials and permissions

---

## Business Errors

### User Not Found on WhatsApp

```json
{
  "error": "User not found on WhatsApp"
}
```

**Cause:** The recipient's number is not registered on WhatsApp.

**Resolution:** Check the number or disable validation (`CHECK_USER_EXISTS=false`).

### Message Send Failed

```json
{
  "error": "Failed to send message",
  "details": "..."
}
```

**Common causes:**
- The recipient blocked your instance
- The message violated WhatsApp policies
- The instance was blocked or banned
- A connectivity problem

**Diagnosis:**
```bash
# Check detailed logs
docker-compose logs -f evolution-go

# Check instance status
curl -H "apikey: YOUR-API-KEY" \
  "http://localhost:4000/instance/status?instanceName=NAME"
```

---

## Debugging

### Enable Detailed Logs

```env
WADEBUG=DEBUG
```

### Check Logs

```bash
# Docker Compose
docker-compose logs -f evolution-go

# Docker (specific container)
docker logs -f evolution-go --tail=100

# File (when LOGTYPE=file)
tail -f logs/evolution-go.log
```

### Structured Logs

Logs include:
- **Timestamp**: Date and time of the event
- **Level**: DEBUG, INFO, WARN, ERROR
- **Module**: Component that generated the log
- **Message**: Event description
- **Context**: Additional data (instanceName, userId, etc.)

---

## Error Codes by Category

### Authentication (401, 403)
- Invalid API key
- Expired token
- Insufficient permissions

### Validation (400)
- Malformed JSON
- Missing required fields
- Invalid format

### Resource (404, 409)
- Instance not found
- Duplicate resource
- Inconsistent state

### Server (500, 503)
- Database error
- Operation timeout
- Service unavailable

---

## Additional Resources

- **[Debugging](../desenvolvimento/debugging.md)** - Complete debugging guide
- **[FAQ](./faq.md)** - Common problems and solutions
- **[Logs](../fundamentos/configuration.md#logs-and-debug)** - Log configuration

---

**Evolution GO Documentation v1.0**
