# Architecture

How Evolution GO is organized internally, explained simply.

## Contents

- [Overview](#overview)
- [Three-Layer Architecture](#three-layer-architecture)
- [Main Components](#main-components)
- [How a Request Works](#how-a-request-works)
- [Folder Structure](#folder-structure)
- [Technologies Used](#technologies-used)

---

## Overview

Evolution GO is organized into **three separate layers**. Think of it like a restaurant:

1. **Front desk** (Handler) - Receives your request
2. **Kitchen** (Service) - Prepares the order
3. **Stockroom** (Repository) - Retrieves the ingredients

Each part has a specific role and does not take over the work of the others.

### Why Separate the Layers?

**Benefits**:
- **Organization**: Everything has its place
- **Maintenance**: Problems are easier to find and fix
- **Testing**: Each part can be tested separately
- **Scalability**: Easier to grow and add features

---

## Three-Layer Architecture

### Layer 1: Handler (Front Desk)

**What it does**: Receives HTTP requests and responds to the client.

**Responsibilities**:
- Receive client data (JSON, forms)
- Validate that the data is correct
- Call the Service to do the work
- Return the response (success or error)

**Analogy**: Like a restaurant server
- Takes your order
- Writes everything down correctly
- Passes it to the kitchen
- Brings your food when it is ready

**Real-world example**:
```
Customer: "I want to send a message to number 11999999999"
Handler: "Okay, I'll pass that to the Service..."
Service: "Message sent!"
Handler: "Done, your message was sent!"
```

### Layer 2: Service (Kitchen)

**What it does**: Implements business logic - where the work happens.

**Responsibilities**:
- Apply business rules
- Coordinate between different parts of the system
- Validate complex data
- Manage transactions
- Decide what to do

**Analogy**: Like a restaurant kitchen
- Receives the order from the server
- Prepares the food according to the recipe
- Coordinates the stove, oven, and refrigerator
- Delivers the finished dish

**Real-world example**:
```
Service receives: "Send a message to 11999999999"

Service does:
1. Finds the WhatsApp instance
2. Checks whether it is connected
3. Formats the number correctly
4. Builds the message
5. Sends it through WhatsApp
6. Saves it to the database
7. Notifies the webhook (if configured)
8. Returns "Success!"
```

### Layer 3: Repository (Stockroom)

**What it does**: Manages database data.

**Responsibilities**:
- Save data to the database
- Read data from the database
- Update existing data
- Delete data

**Analogy**: Like a restaurant stockroom
- Stores ingredients
- Supplies them when the kitchen asks
- Receives new ingredients
- Keeps everything organized

**Real-world example**:
```
Service: "I need the information for the 'vendas' instance"
Repository: "Let me look it up in the database... Here it is!"

Service: "Save this message to the database"
Repository: "Okay, saved!"
```

---

## Main Components

### 1. Whatsmeow Service

**What it is**: The component that connects to WhatsApp.

**Analogy**: It is the system's "phone." Each instance has its own "phone" for communicating with WhatsApp.

**Functions**:
- Connect to WhatsApp
- Keep the connection active
- Send messages
- Receive messages
- Manage sessions

### 2. Event Producer

**What it is**: A component that notifies other systems when something happens.

**Analogy**: Like a mail carrier delivering notifications.

**Notification types**:
- **Webhook**: Sends to one of your URLs
- **RabbitMQ**: Sends to a message queue
- **WebSocket**: Sends in real time
- **NATS**: Sends to an event system

**Event examples**:
- "New message received!"
- "QR code generated!"
- "Client disconnected!"

### 3. Storage Service

**What it is**: A component that stores files (photos, videos, audio).

**Options**:
- **MinIO/S3**: For production (cloud server)
- **Local**: For development (a folder on the computer)

**Analogy**: Like an external drive where files are stored.

### 4. Config Service

**What it is**: A component that loads system settings.

**Settings include**:
- Server port
- Database connection
- API keys
- Webhook URLs
- WhatsApp settings

**Analogy**: Like the "house rules" - all configurable settings are kept here.

---

## How a Request Works

### Example: Send a Text Message

```
1. YOU
   │
   │ POST /send/text
   │ {"number": "11999999999", "text": "Hello!"}
   │
   ▼
2. HANDLER (Front Desk)
   │
   │ "A request came in; I'll validate it..."
   │ ✓ JSON is valid
   │ ✓ Required fields are present
   │
   ▼
3. SERVICE (Kitchen)
   │
   │ "I'll prepare the message..."
   │ 1. Find the WhatsApp client
   │ 2. Check whether it is connected
   │ 3. Format the number (11999999999 → 5511999999999@s.whatsapp.net)
   │ 4. Build the message
   │
   ▼
4. WHATSAPP
   │
   │ "Sending message..."
   │ ✓ Message sent
   │ Returns ID: msg_123456
   │
   ▼
5. SERVICE (continued)
   │
   │ "Message sent! Now I'll record it..."
   │ → Save to the database through the REPOSITORY
   │ → Notify the webhook through the EVENT PRODUCER
   │
   ▼
6. HANDLER (continued)
   │
   │ "All done! I'll respond to the client..."
   │
   ▼
7. YOU
   │
   │ Receive response:
   │ {"status": "success", "messageId": "msg_123456"}
```

### Total Time

All of this happens in less than one second! ⚡

---

## Folder Structure

### Simplified Structure

```
evolution-go/
│
├── cmd/
│   └── evolution-go/
│       └── main.go          ← Main file (starts everything)
│
├── pkg/                     ← Main code
│   │
│   ├── instance/            ← Instance management
│   │   ├── handler/         ← Receives HTTP requests
│   │   ├── service/         ← Business logic
│   │   ├── repository/      ← Database access
│   │   └── model/           ← Data structures
│   │
│   ├── message/             ← Message management
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   │
│   ├── group/               ← Group management
│   ├── user/                ← User management
│   ├── chat/                ← Chat management
│   │
│   ├── whatsmeow/           ← WhatsApp connection
│   ├── events/              ← Event system
│   ├── storage/             ← File storage
│   └── config/              ← Configuration
│
├── docs/                    ← Documentation
├── logs/                    ← Log files
└── .env                     ← Settings (passwords, keys)
```

### Organization Pattern

Each feature uses the same structure:

```
feature/
├── handler/      ← Receives requests
├── service/      ← Processes logic
├── repository/   ← Accesses the database
└── model/        ← Defines structures
```

**Example**: To send messages, you have:
- `message/handler/` - Receives the request
- `message/service/` - Prepares and sends it
- `message/repository/` - Saves it to the database
- `message/model/` - Defines what a message looks like

---

## Technologies Used

### Web Framework

**Gin** - HTTP framework for Go
- Fast and lightweight
- Easy to use
- Manages routes and middleware

**What it does**: Receives HTTP requests and routes them to handlers.

### WhatsApp Client

**Whatsmeow** - Library
- Implements the WhatsApp Web protocol
- Multi-device support
- End-to-end encryption

**What it does**: Communicates with WhatsApp servers.

### Database

**GORM** - ORM (Object-Relational Mapper)
- Makes database work easier
- Supports PostgreSQL and SQLite
- Automatic migrations

**What it does**: Converts data between the code and the database.

### Message Queues

**RabbitMQ** - Queue system
**NATS** - Event system
- Reliably deliver notifications
- Support asynchronous processing

**What they do**: Notify other systems when something happens.

### File Storage

**MinIO** - S3-compatible storage
- Stores photos, videos, and audio
- Scalable

**What it does**: Stores sent and received media files.

### Utilities

**QRCode** - Generates QR codes
**UUID** - Generates unique IDs
**WebSocket** - Real-time communication
**Zap Logger** - Structured logs

---

## Instance Lifecycle

### States

```
1. CREATED
   ↓
   (user creates it through the API)
   ↓
2. DISCONNECTED
   ↓
   (user connects)
   ↓
3. CONNECTING
   ↓
   (generates a QR code)
   ↓
4. WAITING FOR SCAN
   ↓
   (user scans the QR code on their phone)
   ↓
5. OPEN/CONNECTED
   ↓
   (can send and receive messages)
   ↓
   (if disconnected)
   ↓
6. DISCONNECTED
   ↓
   (can reconnect without a QR code)
   ↓
5. OPEN/CONNECTED
```

### Available Actions

| State | Available Actions |
|--------|------------------|
| **Created** | Connect, Delete |
| **Disconnected** | Connect, Reconnect, Delete |
| **Connecting** | Wait, Cancel |
| **Waiting for QR** | Scan QR, Timeout |
| **Open** | Send messages, Disconnect, Log out |

---

## Security

### 1. Authentication

All requests require an API key:
- Administrator: Global API key
- Instance: Instance-specific token

### 2. Isolation

Each instance is fully isolated:
- Cannot access other instances' data
- Has its own WhatsApp client
- Has a separate database session

### 3. Validation

All data is validated before processing:
- Phone number format
- Message length
- Allowed file types

### 4. Encryption

WhatsApp uses end-to-end encryption:
- Messages are encrypted automatically
- Keys are stored securely
- No one can intercept them

---

## Scalability

### Horizontal (More Servers)

You can run multiple Evolution GO instances:

```
           ┌─────────────────┐
           │ Load Balancer   │
           └────────┬─────────┘
                    │
        ┌───────────┼───────────┐
        │           │           │
   ┌────▼───┐  ┌───▼────┐  ┌───▼────┐
   │Server 1│  │Server 2│  │Server 3│
   └────┬───┘  └───┬────┘  └───┬────┘
        │          │           │
        └──────────┼───────────┘
                   │
            ┌──────▼──────┐
            │  PostgreSQL │
            └─────────────┘
```

**Benefits**:
- Supports more users
- If one server goes down, the others continue
- Distributes the load

### Vertical (A More Powerful Server)

Upgrade the existing server:
- More CPU
- More RAM
- More disk space

**When to use it**:
- Up to about 100 instances: vertical scaling
- More than 100: horizontal scaling

---

## Visual Summary

### Complete Flow

```
    REQUEST
        ↓
    ┌────────┐
    │Handler │ ← Validates data
    └───┬────┘
        ↓
    ┌────────┐
    │Service │ ← Applies logic
    └───┬────┘
        ↓
    ┌────────────┐
    │Repository  │ ← Saves/reads data
    └───┬────────┘
        ↓
    ┌────────┐
    │Database│
    └────────┘
```

### Connected Components

```
┌──────────────────────────────────┐
│      Evolution GO Server         │
├──────────────────────────────────┤
│                                  │
│  ┌────────┐      ┌───────────┐  │
│  │Handler │─────>│ Service   │  │
│  └────────┘      └─────┬─────┘  │
│                        │         │
│         ┌──────────────┼────────┐│
│         │              │        ││
│    ┌────▼───┐    ┌────▼────┐   ││
│    │Whatsapp│    │Repository   ││
│    │Service │    └────┬────┘   ││
│    └────┬───┘         │        ││
└─────────┼─────────────┼────────┘│
          │             │          
      ┌───▼────┐    ┌───▼───┐     
      │WhatsApp│    │  DB   │     
      │Servers │    │       │     
      └────────┘    └───────┘     
```

---

## Quick Summary

| Concept | Simple Explanation |
|----------|-------------------|
| **Handler** | Front desk - receives requests |
| **Service** | Kitchen - prepares everything |
| **Repository** | Stockroom - stores data |
| **Whatsmeow** | Phone - communicates with WhatsApp |
| **Events** | Mail carrier - notifies other systems |
| **Storage** | Drive - stores files |

**Remember**:
- 📱 Each layer has a specific role
- 🔄 Requests pass through all the layers
- 🏗️ Organization makes maintenance easier
- 🚀 Scale horizontally or vertically
- 🔒 Security at every layer

---

**Evolution GO Documentation v1.0**
