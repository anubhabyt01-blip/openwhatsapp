# Authentication

Evolution GO authentication using access keys (API keys).

## Contents

- [Overview](#overview)
- [Two Types of Keys](#two-types-of-keys)
- [Global API Key](#global-api-key)
- [Instance Token](#instance-token)
- [How to Use Them](#how-to-use-them)
- [Authentication Flows](#authentication-flows)
- [Security](#security)

---

## Overview

Evolution GO uses **access keys** (API keys) to protect its API. Think of them as special passwords that you send with every request.

### How It Works

Imagine a building with two types of key:
- **Master key (Admin)**: Opens every door and lets you create or delete rooms
- **Individual key (Instance)**: Opens only one specific room

That is how authentication works in Evolution GO.

**Important**: We do not use traditional usernames/passwords, JWTs, or cookies. We use simple keys only.

---

## Two Types of Keys

### 1. Global API Key (Admin)

**What it is**: The system's master key. Anyone with this key has full control.

**What it is used for**:
- Create new WhatsApp instances
- Delete existing instances
- View all instances in the system
- Manage global settings

**How to use it**:
```
Send it in the request header:
apikey: your-global-key-here
```

**Example**:
```bash
# Create a new instance
POST /instance/create
Header: apikey: minha-chave-master-123
```

### 2. Instance Token

**What it is**: The individual key for each connected WhatsApp account.

**What it is used for**:
- Send messages
- Create groups
- Manage contacts
- Perform all WhatsApp operations for that instance

**How to use it**:
```
Send it in the request header:
apikey: your-instance-token
```

**Example**:
```bash
# Send a message
POST /send/text
Header: apikey: token-vendas-123
```

---

## Global API Key

### Configuration

Set the Global API Key as an environment variable:

```env
GLOBAL_API_KEY=minha-chave-super-secreta
```

### Generate a Secure Key

**Recommended** (Linux/Mac):
```bash
# Generate a strong random key
openssl rand -base64 32
```

Example result:
```
dGhpc2lzYXNlY3VyZWtleXRoYXRpc3Zlcnlsb25nYW5kc2VjdXJl
```

**Do not use obvious keys**:
- ❌ `123456`
- ❌ `admin`
- ❌ `minha-senha`

### Where It Is Used

**Endpoints that require the Global API Key**:
- Create an instance: `POST /instance/create`
- Delete an instance: `DELETE /instance/delete/:id`
- List all instances: `GET /instance/all`
- View information: `GET /instance/info/:id`
- Configure a proxy: `POST /instance/proxy/:id`
- View logs: `GET /instance/logs/:id`

---

## Instance Token

### What It Is

Each WhatsApp instance has its own unique token. It identifies the instance in the system, much like a national ID number identifies a person.

### How to Get One

**Option 1: The system generates it automatically**
```json
POST /instance/create
{
  "name": "vendas"
}

Response:
{
  "id": "abc-123",
    "name": "vendas",
  "token": "token-gerado-automaticamente-xyz789"
}
```

**Option 2: You choose the token**
```json
POST /instance/create
{
  "name": "vendas",
  "token": "meu-token-customizado-vendas"
}
```

⚠️ **Warning**: The token must be unique in the system.

### Where It Is Used

**Endpoints that require the Instance Token**:

**Messages**:
- Send text: `POST /send/text`
- Send media: `POST /send/media`
- Send audio: `POST /send/audio`
- React: `POST /message/react`
- Mark as read: `POST /message/markread`

**Groups**:
- List groups: `GET /group/list`
- Create a group: `POST /group/create`
- Add a participant: `POST /group/participant`
- Leave a group: `POST /group/leave`

**Users**:
- View information: `POST /user/info`
- Block: `POST /user/block`
- Unblock: `POST /user/unblock`
- View contacts: `GET /user/contacts`

---

## How to Use Them

### HTTP Header Format

Every request must include the `apikey` header:

```
apikey: your-key-here
```

**Do not use**:
```
❌ Authorization: Bearer your-key
❌ apikey: Bearer your-key
```

### Practical Examples

**1. Creating an instance (uses the Global API Key)**:
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: minha-chave-global" \
  -d '{"name": "vendas", "token": "token-vendas"}'
```

**2. Sending a message (uses the Instance Token)**:
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: token-vendas" \
  -d '{
    "number": "5511999999999",
    "text": "Hello!"
  }'
```

**3. With JavaScript**:
```javascript
fetch('http://localhost:4000/send/text', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'apikey': 'token-vendas'
  },
  body: JSON.stringify({
    number: '5511999999999',
    text: 'Olá!'
  })
});
```

---

## Authentication Flows

### Flow 1: Create an Instance

```
1. You ─────> API
   POST /instance/create
   apikey: GLOBAL-KEY

2. API checks ─────> ✓ Global Key OK

3. API creates instance ─────> Database

4. API responds ─────> You
   {
     "name": "vendas",
     "token": "token-vendas-123"
   }
```

### Flow 2: Send a Message

```
1. You ─────> API
   POST /send/text
   apikey: token-vendas-123

2. API looks it up ─────> Database
   "Which instance has this token?"

3. Database responds ─────> API
   "It is the 'vendas' instance"

4. API sends the message ─────> WhatsApp

5. API responds ─────> You
   {"status": "success"}
```

### Flow 3: Invalid Key

```
1. You ─────> API
   POST /send/text
   apikey: token-errado

2. API looks it up ─────> Database
   "Which instance has this token?"

3. Database responds ─────> API
   "Token not found!"

4. API returns an ERROR ─────> You
   401 Unauthorized
   {"error": "not authorized"}
```

---

## Security

### 1. Protect the Global API Key

**❌ NEVER do this**:
- Share it on Slack, email, or WhatsApp
- Save it in public files on GitHub
- Use obvious values such as "admin" or "123456"
- Put it in source code

**✅ ALWAYS do this**:
- Store it in a `.env` file (and add that file to `.gitignore`)
- Use secrets managers (Vault, AWS Secrets)
- Generate strong keys (32+ random characters)
- Rotate it periodically (replace the key)

### 2. Protect Instance Tokens

**❌ NEVER do this**:
- Put tokens in the URL (`?token=...`)
- Save tokens in logs
- Expose tokens on public pages

**✅ ALWAYS do this**:
- Send them only through the HTTP header
- Use HTTPS in production
- Store them in a secure location (environment variables)

### 3. Use HTTPS in Production

⚠️ **CRITICAL**: Always use HTTPS in production.

```
✅ https://api.yourcompany.com/send/text
❌ http://api.yourcompany.com/send/text
```

Without HTTPS, your keys travel across the internet in **plain text** and can be intercepted.

### 4. Rotate Keys

If a key has been compromised:

**For the Global API Key**:
1. Generate a new strong key
2. Update the `GLOBAL_API_KEY` variable on the server
3. Restart the application
4. Update every client that uses the API

**For an Instance Token**:
1. Create a new instance with a new token
2. Migrate your data
3. Delete the old instance

💡 There is no way to "change" an existing token - you need to create a new instance.

### 5. Monitor Access

**Signs of a problem**:
- Many attempts with invalid keys
- Access from unknown IP addresses
- Unusual access times

**Recommendation**: Configure logs and alerts for unauthorized access attempts.

---

## Everyday Examples

### Scenario 1: First Use

```bash
# 1. Configure the global key on the server
echo "GLOBAL_API_KEY=$(openssl rand -base64 32)" >> .env

# 2. Start the server
docker-compose up -d

# 3. Create your first instance
curl -X POST http://localhost:4000/instance/create \
  -H "apikey: $(grep GLOBAL_API_KEY .env | cut -d '=' -f2)" \
  -H "Content-Type: application/json" \
  -d '{"name": "vendas"}'

# Save the returned token!
```

### Scenario 2: Multiple Instances

```bash
# Sales
curl -X POST http://localhost:4000/send/text \
  -H "apikey: token-vendas" \
  -d '{"number": "5511111111", "text": "Sales team"}'

# Support
curl -X POST http://localhost:4000/send/text \
  -H "apikey: token-suporte" \
  -d '{"number": "5522222222", "text": "Support team"}'
```

Each instance is independent and uses its own token.

---

## Troubleshooting

### Error: "not authorized"

**Possible causes**:
1. The `apikey` header is missing
2. The key value is incorrect
3. You are using the global key where an instance token is required (or vice versa)

**How to resolve it**:
```bash
# Check whether the header is being sent
curl -v http://localhost:4000/send/text

# Confirm the value in .env
cat .env | grep GLOBAL_API_KEY

# List your instances to see their tokens
curl -H "apikey: your-global-key" http://localhost:4000/instance/all
```

### Token Does Not Work After Restarting

**Cause**: Tokens are stored in the database and do not change.

**Solution**: Use the same token that was provided when the instance was created.

### I Forgot My Global API Key

**Solution**:
1. Access the server
2. Open the `.env` file
3. Find `GLOBAL_API_KEY`

---

## Quick Summary

| Type | When to Use | Example |
|------|-------------|---------|
| **Global API Key** | Create/delete instances | `apikey: minha-chave-master` |
| **Instance Token** | Send messages, create groups | `apikey: token-vendas-123` |

**Remember**:
- 🔑 Global API Key = Master key (admin)
- 🎫 Instance Token = Key for one specific room
- 🔒 Always use HTTPS in production
- 📝 Store your keys securely
- 🚫 Never share keys publicly

---

**Evolution GO Documentation v1.0**
