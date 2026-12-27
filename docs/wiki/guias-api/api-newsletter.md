# Newsletters API

Documentation for the endpoints used to manage WhatsApp Newsletters (Channels).

## 📋 Contents

- [Create a Newsletter](#create-a-newsletter)
- [List Subscribed Newsletters](#list-subscribed-newsletters)
- [Newsletter Information](#newsletter-information)
- [Get a Newsletter by Link](#get-a-newsletter-by-link)
- [Subscribe to a Newsletter](#subscribe-to-a-newsletter)
- [List Messages](#list-messages)

---

## What Are Newsletters?

**Newsletters**, also called **Channels**, are a WhatsApp feature for one-way message broadcasts, similar to a broadcast channel.

**Features**:
- **One-way broadcasting**: Only admins post; followers can only read
- **No follower limit**: Unlike groups (1024) or broadcast lists (256)
- **Privacy**: Followers cannot see who else follows the channel
- **Reactions**: Followers can react to messages
- **Public or private content**: Configurable

---

## Create a Newsletter

Creates a new WhatsApp channel (newsletter).

**Endpoint**: `POST /newsletter/create`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "name": "Company News",
  "description": "Official channel for announcements and updates"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | ✅ Yes | Channel name |
| `description` | string | ❌ No | Channel description |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "ID": "120363XXXXXXXXXX@newsletter",
    "Name": "Company News",
    "Description": "Official channel for announcements and updates",
    "SubscriberCount": 0,
    "CreationTime": 1699000000,
    "Settings": {
      "ReactionCodes": ["👍", "❤️", "😂", "😮", "😢", "🙏"]
    },
    "ThreadMetadata": {
      "CreationTime": 1699000000
    }
  }
}
```

**Response fields**:
- `ID`: Unique channel JID (format @newsletter)
- `Name`: Channel name
- `Description`: Description
- `SubscriberCount`: Number of followers
- `Settings.ReactionCodes`: Allowed reactions

**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "name": "Deals Channel",
    "description": "Exclusive promotions and deals"
  }'
```

---

## List Subscribed Newsletters

Lists all channels you follow.

**Endpoint**: `GET /newsletter/list`

**Headers**:
```
apikey: YOUR-API-KEY
```

**Success Response (200)**:
```json
{
  "message": "success",
  "data": [
    {
      "ID": "120363XXXXXXXXXX@newsletter",
      "Name": "Deals Channel",
      "Description": "Exclusive promotions",
      "SubscriberCount": 1523,
      "Role": "SUBSCRIBER",
      "Settings": {
        "ReactionCodes": ["👍", "❤️", "😂"]
      }
    },
    {
      "ID": "120363YYYYYYYYYY@newsletter",
      "Name": "Tech News",
      "Description": "The latest technology updates",
      "SubscriberCount": 5420,
      "Role": "OWNER",
      "Settings": {
        "ReactionCodes": ["👍", "❤️"]
      }
    }
  ]
}
```

**Possible roles**:
- `OWNER`: You created and own the channel
- `ADMIN`: You are an administrator
- `SUBSCRIBER`: You are a follower

**cURL example**:
```bash
curl -X GET http://localhost:4000/newsletter/list \
  -H "apikey: YOUR-API-KEY"
```

---

## Newsletter Information

Gets detailed information about a specific channel.

**Endpoint**: `POST /newsletter/info`

**Body**:
```json
{
  "jid": "120363XXXXXXXXXX@newsletter"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string (JID) | ✅ Yes | Channel JID |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "ID": "120363XXXXXXXXXX@newsletter",
    "State": "ACTIVE",
    "Name": "Deals Channel",
    "Description": "Exclusive promotions",
    "SubscriberCount": 1523,
    "VerificationState": "VERIFIED",
    "Role": "SUBSCRIBER",
    "Settings": {
      "ReactionCodes": ["👍", "❤️", "😂", "😮", "😢", "🙏"]
    },
    "ThreadMetadata": {
      "CreationTime": 1699000000
    },
    "ViewerMetadata": {
      "MuteState": "UNMUTED",
      "ViewerRole": "SUBSCRIBER"
    }
  }
}
```

**Additional fields**:
- `State`: ACTIVE, SUSPENDED, GEOSUSPENDED
- `VerificationState`: VERIFIED (verified channel) or not verified
- `ViewerMetadata.MuteState`: MUTED or UNMUTED

**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/info \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter"
  }'
```

---

## Get a Newsletter by Link

Gets channel information from its invite link.

**Endpoint**: `POST /newsletter/link`

**Body**:
```json
{
  "key": "ABC123XYZ"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `key` | string | ✅ Yes | Invite link code |

**Note**: The `key` is the part after `https://whatsapp.com/channel/` in the channel link.

**Example link**:
```
https://whatsapp.com/channel/ABC123XYZ
                              ↑
                          This is the key
```

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "ID": "120363XXXXXXXXXX@newsletter",
    "Name": "Public Channel",
    "Description": "Our official channel",
    "SubscriberCount": 2547,
    "VerificationState": "VERIFIED",
    "Settings": {
      "ReactionCodes": ["👍", "❤️"]
    }
  }
}
```

**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/link \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "key": "ABC123XYZ"
  }'
```

---

## Subscribe to a Newsletter

Follows a WhatsApp channel.

**Endpoint**: `POST /newsletter/subscribe`

**Body**:
```json
{
  "jid": "120363XXXXXXXXXX@newsletter"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string (JID) | ✅ Yes | Channel JID |

**Note**: To get the JID, first use `/newsletter/link` with the invite code.

**Success Response (200)**:
```json
{
  "message": "success"
}
```

**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/subscribe \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter"
  }'
```

---

## List Messages

Gets messages from a channel.

**Endpoint**: `POST /newsletter/messages`

**Body**:
```json
{
  "jid": "120363XXXXXXXXXX@newsletter",
  "count": 20,
  "before_id": 0
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string (JID) | ✅ Yes | Channel JID |
| `count` | int | ❌ No | Number of messages (default: 20, max: 100) |
| `before_id` | int | ❌ No | Message ID for pagination (0 = most recent) |

**Pagination**: Use the `ServerID` of the last message as `before_id` to fetch older messages.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": [
    {
      "MessageServerID": 12345,
      "ViewsCount": 1234,
      "Message": {
        "conversation": "Welcome to our channel!"
      },
      "ReactionCounts": {
        "👍": 45,
        "❤️": 89
      }
    },
    {
      "MessageServerID": 12344,
      "ViewsCount": 2156,
      "Message": {
        "imageMessage": {
          "url": "https://...",
          "caption": "Unmissable promotion!"
        }
      },
      "ReactionCounts": {
        "👍": 124,
        "😮": 23
      }
    }
  ]
}
```

**Response fields**:
- `MessageServerID`: Unique message ID
- `ViewsCount`: Number of views
- `Message`: Message content (text, image, etc.)
- `ReactionCounts`: Count for each reaction

**cURL examples**:
```bash
# Fetch the latest 20 messages
curl -X POST http://localhost:4000/newsletter/messages \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter",
    "count": 20
  }'

# Fetch the previous 20 messages (pagination)
curl -X POST http://localhost:4000/newsletter/messages \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter",
    "count": 20,
    "before_id": 12340
  }'
```

---

## Complete Workflows

### 1. Create and Configure a Channel

```bash
# 1. Create a channel
NEWSLETTER_JID=$(curl -s -X POST http://localhost:4000/newsletter/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "name": "Special Offers",
    "description": "Exclusive promotions for you"
  }' | jq -r '.data.ID')

echo "Channel created: $NEWSLETTER_JID"

# 2. Get information
curl -X POST http://localhost:4000/newsletter/info \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d "{"jid": "$NEWSLETTER_JID"}"
```

### 2. Subscribe Using a Link

To subscribe to a channel using an invite link:

1. **Get channel information**:
   - Use `POST /newsletter/link` with the invite `key`
   - The response includes the name, description, follower count, and channel JID
2. **Subscribe**:
   - Use `POST /newsletter/subscribe` with the JID you received
   - A status 200 response means the subscription succeeded

### 3. Read Recent Messages

To fetch messages published in a channel:

1. Use `POST /newsletter/messages` with:
   - `jid`: Channel JID
   - `count`: Number of messages to fetch (for example, 20)
   - `before_id`: Previous message ID (use 0 for the latest messages)
2. The response includes these fields for each message:
   - `MessageServerID`: Message ID
   - `ViewsCount`: Number of views
   - `Message`: Message content
   - `ReactionCounts`: Reaction counts by emoji

---

## Use Cases

### 1. Company / Brand

- **Launches**: Announce new products
- **Promotions**: Share exclusive offers
- **Updates**: Corporate announcements
- **Blog**: Share articles

### 2. Influencer / Content Creator

- **Exclusive content**: Posts for followers
- **Behind the scenes**: Photos and videos from behind the scenes
- **Announcements**: New videos, live streams, and events

### 3. Media / Journalism

- **News**: Breaking news
- **Analysis**: Opinion pieces
- **Entertainment**: Exclusive content

### 4. Education

- **Tips**: Educational content
- **Classes**: Links to live classes
- **Materials**: Share PDFs and links

---

## Send Messages to a Channel

To send messages to your channel, use the regular **Messages API**, passing the channel JID:

```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "120363XXXXXXXXXX@newsletter",
    "text": "🔥 Flash sale! 50% OFF all products!"
  }'
```

Works with all message types:
- Text
- Image
- Video
- Document
- Location
- Poll

---

## Limitations and Notes

### Permissions

- **Create a channel**: Any user
- **Post**: OWNER and ADMIN only
- **View messages**: All followers
- **React**: All followers (if allowed)

### WhatsApp Limitations

| Aspect | Limit |
|--------|-------|
| Number of followers | Unlimited |
| Messages per day | Not documented |
| Description length | ~255 characters |
| Reactions | Up to 7 configurable emojis |

### Newsletter vs. Group vs. Broadcast List

| Aspect | Newsletter | Group | Broadcast List |
|--------|------------|-------|----------------|
| Followers | Unlimited | 1024 | 256 |
| Communication | One-way | Two-way | One-way |
| Privacy | Anonymous | Everyone sees everyone | Anonymous |
| Reactions | Yes | Yes | No |
| Replies | No | Yes | Yes (private) |

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `name is required` | Provide the channel name |
| 400 | `jid is required` | Provide the channel JID |
| 400 | `key is required` | Provide the invite link code |
| 500 | `instance not found` | The instance is not connected |
| 500 | `error create newsletter` | Creation failed (try a different name) |
| 500 | `error list newsletter` | Failed to fetch channels |

---

## Best Practices

### 1. Use a Clear Name and Description

```json
{
  "name": "Tech News Daily",
  "description": "The latest technology news every day at 9 AM"
}
```

### 2. Post Consistently

- Set a frequency (daily, weekly)
- Keep a regular schedule
- Let followers know if you are taking a break

### 3. Publish Quality Content

- Keep text concise
- Use high-quality images
- Share relevant information
- Avoid spam

### 4. Encourage Engagement

- Use polls
- Allow relevant reactions
- Answer questions (in other channels)

### 5. Promote the Channel

Share the channel link:
```
https://whatsapp.com/channel/ABC123XYZ
```

---

## Next Steps

- [Messages API](./api-messages.md) - Send content to the channel
- [Groups API](./api-groups.md) - Compare with groups
- [Communities API](./api-community.md) - Organize multiple channels
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
