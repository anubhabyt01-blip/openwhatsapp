# Chats API

Complete documentation for managing conversations (pin, archive, and mute).

## Table of Contents

- [Pin a Chat](#pin-a-chat)
- [Unpin a Chat](#unpin-a-chat)
- [Archive a Chat](#archive-a-chat)
- [Unarchive a Chat](#unarchive-a-chat)
- [Mute a Chat](#mute-a-chat)
- [Unmute a Chat](#unmute-a-chat)
- [Sync Chat History](#sync-chat-history)

---

## Pin a Chat

Pins a conversation to the top of the chat list.

**Endpoint**: `POST /chat/pin`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID (individual or group) |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Examples**:
```bash
# Pin an individual chat
curl -X POST http://localhost:4000/chat/pin \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'

# Pin a group
curl -X POST http://localhost:4000/chat/pin \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "120363XXXXXXXXXX@g.us"
  }'
```

---

## Unpin a Chat

Removes the pin from a conversation.

**Endpoint**: `POST /chat/unpin`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/chat/unpin \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```

---

## Archive a Chat

Moves a conversation to the archive.

**Endpoint**: `POST /chat/archive`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |

**Note**: Archived conversations do not appear in the main list, but they still receive messages.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/chat/archive \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```

---

## Unarchive a Chat

Returns an archived conversation to the main list.

**Endpoint**: `POST /chat/unarchive`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/chat/unarchive \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```

---

## Mute a Chat

Mutes notifications for a conversation for 1 hour.

**Endpoint**: `POST /chat/mute`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |

**Note**: Muting is fixed at **1 hour** (hard-coded in the code as `1*time.Hour`). To mute indefinitely, use the WhatsApp app.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/chat/mute \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```

---

## Unmute a Chat

Removes the mute from a conversation.

**Endpoint**: `POST /chat/unmute`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/chat/unmute \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```

---

## Sync Chat History

Requests synchronization of older message history (WhatsApp Multi-Device).

**Endpoint**: `POST /chat/history-sync`

**Body**:
```json
{
  "messageInfo": {
    "Chat": "5511999999999@s.whatsapp.net",
    "IsFromMe": false,
    "IsGroup": false,
    "ID": "3EB0C5A277F7F9B6C599",
    "Timestamp": "2025-11-11T10:00:00Z"
  },
  "count": 50
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `messageInfo` | object | ✅ Yes | Information about the reference message |
| `messageInfo.Chat` | string | ✅ Yes | Chat JID |
| `messageInfo.IsFromMe` | bool | ✅ Yes | Whether you sent the message |
| `messageInfo.IsGroup` | bool | ✅ Yes | Whether this is a group |
| `messageInfo.ID` | string | ✅ Yes | Reference message ID |
| `messageInfo.Timestamp` | string | ✅ Yes | Message timestamp |
| `count` | int | ✅ Yes | Number of messages to sync |

**Note**: This endpoint syncs older messages from WhatsApp Multi-Device history. A valid reference message is required.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Timestamp": "2025-11-11T10:30:00Z",
    "ID": "abc123",
    "ServerID": 12345
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/chat/history-sync \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "messageInfo": {
      "Chat": "5511999999999@s.whatsapp.net",
      "IsFromMe": false,
      "IsGroup": false,
      "ID": "3EB0C5A277F7F9B6C599",
      "Timestamp": "2025-11-11T10:00:00Z"
    },
    "count": 50
  }'
```

---

## Common Workflows

### Organize Priority Conversations

```bash
# 1. Pin important conversations
curl -X POST http://localhost:4000/chat/pin \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"chat": "5511999999999@s.whatsapp.net"}'

# 2. Archive old conversations
curl -X POST http://localhost:4000/chat/archive \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"chat": "5511888888888@s.whatsapp.net"}'
```

### Manage Notifications

```bash
# Temporarily mute a group (1 hour)
curl -X POST http://localhost:4000/chat/mute \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"chat": "120363XXXXXXXXXX@g.us"}'

# Turn notifications back on
curl -X POST http://localhost:4000/chat/unmute \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"chat": "120363XXXXXXXXXX@g.us"}'
```

### Clear the Chat List

```bash
# Archive multiple conversations
CHATS=("5511111111111@s.whatsapp.net" "5511222222222@s.whatsapp.net" "5511333333333@s.whatsapp.net")

for chat in "\${CHATS[@]}"; do
  curl -X POST http://localhost:4000/chat/archive \
    -H "Content-Type: application/json" \
    -H "apikey: YOUR-API-KEY" \
    -d "{"chat": "$chat"}"
done
```

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `chat is required` | Provide the `chat` field |
| 500 | `instance not found` | The instance is not connected |
| 500 | `invalid phone number` | Invalid JID format |

---

## Best Practices

### 1. Validate JIDs
Always use JIDs in the correct format:
- Individual chat: `5511999999999@s.whatsapp.net`
- Group: `120363XXXXXXXXXX@g.us`

### 2. Track Chat State
Keep track of chat state in your application:
- Record which chats are pinned, archived, and muted.
- A chat cannot be pinned and archived at the same time.
- WhatsApp automatically unarchives a chat when you pin it.

### 3. Temporary Muting
Remember that mute lasts only 1 hour. For permanent muting:
- Use the native WhatsApp app.
- Or implement logic to mute the chat again periodically.

### 4. Pinned Chat Limit
WhatsApp allows up to **3 chats** to be pinned. The API does not validate this, but it is a WhatsApp limitation.

### 5. History Sync
Use this carefully because syncing history consumes resources. Recommendations:
- Sync no more than **100 messages** at a time.
- Wait for a response before starting another sync.
- Use it only when needed (new installation or restore).

---

## Behavior Differences

### Pin vs. Archive
- **Pin**: Keeps a conversation at the top (up to 3).
- **Archive**: Removes it from the main list but keeps notifications.

### Mute vs. Archive
- **Mute**: Silences notifications while the chat remains visible.
- **Archive**: Hides the chat, but notifications continue unless it is also muted.

### Combine Actions
```bash
# Archive AND mute (to hide a chat completely)
curl -X POST http://localhost:4000/chat/archive ...
curl -X POST http://localhost:4000/chat/mute ...

# Pin (automatically unarchives)
curl -X POST http://localhost:4000/chat/pin ...
```

---

## Next Steps

- [Labels API](./api-labels.md) - Organize chats with labels
- [Messages API](./api-messages.md) - Manage messages
- [Groups API](./api-groups.md) - Manage groups
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
