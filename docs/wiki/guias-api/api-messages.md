# Messages API

Complete documentation for the endpoints used to send WhatsApp messages.

## 📋 Table of Contents

### Send Messages
- [Send Text](#send-text)
- [Send Link with Preview](#send-link-with-preview)
- [Send Media](#send-media)
- [Send Poll](#send-poll)
- [Send Sticker](#send-sticker)
- [Send Location](#send-location)
- [Send Contact](#send-contact)
- [Send Buttons](#send-buttons) ➡️ **See [Interactive Messages API](api-interactive.md#send-buttons)**
- [Send Lists](#send-lists) ➡️ **See [Interactive Messages API](api-interactive.md#send-list)**
- [Send Carousels](#send-carousels) ➡️ **See [Interactive Messages API](api-interactive.md#send-carousel)**

### Message Management
- [React to a Message](#react-to-a-message)
- [Mark as Read](#mark-as-read)
- [Edit Message](#edit-message)
- [Delete Message](#delete-message)
- [Presence in the Chat](#presence-in-the-chat)
- [Download Media](#download-media)
- [Message Status](#message-status)

---

## Send Messages

### Send Text

Sends a simple text message.

**Endpoint**: `POST /send/text`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "number": "5511999999999",
  "text": "Hello! How can I help you?",
  "id": "msg-custom-123",
  "delay": 1000,
  "mentionedJid": "5511888888888@s.whatsapp.net",
  "mentionAll": false,
  "formatJid": true,
  "quoted": {
    "messageId": "BAE5...",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number (format: country code + area code + number) |
| `text` | string | ✅ Yes | Message text |
| `id` | string | ❌ No | Custom message ID (if empty, it is generated automatically) |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `mentionedJid` | string | ❌ No | JID of the user to mention |
| `mentionAll` | bool | ❌ No | Mention all participants (groups only) |
| `formatJid` | bool | ❌ No | Automatically format the number (default: true) |
| `quoted` | object | ❌ No | Message to quote |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "ServerID": 12345,
      "Timestamp": "2025-11-11T10:30:00Z",
      "Type": "ExtendedTextMessage"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "phone number is required"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "text": "Hello! This is a test message."
  }'
```

---

### Send Link with Preview

Sends a message with a link preview (title, description, image).

**Endpoint**: `POST /send/link`

**Body**:
```json
{
  "number": "5511999999999",
  "text": "Check out this article: https://example.com/article",
  "title": "Link Title",
  "url": "https://example.com/article",
  "description": "Description of the content",
  "imgUrl": "https://example.com/image.jpg"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `text` | string | ✅ Yes | Text with URL |
| `title` | string | ❌ No | Link preview title (extracted automatically if empty) |
| `url` | string | ❌ No | Link URL |
| `description` | string | ❌ No | Description (extracted automatically if empty) |
| `imgUrl` | string | ❌ No | Link preview image URL |

**Note**: If `title`, `description`, or `imgUrl` are not provided, the system will attempt to extract them automatically from the Open Graph tags of the URL.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ExtendedTextMessage"
    }
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/link \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "text": "See this news: https://g1.globo.com/tecnologia"
  }'
```

---

### Send Media

Sends images, videos, audio, or documents. Supports sending via **URL** or **file upload** (multipart/form-data).

**Endpoint**: `POST /send/media`

#### Option 1: Send by URL

**Body (JSON)**:
```json
{
  "number": "5511999999999",
  "url": "https://example.com/image.jpg",
  "type": "image",
  "caption": "Check out this image!",
  "filename": "photo.jpg"
}
```

#### Option 2: Send File (multipart/form-data)

**Body (form-data)**:
```
number: 5511999999999
type: image
caption: Check out this image!
filename: photo.jpg
file: [binary file]
delay: 0
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `type` | string | ✅ Yes | Type: `image`, `video`, `audio`, `document` |
| `url` | string | ✅ Yes (URL) | Media URL (if not sending a file) |
| `file` | binary | ✅ Yes (file) | Binary file (if not sending a URL) |
| `caption` | string | ❌ No | Media caption |
| `filename` | string | ❌ No | File name |

**Supported Media Types**:

| Type | Accepted Format | Notes |
|------|-----------------|-------|
| `image` | JPG, PNG, WebP | WebP is converted to JPG |
| `video` | MP4 | MP4 only |
| `audio` | OGG | Converted to Opus (PTT) automatically |
| `document` | OGG | Any file type |

**Note**: The system automatically converts audio to Opus (PTT format, WhatsApp style). Prefer local conversion (ffmpeg) or the API converter (configurable via `API_AUDIO_CONVERTER`).

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ImageMessage"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "Invalid file format: 'image/gif'. Only 'image/jpeg', 'image/png' and 'image/webp' are accepted"
}
```

**cURL Example (URL)**:
```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "url": "https://example.com/product.jpg",
    "type": "image",
    "caption": "New product available!"
  }'
```

**cURL Example (File)**:
```bash
curl -X POST http://localhost:4000/send/media \
  -H "apikey: YOUR-API-KEY" \
  -F "number=5511999999999" \
  -F "type=image" \
  -F "caption=Photo sent" \
  -F "file=@/path/to/image.jpg"
```

---

### Send Poll

Creates a poll with multiple options.

**Endpoint**: `POST /send/poll`

**Body**:
```json
{
  "number": "5511999999999",
  "question": "What is your preferred time?",
  "maxAnswer": 1,
  "options": [
    "Morning (8am-12pm)",
    "Afternoon (1pm-6pm)",
    "Night (7pm-10pm)"
  ]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `question` | string | ✅ Yes | Poll question |
| `options` | array | ✅ Yes | Options (minimum 2) |
| `maxAnswer` | int | ❌ No | Maximum number of answers allowed |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "PollCreationMessage"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "minimum 2 options are required"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/poll \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "question": "Which plan do you prefer?",
    "maxAnswer": 1,
    "options": ["Basic", "Intermediate", "Premium"]
  }'
```

---

### Send Sticker

Sends a sticker via URL.

**Endpoint**: `POST /send/sticker`

**Body**:
```json
{
  "number": "5511999999999",
  "sticker": "https://example.com/sticker.webp"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `sticker` | string | ✅ Yes | Image URL (converted to WebP automatically) |

**Note**: The system automatically converts the image to WebP format (WhatsApp sticker style).

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "StickerMessage"
    }
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/sticker \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "sticker": "https://example.com/sticker.png"
  }'
```

---

### Send Location

Sends a geographic location.

**Endpoint**: `POST /send/location`

**Body**:
```json
{
  "number": "5511999999999",
  "name": "Central Office",
  "address": "Av. Paulista, 1000 - São Paulo, SP",
  "latitude": -23.5505199,
  "longitude": -46.6333094
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `latitude` | float64 | ✅ Yes | Location latitude |
| `longitude` | float64 | ✅ Yes | Location longitude |
| `name` | string | ✅ Yes | Location name |
| `address` | string | ✅ Yes | Location address |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "LocationMessage"
    }
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/location \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "name": "Municipal Theater",
    "address": "Ramos de Azevedo Square, São Paulo",
    "latitude": -23.5454614,
    "longitude": -46.6369813
  }'
```

---

### Send Contact

Sends a contact card (vCard).

**Endpoint**: `POST /send/contact`

**Body**:
```json
{
  "number": "5511999999999",
  "vcard": {
    "fullName": "John Smith",
    "phone": "5511888888888",
    "organization": "Company LTDA"
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `vcard.fullName` | string | ✅ Yes | Contact full name |
| `vcard.phone` | string | ✅ Yes | Contact phone number |
| `vcard.organization` | string | ❌ No | Company/organization |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ContactMessage"
    }
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/contact \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "vcard": {
      "fullName": "Maria Santos",
      "phone": "5511777777777",
      "organization": "Sales LTDA"
    }
  }'
```

---

### Send Buttons

> ⚠️ **DEPRECATED ENDPOINT**
>
> This endpoint **does not work anymore**. WhatsApp discontinued the use of interactive buttons for accounts that do not have the official WhatsApp Business API.
>
> **Alternative**:
> - Use **Polls** to collect responses
> - Use **text messages** with instructions
> - For advanced solutions, migrate to the official WhatsApp Business API

~~Sends a message with interactive buttons. Supports different button types.~~

**Endpoint**: ~~`POST /send/button`~~

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Choose an option",
  "description": "Select what you want to do",
  "footer": "Powered by Evolution GO",
  "buttons": [
    {
      "type": "reply",
      "displayText": "View Products",
      "id": "btn_products"
    },
    {
      "type": "url",
      "displayText": "Official Website",
      "url": "https://example.com"
    },
    {
      "type": "call",
      "displayText": "Call",
      "phoneNumber": "5511999999999"
    }
  ]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `title` | string | ✅ Yes | Message title |
| `description` | string | ✅ Yes | Message description/body |
| `footer` | string | ✅ Yes | Message footer |
| `buttons` | array | ✅ Yes | Array of buttons (max 3 for reply type) |

**Button Types**:

| Type | Required Fields | Description | Limits |
|------|----------------|-------------|--------|
| `reply` | `displayText`, `id` | Reply button | Max 3, cannot be mixed with other types |
| `copy` | `displayText`, `copyCode` | Copy text | - |
| `url` | `displayText`, `url` | Open URL | - |
| `call` | `displayText`, `phoneNumber` | Call number | - |
| `pix` | `name`, `key`, `keyType`, `currency` | PIX payment (Brazil) | Cannot be combined with others |

**PIX Button**:
```json
{
  "type": "pix",
  "name": "Example Store",
  "key": "example@pix.com",
  "keyType": "email",
  "currency": "BRL"
}
```

PIX key types: `phone`, `email`, `cpf`, `cnpj`, `random` (EVP).

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ButtonMessage"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "maximum of 3 buttons of type 'reply' allowed"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "title": "Support",
    "description": "How can we help?",
    "footer": "24h Support",
    "buttons": [
      {"type": "reply", "displayText": "Talk to Sales", "id": "sales"},
      {"type": "reply", "displayText": "Technical Support", "id": "support"}
    ]
  }'
```

---

### Send Lists

> ⚠️ **DEPRECATED ENDPOINT**
>
> This endpoint **does not work anymore**. WhatsApp discontinued the use of interactive lists for accounts that do not have the official WhatsApp Business API.
>
> **Alternative**:
> - Use **Polls** to select options
> - Use **text messages** with instructions
> - For advanced solutions, migrate to the official WhatsApp Business API

~~Sends a message with an interactive list menu.~~

**Endpoint**: ~~`POST /send/list`~~

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Our Services",
  "description": "Select a service",
  "buttonText": "View Options",
  "footerText": "Support 24h",
  "sections": [
    {
      "title": "Plans",
      "rows": [
        {
          "title": "Basic Plan",
          "description": "R$ 29.90/month",
          "rowId": "basic_plan"
        },
        {
          "title": "Premium Plan",
          "description": "R$ 59.90/month",
          "rowId": "premium_plan"
        }
      ]
    },
    {
      "title": "Support",
      "rows": [
        {
          "title": "Talk to Attendant",
          "description": "Live chat",
          "rowId": "attendant"
        }
      ]
    }
  ]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `title` | string | ✅ Yes | Message title |
| `description` | string | ✅ Yes | Message description/body |
| `buttonText` | string | ✅ Yes | Text of the button that opens the list |
| `footerText` | string | ✅ Yes | Message footer |
| `sections` | array | ✅ Yes | List sections |

**Section Structure**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Section title |
| `rows` | array | ✅ Yes | Section rows |

**Row Structure**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Option title |
| `description` | string | ❌ No | Option description |
| `rowId` | string | ✅ Yes | Unique option ID |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ListMessage"
    }
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "title": "Main Menu",
    "description": "Choose a category",
    "buttonText": "View Menu",
    "footerText": "Delivery 24h",
    "sections": [
      {
        "title": "Dishes",
        "rows": [
          {"title": "Pizza", "description": "Starting at R$ 35", "rowId": "pizza"},
          {"title": "Hamburger", "description": "Starting at R$ 25", "rowId": "burger"}
        ]
      }
    ]
  }'
```

---

## Message Management

### React to a Message

Adds or removes a reaction (emoji) to a message.

**Endpoint**: `POST /message/react`

**Body**:
```json
{
  "number": "5511999999999",
  "reaction": "👍",
  "id": "3EB0C5A277F7F9B6C599",
  "fromMe": false,
  "participant": "5511888888888@s.whatsapp.net"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Chat number (individual or group) |
| `reaction` | string | ✅ Yes | Reaction emoji (or "remove" to remove) |
| `id` | string | ✅ Yes | Message ID to react to |
| `fromMe` | bool | ✅ Yes | Whether the message was sent by you (true/false) |
| `participant` | string | ❌ No | Participant JID (required in groups when fromMe=false) |

**Note**: To remove a reaction, use `"reaction": "remove"`.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ReactionMessage"
    }
  }
}
```

**cURL Example**:
```bash
# Add reaction
curl -X POST http://localhost:4000/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "reaction": "❤️",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'

# Remove reaction
curl -X POST http://localhost:4000/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "reaction": "remove",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'
```

---

### Mark as Read

Marks message(s) as read.

**Endpoint**: `POST /message/markread`

**Body**:
```json
{
  "number": "5511999999999",
  "id": [
    "3EB0C5A277F7F9B6C599",
    "3EB0C5A277F7F9B6C600"
  ]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Chat number |
| `id` | array | ✅ Yes | Array of message IDs to mark as read |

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
curl -X POST http://localhost:4000/message/markread \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "id": ["3EB0C5A277F7F9B6C599"]
  }'
```

---

### Edit Message

Edits the content of a sent message.

**Endpoint**: `POST /message/edit`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599",
  "message": "Edited message text"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |
| `messageId` | string | ✅ Yes | Message ID to edit |
| `message` | string | ✅ Yes | New message text |

**Note**: Only messages sent by you (`fromMe=true`) can be edited.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/message/edit \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599",
    "message": "Corrected message"
  }'
```

---

### Delete Message

Deletes a message for everyone (revoke).

**Endpoint**: `POST /message/delete`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `chat` | string | ✅ Yes | Chat JID |
| `messageId` | string | ✅ Yes | Message ID to delete |

**Note**: Only messages sent by you can be deleted. WhatsApp has a time limit for deleting messages (usually 1 hour).

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/message/delete \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```

---

### Presence in the Chat

Sets the presence status in the chat (typing, recording audio, online).

**Endpoint**: `POST /message/presence`

**Body**:
```json
{
  "number": "5511999999999",
  "state": "composing",
  "isAudio": false
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Chat number |
| `state` | string | ✅ Yes | State: `composing`, `paused`, `recording`, `available`, `unavailable` |
| `isAudio` | bool | ❌ No | If true, shows "recording audio" (only with state=composing) |

**Available States**:
- `composing` - Typing...
- `paused` - Stopped typing
- `recording` - Recording audio (use `isAudio=true`)
- `available` - Online
- `unavailable` - Offline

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
# Show "typing..."
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": false
  }'

# Show "recording audio..."
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": true
  }'

# Stop typing
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "state": "paused"
  }'
```

---

### Download Media

Downloads media from a received message and returns it as base64.

**Endpoint**: `POST /message/downloadmedia`

**Body**:
```json
{
  "message": {
    "imageMessage": {
      "url": "...",
      "mimetype": "image/jpeg",
      "fileSha256": "...",
      "fileLength": "..."
    }
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `message` | object | ✅ Yes | Complete message object (from webhook/event) |

**Supported Media Types**:
- `imageMessage` - Images
- `videoMessage` - Videos
- `audioMessage` - Audio
- `documentMessage` - Documents
- `stickerMessage` - Stickers (converted to PNG)

**Note**: The `message` object must be the same as received via webhook/event. It contains all information required for download (URL, encryption keys, etc.).

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "base64": "data:image/jpeg;base64,/9j/4AAQSkZJRg...",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/message/downloadmedia \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "message": {
      "imageMessage": {
        "url": "https://mmg.whatsapp.net/...",
        "mimetype": "image/jpeg",
        "fileSha256": "...",
        "fileLength": 123456
      }
    }
  }'
```

---

### Message Status

Checks the delivery/read status of a message in the database.

**Endpoint**: `POST /message/status`

**Body**:
```json
{
  "id": "3EB0C5A277F7F9B6C599"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | ✅ Yes | Message ID |

**Note**: Requires `DATABASE_SAVE_MESSAGES=true` to work. The system needs to store messages in the database.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "result": {
      "id": "3EB0C5A277F7F9B6C599",
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": true,
      "messageType": "conversation",
      "status": "READ",
      "timestamp": "2025-11-11T10:30:00Z"
    },
    "timestamp": "2025-11-11T10:31:00Z"
  }
}
```

**Possible Statuses**:
- `PENDING` - Sending
- `SENT` - Sent
- `DELIVERED` - Delivered
- `READ` - Read

**cURL Example**:
```bash
curl -X POST http://localhost:4000/message/status \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "id": "3EB0C5A277F7F9B6C599"
  }'
```

---

## Additional Resources

### Quoted Messages

To reply to or reference a message, add the `quoted` object to any send endpoint:

```json
{
  "number": "5511999999999",
  "text": "Replying to your message",
  "quoted": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

### Mentions in Groups

To mention users in groups, use `mentionedJid` or `mentionAll`:

```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "Hello @user, how are you?",
  "mentionedJid": "5511888888888@s.whatsapp.net"
}
```

Or mention everyone:

```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "@everyone Meeting at 3pm!",
  "mentionAll": true
}
```

### Delay and Presence

Show typing before sending:

```json
{
  "number": "5511999999999",
  "text": "Message with delay",
  "delay": 3000
}
```

This will show "typing..." for 3 seconds before sending the message.

### Number Verification

By default, the system verifies whether the number exists on WhatsApp before sending (configurable via `CHECK_USER_EXISTS`). If validation fails, messages are sent silently.

### Number Formatting

The `formatJid` parameter (default: true) automatically formats the number:
- Adds country-specific formats
- Adds `@s.whatsapp.net` suffix
- Validates formats

To send to JIDs already formatted (groups, etc.), use `formatJid: false`.

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `phone number is required` | Provide the `number` field |
| 400 | `message body is required` | Provide the `text` or content field |
| 400 | `minimum 2 options are required` | Polls need at least 2 options |
| 400 | `Invalid file format` | File format not supported |
| 500 | `instance not found` | Instance does not exist or is not connected |
| 500 | `client disconnected` | Instance disconnected, reconnect |
| 500 | `number X is not registered on WhatsApp` | Number does not exist on WhatsApp |

---

## Best Practices

### 1. Use Delay in Multiple Messages

When sending multiple messages sequentially, use the `delay` parameter to appear more natural:
- First message: `"delay": 1000` (1 second)
- Second message: `"delay": 2000` (2 seconds)
- Third message: `"delay": 1500` (1.5 seconds)

This simulates the time the person takes to type before sending the message.

### 2. Check Connection Status

Before sending messages in bulk, check whether the instance is connected:
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: INSTANCE-TOKEN"
```

### 3. Error Handling

Always handle HTTP 4xx (validation) and 5xx (server) errors:
- **400**: Validation error (required fields missing, invalid format)
- **500**: Server error (instance disconnected, invalid number, etc.)

Always check the status code and the `error` field in the JSON response.

### 4. Use Webhooks

To receive messages, configure webhooks instead of polling:
```env
WEBHOOK_URL=https://your-server.com/webhook
```

### 5. Media Conversion

For audio, configure a converter for better performance:
```env
API_AUDIO_CONVERTER=https://your-converter.com/convert
API_AUDIO_CONVERTER_KEY=your-key
```

---

## Next Steps

- [Users API](./api-user.md) - Manage profile and contacts
- [Groups API](./api-groups.md) - Create and manage groups
- [Events System](../recursos-avancados/events-system.md) - Receive webhooks
- [API Overview](../guias-api/api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
