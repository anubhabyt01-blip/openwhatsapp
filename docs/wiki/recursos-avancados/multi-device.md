# WhatsApp Multi-Device

Learn how WhatsApp's Multi-Device protocol works and how Evolution GO uses it.

## 📋 Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Signal Protocol](#signal-protocol)
- [Data Synchronization](#data-synchronization)
- [Encryption](#encryption)
- [Limitations](#limitations)
- [Advantages](#advantages)
- [Comparison with the Legacy Version](#comparison-with-the-legacy-version)

---

## Overview

WhatsApp **Multi-Device** is the protocol that lets you connect up to 4 devices at the same time without keeping the phone online after the initial pairing.

### Before vs. After

**Legacy (old WhatsApp Web)**:
```
┌─────────────┐
│   Phone     │ ◄── MUST stay online
│  (Primary)  │
└──────┬──────┘
       │
       │ Relay
       │
       ▼
┌──────────────┐
│ WhatsApp Web │ ◄── Fully dependent on the phone
└──────────────┘
```

**Multi-Device (current)**:
```
┌─────────────┐
│   Phone     │ ◄── Primary device
│  (Primary)  │
└──────┬──────┘
       │
       │ Peer-to-Peer Sync
       │
       ├────────────┬────────────┬────────────┐
       ▼            ▼            ▼            ▼
┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
│WhatsApp  │ │Evolution │ │WhatsApp  │ │WhatsApp  │
│Desktop   │ │   GO     │ │Web       │ │Business  │
└──────────┘ └──────────┘ └──────────┘ └──────────┘

They all work INDEPENDENTLY!
```

---

## Architecture

### Components

1. **Primary Device**
   - Phone with WhatsApp installed
   - The only source of truth for contacts and settings
   - Can work offline after the initial sync

2. **Companion Devices**
   - WhatsApp Web, Desktop, Business API, Evolution GO
   - Up to 4 devices at a time
   - Work independently after pairing

3. **WhatsApp Servers**
   - Facilitate communication between devices
   - Temporarily store encrypted messages
   - Synchronize state between devices

### Communication Diagram

```
┌──────────────────────────────────────────────────────────┐
│                   WhatsApp Servers                       │
│  - Message Routing                                       │
│  - State Synchronization                                 │
│  - End-to-End Encryption Relay                           │
└───────────────────┬──────────────────────────────────────┘
                    │
         ┌──────────┼──────────┬──────────┬──────────┐
         │          │          │          │          │
         ▼          ▼          ▼          ▼          ▼
    ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐
    │Primary │ │Device 1│ │Device 2│ │Device 3│ │Device 4│
    │(Phone) │ │Desktop │ │Evolution│ │   Web  │ │Business│
    └────────┘ └────────┘ └────────┘ └────────┘ └────────┘
         │          │          │          │          │
         └──────────┴──────────┴──────────┴──────────┘
                    │
            Direct Peer Sync
         (when both are online)
```

### How It Works

**Send a message**:
1. Device 1 (Evolution GO) sends an encrypted message to WhatsApp servers
2. Servers forward it to the recipient
3. Servers **also** synchronize it with the sender's other devices
4. The primary device and other companion devices receive a copy

**Receive a message**:
1. WhatsApp servers receive a message addressed to your number
2. Servers replicate it to **all connected devices** at the same time
3. Each device decrypts it independently

---

## Signal Protocol

### What Is the Signal Protocol?

The **Signal Protocol** is the end-to-end encryption (E2EE) protocol used by WhatsApp Multi-Device.

**Created by**: Open Whisper Systems (now Signal Foundation)

**Used in**:
- WhatsApp
- Signal Messenger
- Facebook Messenger (Secret Conversations)
- Google Messages (RCS)

### Signal Protocol Components

#### 1. Identity Keys

Each device has a unique key pair:
- **Public key**: Shared with other devices
- **Private key**: Never leaves the device; used for decryption

#### 2. Pre-Keys

A set of 100 keys automatically generated when you connect a device for the first time. These keys let other devices start encrypted conversations with you even when you are offline.

**Renewal**: New pre-keys are generated automatically as needed.

#### 3. Signed Pre-Keys

A special pre-key signed by your identity key to prove authenticity.

**Renewal**: Every 7 days.

#### 4. Session Keys

Unique keys for each conversation that change automatically with each sent message (a concept called “ratcheting”).

**Security**: If a key is compromised, only that specific message is affected—previous and future messages remain safe (Forward Secrecy).

---

## Data Synchronization

### Synchronization Types

#### 1. Messages

**Initial history**:
- The last **3 months** of conversations
- Media: thumbnails only (full media is downloaded on demand)

**New messages**:
- Synchronized in real time
- All devices receive them simultaneously

#### 2. Contacts

**Synchronization**:
- Complete contact list from the phone
- Automatically updated when a contact changes their name or number

#### 3. Groups

**Synchronized information**:
- List of all groups you belong to
- Metadata (name, description, photo, participant list)
- Settings (muted, pinned)

#### 4. Chats

**Synchronized state**:
- Pinned chats
- Archived chats
- Muted chats
- Read/unread messages

#### 5. Settings

**Synchronized**:
- Profile photo
- Display name
- About text (status text)
- Privacy settings

**NOT synchronized**:
- Notifications (device-specific)
- Theme/appearance (device-specific)

### History Sync Request

**Request history** (implemented through the API):

```bash
POST /chat/history-sync-request
{
  "messageInfo": {
    "Chat": "5511999999999@s.whatsapp.net",
    "IsFromMe": false,
    "IsGroup": false,
    "ID": "3EB0C5A277F7F9B6C599",
    "Timestamp": "2025-11-11T10:00:00Z"
  },
  "count": 50
}
```

**Parameters**:
- `messageInfo`: Reference message (starting point)
- `count`: Number of messages to fetch (max 100)

**Use**: Load older messages from a conversation.

---

## Encryption

### End-to-End Encryption (E2EE)

All messages are encrypted on the sender's device and can only be decrypted on the recipient's device.

**Important**: WhatsApp servers cannot read message content; they only facilitate delivery of the encrypted data.

### Encryption Flow

```
┌────────────┐                                  ┌────────────┐
│   Sender   │                                  │ Recipient  │
│  (Device)  │                                  │  (Device)  │
└─────┬──────┘                                  └──────┬─────┘
      │                                                │
      │ 1. Message: "Hello!"                           │
      │──────────┐                                     │
      │          │                                     │
      │ 2. Encrypt with Session Key                    │
      │<─────────┘                                     │
      │                                                │
      │ 3. Send encrypted blob                         │
      │───────────────────────────────────────────────>│
      │        (through WhatsApp Servers)               │
      │                                                │
      │                                                │ 4. Decrypt
      │                                                │────────────┐
      │                                                │            │
      │                                                │ 5. "Hello!"│
      │                                                │<───────────┘
      │                                                │
```

### Security Verification

**Safety Number**:
- A unique 60-digit code for each conversation
- Compares participants' identity keys
- Changes if a participant switches devices

**How to check in WhatsApp**:
1. Open the conversation
2. Tap the contact's name
3. Select “Encryption”
4. Compare the code with the contact in person or through another secure channel

---

## Limitations

### Device Limit

**Maximum**: 4 companion devices + 1 primary device (phone).

**Example**:
- ✅ Phone (Primary)
- ✅ WhatsApp Web (Device 1)
- ✅ WhatsApp Desktop (Device 2)
- ✅ Evolution GO (Device 3)
- ✅ WhatsApp Business API (Device 4)
- ❌ Another device → Error: “Maximum number of devices reached”

**Solution**: Disconnect a device before connecting a new one.

### Limited History

**Initial synchronization**: Only the last **3 months**.

**Older messages**:
- Are not synchronized automatically
- May be requested through History Sync Request (if available)
- Full media is not transferred (thumbnails only)

### Calls

**Current limitation**: Evolution GO **cannot answer** voice/video calls.

**Supported**:
- ✅ Receive a call notification (event `CALL`)
- ✅ Automatically reject a call

**NOT supported**:
- ❌ Answer a call
- ❌ Real-time audio/video

### Session Expiration

**Inactivity**: If a device stays offline for **more than 14 days**, its session expires.

**Solution**: Pair again using a QR code.

---

## Advantages

### 1. Phone Independence

**Evolution GO works even when the phone is offline** (after the initial synchronization).

**Use cases**:
- Phone battery is dead
- Phone has no internet access
- Traveling internationally (phone is switched off)

### 2. Real-Time Synchronization

**All messages** appear on all devices at the same time.

**Example**:
- Send a message through Evolution GO
- It appears instantly in WhatsApp Web
- It appears on the phone
- It appears on Desktop

### 3. Multiple Accounts at Once

**With Docker containers**, you can run **N Evolution GO instances**, each connected to a different WhatsApp number:

```bash
docker run -d --name evo-sales evolution-go
docker run -d --name evo-support evolution-go
docker run -d --name evo-marketing evolution-go
```

Each container = 1 separate WhatsApp number.

### 4. High Availability

**Redundancy**: If one device fails, the others keep working.

**Load balancing**: Distribute load across multiple Evolution GO instances.

---

## Comparison with the Legacy Version

| Aspect | Legacy (WhatsApp Web) | Multi-Device (Current) |
|--------|-----------------------|------------------------|
| **Must the phone be online?** | ✅ Yes, always | ❌ No (after pairing) |
| **Encryption** | E2EE | E2EE (improved) |
| **Synchronization** | Relay through phone | Peer-to-peer + servers |
| **History** | Depends on phone | 3 months synchronized |
| **Latency** | High (2 hops) | Low (direct) |
| **Simultaneous devices** | 1 (Web) | 4 companions |
| **Calls** | Not supported | Not supported* |
| **Media** | Relayed through phone | Direct download |

*Calls are not supported on companion devices (WhatsApp limitation).

---

## Next Steps

- [QR Code Connection](./qrcode-connection.md) - Pairing process
- [Event System](./events-system.md) - Receive Multi-Device events
- [WhatsApp Instances](../conceitos-core/instances.md) - Device management
- [Database](../conceitos-core/database.md) - Session storage

---

**Documentation generated for Evolution GO v1.0**
