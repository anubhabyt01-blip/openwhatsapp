# Introduction to Evolution GO

## Overview

Evolution GO is a WhatsApp API gateway built with Go that provides a RESTful interface for integrating with the WhatsApp Web protocol. It acts as an abstraction layer between applications and WhatsApp, enabling message automation, management of multiple instances, and integration through standardized APIs.

The project uses the [whatsmeow](https://github.com/tulir/whatsmeow) library, a Go implementation of the WhatsApp Web Multi-Device protocol, and adds business-oriented features such as REST APIs, an event system, data persistence, and multi-instance management.

## What Evolution GO Offers

### REST API Communication

Send and receive WhatsApp messages through standard HTTP requests:
- Formatted text messages
- Media (images, videos, audio, and documents)
- Locations, contacts, and stickers
- Interactive messages (buttons, lists, and polls)
- Groups and communities

### Multi-Instance Management

- Connect multiple WhatsApp accounts at the same time
- Each instance operates independently
- Full lifecycle management
- Per-instance proxy configuration
- Isolated logs for each instance

### Event System

Receive real-time notifications through:
- **Webhooks** - HTTP callbacks to external services
- **RabbitMQ** - Message queues for asynchronous processing
- **NATS** - Lightweight messaging for distributed events
- **WebSocket** - Real-time connections

### Enterprise Storage

- **Dual database** - Separate authentication and user data
- **PostgreSQL** - Primary database for production
- **SQLite** - Alternative for development
- **MinIO/S3** - Scalable media storage
- Optimized connection pooling

## Architecture

Evolution GO follows a layered architecture:

```
┌─────────────────────────────────────────┐
│         Handler Layer (HTTP)            │
│    Request validation and routing       │
├─────────────────────────────────────────┤
│         Service Layer                   │
│       Business logic and rules          │
├─────────────────────────────────────────┤
│       Repository Layer                  │
│    Persistence and data access          │
└─────────────────────────────────────────┘
```

### Main Components

- **Instance Manager** - Manages the lifecycle of WhatsApp sessions
- **Whatsmeow Service** - Wrapper around the whatsmeow library
- **Message Service** - Processes and delivers messages
- **Event System** - Distributes events across multiple channels
- **Storage Service** - Manages media
- **User Service** - Profiles, contacts, and settings
- **Group Service** - Group administration
- **Community Service** - Community management

### Whatsmeow Library

[whatsmeow](https://github.com/tulir/whatsmeow) implements the WhatsApp Web Multi-Device protocol:
- Direct communication with WhatsApp servers
- End-to-end encryption
- Multi-device support
- Message synchronization
- Session management

Evolution GO uses whatsmeow as its foundation and adds a business-oriented layer with REST APIs, multi-instance management, an event system, and persistence.

## Use Cases

**Customer Support Automation**
- Chatbots with automatic replies
- Integration with ticketing systems
- Intelligent conversation routing

**Transactional Notifications**
- Order confirmations
- Payment alerts
- Status updates
- Automatic reminders

**Marketing and Campaigns**
- Bulk messaging
- Audience segmentation
- Engagement tracking

**CRM Integration**
- WhatsApp channel in a CRM
- Unified history
- Workflow automation

**Corporate Communication**
- Internal notifications
- System alerts
- ERP integration

## Technology Stack

- **Language**: Go 1.24+
- **Web framework**: Gin
- **WhatsApp protocol**: whatsmeow
- **ORM**: GORM
- **Database**: PostgreSQL / SQLite
- **Queues**: RabbitMQ (AMQP), NATS
- **Storage**: MinIO (S3-compatible)
- **Documentation**: Swagger/OpenAPI
- **Containers**: Docker multi-stage builds

## Available Endpoints

### Instances
- Create, connect, and manage instances
- QR code authentication
- Connection status and information
- Proxy configuration

### Messages
- Send text, media, and locations
- Buttons, lists, and polls
- Reactions and replies
- Conversation history

### Users
- Profile management
- Contacts and privacy
- Blocking and settings

### Groups
- Creation and administration
- Participant management
- Settings and permissions

### Chats
- Pin, mute, and archive
- Mark as read
- Search and filters

### Other
- Labels
- Calls
- Communities
- Newsletters/channels

## Security and Privacy

- End-to-end encryption is maintained by the WhatsApp protocol
- API key authentication
- HTTPS support
- Audit logs
- Secrets management
- Instance isolation

## Telemetry

The system collects anonymous metrics to guide improvements:
- Most-used routes
- API version in use
- Performance statistics

**Not collected**: messages, phone numbers, names, or personal data.

## Getting Started

### Requirements

- Go 1.24+ (local installation) or Docker 20.10+
- PostgreSQL 12+ or SQLite
- API key for authentication

### Quick Installation

```bash
# Clone the repository
git clone https://git.evoai.app/Evolution/evolution-go.git
cd evolution-go

# Configure the environment
cp .env.example .env

# Run with Docker
docker-compose up -d

# Or run locally
make dev
```

The server will be available at `http://localhost:4000`, with Swagger documentation at `/swagger/index.html`.

## How It Differs

| Aspect | Evolution GO | WhatsApp Business API |
|---------|--------------|----------------------|
| License | Apache 2.0 | Proprietary |
| Cost | Free | Pay per message |
| Approval | Not required | Meta approval required |
| Setup | Minutes | Weeks/months |
| Multi-instance | Unlimited | Contract-limited |
| Flexibility | Full | Limited by policies |
| Features | Complete | Approved subset |

## Documentation

- **[Installation](./installation.md)** - Complete installation guide
- **[Configuration](./configuration.md)** - Environment variables
- **[Quickstart](./quickstart.md)** - First hands-on use
- **[API Overview](../guias-api/api-overview.md)** - API structure
- **[Architecture](../conceitos-core/architecture.md)** - System design

## Support

- **WhatsApp group**: [evolution-api.com/whatsapp](https://evolution-api.com/whatsapp)
- **Discord**: [evolution-api.com/discord](https://evolution-api.com/discord)
- **GitHub Issues**: [github.com/evolution-foundation/evolution-go](https://github.com/evolution-foundation/evolution-go/issues)
- **Documentation**: [doc.evolution-api.com](https://doc.evolution-api.com)

## License

Apache License 2.0 with additional conditions:

1. The logo and copyright information may not be removed from interfaces
2. Use of Evolution GO must be disclosed/credited in the system that uses it

Full details: [apache.org/licenses/LICENSE-2.0](http://www.apache.org/licenses/LICENSE-2.0)

---

**Version**: 1.0.0
**Maintained by**: Evolution API Team
