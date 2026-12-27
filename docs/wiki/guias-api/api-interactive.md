# Interactive Messages API

Complete documentation for the endpoints used to send interactive WhatsApp messages: buttons, lists, and carousels. All endpoints are compatible with **Android**, **iOS (iPhone)**, and **WhatsApp Web/Desktop**.

## 📋 Table of Contents

- [Send Buttons](#send-buttons)
- [Send a List](#send-a-list)
- [Send a Carousel](#send-a-carousel)
- [ButtonClick Event (Tracking)](#buttonclick-event)
- [Button Types](#button-types)
- [Compatibility Notes](#compatibility-notes)

---

## Send Buttons

Sends a message with interactive buttons. Supports quick reply, URL, call, copy, and PIX buttons.

**Endpoint**: `POST /send/button`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Message Title",
  "description": "Message body text",
  "footer": "Footer text",
  "buttons": [
    {
      "type": "reply",
      "displayText": "Button Text",
      "id": "unique_identifier"
    }
  ],
  "delay": 1000,
  "quoted": {
    "messageId": "BAE5..."
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number (format: country code + area code + number) |
| `description` | string | ✅ Yes | Message body text |
| `buttons` | array | ✅ Yes | Array of buttons (see [Button Types](#button-types)) |
| `title` | string | ❌ No | Title shown in bold above the body |
| `footer` | string | ❌ No | Small footer text. **Do not send an empty value** |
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
      "ID": "3EB034D434158AD2CC0B9A",
      "Chat": "5511999999999@s.whatsapp.net",
      "Type": "ButtonMessage",
      "Timestamp": "2026-04-01T17:54:09Z"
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

### Example 1: Quick Reply Buttons

Maximum 3 buttons. Cannot be mixed with other types.

```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "title": "Support",
    "description": "How can we help you today?",
    "footer": "Reply by clicking a button",
    "buttons": [
      {"type": "reply", "displayText": "Technical Support", "id": "support"},
      {"type": "reply", "displayText": "Financial", "id": "financial"},
      {"type": "reply", "displayText": "Sales", "id": "sales"}
    ]
  }'
```

### Example 2: Mixed Buttons (URL + Call + Copy)

These can be freely combined with each other.

```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "title": "Our Channels",
    "description": "Choose how you want to contact us:",
    "footer": "Company XYZ",
    "buttons": [
      {"type": "url", "displayText": "Visit Website", "url": "https://company.com"},
      {"type": "call", "displayText": "Call Us", "phoneNumber": "+5511999999999"},
      {"type": "copy", "displayText": "Copy Email", "copyCode": "contact@company.com"}
    ]
  }'
```

### Example 3: PIX Button

Must be sent **alone**, without any other buttons.

```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "title": "PIX Payment",
    "description": "Make payment via PIX:",
    "buttons": [
      {
        "type": "pix",
        "currency": "BRL",
        "name": "Company XYZ LTDA",
        "keyType": "CNPJ",
        "key": "12345678000199"
      }
    ]
  }'
```

---

## Send a List

Sends a message with options organized into sections. The user taps the button to open the list and select an option.

**Endpoint**: `POST /send/list`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "number": "5511999999999",
  "title": "List Title",
  "description": "Message body text",
  "buttonText": "Button text that opens the list",
  "footerText": "Footer text",
  "sections": [
    {
      "title": "Section Name",
      "rows": [
        {
          "title": "Option Title",
          "description": "Option description",
          "rowId": "unique_identifier"
        }
      ]
    }
  ],
  "delay": 1000,
  "quoted": {
    "messageId": "BAE5..."
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `description` | string | ✅ Yes | Message body text |
| `sections` | array | ✅ Yes | Array of sections containing rows |
| `buttonText` | string | ❌ No | Text on the button that opens the list (default: "View Menu") |
| `title` | string | ❌ No | Bold title at the top |
| `footerText` | string | ❌ No | Footer text |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `mentionedJid` | string | ❌ No | JID of the user to mention |
| `mentionAll` | bool | ❌ No | Mention everyone (groups only) |
| `formatJid` | bool | ❌ No | Automatically format the number |
| `quoted` | object | ❌ No | Message to quote |

**Section Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Section name |
| `rows` | array | ✅ Yes | Array of section options |

**Row Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Option text |
| `description` | string | ❌ No | Option description |
| `rowId` | string | ✅ Yes | Unique ID for click tracking |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Chat": "5511999999999@s.whatsapp.net",
      "Type": "ListMessage",
      "Timestamp": "2026-04-01T18:00:00Z"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "sections are required"
}
```

### Example 1: Digital Menu

```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "title": "Digital Menu",
    "description": "Choose an item from our menu:",
    "buttonText": "View Menu",
    "footerText": "Restaurant XYZ",
    "sections": [
      {
        "title": "Main Dishes",
        "rows": [
          {"title": "Filet Mignon", "description": "With rice and potatoes - R$ 45.90", "rowId": "file_mignon"},
          {"title": "Grilled Salmon", "description": "With vegetables - R$ 52.90", "rowId": "salmon"},
          {"title": "Chicken Parmesan", "description": "With mashed potatoes - R$ 35.90", "rowId": "chicken"}
        ]
      },
      {
        "title": "Beverages",
        "rows": [
          {"title": "Natural Juice", "description": "Orange, Lemon or Passion Fruit - R$ 8.00", "rowId": "juice"},
          {"title": "Soda", "description": "350ml Can - R$ 6.00", "rowId": "soda"},
          {"title": "Mineral Water", "description": "500ml - R$ 4.00", "rowId": "water"}
        ]
      },
      {
        "title": "Desserts",
        "rows": [
          {"title": "Flan", "description": "R$ 12.00", "rowId": "flan"},
          {"title": "Petit Gateau", "description": "R$ 18.00", "rowId": "petit_gateau"}
        ]
      }
    ]
  }'
```

### Example 2: Services Menu

```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "description": "Select the desired service:",
    "buttonText": "View Services",
    "sections": [
      {
        "title": "Support",
        "rows": [
          {"title": "Talk to Attendant", "description": "Human support", "rowId": "attendant"},
          {"title": "FAQ", "description": "Frequently asked questions", "rowId": "faq"},
          {"title": "Open Ticket", "description": "Register occurrence", "rowId": "ticket"}
        ]
      }
    ]
  }'
```

---

## Send a Carousel

Sends a message with swipeable cards, each with an image, text, footer, and buttons. Ideal for product catalogs, plans, and portfolios.

**Endpoint**: `POST /send/carousel`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "number": "5511999999999",
  "body": "Main body text",
  "footer": "Main footer text",
  "cards": [
    {
      "header": {
        "title": "Card Title",
        "imageUrl": "https://image-url.com/photo.jpg"
      },
      "body": "Card body text",
      "footer": "Card footer",
      "buttons": [
        {
          "type": "REPLY",
          "displayText": "Button Text",
          "id": "tracking_id"
        }
      ]
    }
  ],
  "delay": 1000,
  "quoted": {
    "messageId": "BAE5..."
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `cards` | array | ✅ Yes | Array of cards (minimum 2, maximum ~10) |
| `body` | string | ❌ No | Main body text (above the cards) |
| `footer` | string | ❌ No | Main footer |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `formatJid` | bool | ❌ No | Automatically format the number |
| `quoted` | object | ❌ No | Message to quote |

**Card Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `header` | object | ✅ Yes | Card header (must contain an image) |
| `header.title` | string | ❌ No | Card title |
| `header.subtitle` | string | ❌ No | Card subtitle |
| `header.imageUrl` | string | ✅ Yes* | Card image URL |
| `header.videoUrl` | string | ❌ No | Video URL (alternative to image) |
| `body` | string | ✅ Yes | Card body text |
| `footer` | string | ❌ No | Card footer |
| `buttons` | array | ❌ No | Array of card buttons |

> ⚠️ **Important**: All cards **must** have an image (`imageUrl`) for the carousel to render correctly on all devices. JPEG thumbnails are generated automatically for instant loading.

**Card Button Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `type` | string | ❌ No | Button type: `REPLY`, `URL`, `CALL`, `COPY` (default: `REPLY`) |
| `displayText` | string | ✅ Yes | Visible button text |
| `id` | string | ✅ Yes* | Tracking ID (reply) or URL/phone number (url/call) |
| `copyCode` | string | ✅ Yes* | Text to copy (`COPY` only) |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Chat": "5511999999999@s.whatsapp.net",
      "Type": "InteractiveMessage",
      "Timestamp": "2026-04-01T18:30:00Z"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "cards are required (minimum 1)"
}
```

### Example 1: Product Catalog

```bash
curl -X POST http://localhost:4000/send/carousel \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "body": "Check out our featured products!",
    "footer": "XYZ Virtual Store",
    "cards": [
      {
        "header": {
          "title": "Smartphone Pro Max",
          "imageUrl": "https://placehold.co/600x400/1a1a2e/white?text=Smartphone"
        },
        "body": "6.7 AMOLED screen, 256GB, 108MP Camera.\nFrom R$ 4,999 to R$ 3,799!",
        "footer": "12x interest-free",
        "buttons": [
          {"type": "REPLY", "displayText": "Buy", "id": "buy_smartphone"},
          {"type": "URL", "displayText": "See Details", "id": "https://store.com/smartphone"}
        ]
      },
      {
        "header": {
          "title": "Notebook Ultra",
          "imageUrl": "https://placehold.co/600x400/16213e/white?text=Notebook"
        },
        "body": "Intel i7, 16GB RAM, SSD 512GB, 15.6 FHD screen.\nJust R$ 5,299!",
        "footer": "Free shipping",
        "buttons": [
          {"type": "REPLY", "displayText": "Buy", "id": "buy_notebook"},
          {"type": "URL", "displayText": "See Details", "id": "https://store.com/notebook"}
        ]
      },
      {
        "header": {
          "title": "Bluetooth Headphones",
          "imageUrl": "https://placehold.co/600x400/0f3460/white?text=Headphones"
        },
        "body": "Active noise cancellation, 30h battery.\nR$ 299.90",
        "footer": "Immediate shipping",
        "buttons": [
          {"type": "REPLY", "displayText": "Buy", "id": "buy_headphones"},
          {"type": "CALL", "displayText": "Call to Buy", "id": "+5511999999999"}
        ]
      }
    ]
  }'
```

### Example 2: Service Plans

```bash
curl -X POST http://localhost:4000/send/carousel \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "body": "Meet our plans:",
    "cards": [
      {
        "header": {
          "title": "Basic Plan",
          "imageUrl": "https://placehold.co/600x400/2ecc71/white?text=Basic"
        },
        "body": "Ideal for small businesses.\n- 1,000 messages/month\n- 1 instance\n- Email support\n\nR$ 97/month",
        "buttons": [
          {"type": "REPLY", "displayText": "Hire Basic", "id": "basic_plan"},
          {"type": "COPY", "displayText": "Copy Link", "copyCode": "https://plans.com/basic"}
        ]
      },
      {
        "header": {
          "title": "Pro Plan",
          "imageUrl": "https://placehold.co/600x400/3498db/white?text=Pro"
        },
        "body": "For growing businesses.\n- 10,000 messages/month\n- 5 instances\n- Priority support\n\nR$ 297/month",
        "buttons": [
          {"type": "REPLY", "displayText": "Hire Pro", "id": "pro_plan"},
          {"type": "COPY", "displayText": "Copy Link", "copyCode": "https://plans.com/pro"}
        ]
      },
      {
        "header": {
          "title": "Enterprise Plan",
          "imageUrl": "https://placehold.co/600x400/9b59b6/white?text=Enterprise"
        },
        "body": "Complete solution.\n- Unlimited messages\n- Unlimited instances\n- 24/7 support\n\nOn request",
        "buttons": [
          {"type": "REPLY", "displayText": "Request Quote", "id": "enterprise_plan"},
          {"type": "CALL", "displayText": "Talk to Sales", "id": "+5511999999999"}
        ]
      }
    ]
  }'
```

---

## ButtonClick Event

When a user clicks a button, selects a list item, or interacts with a carousel card, the API sends the `ButtonClick` event to all channels configured for the instance.

### Delivery Channels

- **Webhook** - HTTP callback to the configured URL
- **WebSocket** - Real-time event
- **RabbitMQ** - Queue message
- **NATS** - Topic message

### Requirement

The instance must have the `BUTTON_CLICK` or `MESSAGE` event enabled in its events configuration.

### Event Payload

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "support",
    "buttonText": "Technical Support",
    "type": "native_flow_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "John Smith",
    "messageId": "3EB034D434158AD2CC0B9A",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711990500,
    "extraData": {}
  },
  "instanceToken": "instance_token",
  "instanceId": "instance-uuid",
  "instanceName": "instance_name"
}
```

### Event Fields

| Field | Type | Description |
|-------|------|-------------|
| `buttonId` | string | ID of the clicked button/row (as defined when sending) |
| `buttonText` | string | Text shown on the button/row |
| `type` | string | Response type (see table below) |
| `phone` | string | Number of the user who clicked |
| `jid` | string | Full user JID |
| `pushName` | string | Contact name in WhatsApp |
| `messageId` | string | Response message ID |
| `chat` | string | Chat JID |
| `fromMe` | bool | Whether the message is from you |
| `timestamp` | int64 | Unix timestamp of the click |

### Response Types

| `type` value | Origin |
|--------------|--------|
| `native_flow_response` | Click on a button sent via `/send/button` or `/send/carousel` |
| `list_response` | Selection from a list sent via `/send/list` |
| `buttons_response` | Response to legacy buttons (ButtonsMessage) |
| `template_button_reply` | Response to template buttons |

### Example: Reply Button Clicked

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "sales",
    "buttonText": "Sales",
    "type": "native_flow_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "Maria Santos",
    "messageId": "3EB0XXXXXXXXXXXXXX",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711991000
  },
  "instanceToken": "test123",
  "instanceId": "4ee8ab07-8a67-42a8-a029-f382315912b1",
  "instanceName": "my_instance"
}
```

### Example: List Item Selected

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "file_mignon",
    "buttonText": "Filet Mignon",
    "type": "list_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "Peter Oliveira",
    "messageId": "3EB0XXXXXXXXXXXXXX",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711991500
  },
  "instanceToken": "test123",
  "instanceId": "4ee8ab07-8a67-42a8-a029-f382315912b1",
  "instanceName": "my_instance"
}
```

### Example: Carousel Button Clicked

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "buy_smartphone",
    "buttonText": "Buy",
    "type": "native_flow_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "Ana Costa",
    "messageId": "3EB0XXXXXXXXXXXXXX",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711992000
  },
  "instanceToken": "test123",
  "instanceId": "4ee8ab07-8a67-42a8-a029-f382315912b1",
  "instanceName": "my_instance"
}
```

---

## Button Types

### Summary by Endpoint

| Type | SendButton | SendCarousel | Required field |
|------|-----------|-------------|----------------|
| Reply | `"reply"` | `"REPLY"` (default) | `displayText`, `id` |
| URL | `"url"` | `"URL"` | `displayText`, `url` or `id` |
| Call | `"call"` | `"CALL"` | `displayText`, `phoneNumber` or `id` |
| Copy | `"copy"` | `"COPY"` | `displayText`, `copyCode` |
| PIX | `"pix"` | N/A | `currency`, `name`, `keyType`, `key` |

### Combination Rules

- **Reply**: Maximum 3 buttons. Cannot be mixed with other types in the same request.
- **PIX**: Must be sent **alone**, without other buttons.
- **URL / Call / Copy**: Can be freely combined with each other.
- **Carousel**: All types (except PIX) can be combined in the same card.
- **List**: Items do not have buttons. Use `rowId` for tracking.

### Structure of Each Type

**Reply** (Quick Response):
```json
{"type": "reply", "displayText": "Support", "id": "btn_support"}
```

**URL** (Opens a Link):
```json
{"type": "url", "displayText": "Visit Website", "url": "https://company.com"}
```

**Call** (Phone Call):
```json
{"type": "call", "displayText": "Call Now", "phoneNumber": "+5511999999999"}
```

**Copy** (Copy Text):
```json
{"type": "copy", "displayText": "Copy Code", "copyCode": "DISCOUNT20"}
```

**PIX** (Payment):
```json
{
  "type": "pix",
  "currency": "BRL",
  "name": "Company XYZ",
  "keyType": "CPF",
  "key": "12345678901"
}
```

PIX key types: `phone`, `email`, `cpf`, `cnpj`, `random` (EVP).

---

## Compatibility Notes

### Rules for Working on All Devices

| Rule | Detail |
|------|--------|
| Empty footer | **Do not** send an empty `footer` field. Omit it or provide text |
| Carousel images | **All** cards must have `imageUrl` to render correctly |
| Minimum cards | A carousel requires at least **2 cards** |
| Thumbnails | Generated automatically by the API (72px JPEG) for instant loading |
| Number format | Country code + area code + number, without special characters (`5511999999999`) |
| Groups | Use the group JID (e.g. `120363XXXXX@g.us`) |
| Quoted message | Add `"quoted": {"messageId": "ID"}` to the payload |

### Tested Compatibility

| Message Type | Android | iOS (iPhone) | WhatsApp Web |
|--------------|---------|-------------|--------------|
| Buttons (reply) | ✅ | ✅ | ✅ |
| Buttons (url) | ✅ | ✅ | ✅ |
| Buttons (call) | ✅ | ✅ | ✅ |
| Buttons (copy) | ✅ | ✅ | ✅ |
| Buttons (pix) | ✅ | ✅ | ✅ |
| List | ✅ | ✅ | ✅ |
| Carousel | ✅ | ✅ | ✅ |
