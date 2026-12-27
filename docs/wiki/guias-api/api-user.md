# Users API

Complete documentation for endpoints used to manage profiles, contacts, and privacy.

## Table of Contents

- [User Information](#user-information)
- [Check a WhatsApp User](#check-a-whatsapp-user)
- [User Avatar](#user-avatar)
- [List Contacts](#list-contacts)
- [Privacy](#privacy)
  - [Get Privacy Settings](#get-privacy-settings)
  - [Set Privacy Settings](#set-privacy-settings)
- [Contact Blocking](#contact-blocking)
  - [Block a Contact](#block-a-contact)
  - [Unblock a Contact](#unblock-a-contact)
  - [List Blocked Contacts](#list-blocked-contacts)
- [Profile](#profile)
  - [Change Profile Picture](#change-profile-picture)
  - [Change Name](#change-name)
  - [Change Status/About](#change-statusabout)

---

## User Information

Gets detailed information about one or more WhatsApp users.

**Endpoint**: `POST /user/info`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "number": ["5511999999999", "5511888888888"]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | array | ✅ Yes | Array of numbers to look up |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Users": {
      "5511999999999@s.whatsapp.net": {
        "VerifiedName": {
          "Certificate": {...},
          "Details": {
            "Serial": 123,
            "Issuer": "WhatsApp",
            "VerifiedName": "Verified Company LLC"
          }
        },
        "Status": "Hello! I am using WhatsApp.",
        "PictureID": "abc123",
        "Devices": ["5511999999999.0:1@s.whatsapp.net"],
        "LID": "lid_string"
      }
    }
  }
}
```

**Response fields**:
- `VerifiedName`: Verified name (businesses) or null
- `Status`: User's about/status text
- `PictureID`: Profile picture ID
- `Devices`: List of connected devices
- `LID`: Local ID, if available

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/info \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": ["5511999999999"]
  }'
```

---

## Check a WhatsApp User

Checks whether a number exists on WhatsApp and returns the correct JID for messaging.

**Endpoint**: `POST /user/check`

**Body**:
```json
{
  "number": ["5511999999999", "11999999999", "+55 11 99999-9999"],
  "formatJid": false
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | array | ✅ Yes | Array of numbers in any format |
| `formatJid` | bool | ❌ No | Format the number (default: false) |

**Important**: `formatJid=false` by default for checks. If the first format fails, the system automatically tries both formats.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Users": [
      {
        "Query": "5511999999999",
        "IsInWhatsapp": true,
        "JID": "5511999999999@s.whatsapp.net",
        "RemoteJID": "5511999999999@s.whatsapp.net",
        "LID": "lid_string",
        "VerifiedName": "Verified Company LLC"
      },
      {
        "Query": "5511888888888",
        "IsInWhatsapp": false,
        "JID": "",
        "RemoteJID": "5511888888888",
        "LID": null,
        "VerifiedName": ""
      }
    ]
  }
}
```

**Response fields**:
- `Query`: Original number checked
- `IsInWhatsapp`: Whether the number exists on WhatsApp
- `JID`: User JID (empty if the number does not exist)
- `RemoteJID`: Recommended JID for sending messages
- `LID`: Local ID
- `VerifiedName`: Verified name (businesses)

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/check \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": ["5511999999999", "11888888888"]
  }'
```

---

## User Avatar

Gets the URL of a user's profile picture.

**Endpoint**: `POST /user/avatar`

**Body**:
```json
{
  "number": "5511999999999",
  "preview": false
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | User's number |
| `preview` | bool | ❌ No | If true, returns a lower-resolution preview |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "URL": "https://pps.whatsapp.net/v/...",
    "ID": "abc123",
    "Type": "image",
    "DirectPath": "/v/..."
  }
}
```

**Error Response (500)**:
```json
{
  "error": "no profile picture found"
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/avatar \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999",
    "preview": true
  }'
```

---

## List Contacts

Gets all contacts saved in the WhatsApp account.

**Endpoint**: `GET /user/contacts`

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
      "Jid": "5511999999999@s.whatsapp.net",
      "Found": true,
      "FirstName": "John",
      "FullName": "John Smith",
      "PushName": "John",
      "BusinessName": ""
    },
    {
      "Jid": "5511888888888@s.whatsapp.net",
      "Found": true,
      "FirstName": "Maria",
      "FullName": "Maria Santos",
      "PushName": "Maria",
      "BusinessName": "Maria's Shop"
    }
  ]
}
```

**Response fields**:
- `Jid`: Contact JID
- `Found`: Whether the contact was found on WhatsApp
- `FirstName`: First name
- `FullName`: Full name
- `PushName`: Name shown on WhatsApp
- `BusinessName`: Company name, for business accounts

**cURL Example**:
```bash
curl -X GET http://localhost:4000/user/contacts \
  -H "apikey: YOUR-API-KEY"
```

---

## Privacy

### Get Privacy Settings

Gets the account's current privacy settings.

**Endpoint**: `GET /user/privacy`

**Headers**:
```
apikey: YOUR-API-KEY
```

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "GroupAdd": "all",
    "LastSeen": "contacts",
    "Status": "contacts",
    "Profile": "all",
    "ReadReceipts": "all",
    "CallAdd": "all",
    "Online": "all"
  }
}
```

**Possible values**:
- `all` - Everyone
- `contacts` - Contacts only
- `contact_blacklist` - My contacts except...
- `none` - Nobody
- `match_last_seen` - Same as "Last seen"

**cURL Example**:
```bash
curl -X GET http://localhost:4000/user/privacy \
  -H "apikey: YOUR-API-KEY"
```

---

### Set Privacy Settings

Sets the account's privacy settings.

**Endpoint**: `POST /user/privacy`

**Body**:
```json
{
  "groupAdd": "contacts",
  "lastSeen": "contacts",
  "status": "contacts",
  "profile": "all",
  "readReceipts": "all",
  "callAdd": "all",
  "online": "all"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupAdd` | string | ✅ Yes | Who can add me to groups |
| `lastSeen` | string | ✅ Yes | Who can see my last seen |
| `status` | string | ✅ Yes | Who can see my about/status |
| `profile` | string | ✅ Yes | Who can see my profile picture |
| `readReceipts` | string | ✅ Yes | Read receipts |
| `callAdd` | string | ✅ Yes | Who can call me |
| `online` | string | ✅ Yes | Who can see when I am online |

**Allowed values**: `all`, `contacts`, `contact_blacklist`, `none`, `match_last_seen`

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "GroupAdd": "contacts",
    "LastSeen": "contacts",
    "Status": "contacts",
    "Profile": "all",
    "ReadReceipts": "all",
    "CallAdd": "all",
    "Online": "all"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/privacy \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "groupAdd": "contacts",
    "lastSeen": "contacts",
    "status": "contacts",
    "profile": "all",
    "readReceipts": "all",
    "callAdd": "all",
    "online": "all"
  }'
```

---

## Contact Blocking

### Block a Contact

Blocks a contact on WhatsApp.

**Endpoint**: `POST /user/block`

**Body**:
```json
{
  "number": "5511999999999"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Number of the contact to block |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "DHash": "abc123",
    "PrevDHash": "def456",
    "Modifications": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "Action": "block"
      }
    ]
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/block \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999"
  }'
```

---

### Unblock a Contact

Unblocks a previously blocked contact.

**Endpoint**: `POST /user/unblock`

**Body**:
```json
{
  "number": "5511999999999"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Number of the contact to unblock |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "DHash": "abc123",
    "PrevDHash": "def456",
    "Modifications": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "Action": "unblock"
      }
    ]
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/unblock \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999"
  }'
```

---

### List Blocked Contacts

Gets the list of all blocked contacts.

**Endpoint**: `GET /user/blocklist`

**Headers**:
```
apikey: YOUR-API-KEY
```

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "DHash": "abc123",
    "Modifications": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "Action": "block"
      },
      {
        "JID": "5511888888888@s.whatsapp.net",
        "Action": "block"
      }
    ]
  }
}
```

**cURL Example**:
```bash
curl -X GET http://localhost:4000/user/blocklist \
  -H "apikey: YOUR-API-KEY"
```

---

## Profile

### Change Profile Picture

Sets the WhatsApp account's profile picture.

**Endpoint**: `POST /user/profilePicture`

**Body**:
```json
{
  "image": "https://example.com/photo.jpg"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `image` | string | ✅ Yes | Image URL |

**Note**: The image must be accessible over HTTP/HTTPS. Accepted formats: JPG, PNG.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "image": "https://example.com/photo.jpg"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/profilePicture \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "image": "https://example.com/my-photo.jpg"
  }'
```

---

### Change Name

Sets the display name for the WhatsApp account.

**Endpoint**: `POST /user/profileName`

**Body**:
```json
{
  "name": "John Smith"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | ✅ Yes | New display name |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "name": "John Smith"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/profileName \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "name": "My New Name"
  }'
```

---

### Change Status/About

Sets the WhatsApp account's about/status text.

**Endpoint**: `POST /user/profileStatus`

**Body**:
```json
{
  "status": "Available to help 24/7!"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `status` | string | ✅ Yes | New about/status text |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "status": "Available to help 24/7!"
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/user/profileStatus \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "status": "Hello! How can I help?"
  }'
```

---

## Common Use Cases

### Validate Numbers Before Sending

Always check whether a number exists before trying to send a message:

```bash
# 1. Check the number
curl -X POST http://localhost:4000/user/check \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": ["5511999999999"]
  }'

# 2. If IsInWhatsapp=true, use RemoteJID to send
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "number": "5511999999999@s.whatsapp.net",
    "text": "Hello!",
    "formatJid": false
  }'
```

### Configure Maximum Privacy

```bash
curl -X POST http://localhost:4000/user/privacy \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "groupAdd": "contacts",
    "lastSeen": "none",
    "status": "contacts",
    "profile": "contacts",
    "readReceipts": "all",
    "callAdd": "contacts",
    "online": "none"
  }'
```

### Customize the Full Profile

```bash
# 1. Profile picture
curl -X POST http://localhost:4000/user/profilePicture \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"image": "https://example.com/logo.jpg"}'

# 2. Name
curl -X POST http://localhost:4000/user/profileName \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"name": "Example LLC"}'

# 3. Status
curl -X POST http://localhost:4000/user/profileStatus \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"status": "24/7 support - (11) 99999-9999"}'
```

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `phone number is required` | Provide the `number` field |
| 400 | `image is required` | Provide a valid image URL |
| 500 | `instance not found` | The instance is not connected |
| 500 | `no profile picture found` | The user has no profile picture |
| 500 | `invalid phone number` | Invalid number format |

---

## Best Practices

### 1. Cache Checks
Avoid checking the same number repeatedly. Add caching to your application:
- Store the check result for a few hours.
- Before calling the API, see whether a result is already cached.
- This reduces unnecessary requests and improves performance.

### 2. Responsible Privacy Settings
Set appropriate privacy for business accounts:
- `readReceipts: all` - Send read receipts.
- `online: contacts` - Avoid showing online status to everyone.
- `groupAdd: contacts` - Avoid unwanted group invitations.

### 3. Validate Images
Before changing a profile picture, make sure the image:
- Is publicly accessible over HTTP/HTTPS.
- Is JPG or PNG.
- Has an appropriate size (640x640 px recommended).

---

## Next Steps

- [Messages API](./api-messages.md) - Send and manage messages
- [Groups API](./api-groups.md) - Manage WhatsApp groups
- [Chats API](./api-chats.md) - Manage conversations
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
