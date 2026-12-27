# Calls API

Documentation for the endpoint used to manage WhatsApp calls.

## Table of Contents

- [Reject a Call](#reject-a-call)

---

## Reject a Call

Rejects an incoming WhatsApp call.

**Endpoint**: `POST /call/reject`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "callCreator": "5511999999999@s.whatsapp.net",
  "callId": "ABC123XYZ"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `callCreator` | string (JID) | ✅ Yes | JID of the caller |
| `callId` | string | ✅ Yes | Call ID |

**Note**: Call data (`callCreator` and `callId`) is received through a webhook when a call arrives. Capture these values from the `call` event and use them with this endpoint.

**Success Response (200)**:
```json
{
  "message": "success"
}
```

**Error Response (400)**:
```json
{
  "error": "invalid request body"
}
```

**Error Response (500)**:
```json
{
  "error": "instance not found"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/call/reject \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "callCreator": "5511999999999@s.whatsapp.net",
    "callId": "ABC123XYZ"
  }'
```

---

## Complete Automatic Rejection Flow

### 1. Receive a Call Event Through a Webhook

When someone calls your instance, you receive a webhook:

```json
{
  "event": "call",
  "instance": "my-instance",
  "data": {
    "id": "ABC123XYZ",
    "from": "5511999999999@s.whatsapp.net",
    "timestamp": "2025-11-11T10:30:00Z",
    "isVideo": false,
    "isGroup": false
  }
}
```

### 2. Reject Automatically

In your webhook receiver, when a call event arrives:
1. Capture `id` and `from` from the event.
2. Send a POST request to `/call/reject`.
3. Pass the captured values as `callId` and `callCreator`.

This rejects calls automatically as soon as they arrive.

### 3. Selective Rejection

To reject calls only from unauthorized numbers:
1. Keep a list of allowed numbers.
2. When a call event arrives, check whether the number is on the list.
3. If it is not, reject the call using `/call/reject`.
4. If it is authorized, do nothing and let it ring.

---

## Use Cases

### 1. Reject All Calls

Useful for support accounts that respond only to messages:
1. Configure your webhook to receive call events.
2. When a `call` event arrives, reject it immediately.
3. Send a text message explaining that calls are not answered.

### 2. Business Hours

Reject calls outside working hours:
1. When a call event arrives, check the current time.
2. If it is outside business hours (for example, Monday to Friday, 9 a.m.–6 p.m.), reject it.
3. Send a message with your support hours.

### 3. Reject Video Calls

Accept audio calls only:
1. Check the `isVideo` field in the call event.
2. If it is `true`, reject the call.
3. Send a message asking the caller to make a voice call.

---

## Limitations and Notes

### WhatsApp Limitations

1. **Calls cannot be accepted through the API**: The WhatsApp Multi-Device API does not allow calls to be accepted programmatically. You can only reject them.
2. **Group calls**: Group calls also trigger the event, and the `isGroup` field is `true`.
3. **Timing**: Reject the call quickly. If you take too long, the call may end before the rejection is processed.

### Best Practices

1. **Respond to the webhook quickly**: Reject the call in under 2 seconds to avoid a timeout.
2. **Send an explanatory message**: After rejecting, tell the user why by sending a text message.
3. **Log rejected calls**: Keep a record for analysis, including date/time, number, call ID, and reason for rejection.
4. **Handle errors**: Handle possible rejection errors so a failed request does not block your webhook.

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `invalid request body` | Check the JSON format |
| 500 | `instance not found` | The instance is not connected |
| 500 | `error reject call` | The call does not exist or has already expired |

---

## Call Event Structure

When you receive a call webhook, its structure is:

```json
{
  "event": "call",
  "instance": "my-instance",
  "data": {
    "id": "ABC123XYZ",
    "from": "5511999999999@s.whatsapp.net",
    "timestamp": "2025-11-11T10:30:00Z",
    "isVideo": false,
    "isGroup": false,
    "status": "ringing"
  }
}
```

**Fields**:
- `id`: Unique call ID (use as `callId`)
- `from`: JID of the caller (use as `callCreator`)
- `timestamp`: When the call started
- `isVideo`: Whether it is a video call (`true`) or audio call (`false`)
- `isGroup`: Whether it is a group call
- `status`: Call status (`ringing`, `timeout`, `reject`)

---

## Webhook Configuration

To receive call events, configure the webhook:

```env
WEBHOOK_URL=https://your-server.com/webhook
```

Make sure your server:
1. Accepts POST requests.
2. Responds quickly (under 5 seconds).
3. Returns status 200 to confirm receipt.

---

## Next Steps

- [Events System](../recursos-avancados/events-system.md) - Configure webhooks
- [Messages API](./api-messages.md) - Send a message after rejecting a call
- [Users API](./api-user.md) - Manage contacts
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
