# API Overview

Complete guide to using the Evolution GO REST API.

## Base URL

```
http://localhost:4000
```

## Authentication

All requests require the `apikey` header:

```bash
curl -H "apikey: YOUR-API-KEY" http://localhost:4000/endpoint
```

**API key types**:
- **GLOBAL_API_KEY**: Set in an environment variable and used for administrative operations (creating/deleting instances).
- **Instance token**: Set when creating an instance and used for instance operations (sending messages, connecting, etc.).

## Request Format

### Content-Type

```
Content-Type: application/json
```

### Request Example

```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: GLOBAL_API_KEY" \
  -d '{
    "name": "test",
    "token": "test-token-123"
  }'
```

## Response Format

### Success (HTTP 200/201)

```json
{
  "message": "success",
  "data": {
    "id": "uuid-abc-123",
    "name": "test",
    "token": "test-token-123",
    "connected": false
  }
}
```

### Error (HTTP 4xx/5xx)

```json
{
  "error": "Instance not found",
  "message": "The specified instance does not exist"
}
```

## HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 400 | Bad Request - Invalid data |
| 401 | Unauthorized - Invalid API key |
| 404 | Not Found - Resource not found |
| 500 | Internal Server Error - Server error |

## API Structure

The API is organized into modules:

### Instances
Manage WhatsApp connections.
- `POST /instance/create` - Create an instance
- `POST /instance/connect` - Connect using a QR code
- `GET /instance/status` - View status
- `DELETE /instance/delete/:id` - Delete an instance

### Messages
Send and manage messages.
- `POST /send/text` - Plain text
- `POST /send/link` - Link with preview
- `POST /send/media` - Media (image, video, audio, document)
- `POST /send/sticker` - Sticker
- `POST /send/location` - Location
- `POST /send/contact` - Contact
- `POST /send/poll` - Poll
- `POST /send/button` - Interactive buttons
- `POST /send/list` - Options list

### Manage Messages
Interact with sent and received messages.
- `POST /message/react` - React to a message
- `POST /message/markread` - Mark as read
- `POST /message/delete` - Delete for everyone
- `POST /message/edit` - Edit a message
- `POST /message/presence` - Set presence (typing, recording)
- `POST /message/downloadmedia` - Download media
- `POST /message/status` - View delivery status

### Users
Manage profiles and contacts.
- `POST /user/info` - User information
- `POST /user/check` - Check whether a number exists
- `POST /user/avatar` - Get avatar
- `GET /user/contacts` - List contacts
- `GET /user/privacy` - View privacy settings
- `POST /user/privacy` - Set privacy settings
- `POST /user/block` - Block a contact
- `POST /user/unblock` - Unblock a contact
- `GET /user/blocklist` - View blocked contacts
- `POST /user/profilePicture` - Change profile picture
- `POST /user/profileName` - Change name
- `POST /user/profileStatus` - Change status/about

### Groups
Manage WhatsApp groups.
- `GET /group/list` - List all groups
- `POST /group/create` - Create a group
- `POST /group/info` - Get group information
- `POST /group/invitelink` - Get an invite link
- `POST /group/photo` - Change group picture
- `POST /group/name` - Change group name
- `POST /group/description` - Change description
- `POST /group/participant` - Manage participants (add/remove/promote)
- `POST /group/join` - Join using a link
- `POST /group/leave` - Leave a group

### Chats
Manage conversations.
- `POST /chat/pin` - Pin a conversation
- `POST /chat/unpin` - Unpin a conversation
- `POST /chat/archive` - Archive a conversation
- `POST /chat/unarchive` - Unarchive a conversation
- `POST /chat/mute` - Mute notifications
- `POST /chat/unmute` - Turn notifications back on
- `POST /chat/history-sync` - Request history synchronization

### Labels
Organize conversations with labels.
- `POST /label/chat` - Add a label to a chat
- `POST /label/message` - Add a label to a message
- `POST /label/edit` - Create or edit a label
- `GET /label/list` - List all labels
- `POST /unlabel/chat` - Remove a label from a chat
- `POST /unlabel/message` - Remove a label from a message

### Calls
Manage calls.
- `POST /call/reject` - Reject a call

### Newsletters (Channels)
Manage newsletters/channels.
- `POST /newsletter/create` - Create a newsletter
- `GET /newsletter/list` - List newsletters
- `POST /newsletter/info` - Get newsletter information
- `POST /newsletter/link` - Get an invite link
- `POST /newsletter/subscribe` - Subscribe
- `POST /newsletter/messages` - View messages

### Communities
Manage communities.
- `POST /community/create` - Create a community
- `POST /community/add` - Add a group to a community
- `POST /community/remove` - Remove a group from a community

## Common Parameters

### number
WhatsApp number (country code + area code + number).
- Format: digits only
- Example: `"5511999999999"` (Brazil)
- Example: `"1234567890"` (USA)

## Number Formats

### Individual Number
```json
{
  "number": "5511999999999"
}
```

### Group
```json
{
  "number": "120363XXXXXXXXXX@g.us"
}
```

Evolution GO formats numbers automatically when needed.

## Pagination

Endpoints that return lists support pagination:

```bash
GET /endpoint?page=1&limit=50
```

## WebSocket

To receive events in real time over WebSocket:

```
ws://localhost:4000/ws?token=YOUR-API-KEY&instanceId=my-instance
```

## Webhooks

Configure webhooks with an environment variable:

```env
WEBHOOK_URL=https://your-server.com/webhook
```

Events are sent to the configured URL using POST.

## Rate Limiting

Rate limiting is not currently configured, but these limits are recommended:
- No more than 50 requests per second per instance.
- Wait for a response before sending the next message.

## Swagger/OpenAPI

Interactive documentation is available at:

```
http://localhost:4000/swagger/index.html
```

Swagger features:
- Test endpoints directly
- View all parameters
- See request/response examples
- Integrated authentication

## Practical Examples

### Create and Connect an Instance

```bash
# 1. Create an instance (uses GLOBAL_API_KEY)
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: GLOBAL_API_KEY" \
  -d '{
    "name": "sales",
    "token": "sales-token-123"
  }'

# 2. Connect (uses the instance token)
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: sales-token-123" \
  -d '{
    "webhookUrl": "https://my-server.com/webhook"
  }'

# 3. Get the QR code (uses the instance token)
curl -X GET http://localhost:4000/instance/qr \
  -H "apikey: sales-token-123"
```

### Send a Message with Media

```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: sales-token-123" \
  -d '{
    "number": "5511999999999",
    "url": "https://example.com/product.jpg",
    "type": "image",
    "caption": "Check out our product!"
  }'
```

### Create a Group

```bash
curl -X POST http://localhost:4000/group/create \
  -H "Content-Type: application/json" \
  -H "apikey: sales-token-123" \
  -d '{
    "name": "Sales Team",
    "participants": ["5511999999999", "5511888888888"]
  }'
```

## Best Practices

### 1. Validate Numbers
Use `/user/check` to verify that a number exists on WhatsApp.

### 2. Handle Errors
Always handle HTTP 4xx and 5xx errors.

### 3. Use Webhooks
To receive messages, configure webhooks instead of polling.

### 4. Use Multiple Instances
Use one instance per WhatsApp number.

### 5. Logs
Configure logs appropriately for debugging.

## Troubleshooting

### 401 Unauthorized
Check that the `apikey` is correct.

### 404 Instance not found
Make sure you created the instance first.

### Message Not Sent
1. Check the connection status.
2. Confirm the number format.
3. Check whether the number exists on WhatsApp.

## Next Steps

- [Instances API](./api-instances.md) - Manage instances
- [Messages API](./api-messages.md) - Send messages
- [Groups API](./api-groups.md) - Manage groups
- [Events System](../recursos-avancados/events-system.md) - Webhooks and events

---

**Tip**: Use Swagger to explore all available endpoints!
