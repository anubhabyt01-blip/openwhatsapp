# QR Code Connection

How the QR code authentication process works in Evolution GO.

## 📋 Contents

- [Overview](#overview)
- [Connection Flow](#connection-flow)
- [QR Code Generation](#qr-code-generation)
- [Reading the QR Code](#reading-the-qr-code)
- [Pairing with a Code](#pairing-with-a-code)
- [Connection States](#connection-states)
- [Automatic Reconnection](#automatic-reconnection)
- [Troubleshooting](#troubleshooting)
- [Best Practices](#best-practices)

---

## Overview

Evolution GO uses WhatsApp's Multi-Device protocol to authenticate instances. The process is based on a QR code, similar to WhatsApp Web.

### How It Works

1. **Generate a QR code**: Evolution GO creates a unique code
2. **Scan it**: Scan the code with WhatsApp on your phone
3. **Pair**: WhatsApp and Evolution GO exchange encryption keys
4. **Active session**: The connection is established and saved in the database

### Why a QR Code?

**Advantages**:
- ✅ Secure: cryptographic keys are exchanged securely
- ✅ No password or phone number required
- ✅ Supports multiple connected devices at the same time
- ✅ Simple and quick process

**Important**: WhatsApp does not offer username and password login for APIs. Authentication is done exclusively through a QR code or pairing code.

---

## Connection Flow

### Full Diagram

```
┌──────────────┐                                        ┌──────────────┐
│ Evolution GO │                                        │  WhatsApp    │
│   Client     │                                        │   Servers    │
└──────┬───────┘                                        └──────┬───────┘
       │                                                       │
       │ 1. POST /instance/connect                            │
       │────────────────────────┐                             │
       │                        │                             │
       │ 2. StartClient()       │                             │
       │<───────────────────────┘                             │
       │                                                       │
       │ 3. Connect WebSocket                                 │
       │──────────────────────────────────────────────────────>│
       │                                                       │
       │ 4. Request QR Code                                   │
       │──────────────────────────────────────────────────────>│
       │                                                       │
       │ 5. QR Code Data (ref + public key)                   │
       │<──────────────────────────────────────────────────────│
       │                                                       │
       │ 6. Generate PNG QR Code                              │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 7. Save QR to Database (base64|text)                 │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 8. Emit QR_CODE Event                                │
       │────────────┐                                          │
       │            │ (Webhook/WebSocket)                      │
       │<───────────┘                                          │
       │                                                       │
┌──────▼───────┐                                              │
│    User      │                                              │
│ (Smartphone) │                                              │
└──────┬───────┘                                              │
       │                                                       │
       │ 9. Open WhatsApp App                                 │
       │    → Linked Devices                                  │
       │    → Scan QR Code                                    │
       │                                                       │
       │ 10. Send Pairing Data (encrypted)                    │
       │──────────────────────────────────────────────────────>│
       │                                                       │
       │ 11. Pairing Success                                  │
       │<──────────────────────────────────────────────────────│
       │                                                       │
┌──────▼───────┐                                              │
│ Evolution GO │                                              │
└──────┬───────┘                                              │
       │                                                       │
       │ 12. Receive Pairing Success Event                    │
       │<──────────────────────────────────────────────────────│
       │                                                       │
       │ 13. Generate Identity & Pre-Keys                     │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 14. Save Session to Database                         │
       │────────────┐                                          │
       │            │ (JID, Keys, Device Info)                │
       │<───────────┘                                          │
       │                                                       │
       │ 15. Update Instance (connected=true, jid=...)        │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 16. Emit CONNECTED Event                             │
       │────────────┐                                          │
       │            │                                          │
       │<───────────┘                                          │
       │                                                       │
       │ 17. Start Message Sync                               │
       │<─────────────────────────────────────────────────────>│
       │                    (bidirectional)                    │
       │                                                       │
```

### Detailed Steps

#### 1. Connect an Instance

**API call**:
```bash
POST /instance/connect
{
  "instanceName": "sales"
}
```

**Actions**:
- Checks whether the instance exists in the database
- Starts a goroutine with the whatsmeow client
- Establishes a WebSocket connection to WhatsApp servers

#### 2. Request a QR Code

Evolution GO requests a unique QR code from WhatsApp. It contains:
- **Ref**: Unique reference that identifies this connection attempt
- **Public Key**: Public key used to start encrypted pairing

#### 3. Generate the QR Image

**Text format in the QR code**:
```
version@ref,public_key,secret,additional_data
```

**Example**:
```
2@ABC123DEF456,GHI789JKL012MNO345,PQR678STU901VWX234,YZA567
```

**Storage**:
The QR code is converted to a PNG image, encoded in base64, and saved in the database together with the original text.

#### 4. Display the QR Code

**In a browser**:
```
GET /instance/qr?instanceName=sales
```

**HTML response**:
```html
<img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUg..." />
```

**JSON API response**:
```bash
GET /instance/qr?instanceName=sales
```

```json
{
  "qrcode": "iVBORw0KGgoAAAANSUhEUgAA...",
  "code": "2@ABC123,DEF456,GHI789,JKL012"
}
```

#### 5. User Scans the Code

**On the smartphone**:
1. Open WhatsApp
2. Menu → Linked Devices
3. Link a device
4. Scan the QR code

**WhatsApp sends**:
- The device's public keys
- The phone number's JID (WhatsApp ID)
- Device information (model, OS)

#### 6. Pairing Completes

After the user scans the QR code:

1. **Evolution GO receives confirmation** from WhatsApp
2. **The session is saved** in the database with:
   - Identity keys
   - Pre-generated keys
   - JID (WhatsApp identifier)
   - Device information
3. **The instance is marked as connected**
4. **The CONNECTED event** is published

---

## QR Code Generation

### QR Code Event

When a QR code is generated:

1. **QR code text** is received from WhatsApp
2. A **PNG image** is created from the text
3. It is **saved in the database** as base64
4. The **QR_CODE event** is published to configured webhooks/websockets

### QR Format

**Structure**:
```
version@ref,pub_key,secret,adv
```

**Components**:
- `version`: Protocol version (usually `2`)
- `ref`: Unique reference (identifies this pairing attempt)
- `pub_key`: Server public key
- `secret`: Shared secret
- `adv`: Advertising data (device info)

**Real example**:
```
2@12345abcdef,67890ghijk,lmnop12345,qrstu67890
```

### Expiration

**Lifetime**: about 40 seconds

**After expiration**:
- Whatsmeow emits a new QR event
- A new QR code is generated
- This repeats up to `max_attempts` (default: 5 attempts)

**Timeout event**:
```go
case *events.QRTimeout:
    logger.Warn("QR Code expired, generating a new one...")
```

---

## Reading the QR Code

### HTTP Endpoint

**Get the QR code through the API**:
```bash
GET /instance/qr?instanceName=sales
```

**Response (JSON)**:
```json
{
  "qrcode": "iVBORw0KGgoAAAANSUhEUgAABAA...",
  "code": "2@12345abcdef,67890ghijk,lmnop12345,qrstu67890"
}
```

**Response (HTML)** - when the request accepts `text/html`:
```html
<!DOCTYPE html>
<html>
<head><title>QR Code - sales</title></head>
<body>
    <h1>QR Code - Instance: sales</h1>
    <img src="data:image/png;base64,iVBORw0KG..." />
    <p>Scan with WhatsApp</p>
</body>
</html>
```

### Through WebSocket

**Connect**:
```javascript
const ws = new WebSocket('ws://localhost:4000/ws?token=TOKEN&instanceId=sales');

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);

    if (data.queue === 'qrcode') {
        const payload = JSON.parse(data.payload);
        const qrBase64 = payload.qrcode;

        // Display the QR code
        document.getElementById('qr-img').src =
            `data:image/png;base64,${qrBase64}`;
    }
};
```

### Through a Webhook

**Configure the webhook**:
```bash
POST /instance/connect
{
  "instanceName": "sales",
  "webhookUrl": "https://my-server.com/webhook",
  "subscribe": ["QRCODE"]
}
```

**Received event**:
```json
{
  "event": "QRCODE",
  "instance": "sales",
  "data": {
    "qrcode": "iVBORw0KGgoAAAANSUhEUgA...",
    "code": "2@12345abcdef,67890ghijk,lmnop12345,qrstu67890"
  }
}
```

---

## Pairing with a Code

### Alternative to a QR Code

You can also pair with an **8-digit code** instead of a QR code.

**Endpoint**:
```bash
POST /instance/pair
{
  "instanceName": "sales",
  "phone": "5511999999999"
}
```

**Response**:
```json
{
  "pairingCode": "ABCD-1234"
}
```

### How to Use It

**On the smartphone**:
1. Open WhatsApp
2. Menu → Linked Devices
3. Link a device
4. Link with phone number
5. Enter `ABCD-1234`

**Advantages**:
- ✅ No camera or QR scanner needed
- ✅ Easier to share remotely

**Disadvantages**:
- ❌ Requires manual entry
- ❌ Less visual than a QR code

### How It Works

Evolution GO generates a unique 8-digit code and returns it through the API. The code is valid for a limited time and can only be used once.

---

## Connection States

### State Machine

```
┌─────────────┐
│ CREATED     │ Instance created, never connected
└──────┬──────┘
       │ POST /instance/connect
       ▼
┌─────────────┐
│ CONNECTING  │ WebSocket starting
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ WAITING_QR  │ Waiting for user to scan
└──────┬──────┘
       │ User scans QR code
       ▼
┌─────────────┐
│ PAIRING     │ Exchanging encryption keys
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ OPEN        │ Connected and authenticated
└──────┬──────┘
       │
       │ Connection error or logout
       ▼
┌─────────────┐
│ DISCONNECTED│
└─────────────┘
```

### Related Events

#### QRCODE
```json
{
  "event": "QRCODE",
  "data": {
    "qrcode": "base64...",
    "code": "2@..."
  }
}
```

#### QR_TIMEOUT
```json
{
  "event": "QR_TIMEOUT",
  "data": {
    "attempts": 1,
    "maxAttempts": 5
  }
}
```

#### QR_SUCCESS
```json
{
  "event": "QR_SUCCESS",
  "data": {
    "jid": "5511999999999@s.whatsapp.net"
  }
}
```

#### CONNECTED
```json
{
  "event": "CONNECTED",
  "data": {
    "jid": "5511999999999@s.whatsapp.net",
    "name": "João Silva",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

---

## Automatic Reconnection

### After the First Pairing

After the first successful QR code pairing:

1. **The session is saved** in the PostgreSQL database
2. **On the next startup**: The session is loaded automatically
3. **The client connects directly** without requiring another QR code

Evolution GO maintains several tables to store session information and the cryptographic keys required for reconnection.

### Reconnection Attempts

If a connection drops, Evolution GO automatically attempts to reconnect using an increasing delay:

- Attempt 1: 2 seconds
- Attempt 2: 4 seconds
- Attempt 3: 8 seconds
- Attempt 4: 16 seconds
- Attempt 5: 32 seconds

### When a New QR Code Is Needed

A new QR code is required in some situations:

- ❌ After an explicit logout through the API
- ❌ The device is manually removed in the WhatsApp app
- ❌ The session expires (more than 14 days offline)
- ❌ The account is temporarily or permanently blocked

---

## Troubleshooting

### QR Code Does Not Appear

**Diagnosis**:
```bash
GET /instance/logs/:instanceId?level=ERROR
```

**Common causes**:
1. Client is not connected to the WebSocket
2. Firewall is blocking the connection to WhatsApp servers
3. Instance is already connected (no QR code is needed)

**Solution**:
```bash
# Force a reconnection
POST /instance/reconnect
{
  "instanceName": "sales"
}
```

### QR Code Expires Too Quickly

**Cause**: Delay between generation and display.

**Solution**: Use WebSocket to receive QR codes in real time.

```javascript
const ws = new WebSocket('ws://localhost:4000/ws?token=TOKEN&instanceId=sales');

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    if (data.queue === 'qrcode') {
        // Display immediately
        showQRCode(data.payload.qrcode);
    }
};
```

### Scanned the QR Code but Did Not Connect

**Diagnosis**:
```bash
GET /instance/status?instanceName=sales
```

**Expected response after scanning**:
```json
{
  "connected": true,
  "loggedIn": true,
  "jid": "5511999999999@s.whatsapp.net"
}
```

**If `connected: false` persists**:
1. Check the error logs
2. Try logging out and generating a new QR code
3. Check that WhatsApp is up to date

### Error: “too many attempts”

**Cause**: The QR code expired 5 times.

**Solution**:
```bash
# Disconnect
POST /instance/disconnect

# Wait 30 seconds

# Reconnect
POST /instance/connect
```

---

## Best Practices

### 1. Display QR Codes in Real Time

Use WebSocket instead of polling:

**❌ Avoid** (polling):
```javascript
setInterval(() => {
    fetch('/instance/qr?instanceName=sales')
        .then(res => res.json())
        .then(data => showQR(data.qrcode));
}, 5000);  // Every 5 seconds
```

**✅ Recommended** (WebSocket):
```javascript
const ws = new WebSocket('ws://localhost:4000/ws?token=TOKEN&instanceId=sales');
ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    if (data.queue === 'qrcode') showQR(data.payload.qrcode);
};
```

### 2. Show Visual Feedback

Show the user the connection state:

```javascript
ws.onmessage = (event) => {
    const { queue } = JSON.parse(event.data);

    switch(queue) {
        case 'qrcode':
            showStatus('Scan the QR code');
            break;
        case 'qr_success':
            showStatus('QR code scanned! Connecting...');
            break;
        case 'connected':
            showStatus('Connected successfully!');
            break;
    }
};
```

### 3. Set an Inactivity Timeout

Disconnect if the QR code is not scanned within a reasonable time:

```javascript
let qrTimeout;

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);

    if (data.queue === 'qrcode') {
        // Cancel the previous timeout
        clearTimeout(qrTimeout);

        // 2-minute timeout
        qrTimeout = setTimeout(() => {
            alert('QR code expired. Please try again.');
            ws.close();
        }, 120000);
    }

    if (data.queue === 'connected') {
        clearTimeout(qrTimeout);
    }
};
```

### 4. Validate the Session Before Requesting a QR Code

```bash
# Check status first
GET /instance/status?instanceName=sales

# If already connected, no QR code is needed
# If disconnected but a session exists, try reconnecting
# Generate a QR code only if there is no session
```

---

## Next Steps

- [Multi-Device](./multi-device.md) - Understand the Multi-Device protocol
- [WhatsApp Instances](../conceitos-core/instances.md) - Full lifecycle
- [Event System](./events-system.md) - Receive connection events
- [Instances API](../guias-api/api-instances.md) - All endpoints

---

**Documentation generated for Evolution GO v1.0**
