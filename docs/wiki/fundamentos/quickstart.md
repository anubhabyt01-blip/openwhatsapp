# Quickstart

Hands-on tutorial for configuring your first WhatsApp instance and sending messages through Evolution GO.

## Prerequisites

- Evolution GO installed and running
- API key configured (`GLOBAL_API_KEY`)
- Smartphone with WhatsApp active

If you have not installed it yet, see the [Installation Guide](./installation.md).

---

## 1. Check the API

Confirm that the server is responding:

```bash
curl http://localhost:4000/server/ok
```

**Expected response:**
```json
{
  "status": "ok"
}
```

---

## 2. Create an Instance

An instance represents a unique WhatsApp connection. Create your first one:

```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-GLOBAL-API-KEY" \
  -d '{
    "name": "minha-instancia",
    "token": "token-secreto-da-instancia"
  }'
```

> **Important:**
> - `apikey` header: Use the `GLOBAL_API_KEY` configured on the server
> - `token`: Create a unique token for this instance (it will authenticate requests for this instance)
> - `name`: A name that identifies the instance

**Response:**
```json
{
  "message": "success",
  "data": {
    "instanceId": "uuid-gerado",
    "name": "minha-instancia",
    "token": "token-secreto-da-instancia",
    "status": "created"
  }
}
```

The instance has been created, but it is not yet authenticated with WhatsApp.

---

## 3. Authenticate with a QR Code

### Start the Connection

```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```

> **Note:** Now use the instance `token` in the `apikey` header (not the `GLOBAL_API_KEY`).

### Get the QR Code

**In a browser:**
```
http://localhost:4000/instance/qr
```
(with the header `apikey: token-secreto-da-instancia`)

**Through the API:**
```bash
curl "http://localhost:4000/instance/qr" \
  -H "apikey: token-secreto-da-instancia"
```

### Scan in WhatsApp

1. Open WhatsApp on your smartphone
2. Go to **More options (⋮)** → **Linked devices**
3. Tap **Link a device**
4. Scan the displayed QR code

The connection should be established in about 10 seconds.

---

## 4. Check the Status

Confirm that the instance is connected:

```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: token-secreto-da-instancia"
```

**Response when connected:**
```json
{
  "message": "success",
  "data": {
    "instanceId": "uuid-da-instancia",
    "name": "minha-instancia",
    "status": "open",
    "profilePictureUrl": "https://...",
    "profileName": "Profile Name"
  }
}
```

**Possible statuses:**
- `created` - Instance created and waiting for authentication
- `connecting` - Connection is in progress
- `open` - Connected and operational
- `close` - Disconnected

---

## 5. Send a Message

### Text Message

```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia" \
  -d '{
    "number": "5511999999999",
    "text": "Test message via Evolution GO"
  }'
```

> **Note:** The instance is identified by the token in the `apikey` header. You do not need to send `instanceName` in the body.

**Phone number format:**
- Country calling code + area code + number (digits only)
- Brazil example: `5511999999999` (55=Brazil, 11=São Paulo)

**Response:**
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0...",
    "status": "sent"
  }
}
```

### Message with Media

```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia" \
  -d '{
    "number": "5511999999999",
    "mediaUrl": "https://exemplo.com/imagem.jpg",
    "caption": "Image caption"
  }'
```

### Message with a Document

```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia" \
  -d '{
    "number": "5511999999999",
    "mediaUrl": "https://exemplo.com/documento.pdf",
    "fileName": "relatorio.pdf"
  }'
```

---

## Instance Management

### List Instances

```bash
curl "http://localhost:4000/instance/all" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

> **Note:** Use the `GLOBAL_API_KEY` to list all instances.

### Instance Details

```bash
curl "http://localhost:4000/instance/info/uuid-da-instancia" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

> **Note:** Use the instance `instanceId` (UUID) in the URL.

### Disconnect

```bash
curl -X POST http://localhost:4000/instance/disconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```

### Reconnect (New QR Code)

```bash
curl -X POST http://localhost:4000/instance/reconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```

### Delete

```bash
curl -X DELETE "http://localhost:4000/instance/delete/uuid-da-instancia" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

> **Note:** Use the `GLOBAL_API_KEY` and the instance `instanceId` (UUID) to delete it.

---

## Interactive Documentation (Swagger)

Open the Swagger interface to explore and test all endpoints:

```
http://localhost:4000/swagger/index.html
```

**Steps:**
1. Click **Authorize** at the top of the page
2. Enter your API key
3. Confirm authentication
4. Explore and test the available endpoints

---

## Troubleshooting

### QR Code Expires

A QR code is valid for a limited time (about 60 seconds). If it expires:

```bash
curl -X POST http://localhost:4000/instance/reconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```

### Instance Not Found

Check that you are using the correct token:

```bash
# List all instances
curl "http://localhost:4000/instance/all" \
  -H "apikey: YOUR-GLOBAL-API-KEY"
```

### Message Not Delivered

**Checks:**

1. **Connection status:**
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: token-secreto-da-instancia"
```
The status must be `open`.

2. **Phone number format:**
   - Digits only (no spaces, hyphens, or symbols)
   - Include the country calling code and area code
   - Confirm the number exists on WhatsApp

3. **Server logs:**
```bash
docker-compose logs -f evolution-go
```

### Authentication Error

Check that you are sending the correct header:
```bash
-H "apikey: your-key-here"
```

Confirm the key configured in `docker-compose.yml` or `.env`.

---

## Next Steps

### API Documentation

- **[Messages API](../guias-api/api-messages.md)** - All message types
- **[Groups API](../guias-api/api-groups.md)** - Group management
- **[Users API](../guias-api/api-user.md)** - Profiles and contacts
- **[Complete Reference](../referencia/api-reference.md)** - All endpoints

### Advanced Features

- **[Event System](../recursos-avancados/events-system.md)** - Webhooks and queues
- **[Media Storage](../recursos-avancados/media-storage.md)** - Media storage

### Deployment and Security

- **[Configuration](./configuration.md)** - Environment variables
- **[Docker Deployment](../deploy-producao/docker-deployment.md)** - Production deployment
- **[Security](../deploy-producao/security.md)** - Security best practices

---

**Evolution GO Documentation v1.0**
