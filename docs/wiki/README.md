<div align="center">

# 📚 Evolution GO Documentation

**High-performance WhatsApp API gateway built with Go**

[![Documentation: 100%](https://img.shields.io/badge/Documentation-100%25-success?style=flat-square)]()
[![Endpoints: 79](https://img.shields.io/badge/Endpoints-79-blue?style=flat-square)]()
[![Guides: 30](https://img.shields.io/badge/Guides-30-informational?style=flat-square)]()

</div>

---

Welcome to the official Evolution GO documentation. Here you'll find comprehensive guides, API references, and best practices for integrating WhatsApp into your applications professionally and at scale.

## 🚀 Quick Start

**New here?** Follow this path:

1. 📖 [**Introduction**](./fundamentos/introduction.md) - Learn what Evolution GO is
2. 🔧 [**Installation**](./fundamentos/installation.md) - Set it up in 5 minutes
3. ⚡ [**Quickstart**](./fundamentos/quickstart.md) - Send your first message
4. 📡 [**API Overview**](./guias-api/api-overview.md) - Explore the available endpoints

## 📖 What do you want to do?

### Send Messages
- [Send text, images, and documents](./guias-api/api-messages.md)
- [Create interactive polls](./guias-api/api-messages.md#enviar-enquete)
- [Send locations and contacts](./guias-api/api-messages.md#enviar-localização)

### Manage Instances
- [Create and connect instances](./guias-api/api-instances.md)
- [Authenticate with a QR code](./recursos-avancados/qrcode-connection.md)
- [Manage multiple accounts](./conceitos-core/instances.md)

### Automate Workflows
- [Receive events through webhooks](./recursos-avancados/events-system.md)
- [Integrate with RabbitMQ/NATS](./recursos-avancados/events-system.md)
- [Store media automatically](./recursos-avancados/media-storage.md)

### Deploy to Production
- [Deploy with Docker](./deploy-producao/docker-deployment.md)
- [Security and compliance](./deploy-producao/security.md)
- [Scalability](./conceitos-core/architecture.md)

---

## 📚 Complete Documentation

### 🎯 Fundamentals

Essential documentation for getting started with Evolution GO.

| Document | Description |
|-----------|-------------|
| [**Introduction**](./fundamentos/introduction.md) | What Evolution GO is, its features, and use cases |
| [**Installation**](./fundamentos/installation.md) | Complete installation guide (Docker, local, Swarm) |
| [**Configuration**](./fundamentos/configuration.md) | Environment variables and settings |
| [**Quickstart**](./fundamentos/quickstart.md) | Hands-on tutorial: create your first instance in minutes |

### 🏗️ Core Concepts

Learn how Evolution GO works internally.

| Document | Description |
|-----------|-------------|
| [**Architecture**](./conceitos-core/architecture.md) | Layered architecture, components, and flows |
| [**Instances**](./conceitos-core/instances.md) | How WhatsApp instances work |
| [**Authentication**](./conceitos-core/authentication.md) | API keys, tokens, and security |
| [**Database**](./conceitos-core/database.md) | Dual structure: evogo_auth + evogo_users |

### 📡 API Reference

Complete reference for all available endpoints.

| API | Endpoints | Description |
|-----|-----------|-------------|
| [**Overview**](./guias-api/api-overview.md) | - | REST API overview |
| [**Instances**](./guias-api/api-instances.md) | 16 | Create, connect, and manage instances |
| [**Messages**](./guias-api/api-messages.md) | 16 | Send text, media, polls, and stickers |
| [**Users**](./guias-api/api-user.md) | 13 | Profile, contacts, privacy, and blocking |
| [**Groups**](./guias-api/api-groups.md) | 11 | Create and administer groups |
| [**Chats**](./guias-api/api-chats.md) | 7 | Pin, archive, mute, and view history |
| [**Labels**](./guias-api/api-labels.md) | 6 | Label chats and messages |
| [**Calls**](./guias-api/api-call.md) | 1 | Reject incoming calls |
| [**Communities**](./guias-api/api-community.md) | 3 | Create and manage communities |
| [**Newsletters**](./guias-api/api-newsletter.md) | 6 | WhatsApp channels |
| [**Webhooks**](./recursos-avancados/events-system.md) | - | Configure real-time events |

### 🚀 Advanced Features

Advanced functionality for complex use cases.

| Document | Description |
|-----------|-------------|
| [**Event System**](./recursos-avancados/events-system.md) | Webhooks, RabbitMQ, NATS, and WebSocket |
| [**Media Storage**](./recursos-avancados/media-storage.md) | MinIO/S3 and presigned URLs |
| [**QR Code Connection**](./recursos-avancados/qrcode-connection.md) | Detailed authentication flow |
| [**Multi-Device**](./recursos-avancados/multi-device.md) | WhatsApp Multi-Device protocol |

### 🐳 Deployment and Production

Guides for running Evolution GO in production.

| Document | Description |
|-----------|-------------|
| [**Docker Deployment**](./deploy-producao/docker-deployment.md) | Docker Compose, Swarm, and Kubernetes |
| [**Security**](./deploy-producao/security.md) | SSL/TLS, API keys, firewall, and hardening |

### 💻 Development

For developers who want to contribute or customize the project.

| Document | Description |
|-----------|-------------|
| [**Development Guide**](./desenvolvimento/development-guide.md) | Set up the development environment |
| [**Contributing**](./desenvolvimento/contributing.md) | Code standards and PR process |
| [**Debugging**](./desenvolvimento/debugging.md) | Troubleshooting and profiling |

### 📖 Technical Reference

A quick reference for developers.

| Document | Description |
|-----------|-------------|
| [**API Reference**](./referencia/api-reference.md) | All 79 endpoints on one page |
| [**Environment Variables**](./referencia/environment-variables.md) | Complete list of environment variables |
| [**Error Codes**](./referencia/error-codes.md) | HTTP codes and application errors |
| [**FAQ**](./referencia/faq.md) | Frequently asked questions and solutions |

---

## 💡 Need Help?

### 📖 Learning Resources
- **New to Evolution GO?** Start with the [Quickstart](./fundamentos/quickstart.md)
- **Frequently asked questions?** Check the [FAQ](./referencia/faq.md)
- **Technical issues?** See the [Debugging](./desenvolvimento/debugging.md) guide

### 🔗 Important Links
- 🌐 [Official Repository](https://git.evoai.app/Evolution/evolution-go)
- 📚 [Whatsmeow Library](https://github.com/tulir/whatsmeow)
- 🔧 [Swagger API](http://localhost:4000/swagger/index.html) (when the server is running)
- 🐛 [Report Issues](https://git.evoai.app/Evolution/evolution-go/issues)

### 💬 Support
- **Technical issues**: Open an issue in the repository
- **API questions**: Consult the [API Reference](./referencia/api-reference.md)
- **Errors and codes**: See [Error Codes](./referencia/error-codes.md)

## 🎯 Key Features

- ✅ **79 documented REST endpoints**
- ✅ **Multi-instance** - Manage multiple WhatsApp accounts
- ✅ **Multi-device** - Native WhatsApp Multi-Device support
- ✅ **Real-time events** - Webhooks, RabbitMQ, NATS, and WebSocket
- ✅ **Media storage** - Integrated MinIO/S3
- ✅ **High performance** - Built with Go
- ✅ **Docker-ready** - Easy production deployment

---

<div align="center">

**Maintained by EvoAI Services** • **Documentation version: 1.0.0**

[⬆️ Back to top](#-evolution-go-documentation)

</div>
