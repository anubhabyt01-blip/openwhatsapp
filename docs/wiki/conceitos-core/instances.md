# WhatsApp Instances

A simple explanation of how WhatsApp connections work in Evolution GO.

## 📋 Contents

- [What Is an Instance](#what-is-an-instance)
- [Instance Information](#instance-information)
- [Instance States](#instance-states)
- [Lifecycle](#lifecycle)
- [Advanced Settings](#advanced-settings)
- [Event System](#event-system)
- [Proxy](#proxy)
- [Best Practices](#best-practices)

---

## What Is an Instance

An **instance** is an independent connection to WhatsApp. Think of it this way:

### Phone Analogy

Imagine that each instance is a separate phone:
- 📱 Phone 1 = Instance “sales”
- 📱 Phone 2 = Instance “support”
- 📱 Phone 3 = Instance “marketing”

Each one:
- Has its own WhatsApp number
- Sends and receives messages independently
- Does not interfere with the others
- Has its own settings

### Features

**Isolation**: Each instance is completely separate
- They do not share messages
- They do not share contacts
- They do not share settings

**Persistence**: The connection is saved
- If the server restarts, it reconnects automatically
- You do not need to scan a QR code again
- The session is stored securely

**Multi-Device**: Uses the WhatsApp Web protocol
- Works like WhatsApp on a computer
- Does not disconnect the phone
- Up to 4 devices per number

---

## Instance Information

### Basic Data

Every instance has this information:

**id** - Unique identifier (like a national ID number)
```
Example: abc-123-def-456
```

**name** - Friendly name
```
Example: "sales", "support", "customer-service-24h"
Must be unique in the system
```

**token** - Access key
```
Example: "sales-secret-token-123"
Used to authenticate requests
Must be unique in the system
```

**jid** - WhatsApp ID (your number)
```
Format: 5511999999999@s.whatsapp.net
Only appears after connecting
```

**connected** - Is it connected?
```
true = Connected and working
false = Disconnected
```

**qrcode** - QR code used to connect
```
Format: image_base64|text_code
Expires in about 40 seconds
```

### Integration Data

**webhook** - URL for receiving notifications
```
Example: https://mysite.com/webhook
Receives events in real time
```

**events** - Events to receive
```
Example: "MESSAGE,GROUP_UPDATE,CALL"
Can be "ALL" to receive everything
```

**rabbitmqEnable** - Use RabbitMQ?
```
"true" = Yes, send events
"false" = Do not use
```

**websocketEnable** - Use WebSocket?
```
"true" = Yes, real-time events
"false" = Do not use
```

---

## Instance States

### State Diagram

```
┌──────────────┐
│   CREATED    │ ← Just created
└──────┬───────┘
       │ (waiting for connection)
       ▼
┌──────────────┐
│DISCONNECTED  │ ← No WhatsApp connection
└──────┬───────┘
       │ (connect)
       ▼
┌──────────────┐
│ CONNECTING   │ ← Starting connection
└──────┬───────┘
       │ (generates QR code)
       ▼
┌──────────────┐
│ WAITING FOR QR│ ← Waiting for scan
└──────┬───────┘
       │ (scan with phone)
       ▼
┌──────────────┐
│    OPEN      │ ← Connected! ✓
└──────┬───────┘
       │ (can send/receive)
       │
       │ (if disconnected)
       ▼
┌──────────────┐
│DISCONNECTED  │
└──────────────┘
```

### Check the State

**Through the API**:
```bash
GET /instance/status?instanceName=sales

Response:
{
  "connected": true,
  "loggedIn": true,
  "jid": "5511999999999@s.whatsapp.net",
  "name": "João Silva"
}
```

---

## Lifecycle

### 1. Create an Instance

**Endpoint**: `POST /instance/create`

**What happens**:
1. The system checks whether the name already exists
2. It automatically generates a unique ID
3. It saves the instance in the database
4. It returns the instance information
5. **It does not connect yet**—it only creates the record

**Example**:
```json
POST /instance/create
{
  "name": "sales",
  "token": "my-sales-token"
}

Response:
{
  "id": "abc-123",
  "name": "sales",
  "token": "my-sales-token",
  "connected": false
}
```

### 2. Connect an Instance

**Endpoint**: `POST /instance/connect`

**What happens**:
1. The system starts the WhatsApp client
2. It generates a QR code
3. It saves the QR code in the database
4. It waits for you to scan it

**Example**:
```json
POST /instance/connect
{
  "instanceName": "sales",
  "webhookUrl": "https://mysite.com/webhook",
  "subscribe": ["MESSAGE", "GROUP_UPDATE"]
}
```

**Important**: The connection is asynchronous. The QR code appears after a few seconds.

### 3. Get a QR Code

**Endpoint**: `GET /instance/qr?instanceName=sales`

**What happens**:
1. The system checks whether the instance is already connected
2. If not, it returns the QR code
3. The QR code has two parts separated by `|`

**QR code format**:
```
part1|part2

part1 = base64 PNG image
part2 = QR text code
```

**Practical use**:
```html
<!-- Display the QR code on the page -->
<img src="part1" />

<!-- Or use the JavaScript library -->
<qrcode value="part2"></qrcode>
```

### 4. Pair with a Code

**Endpoint**: `POST /instance/pair`

**Alternative to a QR code**: You receive an 8-digit code to enter on your phone.

**Example**:
```json
POST /instance/pair
{
  "instanceName": "sales",
  "phone": "5511999999999"
}

Response:
{
  "pairingCode": "1234-5678"
}
```

**How to use it**:
1. Open WhatsApp on your phone
2. Go to Linked Devices
3. Link a device
4. Enter the code: 1234-5678

### 5. Reconnect

**Endpoint**: `POST /instance/reconnect`

**Important difference**:
- **Connect**: First time; requires a QR code
- **Reconnect**: Connected before; reuses the session

**When to use it**:
- After restarting the server
- After a temporary connection loss
- To force a reconnection

**No QR code is needed!** The session is already saved.

### 6. Disconnect

**Endpoint**: `POST /instance/disconnect`

**What happens**:
1. Closes the WhatsApp connection
2. Stops receiving messages
3. **Keeps the session saved**
4. You can reconnect later without a QR code

**When to use it**:
- Temporary maintenance
- Pausing operations
- Changing settings

### 7. Log Out

**Endpoint**: `POST /instance/logout`

**How it differs from Disconnect**:
- **Disconnect**: Turns off the connection but keeps the session
- **Logout**: Removes the session completely

**What happens**:
1. Removes the WhatsApp session
2. Disconnects completely
3. **A new QR code is required** to connect again
4. It is as if the instance had never connected

**When to use it**:
- Switching numbers
- Completely clearing the connection
- Resetting the instance

### 8. Delete

**Endpoint**: `DELETE /instance/delete/:id`

**What happens**:
1. Logs out if the instance is connected
2. Removes all messages for that instance
3. Removes all labels for that instance
4. **Deletes everything from the database**
5. This operation cannot be undone

**⚠️ WARNING**: There is no way to undo this!

---

## Advanced Settings

### What They Are

Additional settings for changing an instance's behavior.

### Available Options

**alwaysOnline** - Always appear online
```
true = Always show as "online"
false = Normal (online when in use)
```

**rejectCall** - Automatically reject calls
```
true = Reject voice/video calls
false = Handle normally
```

**msgRejectCall** - Message sent when rejecting a call
```
Example: "Sorry, I can't take calls. Please send a text message."
Sent automatically when a call is rejected
```

**readMessages** - Automatically mark messages as read
```
true = Mark all incoming messages as read
false = Normal (you mark them manually)
```

**ignoreGroups** - Ignore group messages
```
true = Do not process group events
false = Normal (receive everything)
```

**ignoreStatus** - Ignore statuses/stories
```
true = Do not process status updates
false = Normal (receive everything)
```

### Configure Settings

**Endpoint**: `POST /instance/:id/advanced-settings`

**Example**:
```json
{
  "alwaysOnline": true,
  "rejectCall": true,
  "msgRejectCall": "I can't take calls; please send a message!",
  "readMessages": false,
  "ignoreGroups": false,
  "ignoreStatus": true
}
```

**Effect**: Applied immediately without reconnecting!

---

## Event System

### What Events Are

Notifications that Evolution GO sends when something happens.

**Analogy**: Like phone notifications
- “New message received!”
- “Someone joined the group!”
- “Incoming call!”

### Event Types

**Messages**:
- `MESSAGE` - Message received
- `MESSAGE_SENT` - Message sent
- `MESSAGE_UPDATE` - Message edited/deleted
- `MESSAGE_REACTION` - Reaction to a message

**Groups**:
- `GROUP_UPDATE` - Group updated
- `GROUP_PARTICIPANT_UPDATE` - Someone joined/left

**Connection**:
- `CONNECTION_UPDATE` - Connection status changed
- `QR_CODE` - QR code generated
- `QRCODE_UPDATED` - QR code updated

**Other**:
- `PRESENCE_UPDATE` - Someone came online/went offline
- `CALL` - Incoming call
- `CONTACT_UPDATE` - Contact updated
- `LABEL` - Label created/updated

### Subscribe to Events

**Choose the events you want when connecting**:

```json
POST /instance/connect
{
  "instanceName": "sales",
  "subscribe": ["MESSAGE", "GROUP_UPDATE", "CALL"]
}
```

**Options**:
- Specific list: `["MESSAGE", "CALL"]`
- All events: `["ALL"]`
- Messages only (default): `["MESSAGE"]`

### Event Destinations

Events can be sent to multiple destinations at the same time:

**Webhook** (HTTP POST):
```json
{
  "webhookUrl": "https://mysite.com/webhook"
}
```

**RabbitMQ** (message queue):
```json
{
  "rabbitmqEnable": "true"
}
```

**WebSocket** (real time):
```json
{
  "websocketEnable": "true"
}
```

**NATS** (event system):
```json
{
  "natsEnable": "true"
}
```

**You can enable them all together!** Each event is sent to every configured destination.

---

## Proxy

### What a Proxy Is

An intermediary server between you and WhatsApp.

**Analogy**: Like using a courier service
- You → Courier → Recipient
- Your IP address is hidden
- WhatsApp sees the proxy's IP address

### When to Use One

**Recommended if**:
- You have many instances (>10)
- You want to hide your real IP address
- You need multiple IP addresses
- WhatsApp has blocked your IP address

### Configure a Proxy

**Endpoint**: `POST /instance/proxy/:id`

**Example**:
```json
{
  "host": "proxy.example.com",
  "port": "8080",
  "username": "user",       // Optional
  "password": "password"    // Optional
}
```

**Important**: Reconnect for the change to take effect!

### Remove a Proxy

**Endpoint**: `DELETE /instance/proxy/:id`

Removes the proxy and switches back to a direct connection.

---

## Best Practices

### 1. Naming

Use descriptive names:

**✅ Good**:
- `sales-south-region`
- `support-level-1`
- `marketing-campaigns`
- `customer-service-24h`

**❌ Avoid**:
- `test`
- `instance1`
- `my-instance`
- `zap`

### 2. Manage Events

**Subscribe only to what you need**:

```json
// ✅ Good - only what you need
{"subscribe": ["MESSAGE", "GROUP_UPDATE"]}

// ❌ Avoid - unnecessary traffic
{"subscribe": ["ALL"]}
```

Fewer events = less processing = faster performance

### 3. Advanced Settings

**Optimize settings for your use case**:

```json
// Customer service bot
{
  "ignoreGroups": true,    // Does not need groups
  "ignoreStatus": true,    // Does not need statuses
  "readMessages": true    // Automatically marks messages as read
}

// Group monitoring
{
  "ignoreGroups": false,   // Needs groups
  "ignoreStatus": true,    // Does not need statuses
  "readMessages": false   // Does not mark messages as read
}
```

### 4. Use a Proxy

**If you have many instances** (>10):

- Helps avoid IP blocks
- Distributes the load
- Improves stability

### 5. Monitor Logs

**Keep an eye on your instance**:

```bash
GET /instance/logs/sales?level=ERROR&limit=50
```

Find errors before they cause problems!

### 6. Clean Up Regularly

**Delete unused instances**:

```bash
DELETE /instance/delete/old-test
```

Frees resources and keeps the system organized.

### 7. Reconnect vs. Logout

**Know the difference**:

| Situation | Use |
|-----------|-----|
| Server restarted | Reconnect |
| Connection lost | Reconnect |
| Switching numbers | Logout |
| Clear everything | Logout + Delete |

---

## Limitations

### WhatsApp Limits

**Devices**:
- Maximum of 4 devices per number
- Evolution GO counts as 1 device

**QR code**:
- Expires in about 40 seconds
- Limited number of attempts per hour

**Reconnection**:
- Do not reconnect more than once per minute
- The account may be temporarily blocked

### Evolution GO Limits

**Per server**:
- Depends on available RAM
- Each instance uses about 50-100MB
- Example: 16GB RAM = about 100 instances

**Database**:
- PostgreSQL: 100 simultaneous connections (default)
- You can configure a higher limit if needed

---

## Troubleshooting

### `no active session found`

**Problem**: Client does not exist.

**Cause**: It has not connected yet or the session expired.

**Solution**:
1. Connect with `POST /instance/connect`
2. Scan the QR code
3. Wait for the connection to complete

### `client disconnected`

**Problem**: Lost the connection to WhatsApp.

**Cause**: Internet connection dropped or WhatsApp is unstable.

**Solution**:
```bash
POST /instance/reconnect
```

### QR Code Does Not Appear

**Problem**: QR code is empty or null.

**Cause**: Client is still starting up.

**Solution**:
1. Wait 2-3 seconds after `/connect`
2. Try `/instance/qr` again
3. If the issue continues, try reconnecting

### Does Not Reconnect After Restart

**Problem**: You have to scan a QR code again.

**Cause**: Session is corrupted or expired.

**Solution**:
```bash
# 1. Log out completely
POST /instance/logout

# 2. Connect again
POST /instance/connect

# 3. Scan the new QR code
```

### Messages Do Not Arrive

**Problem**: Events are not received.

**Cause**: Incorrect event configuration.

**Solution**:
1. Check that you subscribed to the `MESSAGE` event
2. Test the webhook/RabbitMQ
3. Check the instance logs

---

## Complete Example

### From Setup to Sending a Message

```bash
# 1. Create an instance
POST /instance/create
{
  "name": "sales",
  "token": "sales-token-123"
}

# 2. Connect
POST /instance/connect
{
  "instanceName": "sales",
  "webhookUrl": "https://mysite.com/webhook",
  "subscribe": ["MESSAGE"]
}

# 3. Wait 2 seconds...

# 4. Get the QR code
GET /instance/qr?instanceName=sales

# 5. Scan the QR code with your phone

# 6. Wait for the connection (about 5 seconds)

# 7. Send a message!
POST /send/text
Headers: apikey: sales-token-123
{
  "number": "5511999999999",
  "text": "Hello! This is my first message!"
}
```

---

## Quick Summary

| Concept | Explanation |
|---------|-------------|
| **Instance** | An independent WhatsApp connection |
| **QR code** | Code used to pair with a phone |
| **Connect** | First connection (requires QR code) |
| **Reconnect** | Reconnection (does not require QR code) |
| **Logout** | Removes the session completely |
| **Delete** | Deletes everything (cannot be undone) |
| **Events** | Notifications when something happens |
| **Proxy** | Intermediary server |

**Remember**:
- 📱 Each instance = 1 WhatsApp account
- 🔄 Reconnect does not require a QR code
- 🚪 Logout removes everything
- 📊 Configure only the events you need
- 🔒 Use a proxy for many instances
- 🗑️ Delete unused instances

---

**Evolution GO Documentation v1.0**
