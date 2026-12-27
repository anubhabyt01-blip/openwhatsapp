# Groups API

Complete documentation for endpoints used to manage WhatsApp groups.

## Table of Contents

- [List Groups](#list-groups)
- [Group Information](#group-information)
- [Invite Link](#invite-link)
- [Create a Group](#create-a-group)
- [Manage Participants](#manage-participants)
- [Group Settings](#group-settings)
  - [Change Picture](#change-picture)
  - [Change Name](#change-name)
  - [Change Description](#change-description)
- [My Groups (Admin)](#my-groups-admin)
- [Join Using a Link](#join-using-a-link)
- [Leave a Group](#leave-a-group)

---

## List Groups

Lists all groups you belong to.

**Endpoint**: `GET /group/list`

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
      "JID": "120363XXXXXXXXXX@g.us",
      "OwnerJID": "5511999999999@s.whatsapp.net",
      "GroupName": {
        "Name": "Sales Team",
        "NameSetAt": "2025-01-15T10:30:00Z",
        "NameSetBy": "5511999999999@s.whatsapp.net"
      },
      "GroupTopic": {
        "Topic": "Sales and targets discussion",
        "TopicID": "abc123",
        "TopicSetAt": "2025-01-15T10:35:00Z",
        "TopicSetBy": "5511999999999@s.whatsapp.net"
      },
      "GroupCreated": "2025-01-15T10:00:00Z",
      "Participants": [
        {"JID": "5511999999999@s.whatsapp.net", "IsAdmin": true, "IsSuperAdmin": true},
        {"JID": "5511888888888@s.whatsapp.net", "IsAdmin": false, "IsSuperAdmin": false}
      ],
      "ParticipantVersionID": "abc123"
    }
  ]
}
```

**Response fields**:
- `JID`: Unique group ID (always ends with `@g.us`)
- `OwnerJID`: Group creator
- `GroupName`: Name and metadata
- `GroupTopic`: Group description
- `Participants`: Participants and their permissions

**cURL Example**:
```bash
curl -X GET http://localhost:4000/group/list \
  -H "apikey: YOUR-API-KEY"
```

---

## Group Information

Gets detailed information about a specific group.

**Endpoint**: `POST /group/info`

**Body**:
```json
{"groupJid": "120363XXXXXXXXXX@g.us"}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "JID": "120363XXXXXXXXXX@g.us",
    "OwnerJID": "5511999999999@s.whatsapp.net",
    "GroupName": {"Name": "Sales Team", "NameSetAt": "2025-01-15T10:30:00Z", "NameSetBy": "5511999999999@s.whatsapp.net"},
    "GroupTopic": {"Topic": "Sales discussion", "TopicID": "abc123", "TopicSetAt": "2025-01-15T10:35:00Z", "TopicSetBy": "5511999999999@s.whatsapp.net"},
    "GroupCreated": "2025-01-15T10:00:00Z",
    "Participants": [{"JID": "5511999999999@s.whatsapp.net", "IsAdmin": true, "IsSuperAdmin": true}]
  }
}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/group/info \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"groupJid": "120363XXXXXXXXXX@g.us"}'
```

---

## Invite Link

Gets or regenerates a group's invite link.

**Endpoint**: `POST /group/invitelink`

**Body**:
```json
{"groupJid": "120363XXXXXXXXXX@g.us", "reset": false}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |
| `reset` | bool | ❌ No | If true, creates a new link and invalidates the old one |

**Note**: Only admins can get or reset invite links.

**Success Response (200)**:
```json
{"message": "success", "data": "https://chat.whatsapp.com/ABCDEFGHIJKLMNOP"}
```

**cURL Examples**:
```bash
# Get the current link
curl -X POST http://localhost:4000/group/invitelink \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"groupJid": "120363XXXXXXXXXX@g.us", "reset": false}'

# Generate a new link
curl -X POST http://localhost:4000/group/invitelink \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"groupJid": "120363XXXXXXXXXX@g.us", "reset": true}'
```

---

## Create a Group

Creates a new WhatsApp group.

**Endpoint**: `POST /group/create`

**Body**:
```json
{
  "groupName": "Sales Team",
  "participants": ["5511999999999", "5511888888888", "5511777777777"]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupName` | string | ✅ Yes | Group name |
| `participants` | array | ✅ Yes | Participant numbers (at least 1) |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "jid": "120363XXXXXXXXXX@g.us",
    "name": "Sales Team",
    "owner": "5511999999999@s.whatsapp.net",
    "added": ["5511999999999@s.whatsapp.net", "5511888888888@s.whatsapp.net"],
    "failed": ["5511777777777@s.whatsapp.net"]
  }
}
```

**Response fields**: `jid` is the created group ID; `name` is the group name; `owner` is the creator; `added` lists successful additions; `failed` lists participants that could not be added (invalid number, blocked, etc.). It is normal for some participants to fail.

**cURL Example**:
```bash
curl -X POST http://localhost:4000/group/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"groupName": "My Group", "participants": ["5511999999999", "5511888888888"]}'
```

---

## Manage Participants

Adds, removes, promotes, or demotes group participants.

**Endpoint**: `POST /group/participant`

**Body**:
```json
{"groupJid": "120363XXXXXXXXXX@g.us", "action": "add", "participants": ["5511999999999", "5511888888888"]}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |
| `action` | string | ✅ Yes | Action to perform |
| `participants` | array | ✅ Yes | Array of numbers |

**Available Actions**:

| Action | Description | Admin required |
|--------|-------------|----------------|
| `add` | Add participants | ✅ Yes |
| `remove` | Remove participants | ✅ Yes |
| `promote` | Promote to admin | ✅ Yes |
| `demote` | Remove admin privileges | ✅ Yes |

**Success Response (200)**:
```json
{"message": "success"}
```

**Error Response (500)**:
```json
{"error": "error create group: 403 forbidden"}
```

**cURL Examples**:
```bash
# Add participants
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "add", "participants": ["5511999999999"]}'

# Remove participants
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "remove", "participants": ["5511888888888"]}'

# Promote to admin
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "promote", "participants": ["5511999999999"]}'

# Demote an admin
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "demote", "participants": ["5511999999999"]}'
```

---

## Group Settings

### Change Picture

Sets the group picture.

**Endpoint**: `POST /group/photo`

**Body** (URL):
```json
{"groupJid": "120363XXXXXXXXXX@g.us", "image": "https://example.com/logo.jpg"}
```

Or use base64:
```json
{"groupJid": "120363XXXXXXXXXX@g.us", "image": "data:image/jpeg;base64,/9j/4AAQSkZJRg..."}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |
| `image` | string | ✅ Yes | Image URL or base64 data |

Accepted formats: URL (`http://` or `https://`) and base64 (`data:image/jpeg;base64,...` or `data:image/png;base64,...`). Only admins can change the picture.

**Success Response (200)**:
```json
{"message": "success", "data": "abc123"}
```

The `data` field contains the new picture ID.

**cURL Examples**:
```bash
# Use a URL
curl -X POST http://localhost:4000/group/photo -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "image": "https://example.com/logo.jpg"}'

# Use base64
curl -X POST http://localhost:4000/group/photo -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "image": "data:image/jpeg;base64,/9j/4AAQSkZJRg..."}'
```

---

### Change Name

Changes the group name.

**Endpoint**: `POST /group/name`

**Body**:
```json
{"groupJid": "120363XXXXXXXXXX@g.us", "name": "New Group Name"}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |
| `name` | string | ✅ Yes | New name (maximum 25 characters) |

Only admins can change the name.

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/group/name -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "name": "Marketing Team 2025"}'
```

---

### Change Description

Changes the group description.

**Endpoint**: `POST /group/description`

**Body**:
```json
{"groupJid": "120363XXXXXXXXXX@g.us", "description": "Group for marketing and sales strategy discussions."}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |
| `description` | string | ✅ Yes | New description (maximum 512 characters) |

Only admins can change the description.

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/group/description -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "description": "Official company group - Business topics only"}'
```

---

## My Groups (Admin)

Lists only groups where you are the **owner/creator**.

**Endpoint**: `GET /group/myall`

**Headers**:
```
apikey: YOUR-API-KEY
```

**Success Response (200)**:
```json
{"message": "success", "data": [{"JID": "120363XXXXXXXXXX@g.us", "OwnerJID": "5511999999999@s.whatsapp.net", "GroupName": {"Name": "My Group", "NameSetAt": "2025-01-15T10:30:00Z", "NameSetBy": "5511999999999@s.whatsapp.net"}, "Participants": [...]}]}
```

**Difference**:
- `/group/list` - All groups you belong to
- `/group/myall` - Only groups you created (owner)

**cURL Example**:
```bash
curl -X GET http://localhost:4000/group/myall -H "apikey: YOUR-API-KEY"
```

---

## Join Using a Link

Joins a group through an invite link.

**Endpoint**: `POST /group/join`

**Body** (code):
```json
{"code": "ABCDEFGHIJKLMNOP"}
```

Or pass the full URL:
```json
{"code": "https://chat.whatsapp.com/ABCDEFGHIJKLMNOP"}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `code` | string | ✅ Yes | Invite code or full URL |

The code is the part after `https://chat.whatsapp.com/`.

**Success Response (200)**:
```json
{"message": "success"}
```

**Error Response (500)**:
```json
{"error": "error create group: 404 not found"}
```

Common errors: `404 not found` (invalid or expired link), `403 forbidden` (you were banned or removed), `406 not acceptable` (group is full; 256 participants).

**cURL Examples**:
```bash
# Use the code
curl -X POST http://localhost:4000/group/join -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"code": "ABCDEFGHIJKLMNOP"}'

# Use the full URL
curl -X POST http://localhost:4000/group/join -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"code": "https://chat.whatsapp.com/ABCDEFGHIJKLMNOP"}'
```

---

## Leave a Group

Leaves a WhatsApp group.

**Endpoint**: `POST /group/leave`

**Body**:
```json
{"groupJid": "120363XXXXXXXXXX@g.us"}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `groupJid` | string | ✅ Yes | Group JID |

If you are the only admin, the group will have no admins until another participant is promoted or the group is deleted.

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/group/leave -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us"}'
```

---

## Complete Management Workflows

### 1. Create and Configure a Group

```bash
# 1. Create a group
GROUP_JID=$(curl -X POST http://localhost:4000/group/create -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupName": "My Group", "participants": ["5511999999999"]}' | jq -r '.data.jid')

# 2. Set the picture
curl -X POST http://localhost:4000/group/photo -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d "{
  "groupJid": "$GROUP_JID",
  "image": "https://example.com/logo.jpg"
}"

# 3. Set the description
curl -X POST http://localhost:4000/group/description -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d "{
  "groupJid": "$GROUP_JID",
  "description": "Official company group"
}"

# 4. Get the invite link
curl -X POST http://localhost:4000/group/invitelink -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d "{
  "groupJid": "$GROUP_JID",
  "reset": false
}"
```

### 2. Manage Participants

```bash
# Add new members
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "add", "participants": ["5511888888888", "5511777777777"]}'

# Promote to admin
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "promote", "participants": ["5511888888888"]}'
```

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `groupJid is required` | Provide the group JID |
| 400 | `groupName is required` | Provide the group name |
| 400 | `participants are required` | Provide an array of participants |
| 400 | `action is required` | Specify the action (add/remove/promote/demote) |
| 500 | `invalid group jid` | Invalid group JID (must end with `@g.us`) |
| 500 | `403 forbidden` | Permission denied (you are not an admin) |
| 500 | `404 not found` | Group does not exist or the link is invalid |

---

## Best Practices

### 1. Check Permissions
Check whether you are an admin before changing group settings:
```bash
# 1. Get group information
INFO=$(curl -s -X POST http://localhost:4000/group/info -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us"}')

# 2. Check whether you are an admin
echo $INFO | jq '.data.Participants[] | select(.IsAdmin == true)'
```

### 2. Validate Numbers
Validate numbers before adding them to a group:
```bash
# 1. Check whether the number exists
curl -X POST http://localhost:4000/user/check -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"number": ["5511999999999"]}'

# 2. If IsInWhatsapp=true, add the participant
curl -X POST http://localhost:4000/group/participant -H "Content-Type: application/json" -H "apikey: YOUR-API-KEY" -d '{"groupJid": "120363XXXXXXXXXX@g.us", "action": "add", "participants": ["5511999999999"]}'
```

### 3. WhatsApp Limits
Observe WhatsApp limits:
- **256 participants** per group
- **25 characters** for the group name
- **512 characters** for the description
- Do not add more than **20 participants at a time**

### 4. Handle Failures
When creating a group, always check the `failed` field:
- `added` contains participants added successfully.
- `failed` contains participants that could not be added (invalid number, no WhatsApp account, etc.).
- Verify failed numbers before trying again.

---

## Next Steps

- [Messages API](./api-messages.md) - Send messages in groups
- [Users API](./api-user.md) - Manage contacts
- [Chats API](./api-chats.md) - Manage conversations
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
