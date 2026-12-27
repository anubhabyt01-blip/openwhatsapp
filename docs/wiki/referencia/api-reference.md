# API Reference

Quick reference for the endpoints available in the Evolution GO API.

## Authentication

All endpoints require an authentication header:

```
apikey: YOUR-API-KEY
```

## Base URL

```
http://localhost:4000
```

---

## Endpoints by Category

### Instances (16 endpoints)

**Management (requires GLOBAL_API_KEY):**
- `POST /instance/create` - Create a new instance
- `GET /instance/all` - List all instances
- `GET /instance/info/:instanceId` - Get instance details
- `DELETE /instance/delete/:instanceId` - Remove an instance

**Operations (requires the instance token):**
- `POST /instance/connect` - Start a connection
- `GET /instance/status` - Get connection status
- `GET /instance/qr` - Get the QR code
- `POST /instance/pair` - Pair using a code
- `POST /instance/disconnect` - Disconnect
- `POST /instance/reconnect` - Reconnect
- `DELETE /instance/logout` - Log out

**Full documentation:** [Instances API](../guias-api/api-instances.md)

---

### Messages (16 endpoints)

**Sending:**
- `POST /send/text` - Text message
- `POST /send/media` - Media (image/video/audio/document)
- `POST /send/link` - Link with preview
- `POST /send/location` - Location
- `POST /send/contact` - Contact
- `POST /send/poll` - Poll
- `POST /send/sticker` - Sticker
- `POST /send/button` - Interactive buttons
- `POST /send/list` - List of options

**Operations:**
- `POST /message/react` - React to a message
- `POST /message/markread` - Mark as read
- `POST /message/edit` - Edit a message
- `POST /message/delete` - Delete a message
- `POST /message/presence` - Presence status (typing/recording)
- `POST /message/downloadmedia` - Download media
- `POST /message/status` - Delivery/read status

**Full documentation:** [Messages API](../guias-api/api-messages.md)

---

### Users (13 endpoints)

- `POST /user/info` - User information
- `POST /user/check` - Check whether a number is on WhatsApp
- `POST /user/avatar` - Get avatar
- `GET /user/contacts` - List contacts
- `GET /user/privacy` - Privacy settings
- `POST /user/privacy` - Update privacy settings
- `POST /user/block` - Block a contact
- `POST /user/unblock` - Unblock a contact
- `GET /user/blocklist` - Block list
- `POST /user/profilePicture` - Update profile picture
- `POST /user/profileName` - Update name
- `POST /user/profileStatus` - Update status/about

**Full documentation:** [Users API](../guias-api/api-user.md)

---

### Groups (11 endpoints)

- `GET /group/list` - List groups
- `POST /group/create` - Create a group
- `POST /group/info` - Get group information
- `POST /group/participant` - Manage participants
- `POST /group/photo` - Update photo
- `POST /group/name` - Update name
- `POST /group/description` - Update description
- `POST /group/invitelink` - Generate an invite link
- `POST /group/join` - Join using a link
- `POST /group/leave` - Leave a group
- `GET /group/myall` - List the user's groups

**Full documentation:** [Groups API](../guias-api/api-groups.md)

---

### Chats (7 endpoints)

- `POST /chat/pin` - Pin a conversation
- `POST /chat/unpin` - Unpin a conversation
- `POST /chat/archive` - Archive
- `POST /chat/unarchive` - Unarchive
- `POST /chat/mute` - Mute
- `POST /chat/unmute` - Unmute
- `POST /chat/history-sync` - Sync history

**Full documentation:** [Chats API](../guias-api/api-chats.md)

---

### Labels (6 endpoints)

- `POST /label/chat` - Add a label to a chat
- `POST /label/message` - Add a label to a message
- `POST /label/edit` - Edit a label
- `GET /label/list` - List labels
- `POST /unlabel/chat` - Remove a label from a chat
- `POST /unlabel/message` - Remove a label from a message

**Full documentation:** [Labels API](../guias-api/api-labels.md)

---

### Communities (3 endpoints)

- `POST /community/create` - Create a community
- `POST /community/add` - Add a group
- `POST /community/remove` - Remove a group

**Full documentation:** [Communities API](../guias-api/api-community.md)

---

### Newsletters (6 endpoints)

- `POST /newsletter/create` - Create a newsletter/channel
- `GET /newsletter/list` - List newsletters
- `POST /newsletter/info` - Get newsletter information
- `POST /newsletter/link` - Generate an invite link
- `POST /newsletter/subscribe` - Subscribe
- `POST /newsletter/messages` - List messages

**Full documentation:** [Newsletters API](../guias-api/api-newsletter.md)

---

### Calls (1 endpoint)

- `POST /call/reject` - Reject an incoming call

**Full documentation:** [Calls API](../guias-api/api-call.md)

---

## Additional Resources

### Interactive Documentation

- **Swagger UI**: http://localhost:4000/swagger/index.html (when the server is running)
- Test endpoints directly in your browser
- View request and response payloads
- Full documentation with examples

### API Guides

- [API Overview](../guias-api/api-overview.md)
- [Authentication](../conceitos-core/authentication.md)
- [Events System](../recursos-avancados/events-system.md)

---

**Total available endpoints: 79**

**Evolution GO Documentation v1.0**
