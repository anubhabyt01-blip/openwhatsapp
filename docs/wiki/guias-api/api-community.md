# Community API

Documentation for the endpoints used to manage WhatsApp Communities.

## 📋 Contents

- [Create a Community](#create-a-community)
- [Add Groups](#add-groups)
- [Remove Groups](#remove-groups)

---

## What Are Communities?

**Communities** are a WhatsApp feature that lets you group related groups under a single structure. Think of it as a “group of groups.”

**Features**:
- A community can contain **up to 50 groups**
- Each community has an **announcements channel** (parent group)
- Community members can see all linked groups
- Makes it easier to organize organizations, schools, residential complexes, and more

---

## Create a Community

Creates a new WhatsApp community.

**Endpoint**: `POST /community/create`

**Headers**:
```
Content-Type: application/json
apikey: YOUR-API-KEY
```

**Body**:
```json
{
  "communityName": "ABC School"
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `communityName` | string | ✅ Yes | Community name |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "JID": "120363XXXXXXXXXX@g.us",
    "OwnerJID": "5511999999999@s.whatsapp.net",
    "GroupName": {
      "Name": "ABC School",
      "NameSetAt": "2025-11-11T10:30:00Z",
      "NameSetBy": "5511999999999@s.whatsapp.net"
    },
    "GroupCreated": "2025-11-11T10:30:00Z",
    "GroupParent": {
      "IsParent": true
    }
  }
}
```

**Response fields**:
- `JID`: Unique community ID (group format, @g.us)
- `OwnerJID`: Community creator
- `GroupName`: Name and metadata
- `GroupParent.IsParent`: `true` (indicates that this is a community)

**cURL example**:
```bash
curl -X POST http://localhost:4000/community/create \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "communityName": "Residential Complex"
  }'
```

---

## Add Groups

Adds (links) existing groups to a community.

**Endpoint**: `POST /community/add`

**Body**:
```json
{
  "communityJid": "120363XXXXXXXXXX@g.us",
  "groupJid": [
    "120363YYYYYYYYYY@g.us",
    "120363ZZZZZZZZZZ@g.us"
  ]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `communityJid` | string | ✅ Yes | Community JID |
| `groupJid` | array | ✅ Yes | Array of group JIDs to add |

**Note**: The groups must **already exist**, and you must be an **admin** of both the community and the groups.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "success": [
      "120363YYYYYYYYYY@g.us",
      "120363ZZZZZZZZZZ@g.us"
    ],
    "failed": []
  }
}
```

**Response fields**:
- `success`: Array of groups added successfully
- `failed`: Array of groups that could not be added (not found, permission denied, etc.)

**cURL example**:
```bash
curl -X POST http://localhost:4000/community/add \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "communityJid": "120363XXXXXXXXXX@g.us",
    "groupJid": [
      "120363YYYYYYYYYY@g.us"
    ]
  }'
```

---

## Remove Groups

Removes (unlinks) groups from a community.

**Endpoint**: `POST /community/remove`

**Body**:
```json
{
  "communityJid": "120363XXXXXXXXXX@g.us",
  "groupJid": [
    "120363YYYYYYYYYY@g.us"
  ]
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `communityJid` | string | ✅ Yes | Community JID |
| `groupJid` | array | ✅ Yes | Array of group JIDs to remove |

**Note**: Removing a group from a community **does not delete the group**; it only unlinks it.

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "success": [
      "120363YYYYYYYYYY@g.us"
    ],
    "failed": []
  }
}
```

**cURL example**:
```bash
curl -X POST http://localhost:4000/community/remove \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR-API-KEY" \
  -d '{
    "communityJid": "120363XXXXXXXXXX@g.us",
    "groupJid": [
      "120363YYYYYYYYYY@g.us"
    ]
  }'
```

---

## Complete Management Workflow

### 1. Create a Community and Organize Groups

**Complete workflow**:

1. **Create the community** with `POST /community/create`
2. **Create the groups** that will belong to the community with `POST /group/create`
3. **Add the groups to the community** with `POST /community/add`, using the JIDs returned in the previous steps

Example:
- First, create a community called “Municipal School” and save the returned `JID`
- Then create two groups, “Year 1 A” and “Year 2 B,” and save their JIDs
- Finally, add the groups to the community using those JIDs

### 2. Reorganize a Community

To reorganize a community (remove old groups and add new ones):

1. Use `POST /community/remove` to remove groups that are no longer part of it
2. Use `POST /community/add` to add new groups

Example: To replace the group `120363OLD1@g.us` with two new groups, remove the old group first, then add the new ones using their respective endpoints.

---

## Use Cases

### 1. School / University

```
Community: "XYZ University"
├── Group: Administration
├── Group: Engineering - Year 1
├── Group: Engineering - Year 2
├── Group: Medicine - Year 1
└── Group: Events
```

### 2. Residential Complex

```
Community: "Residential Complex"
├── Group: Property Manager and Caretakers
├── Group: Building A
├── Group: Building B
├── Group: BBQ Area (Reservations)
└── Group: General Announcements
```

### 3. Company

```
Community: "Example Company Ltd."
├── Group: Leadership
├── Group: IT
├── Group: Sales
├── Group: Marketing
└── Group: HR
```

### 4. Church / Religious Organization

```
Community: "Central Church"
├── Group: Leadership
├── Group: Youth
├── Group: Women
├── Group: Events
└── Group: Volunteers
```

---

## Permissions and Limitations

### Required Permissions

To manage communities, you must be:
1. The **community creator** (to add or remove groups)
2. An **admin** of the groups you want to link

### WhatsApp Limitations

| Limit | Value |
|-------|-------|
| Maximum groups per community | 50 |
| Maximum participants per group | 1024 |
| Maximum admins per group | Unlimited |

### Behavior

- **Unlink a group**: Does not delete the group; it only removes it from the community
- **Delete a community**: Does not delete linked groups
- **Leave a community**: You leave all linked groups

---

## Common Error Codes

| Code | Error | Solution |
|------|-------|----------|
| 400 | `community name is required` | Provide the community name |
| 400 | `community jid is required` | Provide the community JID |
| 400 | `group jid is required` | Provide an array of group JIDs |
| 500 | `instance not found` | The instance is not connected |
| 500 | `error parse community jid` | Invalid JID |
| 500 | `error link group` | Permission denied or group does not exist |

---

## Best Practices

### 1. Plan the Structure

Define the organization before creating it:
```
Community (General topic)
├── Group 1 (Specific category)
├── Group 2 (Specific category)
└── Group 3 (Specific category)
```

### 2. Use Clear Names

Choose descriptive names:
- ✅ “ABC School - Year 1 A”
- ✅ “XYZ Complex - Building A”
- ❌ “Group 1”
- ❌ “ABC”

### 3. Announcements Channel

The community itself acts as an announcements channel for all groups. Use it for:
- General announcements
- Important events
- Information relevant to everyone

### 4. Organize by Hierarchy

```
Community (Top level)
└── Groups (Specific level)
    └── Participants (Individual level)
```

### 5. Group Limit

Do not exceed 50 groups per community. If you need more:
- Create multiple communities
- Organize groups by topic
- Archive inactive groups

---

## Community vs. Group

| Aspect | Community | Group |
|--------|-----------|-------|
| Purpose | Group related groups together | Direct conversation |
| Member limit | 50 groups × 1024 = 51,200 | 1024 |
| Structure | Hierarchical (parents) | Flat (participants) |
| Messages | Announcements channel | Full conversation |
| Admin | Community admin | Group admin |

---

## Next Steps

- [Groups API](./api-groups.md) - Create and manage groups
- [Messages API](./api-messages.md) - Send announcements
- [Users API](./api-user.md) - Manage contacts
- [API Overview](./api-overview.md)

---

**Documentation generated for Evolution GO v1.0**
