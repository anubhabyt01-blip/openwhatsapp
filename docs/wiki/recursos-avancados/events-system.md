# Event System

A complete real-time notification system for Evolution GO. Receive WhatsApp events through multiple channels: Webhooks, RabbitMQ, NATS, and WebSocket.

## 📋 Contents

- [Overview](#overview)
- [Available Channels](#available-channels)
- [Webhook](#webhook)
- [RabbitMQ](#rabbitmq)
- [NATS](#nats)
- [WebSocket](#websocket)
- [Configuration](#configuration)
- [Event Types](#event-types)
- [Payload Format](#payload-format)
- [Multiple Channels at Once](#multiple-channels-at-once)
- [Practical Examples](#practical-examples)

---

## Overview

Evolution GO sends WhatsApp event notifications in real time through different communication channels:

- **Webhook (HTTP POST)**: Ideal for simple integration with external APIs
- **RabbitMQ (AMQP)**: Message broker for enterprise architectures and reliable queues
- **NATS**: Lightweight message broker for high-performance communication
- **WebSocket**: Persistent connection for dashboards and web applications

You can enable multiple channels at the same time; events are sent to every configured channel.

### Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    WhatsApp Event                        │
│                  (message received)                      │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│               Whatsmeow Event Handler                    │
│          (detects WhatsApp event)                        │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                Event Router/Dispatcher                   │
│           (filters subscribed events)                    │
└─────┬──────┬──────┬──────┬────────────────────────────┘
      │      │      │      │
      ▼      ▼      ▼      ▼
   ┌────┐ ┌────┐ ┌────┐ ┌─────┐
   │Web │ │AMQP│ │NATS│ │Web  │
   │hook│ │MQ  │ │    │ │Socket│
   └─┬──┘ └─┬──┘ └─┬──┘ └──┬──┘
     ▼      ▼      ▼       ▼
  ┌────┐ ┌────┐ ┌────┐ ┌─────┐
  │HTTP│ │Queue│ │Topic│ │WS   │
  │POST│ │     │ │     │ │Conn │
  └────┘ └────┘ └────┘ └─────┘
```

---

## Available Channels

### Channel Comparison

| Producer | Latency | Throughput | Persistence | Complexity | Use case |
|----------|---------|------------|-------------|------------|----------|
| **Webhook** | Low | Medium | No | Low | Simple API integration |
| **RabbitMQ** | Medium | High | Yes | High | Distributed architectures, queues |
| **NATS** | Very low | Very high | Optional | Medium | Real time, pub/sub, microservices |
| **WebSocket** | Very low | High | No | Medium | Web apps, dashboards |

---

## Webhook

### Overview

Sends events through HTTP POST to a URL you configure. It is the simplest way to integrate Evolution GO with your applications.

### Features

- **Automatic retry**: 5 attempts, with a 30-second interval between attempts
- **Timeout**: Configurable
- **Content-Type**: `application/json`
- **Method**: HTTP POST

### Configuration

**Environment variables**:
```env
# Global webhook (receives events from all instances)
WEBHOOK_URL=https://my-server.com/webhook
```

**Per instance** (through Connect):
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "apikey: instance-token" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://my-server.com/sales-webhook",
    "subscribe": ["MESSAGE", "READ_RECEIPT", "GROUP", "CALL"],
    "rabbitmqEnabled": "disabled",
    "websocketEnable": "disabled",
    "natsEnabled": "disabled"
  }'
```

> **Note**: The instance is identified by the token in the `apikey` header, not by `instanceName` in the body.

### How It Works

When a WhatsApp event occurs:

1. **Global webhook**: If `WEBHOOK_URL` is configured, all events are sent to this URL
2. **Per-instance webhook**: If configured in `POST /instance/connect`, that instance's events go to its specific URL
3. **Automatic retry**: If the request fails, Evolution GO retries up to 5 times
4. **Interval**: 30 seconds between attempts

### HTTP Request

**Headers**:
```
POST /webhook HTTP/1.1
Host: my-server.com
Content-Type: application/json
```

**Body**:
```json
{
  "event": "MESSAGE",
  "instance": "sales",
  "data": {
    "key": {
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": false,
      "id": "3EB0C5A277F7F9B6C599"
    },
    "message": {
      "conversation": "Hello!"
    },
    "messageTimestamp": "1699999999"
  }
}
```

### Receiver Server Implementations

**Node.js (Express)**:
```javascript
const express = require('express');
const app = express();

app.use(express.json());

app.post('/webhook', (req, res) => {
    const { event, instance, data } = req.body;

    console.log(`Received event: ${event} from instance ${instance}`);
    console.log('Data:', JSON.stringify(data, null, 2));

    // Process the event
    if (event === 'MESSAGE') {
        const message = data.message.conversation;
        const from = data.key.remoteJid;
        console.log(`Message from ${from}: ${message}`);
    }

    // IMPORTANT: Return 200 OK quickly
    res.status(200).json({ received: true });
});

app.listen(3000, () => console.log('Webhook server running on port 3000'));
```

**Python (Flask)**:
```python
from flask import Flask, request, jsonify

app = Flask(__name__)

@app.route('/webhook', methods=['POST'])
def webhook():
    data = request.json
    event = data.get('event')
    instance = data.get('instance')
    payload = data.get('data')

    print(f"Received event: {event} from instance {instance}")

    if event == 'MESSAGE':
        message = payload.get('message', {}).get('conversation')
        from_jid = payload.get('key', {}).get('remoteJid')
        print(f"Message from {from_jid}: {message}")

    return jsonify({'received': True}), 200

if __name__ == '__main__':
    app.run(port=3000)
```

---

## RabbitMQ

### Overview

Publishes events to RabbitMQ queues (AMQP). Ideal for distributed architectures that need reliable, persistent queues.

### Features

- **Durable queues**: Messages survive server restarts
- **High availability**: Automatic replication across nodes
- **Automatic retry**: 3 attempts with increasing intervals
- **Delivery confirmations**: Confirms that the message was received
- **Heartbeat**: Checks the connection every 30 seconds
- **Automatic reconnection**: Reconnects automatically after a failure

### Configuration

**Environment variables**:
```env
# RabbitMQ connection URL
AMQP_URL=amqp://user:password@localhost:5672/

# Enable RabbitMQ globally
AMQP_GLOBAL_ENABLED=true

# Global events (fallback mode)
AMQP_GLOBAL_EVENTS=MESSAGE,SEND_MESSAGE,GROUP,CALL

# Specific events (takes priority over global)
AMQP_SPECIFIC_EVENTS=message,sendmessage,groupinfo,calloffer
```

### Queue Types

#### Mode 1: AMQP_SPECIFIC_EVENTS (Recommended)

Creates queues for exact events:

```env
AMQP_SPECIFIC_EVENTS=message,sendmessage,receipt,presence
```

**Queues created**:
- `message` - Received messages
- `sendmessage` - Sent messages
- `receipt` - Read receipts
- `presence` - Online/offline status

#### Mode 2: AMQP_GLOBAL_EVENTS (Fallback)

Maps global events to multiple queues:

```env
AMQP_GLOBAL_EVENTS=MESSAGE,CALL,CONNECTION
```

**Event mapping**:
- `MESSAGE` → queue `message`
- `SEND_MESSAGE` → queue `sendmessage`
- `READ_RECEIPT` → queue `receipt`
- `PRESENCE` → queue `presence`
- `CALL` → queues `calloffer`, `callaccept`, `callterminate`
- `CONNECTION` → queues `connected`, `disconnected`, `loggedout`
- `GROUP` → queues `groupinfo`, `joinedgroup`
- `QRCODE` → queues `qrcode`, `qrtimeout`, `qrsuccess`

### Queue Properties

RabbitMQ queues created by Evolution GO are configured with:

- **Quorum queues**: Automatic replication for high availability
- **Durability**: Messages persist after a server restart
- **Persistence**: All messages are marked as persistent

### Consume Messages

**Go (amqp091-go)**:
```go
package main

import (
    "fmt"
    "log"
    amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
    conn, err := amqp.Dial("amqp://user:password@localhost:5672/")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        log.Fatal(err)
    }
    defer ch.Close()

    msgs, err := ch.Consume(
        "message",  // queue
        "",         // consumer
        true,       // auto-ack
        false,      // exclusive
        false,      // no-local
        false,      // no-wait
        nil,        // args
    )
    if err != nil {
        log.Fatal(err)
    }

    forever := make(chan bool)

    go func() {
        for d := range msgs {
            fmt.Printf("Received: %s\n", d.Body)
        }
    }()

    fmt.Println("Waiting for messages...")
    <-forever
}
```

**Python (pika)**:
```python
import pika
import json

connection = pika.BlockingConnection(
    pika.ConnectionParameters('localhost'))
channel = connection.channel()

def callback(ch, method, properties, body):
    data = json.loads(body)
    print(f"Received event: {data}")

    if data.get('event') == 'MESSAGE':
        message = data.get('data', {}).get('message', {}).get('conversation')
        print(f"Message: {message}")

channel.basic_consume(queue='message', on_message_callback=callback, auto_ack=True)

print('Waiting for messages...')
channel.start_consuming()
```

---

## NATS

### Overview

Publishes events to NATS subjects. Ideal for real-time communication with minimal latency.

### Features

- **Ultra-low latency**: Extremely fast communication
- **Native pub/sub**: Multiple consumers can receive the same event
- **Lightweight and fast**: Less overhead than RabbitMQ
- **Clustering**: Native support for distributed clusters

### Configuration

```env
# NATS connection URL
NATS_URL=nats://localhost:4222

# Enable NATS
NATS_ENABLED=true
```

### Subjects

Events are published to subjects in this format:

```
evolution.{instance}.{event_type}
```

**Examples**:
- `evolution.sales.message` - Messages from the "sales" instance
- `evolution.support.calloffer` - Calls from the "support" instance
- `evolution.*.message` - Messages from all instances (wildcard)

### Consume Events

**Go (nats.go)**:
```go
package main

import (
    "fmt"
    "log"
    "github.com/nats-io/nats.go"
)

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal(err)
    }
    defer nc.Close()

    // Subscribe to message events from all instances
    sub, err := nc.Subscribe("evolution.*.message", func(m *nats.Msg) {
        fmt.Printf("Received on subject %s: %s\n", m.Subject, string(m.Data))
    })
    if err != nil {
        log.Fatal(err)
    }
    defer sub.Unsubscribe()

    // Keep running
    select {}
}
```

---

## WebSocket

### Overview

Sends events through a persistent WebSocket connection. Ideal for dashboards and web applications that need real-time updates.

### Features

- **Two-way connection**: Bidirectional communication
- **Low latency**: Ideal for real-time interfaces
- **Secure management**: Multiple simultaneous connections
- **Two modes**: Broadcast (all events) or per-instance

### Connection Types

#### 1. Per-Instance Connection

Receives events from a single instance:

```
ws://localhost:4000/ws?token=INSTANCE_TOKEN&instanceId=sales
```

#### 2. Broadcast Connection

Receives events from **all instances**:

```
ws://localhost:4000/ws?token=GLOBAL_API_KEY
```

### Connection Management

Evolution GO manages WebSocket connections automatically:

- **Per-instance connections**: Each instance can have its own connection
- **Broadcast connections**: Receive events from all instances
- **Automatic disconnect**: Detects and removes inactive connections
- **Thread-safe**: Multiple connections can be managed at once

### JavaScript Client

```javascript
// Connect to a specific instance
const token = 'sales-instance-token';
const instanceId = 'sales';
const ws = new WebSocket(`ws://localhost:4000/ws?token=${token}&instanceId=${instanceId}`);

ws.onopen = () => {
    console.log('WebSocket connected!');
};

ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    console.log('Received event:', data.queue);
    console.log('Payload:', JSON.parse(data.payload));

    if (data.queue === 'message') {
        const message = JSON.parse(data.payload);
        console.log('New message:', message.data.message.conversation);
    }
};

ws.onerror = (error) => {
    console.error('WebSocket error:', error);
};

ws.onclose = () => {
    console.log('WebSocket disconnected');
    // Reconnect after 5 seconds
    setTimeout(() => {
        console.log('Reconnecting...');
        // Create a new connection
    }, 5000);
};
```

### Python Client

```python
import asyncio
import websockets
import json

async def listen_events():
    uri = "ws://localhost:4000/ws?token=TOKEN&instanceId=sales"

    async with websockets.connect(uri) as websocket:
        print("WebSocket connected!")

        async for message in websocket:
            data = json.loads(message)
            queue = data.get('queue')
            payload = json.loads(data.get('payload'))

            print(f"Event: {queue}")

            if queue == 'message':
                msg_text = payload.get('data', {}).get('message', {}).get('conversation')
                print(f"Received message: {msg_text}")

asyncio.run(listen_events())
```

---

## Configuration

### Complete Example (.env)

```env
# ===== WEBHOOK =====
WEBHOOK_URL=https://my-server.com/global-webhook

# ===== RABBITMQ =====
AMQP_URL=amqp://admin:password@rabbitmq:5672/
AMQP_GLOBAL_ENABLED=true
AMQP_SPECIFIC_EVENTS=message,sendmessage,receipt,presence,calloffer

# ===== NATS =====
NATS_URL=nats://nats:4222
NATS_ENABLED=true

# ===== WEBSOCKET =====
# WebSocket is enabled automatically
# Open: ws://localhost:4000/ws
```

### Per-Instance Configuration

```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "apikey: sales-instance-token" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://my-server.com/sales-webhook",
    "subscribe": ["MESSAGE", "GROUP", "CALL"],
    "rabbitmqEnabled": "enabled",
    "websocketEnable": "disabled",
    "natsEnabled": "enabled"
  }'
```

**Behavior**:
- `rabbitmqEnabled: "enabled"` or `"disabled"` - Enables/disables RabbitMQ for this instance
- `websocketEnable: "disabled"` or another value - Enables/disables WebSocket
- `natsEnabled: "enabled"` or `"disabled"` - Enables/disables NATS
- `webhookUrl` - URL for this instance
- `subscribe` - Array of event categories: `MESSAGE`, `READ_RECEIPT`, `PRESENCE`, `HISTORY_SYNC`, `CHAT_PRESENCE`, `CALL`, `CONNECTION`, `QRCODE`, `LABEL`, `CONTACT`, `GROUP`, `NEWSLETTER`, or `ALL`

---

## Event Types

### Categories vs. Individual Events

Evolution GO uses two levels of event classification:

**Event categories** (used in `subscribe`):
- Written in **UPPERCASE**: `MESSAGE`, `GROUP`, `CALL`, etc.
- Group multiple related events
- Used to filter which event categories you receive through `subscribe`

**Individual events** (names of emitted events):
- Written in **lowercase**: `message`, `groupinfo`, `calloffer`, etc.
- These are the specific events received through the webhook/queue
- Each category can produce multiple individual events

**Example mapping**:

| Category (`subscribe`) | Individual events emitted |
|------------------------|---------------------------|
| `MESSAGE` | `Message` (event received by the webhook) |
| `SEND_MESSAGE` | `SendMessage` |
| `READ_RECEIPT` | `Receipt` |
| `GROUP` | `GroupInfo`, `JoinedGroup` |
| `CALL` | `CallOffer`, `CallAccept`, `CallTerminate` |
| `CONNECTION` | `Connected`, `Disconnected`, `LoggedOut` |
| `QRCODE` | `PairSuccess`, `Disconnected` (with QR) |
| `ALL` | All events |

**Practical example**:
```json
// In connect, filter by category:
{
  "subscribe": ["MESSAGE", "GROUP", "CALL"]
}

// The webhook receives the individual event:
{
  "event": "Message",  // or "GroupInfo", "CallOffer", etc.
  "data": { ... }
}
```

### Message Events

**Categories**: `MESSAGE` and `SEND_MESSAGE`

- `Message` - Message received
- `SendMessage` - Message sent
- `Receipt` - Read receipt (`READ_RECEIPT`)
- Reactions, edits, and message deletions

### Group Events

**Category**: `GROUP`

- `GroupInfo` - Group information updated (name, description, participants)
- `JoinedGroup` - Bot added to a group

### Call Events

**Category**: `CALL`

- `CallOffer` - Incoming call
- `CallAccept` - Call accepted
- `CallTerminate` - Call ended

### Connection Events

**Category**: `CONNECTION`

- `Connected` - Instance connected successfully
- `Disconnected` - Instance disconnected
- `LoggedOut` - Logged out (by another session or WhatsApp)
- `TemporaryBan` - Account temporarily banned

### QR Code Events

**Category**: `QRCODE`

- `PairSuccess` - QR code scanned successfully
- `Disconnected` - Disconnected (may include QR information)

### Presence Events

**Categories**: `PRESENCE` and `CHAT_PRESENCE`

- `Presence` - Contact online/offline status
- `ChatPresence` - Typing/recording audio

### Contact Events

**Category**: `CONTACT`

- `Contact` - Contact information updated
- `PushName` - Contact name changed

### Label Events

**Category**: `LABEL`

- `LabelEdit` - Label created/edited/deleted
- `LabelAssociationChat` - Label associated with a chat
- `LabelAssociationMessage` - Label associated with a message

### Newsletter Events

**Category**: `NEWSLETTER`

- `NewsletterJoin` - Subscribed to a newsletter
- `NewsletterLeave` - Left a newsletter

### History Synchronization

**Category**: `HISTORY_SYNC`

- `HistorySync` - Phone history synchronization
- `OfflineSyncCompleted` - Offline synchronization completed

---

## Payload Format

> **📚 Detailed Webhook Examples**
>
> For complete JSON examples of all webhook events, see our detailed documentation:
>
> 🔗 **[Webhook - Complete Examples (Notion)](https://atendai.notion.site/Webhook-11b50bf742da80d99acafe4d92ccd054?pvs=74)**
>
> This guide contains real payload examples for every event type, including text messages, media, groups, calls, and more.

### Standard Structure

```json
{
  "event": "MESSAGE",
  "instance": "instance-name",
  "data": {
    // ... event-specific data
  }
}
```

### Example: Incoming Message

```json
{
  "event": "MESSAGE",
  "instance": "sales",
  "data": {
    "key": {
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": false,
      "id": "3EB0C5A277F7F9B6C599"
    },
    "message": {
      "conversation": "Hello! I would like information about your products."
    },
    "messageTimestamp": "1699999999",
    "pushName": "João Silva"
  }
}
```

### Example: Group Created

```json
{
  "event": "GROUP_UPDATE",
  "instance": "support",
  "data": {
    "jid": "120363XXXXXXXXXX@g.us",
    "subject": "Technical Support",
    "announce": false,
    "participants": [
      "5511999999999@s.whatsapp.net",
      "5511888888888@s.whatsapp.net"
    ]
  }
}
```

### Example: Incoming Call

```json
{
  "event": "CALL",
  "instance": "sales",
  "data": {
    "id": "ABC123",
    "from": "5511999999999@s.whatsapp.net",
    "timestamp": "1699999999",
    "isVideo": false,
    "isGroup": false
  }
}
```

---

## Multiple Channels at Once

### Scenario: All Channels Active

```env
# Enable everything
WEBHOOK_URL=https://api.example.com/webhook
AMQP_URL=amqp://localhost:5672/
AMQP_GLOBAL_ENABLED=true
NATS_URL=nats://localhost:4222
NATS_ENABLED=true
```

```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "apikey: sales-token" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://api.example.com/sales-webhook",
    "rabbitmqEnabled": "enabled",
    "websocketEnable": "disabled",
    "natsEnabled": "enabled",
    "subscribe": ["MESSAGE"]
  }'
```

**Result**: When one message arrives, the event is sent to:
1. ✅ Global webhook (`WEBHOOK_URL`)
2. ✅ Instance webhook (`webhookUrl`)
3. ✅ RabbitMQ `message` queue
4. ✅ NATS subject `evolution.sales.message`
5. ✅ Connected WebSocket clients

**Total**: **5 destinations** for the same event!

---

## Practical Examples

### 1. Basic Webhook Setup

```bash
# .env
WEBHOOK_URL=https://my-domain.com/webhook

# Connect an instance
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: bot-token-123" \
  -d '{
    "subscribe": ["MESSAGE"]
  }'

# Receiver server
node webhook-server.js
```

### 2. Distributed Architecture with RabbitMQ

```bash
# Docker Compose
 docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management

# .env
AMQP_URL=amqp://guest:guest@localhost:5672/
AMQP_GLOBAL_ENABLED=true
AMQP_SPECIFIC_EVENTS=message,sendmessage

# Python consumer
python rabbitmq-consumer.py
```

### 3. Real-Time Dashboard with WebSocket

```html
<!DOCTYPE html>
<html>
<head>
    <title>Evolution GO Dashboard</title>
</head>
<body>
    <h1>Real-Time Messages</h1>
    <div id="messages"></div>

    <script>
        const ws = new WebSocket('ws://localhost:4000/ws?token=GLOBAL_API_KEY');

        ws.onmessage = (event) => {
            const data = JSON.parse(event.data);
            const payload = JSON.parse(data.payload);

            if (data.queue === 'message') {
                const message = payload.data.message.conversation;
                const from = payload.data.pushName;

                const div = document.getElementById('messages');
                div.innerHTML += `<p><strong>${from}:</strong> ${message}</p>`;
            }
        };
    </script>
</body>
</html>
```

### 4. Microservices with NATS

```bash
# Service 1: Process messages
nats-consumer-messages.py

# Service 2: Process calls
nats-consumer-calls.py

# Service 3: Analytics
nats-consumer-analytics.py

# Each consumes independently
```

---

## Best Practices

### 1. Choose the Right Channel

**Webhook** is ideal for:
- Simple integration with existing APIs
- Applications that do not need complex delivery guarantees
- Cases where you control the receiving server

**RabbitMQ** is ideal for:
- Distributed architectures with multiple consumers
- Cases where you need to ensure no message is lost
- Systems that require high availability

**NATS** is ideal for:
- Real-time communication with minimal latency
- Microservice architectures
- High message volumes

**WebSocket** is ideal for:
- Dashboards and control panels
- Web applications showing real-time data
- Instant interface updates

### 2. Subscribe Only to Necessary Events

Configure only the events your application will process:

```javascript
// ❌ Avoid: subscribing to every event
{"subscribe": ["ALL"]}

// ✅ Better: specify only what you need
{"subscribe": ["MESSAGE", "GROUP_UPDATE"]}
```

### 3. Implement Idempotency

With retries, the same event may arrive more than once. Add logic to avoid duplicate processing:

```python
processed_messages = set()

def process_event(message_id, content):
    # Check whether it was already processed
    if message_id in processed_messages:
        print(f"Event {message_id} already processed; ignoring duplicate")
        return

    # Process the event
    print(f"Processing event: {content}")

    # Mark it as processed
    processed_messages.add(message_id)
```

### 4. Monitor Queues

**RabbitMQ**:
```bash
# Check queues
rabbitmqctl list_queues name messages consumers

# Web interface
http://localhost:15672
```

**NATS**:
```bash
nats server list
nats sub "evolution.>"
```

### 5. Configure a Dead Letter Queue

For RabbitMQ, configure a dead letter queue to capture events that could not be processed after several attempts. See RabbitMQ documentation for configuration details.

---

## Troubleshooting

### Webhook Is Not Being Called

**Diagnosis**:
```bash
# Check instance logs
GET /instance/logs/:instanceId?level=ERROR
```

**Common causes**:
1. Invalid or unreachable URL
2. Firewall blocking requests
3. Server not returning 2xx

**Solution**:
```bash
# Test the URL manually
curl -X POST https://your-webhook.com/endpoint -H "Content-Type: application/json" -d '{"test": true}'
```

### RabbitMQ Does Not Connect

**Error**: `failed to connect to RabbitMQ`

**Solutions**:
1. Check that RabbitMQ is running: `docker ps | grep rabbitmq`
2. Test the connection: `telnet localhost 5672`
3. Check credentials in `AMQP_URL`

### WebSocket Disconnects Constantly

**Causes**:
- Proxy/load balancer does not support WebSocket
- Idle connection timeout

**Solution (Nginx)**:
```nginx
location /ws {
    proxy_pass http://localhost:4000;
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
    proxy_read_timeout 86400;  # 24 hours
}
```

---

## Next Steps

- [Media Storage](./media-storage.md) - MinIO/S3 for files
- [QR Code Connection](./qrcode-connection.md) - Authentication process
- [Multi-Device](./multi-device.md) - Multi-Device support
- [Webhooks API](../guias-api/api-webhooks.md) - Configure webhooks through the API

---

**Documentation generated for Evolution GO v1.0**
