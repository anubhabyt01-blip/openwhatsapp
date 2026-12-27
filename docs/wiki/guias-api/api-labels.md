# Labels API

Complete documentation for endpoints used to organize chats and messages with labels.

## Table of Contents

- [Add a Label to a Chat](#add-a-label-to-a-chat)
- [Add a Label to a Message](#add-a-label-to-a-message)
- [Edit a Label](#edit-a-label)
- [Remove a Label from a Chat](#remove-a-label-from-a-chat)
- [Remove a Label from a Message](#remove-a-label-from-a-message)
- [List All Labels](#list-all-labels)

---

## Add a Label to a Chat

Adds a label to a chat.

**Endpoint**: `POST /label/chat`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{"jid": "5511999999999@s.whatsapp.net", "labelId": "1"}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string | ✅ Yes | Chat JID (individual or group) |
| `labelId` | string | ✅ Yes | Label ID |

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/label/chat \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"jid": "5511999999999@s.whatsapp.net", "labelId": "1"}'
```

---

## Add a Label to a Message

Adds a label to a specific message.

**Endpoint**: `POST /label/message`

**Body**:
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "labelId": "2",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string | ✅ Yes | Chat JID |
| `labelId` | string | ✅ Yes | Label ID |
| `messageId` | string | ✅ Yes | Message ID |

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/label/message \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"jid": "5511999999999@s.whatsapp.net", "labelId": "2", "messageId": "3EB0C5A277F7F9B6C599"}'
```

---

## Edit a Label

Changes the name or color of an existing label, or marks it as deleted.

**Endpoint**: `POST /label/edit`

**Body**:
```json
{
  "labelId": "1",
  "name": "VIP Customers",
  "color": 0,
  "deleted": false
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `labelId` | string | ✅ Yes | ID of the label to edit |
| `name` | string | ✅ Yes | New label name |
| `color` | int | ❌ No | Color code (0-19) |
| `deleted` | bool | ❌ No | If true, marks the label as deleted |

**Available Colors (0-19)**:

| Code | Color |
|------|-------|
| 0 | Blue |
| 1 | Pink |
| 2 | Purple |
| 3 | Green |
| 4 | Orange |
| 5 | Gray |
| 6 | Red |
| 7 | Brown |
| 8 | Teal |
| 9 | Yellow |
| 10-19 | Variations |

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Examples**:
```bash
# Rename a label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"labelId": "1", "name": "VIP Customers", "color": 3}'

# Delete a label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"labelId": "1", "name": "Old label", "deleted": true}'
```

---

## Remove a Label from a Chat

Removes a label from a chat.

**Endpoint**: `POST /unlabel/chat`

**Body**:
```json
{"jid": "5511999999999@s.whatsapp.net", "labelId": "1"}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string | ✅ Yes | Chat JID |
| `labelId` | string | ✅ Yes | ID of the label to remove |

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/unlabel/chat \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"jid": "5511999999999@s.whatsapp.net", "labelId": "1"}'
```

---

## Remove a Label from a Message

Removes a label from a specific message.

**Endpoint**: `POST /unlabel/message`

**Body**:
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "labelId": "2",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `jid` | string | ✅ Yes | Chat JID |
| `labelId` | string | ✅ Yes | Label ID |
| `messageId` | string | ✅ Yes | Message ID |

**Success Response (200)**:
```json
{"message": "success"}
```

**cURL Example**:
```bash
curl -X POST http://localhost:4000/unlabel/message \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"jid": "5511999999999@s.whatsapp.net", "labelId": "2", "messageId": "3EB0C5A277F7F9B6C599"}'
```

---

## List All Labels

Gets all labels for the instance.

**Endpoint**: `GET /label`

**Headers**:
```
apikey: YOUR-API-KEY
```

**Success Response (200)**:
```json
[
  {
    "ID": 1,
    "LabelID": "1",
    "Name": "VIP Customers",
    "Color": 3,
    "Deleted": false,
    "PredefinedID": 0,
    "InstanceID": "my-instance"
  },
  {
    "ID": 2,
    "LabelID": "2",
    "Name": "Support",
    "Color": 6,
    "Deleted": false,
    "PredefinedID": 0,
    "InstanceID": "my-instance"
  }
]
```

**Response fields**:
- `ID`: Internal database ID
- `LabelID`: WhatsApp label ID
- `Name`: Label name
- `Color`: Color code (0-19)
- `Deleted`: Whether the label was deleted
- `PredefinedID`: Predefined label ID (0 for custom labels)
- `InstanceID`: Instance ID

**cURL Example**:
```bash
curl -X GET http://localhost:4000/label \
  -H "apikey: YOUR-API-KEY"
```

---

## Complete Usage Workflows

### 1. Customer Categorization

```bash
# 1. List existing labels
LABELS=$(curl -s -X GET http://localhost:4000/label \
  -H "apikey: YOUR-API-KEY")

echo $LABELS | jq '.'

# 2. Create a label (through editing)
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"labelId": "10", "name": "Qualified Lead", "color": 3, "deleted": false}'

# 3. Label customer chats
CUSTOMERS=("5511999999999@s.whatsapp.net" "5511888888888@s.whatsapp.net")

for customer in "\${CUSTOMERS[@]}"; do
  curl -X POST http://localhost:4000/label/chat \
    -H "Content-Type: application/json" \
    -H "apikey: YOUR-API-KEY" \
    -d "{
      "jid": "$customer",
      "labelId": "10"
    }"
done
```

### 2. Mark Important Messages

```bash
# Label a specific message as "Urgent"
curl -X POST http://localhost:4000/label/message \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"jid": "5511999999999@s.whatsapp.net", "labelId": "5", "messageId": "3EB0C5A277F7F9B6C599"}'
```

### 3. Manage Support Labels

```bash
# Create support status labels
LABELS=(
  "1:Waiting:0"
  "2:In Progress:3"
  "3:Resolved:4"
  "4:Cancelled:6"
)

for label_data in "\${LABELS[@]}"; do
  IFS=':' read -r id name color <<< "$label_data"
  curl -X POST http://localhost:4000/label/edit \
    -H "Content-Type: application/json" \
    -H "apikey: YOUR-API-KEY" \
    -d "{
      "labelId": "$id",
      "name": "$name",
      "color": $color,
      "deleted": false
    }"
done
```

### 4. Reorganize Labels

```bash
# Rename an existing label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"labelId": "1", "name": "Premium Customers", "color": 1}'

# Delete an obsolete label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{"labelId": "99", "name": "Old Label", "deleted": true}'
```

---

## Practical Use Cases

### Simple CRM
Use labels to categorize customers:
- **Label 1**: Leads
- **Label 2**: Active Customers
- **Label 3**: Inactive Customers
- **Label 4**: VIP

### Customer Support
Organize tickets by status:
- **Label 1**: Open
- **Label 2**: In Progress
- **Label 3**: Waiting for Customer
- **Label 4**: Resolved

### E-commerce
Categorize conversations by stage:
- **Label 1**: Interested
- **Label 2**: Order Placed
- **Label 3**: Shipped
- **Label 4**: Delivered

### Teams
Assign conversations to departments:
- **Label 1**: Sales
- **Label 2**: Support
- **Label 3**: Finance
- **Label 4**: Management

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `jid is required` | Provide the chat JID |
| 400 | `label id is required` | Provide the label ID |
| 400 | `message id is required` | Provide the message ID |
| 400 | `name is required` | Provide the label name when editing |
| 500 | `instance not found` | The instance is not connected |
| 500 | `error parse community jid` | Invalid JID |

---

## Best Practices

### 1. Plan Your Labels
Define a categorization system first. For example:
- **Label 1**: "New Lead" (blue/0)
- **Label 2**: "Qualified" (green/3)
- **Label 3**: "Customer" (pink/1)
- **Label 4**: "Inactive" (brown/5)

### 2. Use Consistent Colors
Keep a consistent color scheme:
- **Green (3)**: Positive status
- **Red (6)**: Urgent/problem
- **Blue (0)**: New/neutral
- **Orange (4)**: In progress

### 3. Document IDs
Keep a reference table:
```
ID | Name | Color | Description
---|------|-------|------------
1  | VIP  | 1     | Premium customers
2  | Lead | 0     | New contacts
3  | Urg  | 6     | Needs attention
```

### 4. Avoid Too Many Labels
Limit your set to **10-15 labels**. Too many labels make organization harder.

### 5. Clean Up Old Labels
Review and delete unused labels periodically:
```bash
# List all labels
curl -s http://localhost:4000/label -H "apikey: KEY" | jq '.'

# Delete obsolete labels
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: KEY" \
  -d '{"labelId": "99", "name": "Old", "deleted": true}'
```

### 6. Labels on Messages
Use message labels only for special cases:
- Messages containing orders
- Important information for reference
- Complaints or problems

Avoid labeling every message, which creates visual clutter.

---

## WhatsApp Limitations

### Known Limits
- **Maximum number of labels**: Not officially documented; keeping below 100 is recommended.
- **Labels per chat**: No known limit.
- **Labels per message**: 1 label per message.

### Synchronization
Labels sync across devices through WhatsApp Multi-Device. Changes may take a few seconds to appear on other devices.

### Visibility
Labels are **private**; only you can see them. Recipients cannot see labels applied to a chat or message.

---

## Next Steps

- [Chats API](./api-chats.md) - Manage conversations (pin, archive, mute)
- [Messages API](./api-messages.md) - Send and manage messages
- [Users API](./api-user.md) - Manage profile and contacts
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
