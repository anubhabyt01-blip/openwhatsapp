# Database

Evolution GO data storage uses separate databases for different purposes.

## Contents

- [Overview](#overview)
- [Why Two Databases](#why-two-databases)
- [Auth Database](#auth-database)
- [Users Database](#users-database)
- [Main Tables](#main-tables)
- [How the Data Relates](#how-the-data-relates)
- [Best Practices](#best-practices)

---

## Overview

Evolution GO uses **two separate databases**. Think of them as two different cabinets:

1. **Auth database** (`evogo_auth`): Stores WhatsApp's technical data
2. **Users database** (`evogo_users`): Stores your application's data

### Supported Database Types

- **PostgreSQL**: Recommended for production (servers)
- **SQLite**: Used for development and testing (local file)

---

## Why Two Databases

### Cabinet Analogy

Imagine you own a store:
- **Cabinet 1** (Auth): Stores keys, secrets, and technical equipment
- **Cabinet 2** (Users): Stores products, customers, and sales

Keeping them separate makes everything more organized and secure.

### Benefits

1. **Organization**: WhatsApp data is separate from your API data
2. **Security**: Backups can be managed independently for each type of data
3. **Performance**: Each database can be tuned for its workload
4. **Scalability**: Each database can run on a different server

---

## Auth Database

### What It Stores

All WhatsApp technical data (from the whatsmeow library):

- **Encryption keys** - Protect your messages
- **Device information** - Identifies your WhatsApp device
- **Active sessions** - Open connections
- **Synced contacts** - Contact list

### Important Tables

WhatsApp creates several tables automatically:

1. **whatsmeow_device** - Your "virtual phone"
2. **whatsmeow_identity_keys** - Security keys
3. **whatsmeow_sessions** - Conversation sessions
4. **whatsmeow_contacts** - Contact list
5. ... and 6-7 other technical tables

⚠️ **IMPORTANT**: Do not edit these tables manually. WhatsApp manages them automatically.

### Why It Is Critical

This database contains the **encryption keys**. Without a backup:
- ✅ With a backup: Reconnects automatically after a restart
- ❌ Without a backup: You must scan the QR code again

---

## Users Database

### What It Stores

All data for **your application**:

- **Instances** - Each connected WhatsApp account
- **Messages** - History of sent messages
- **Labels** - Labels/tags
- **Settings** - Webhooks, events, and more

### Main Tables

#### 1. `instances` Table

**What it is**: The most important table. Each row represents a connected WhatsApp account.

**Stored information**:
- **id**: Unique identifier (like a national ID number)
- **name**: Friendly name (for example, "sales" or "support")
- **token**: Instance access key
- **webhook**: URL for receiving events
- **jid**: WhatsApp number (for example, 5511999999999@s.whatsapp.net)
- **connected**: Is it connected? (true/false)
- **qrcode**: QR code for connecting
- **events**: Events to receive

**Advanced settings**:
- **always_online**: Always appear online
- **reject_call**: Automatically reject calls
- **read_messages**: Mark messages as read
- **ignore_groups**: Ignore group messages
- **ignore_status**: Ignore statuses/stories

#### 2. `messages` Table

**What it is**: Message history (optional; can be disabled).

**Stored information**:
- **id**: Unique identifier
- **message_id**: WhatsApp message ID
- **timestamp**: When it was sent
- **status**: Status (sent, delivered, read)
- **source**: The instance it came from

💡 **Tip**: By default, the complete message content is not saved to reduce storage usage.

#### 3. `labels` Table

**What it is**: WhatsApp labels/tags.

**Stored information**:
- **id**: Unique identifier
- **instance_id**: The instance it belongs to
- **label_name**: Label name (for example, "VIP Customer")
- **label_color**: Label color (0-19)

---

## Main Tables

### Visual Structure

```
┌──────────────┐
│  instances   │  (Main Table)
│              │
│ - id         │◄─────────┐
│ - name       │          │
│ - token      │          │  Relationship
│ - connected  │          │
└──────────────┘          │
                       │
           ┌──────────────┴──────────────┐
           │                             │
    ┌──────▼──────┐             ┌───────▼──────┐
    │  messages   │             │   labels     │
    │             │             │              │
    │ - id        │             │ - id         │
    │ - source ───┼─────┐       │ - instance_id│───┐
    │   (FK)      │     │       │   (FK)       │   │
    └─────────────┘     │       └──────────────┘   │
                        │                           │
                        └──── Points to ────────────┘
                              instances.id
```

**FK = Foreign Key**
- It points to another table
- It acts like a link between tables

### When You Delete an Instance

Deleting an instance automatically deletes:
- ✅ All messages belonging to that instance
- ✅ All labels belonging to that instance

This is called **cascade deletion** - like a domino effect.

---

## How the Data Relates

### Practical Example

Imagine you have:

**1 Instance**:
```
ID: abc-123
Name: vendas
Token: token-vendas-123
```

**3 Messages from this instance**:
```
Message 1: source = abc-123
Message 2: source = abc-123
Message 3: source = abc-123
```

**2 Labels for this instance**:
```
Label 1: instance_id = abc-123
Label 2: instance_id = abc-123
```

If you delete instance `abc-123`:
- ❌ Instance deleted
- ❌ 3 messages deleted automatically
- ❌ 2 labels deleted automatically

---

## Configuration

### Environment Variables

```env
# Auth database (WhatsApp data)
POSTGRES_AUTH_DB=postgresql://user:pass@localhost:5432/evogo_auth

# Users database (API data)
POSTGRES_USERS_DB=postgresql://user:pass@localhost:5432/evogo_users
```

### Automatic Table Creation

When you start Evolution GO for the first time:

1. The system checks whether the tables exist
2. If they do not, it creates them automatically
3. If they do, it connects to them
4. **It never removes or changes existing tables** (safe)

This is called **Auto-Migration**.

---

## Best Practices

### 1. Back Up Regularly

**Recommended**: Automated daily backups

```bash
# Back up the Auth database (CRITICAL!)
pg_dump -U postgres evogo_auth > backup_auth_$(date +%Y%m%d).sql

# Back up the Users database
pg_dump -U postgres evogo_users > backup_users_$(date +%Y%m%d).sql
```

💡 The **Auth** backup is more critical because it contains the encryption keys.

### 2. Monitor Storage

Tables grow over time:

| Table | Growth |
|--------|-------------|
| **messages** | Fast (if messages are saved) |
| **instances** | Slow |
| **labels** | Slow |
| **whatsmeow_***| Medium |

**Recommendation**: Regularly clean up old messages.

### 3. Connection Pooling

**What it is**: Reusing database connections instead of opening and closing them repeatedly.

**Recommended settings**:

**Development** (local computer):
- Up to 20 simultaneous connections
- 5 idle connections

**Production** (server):
- Up to 100 simultaneous connections
- 25 idle connections

### 4. Performance Indexes

**What indexes are**: Like the index of a book - they help you find things faster.

**Important indexes already created**:
- `instances.name` - Search by name
- `instances.token` - Search by token
- `messages.source` - Find messages for an instance
- `labels.instance_id` - Find labels for an instance

### 5. Data Cleanup

**Recommendations**:

```bash
# Delete messages older than 90 days
DELETE FROM messages WHERE timestamp < NOW() - INTERVAL '90 days';

# Delete instances disconnected for more than 30 days
DELETE FROM instances 
WHERE connected = false 
AND updated_at < NOW() - INTERVAL '30 days';
```

---

## Troubleshooting

### Error: "too many connections"

**Problem**: Too many open connections to the database.

**Solutions**:
1. Check how many connections PostgreSQL allows
2. Reduce the maximum number of connections in Evolution GO
3. Increase the limit in PostgreSQL

```bash
# Check the current limit
psql -c "SHOW max_connections;"

# Increase it to 200 (edit postgresql.conf)
max_connections = 200
```

### Error: "table does not exist"

**Problem**: The table was not created.

**Solution**: Restart the application. It creates the tables automatically.

### Database Growing Too Large

**Problem**: The database is using too much disk space.

**Diagnosis**:
```sql
-- Check the size of each table
SELECT 
  tablename,
  pg_size_pretty(pg_total_relation_size(tablename::text)) as size
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(tablename::text) DESC;
```

**Solution**: Clean up old messages or disable message saving.

### Slow Queries

**Problem**: Operations are taking too long.

**Solution**: An index may be missing. Consult a DBA (database administrator).

---

## Visual Summary

### Separation of Responsibilities

```
┌────────────────────────┐         ┌────────────────────────┐
│   Auth Database        │         │   Users Database       │
│   (evogo_auth)         │         │   (evogo_users)        │
├────────────────────────┤         ├────────────────────────┤
│                        │         │                        │
│ WhatsApp               │         │ Your Application       │
│ Technical Data         │         │ Business Data          │
│                        │         │                        │
│ • Crypto keys          │         │ • Instances            │
│ • Sessions             │         │ • Messages             │
│ • Device info          │         │ • Labels               │
│ • Contacts             │         │ • Webhooks             │
│                        │         │ • Settings             │
└────────────────────────┘         └────────────────────────┘
         ▲                                   ▲
         │                                   │
         └───────── Managed by ──────────────┘
                   Evolution GO
```

### Data Flow

```
1. User creates an instance
   ↓
2. Saved in: users → instances

3. User connects WhatsApp
   ↓
4. WhatsApp session saved in: auth → whatsmeow_device

5. Message sent
   ↓
6. Saved in: users → messages

7. Label created
   ↓
8. Saved in: users → labels
```

---

## Quick Summary

| Concept | Explanation |
|----------|------------|
| **2 databases** | Auth (WhatsApp) + Users (API) |
| **Auto-Migration** | Creates tables automatically |
| **Cascade** | Deleting an instance deletes related data |
| **Backup** | Critical for Auth (encryption keys) |
| **Indexes** | Make searches faster |

**Remember**:
- 🔐 Auth database = WhatsApp data (critical!)
- 📊 Users database = Your application data
- 💾 Back up regularly
- 🧹 Clean up old data
- 📈 Monitor growth

---

**Evolution GO Documentation v1.0**
