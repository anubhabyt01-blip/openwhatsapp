# Instances API

Complete documentation for the endpoints used to manage WhatsApp instances.

## Overview

An **instance** represents an individual WhatsApp connection. Each instance has its own session, authentication, and independent settings.

**Important**: Most routes identify the instance automatically through the `apikey` header (the instance token). Only administrative routes use `:instanceId` in the URL and require the `GLOBAL_API_KEY` configured in the environment.

## Available Endpoints

### Basic Management (administrative - uses GLOBAL_API_KEY)
- `POST /instance/create` - Create an instance
- `GET /instance/all` - List all instances
- `GET /instance/info/:instanceId` - Get instance information
- `DELETE /instance/delete/:instanceId` - Delete an instance

### Connection (uses the instance token)
- `POST /instance/connect` - Connect using a QR code
- `GET /instance/qr` - Get the QR code
- `POST /instance/pair` - Connect using a pairing code
- `GET /instance/status` - Get connection status
- `POST /instance/disconnect` - Disconnect
- `POST /instance/reconnect` - Reconnect
- `DELETE /instance/logout` - Log out

### Advanced Management (administrative - uses GLOBAL_API_KEY)
- `POST /instance/proxy/:instanceId` - Configure a proxy
- `DELETE /instance/proxy/:instanceId` - Remove a proxy
- `POST /instance/forcereconnect/:instanceId` - Force a reconnection
- `GET /instance/logs/:instanceId` - Get logs
- `GET /instance/:instanceId/advanced-settings` - Get advanced settings
- `PUT /instance/:instanceId/advanced-settings` - Update settings

---

## Create an Instance

Creates a new WhatsApp instance.

### Endpoint
```
POST /instance/create
```

### Headers
```
Content-Type: application/json
apikey: YOUR-GLOBAL-API-KEY
```

**Note**: This route uses the `GLOBAL_API_KEY` (an environment variable), not the instance token.

### Body
```json
{
  "name": "sales",
  "token": "unique-secure-token",
  "webhook": "https://your-server.com/webhook",
  "webhookEvents": ["messages.upsert", "connection.update"],
  "proxy": {
    "host": "proxy.example.com",
    "port": "8080",
    "username": "user",
    "password": "password"
  }
}
```

### Parameters

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | ✅ Yes | Unique instance name |
| token | string | ✅ Yes | Instance authentication token |
| webhook | string | ❌ No | URL for receiving webhooks |
| webhookEvents | array | ❌ No | Specific events sent to the webhook |
| proxy | object | ❌ No | Proxy configuration |

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "name": "sales",
    "token": "unique-secure-token",
    "webhook": "https://your-server.com/webhook",
    "status": "created",
    "createdAt": "2025-01-15T10:30:00Z"
  }
}
```

### Error Response (400)
```json
{
  "error": "name is required"
}
```

### cURL Example
```bash
curl -X POST http://localhost:4000/instance/create   -H "Content-Type: application/json"   -H "apikey: YOUR-API-KEY"   -d '{
    "name": "sales",
    "token": "my-secure-token"
  }'
```

---

## Connect an Instance

Starts the connection process using a QR code.

### Endpoint
```
POST /instance/connect
```

### Headers
```
Content-Type: application/json
apikey: INSTANCE-TOKEN
```

**Note**: Use the `token` you set when creating the instance, not the `GLOBAL_API_KEY`.

### Body
```json
{
  "webhookUrl": "https://your-server.com/webhook",
  "subscribe": ["messages.upsert", "connection.update"]
}
```

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "jid": "5511999999999@s.whatsapp.net",
    "webhookUrl": "https://your-server.com/webhook",
    "eventString": "messages.upsert,connection.update"
  }
}
```

### cURL Example
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: sales-instance-token" \
  -d '{
    "webhookUrl": "https://your-server.com/webhook",
    "subscribe": ["messages.upsert"]
  }'
```

---

## Get the QR Code

Returns the QR code to scan with WhatsApp.

### Endpoint
```
GET /instance/qr
```

### Headers
```
apikey: INSTANCE-TOKEN
```

**Note**: The instance is identified automatically by the token in the header.

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "qrcode": "2@abcd1234...",
    "code": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUg..."
  }
}
```

### cURL Example
```bash
curl "http://localhost:4000/instance/qr" \
  -H "apikey: sales-instance-token"
```

---

## Connect with a Pairing Code

Connects using an 8-digit code instead of a QR code.

### Endpoint
```
POST /instance/pair
```

### Headers
```
Content-Type: application/json
apikey: INSTANCE-TOKEN
```

### Body
```json
{
  "phone": "5511999999999"
}
```

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "code": "12345678"
  }
}
```

### How to Use
1. Make the request with your phone number.
2. Receive the 8-digit code.
3. In WhatsApp, go to Linked devices > Link a device > Link with phone number.
4. Enter the code.

### cURL Example
```bash
curl -X POST http://localhost:4000/instance/pair \
  -H "Content-Type: application/json" \
  -H "apikey: sales-instance-token" \
  -d '{"phone": "5511999999999"}'
```

---

## Connection Status

Checks the current instance status.

### Endpoint
```
GET /instance/status
```

### Headers
```
apikey: INSTANCE-TOKEN
```

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "connected": true,
    "loggedIn": true,
    "name": "My Company",
    "myJid": "5511999999999@s.whatsapp.net"
  }
}
```

### Possible Statuses
- `connected: false, loggedIn: false` - Instance created but not connected
- `connected: true, loggedIn: false` - Connecting (waiting for a QR code)
- `connected: true, loggedIn: true` - Connected and active
- `connected: false, loggedIn: true` - Valid session but temporarily disconnected

### cURL Example
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: sales-instance-token"
```

---

## List All Instances

Returns all registered instances.

### Endpoint
```
GET /instance/all
```

### Headers
```
apikey: YOUR-GLOBAL-API-KEY
```

**Note**: This administrative route uses the `GLOBAL_API_KEY`.

### Success Response (200)
```json
{
  "message": "success",
  "data": [
    {
      "id": "abc123",
      "name": "sales",
      "connected": true,
      "jid": "5511999999999@s.whatsapp.net"
    },
    {
      "id": "def456",
      "name": "support",
      "connected": false,
      "jid": null
    }
  ]
}
```

### cURL Example
```bash
curl "http://localhost:4000/instance/all" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

---

## Instance Information

Gets detailed information about a specific instance.

### Endpoint
```
GET /instance/info/:instanceId
```

### Headers
```
apikey: YOUR-GLOBAL-API-KEY
```

**Note**: This administrative route uses `GLOBAL_API_KEY` and the instance ID in the path.

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "id": "abc123",
    "name": "sales",
    "token": "secure-token",
    "webhook": "https://your-server.com/webhook",
    "events": "messages.upsert,connection.update",
    "connected": true,
    "jid": "5511999999999@s.whatsapp.net",
    "createdAt": "2025-01-15T10:30:00Z"
  }
}
```

### cURL Example
```bash
curl "http://localhost:4000/instance/info/sales" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

---

## Disconnect an Instance

Disconnects the instance but keeps its data.

### Endpoint
```
POST /instance/disconnect
```

### Headers
```
apikey: INSTANCE-TOKEN
```

### Body
```json
{}
```

**Note**: The body can be empty. The instance is identified by the `apikey` header.

### Success Response (200)
```json
{
  "message": "success"
}
```

### cURL Example
```bash
curl -X POST http://localhost:4000/instance/disconnect \
  -H "Content-Type: application/json" \
  -H "apikey: sales-instance-token" \
  -d '{}'
```

---

## Reconnect an Instance

Reconnects a disconnected instance.

### Endpoint
```
POST /instance/reconnect
```

### Headers
```
apikey: INSTANCE-TOKEN
```

### Body
```json
{}
```

### Success Response (200)
```json
{
  "message": "success"
}
```

### cURL Example
```bash
curl -X POST http://localhost:4000/instance/reconnect \
  -H "Content-Type: application/json" \
  -H "apikey: sales-instance-token" \
  -d '{}'
```

---

## Log Out

Logs out completely and removes the WhatsApp session.

### Endpoint
```
DELETE /instance/logout
```

### Headers
```
apikey: INSTANCE-TOKEN
```

### Body
```json
{}
```

### Success Response (200)
```json
{
  "message": "success"
}
```

**Note**: After logging out, you must scan the QR code again.

### cURL Example
```bash
curl -X DELETE http://localhost:4000/instance/logout \
  -H "Content-Type: application/json" \
  -H "apikey: sales-instance-token" \
  -d '{}'
```

---

## Delete an Instance

Completely removes the instance and all its data.

### Endpoint
```
DELETE /instance/delete/:instanceId
```

### Headers
```
apikey: YOUR-GLOBAL-API-KEY
```

**Note**: This route uses the administrative `GLOBAL_API_KEY`. This action cannot be undone.

### Success Response (200)
```json
{
  "message": "success"
}
```

### cURL Example
```bash
curl -X DELETE "http://localhost:4000/instance/delete/sales" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

---

## Configure a Proxy

Configures an HTTP proxy for the instance.

### Endpoint
```
POST /instance/proxy/:instanceId
```

### Headers
```
Content-Type: application/json
apikey: YOUR-GLOBAL-API-KEY
```

### Body
```json
{
  "host": "proxy.example.com",
  "port": "8080",
  "username": "user",
  "password": "password"
}
```

### Success Response (200)
```json
{
  "message": "success",
  "data": {
    "host": "proxy.example.com",
    "port": "8080",
    "hasAuth": true
  }
}
```

### cURL Example
```bash
curl -X POST "http://localhost:4000/instance/proxy/sales" \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-GLOBAL-API-KEY" \
  -d '{
    "host": "proxy.example.com",
    "port": "8080",
    "username": "user",
    "password": "password"
  }'
```

---

## Remove a Proxy

Removes the proxy configuration from an instance.

### Endpoint
```
DELETE /instance/proxy/:instanceId
```

### Headers
```
apikey: YOUR-GLOBAL-API-KEY
```

### Success Response (200)
```json
{
  "message": "success"
}
```

### cURL Example
```bash
curl -X DELETE "http://localhost:4000/instance/proxy/sales" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

---

## Force a Reconnection

Forces a reconnection with a specific number (useful for troubleshooting).

### Endpoint
```
POST /instance/forcereconnect/:instanceId
```

### Headers
```
Content-Type: application/json
apikey: YOUR-GLOBAL-API-KEY
```

### Body
```json
{
  "number": "5511999999999"
}
```

### Success Response (200)
```json
{
  "message": "success"
}
```

### cURL Example
```bash
curl -X POST "http://localhost:4000/instance/forcereconnect/sales" \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-GLOBAL-API-KEY" \
  -d '{"number": "5511999999999"}'
```

---

## Get Logs

Gets instance logs.

### Endpoint
```
GET /instance/logs/:instanceId?start_date=DATE&end_date=DATE&level=LEVEL&limit=N
```

### Headers
```
apikey: YOUR-GLOBAL-API-KEY
```

### Query Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| start_date | string | ❌ No | Start date (YYYY-MM-DD) |
| end_date | string | ❌ No | End date (YYYY-MM-DD) |
| level | string | ❌ No | Log level (INFO, DEBUG, ERROR) |
| limit | integer | ❌ No | Number of records (default: 100) |

### Success Response (200)
```json
[
  {
    "timestamp": "2025-01-15T10:30:00Z",
    "level": "INFO",
    "message": "Instance connected successfully",
    "instanceId": "sales"
  }
]
```

### cURL Example
```bash
curl "http://localhost:4000/instance/logs/sales?start_date=2025-01-01&limit=50" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

---

## Advanced Settings

### Get Settings

```
GET /instance/:instanceId/advanced-settings
```

### Headers
```
apikey: YOUR-GLOBAL-API-KEY
```

### Response (200)
```json
{
  "rejectCall": false,
  "msgCall": "I am unavailable for calls",
  "groupsIgnore": true,
  "alwaysOnline": false,
  "readMessages": false,
  "readStatus": false,
  "syncFullHistory": false
}
```

### Update Settings

```
PUT /instance/:instanceId/advanced-settings
```

### Headers
```
Content-Type: application/json
apikey: YOUR-GLOBAL-API-KEY
```

### Body
```json
{
  "rejectCall": true,
  "msgCall": "Please send a message",
  "groupsIgnore": false,
  "alwaysOnline": true,
  "readMessages": true,
  "readStatus": true,
  "syncFullHistory": false
}
```

### cURL Example
```bash
curl -X PUT "http://localhost:4000/instance/sales/advanced-settings" \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-GLOBAL-API-KEY" \
  -d '{
    "rejectCall": true,
    "alwaysOnline": true
  }'
```

---

## Complete Usage Flow

### 1. Create an Instance (Administrative)
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-GLOBAL-API-KEY" \
  -d '{
    "name": "sales",
    "token": "sales-token-123"
  }'
```

### 2. Connect (Using the Instance Token)
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: sales-token-123" \
  -d '{
    "webhookUrl": "https://my-server.com/webhook",
    "subscribe": ["messages.upsert"]
  }'
```

### 3. Get the QR Code
```bash
curl "http://localhost:4000/instance/qr" \
  -H "apikey: sales-token-123"
```

### 4. Scan the QR Code with WhatsApp

Open WhatsApp > Linked devices > Link a device > Scan the QR code.

### 5. Check the Status
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: sales-token-123"
```

---

## Best Practices

### 1. Token Management

**GLOBAL_API_KEY**:
- Use it for administrative routes (create, delete, and list instances).
- Keep it secret in an environment variable.
- Never expose it in frontend code.
- Rotate it periodically.

**Instance token**:
- Set it when creating the instance (`token` in the body).
- Use it for operations on that instance (send messages, get status).
- Use a unique token for each instance.
- Use UUIDs: `uuidgen` or `python3 -c "import uuid; print(uuid.uuid4())"`

### 2. Instance Names
- Use descriptive, unique names.
- Use only letters, numbers, and hyphens.
- Examples: `sales-company`, `support-01`

### 3. Webhooks
- Configure a webhook to receive events in real time.
- Use HTTPS in production.
- Validate incoming events.
- Return status 200 quickly.

### 4. Management
- Monitor instance status regularly.
- Configure automatic reconnection if needed.
- Keep logs for debugging.
- Use advanced settings as needed.

---

## Common Errors

### `not authorized`
**Cause**: Incorrect or missing API key.
**Solution**:
- Administrative routes: Use `GLOBAL_API_KEY`.
- Operational routes: Use the instance token.

### `instance not found`
**Cause**: The instance does not exist or the token is incorrect.
**Solution**: Confirm the instance was created and that you are using the correct token.

### `name is required`
**Cause**: A required field was not sent.
**Solution**: Include all required fields in the body.

### QR Code Expires
**Cause**: QR codes are valid for about 40 seconds.
**Solution**: Use `/instance/reconnect` to generate a new QR code.

### `session already logged in`
**Cause**: You tried to get a QR code for an instance that is already connected.
**Solution**: The instance is connected and does not need a QR code.

---

## Next Steps

- [Messages API](./api-messages.md) - Send different types of messages
- [Users API](./api-user.md) - Manage profile and contacts
- [Events System](../recursos-avancados/events-system.md) - Webhooks and events
- [Configuration](../fundamentos/configuration.md) - Environment variables

---

**Tip**: Use Swagger at `http://localhost:4000/swagger/index.html` to test endpoints interactively!
