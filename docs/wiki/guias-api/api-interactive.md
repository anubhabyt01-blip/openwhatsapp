# Interactive Messages API

Complete documentation for the endpoints used to send interactive WhatsApp messages: buttons, lists, and carousels. All endpoints are compatible with **Android**, **iOS (iPhone)**, and **WhatsApp Web/Desktop**.

## 📋 Table of Contents

- [Send Buttons](#send-buttons)
- [Send a List](#send-a-list)
- [Send a Carousel](#send-a-carousel)
- [ButtonClick Event (Tracking)](#buttonclick-event)
- [Button Types](#button-types)
- [Compatibility Notes](#compatibility-notes)

---

## Send Buttons

Sends a message with interactive buttons. Supports quick reply, URL, call, copy, and PIX buttons.

**Endpoint**: `POST /send/button`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Título da Mensagem",
  "description": "Texto do corpo da mensagem",
  "footer": "Texto do rodapé",
  "buttons": [
    {
      "type": "reply",
      "displayText": "Texto do Botão",
      "id": "identificador_unico"
    }
  ],
  "delay": 1000,
  "quoted": {
    "messageId": "BAE5..."
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number (format: country code + area code + number) |
| `description` | string | ✅ Yes | Message body text |
| `buttons` | array | ✅ Yes | Array of buttons (see [Button Types](#button-types)) |
| `title` | string | ❌ No | Title shown in bold above the body |
| `footer` | string | ❌ No | Small footer text. **Do not send an empty value** |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `mentionedJid` | string | ❌ No | JID of the user to mention |
| `mentionAll` | bool | ❌ No | Mention all participants (groups only) |
| `formatJid` | bool | ❌ No | Automatically format the number (default: true) |
| `quoted` | object | ❌ No | Message to quote |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB034D434158AD2CC0B9A",
      "Chat": "5511999999999@s.whatsapp.net",
      "Type": "ButtonMessage",
      "Timestamp": "2026-04-01T17:54:09Z"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "phone number is required"
}
```

### Example 1: Quick Reply Buttons

Maximum 3 buttons. Cannot be mixed with other types.

```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Atendimento",
    "description": "Como podemos ajudar você hoje?",
    "footer": "Responda clicando em um botão",
    "buttons": [
      {"type": "reply", "displayText": "Suporte Técnico", "id": "suporte"},
      {"type": "reply", "displayText": "Financeiro", "id": "financeiro"},
      {"type": "reply", "displayText": "Vendas", "id": "vendas"}
    ]
  }'
```

### Example 2: Mixed Buttons (URL + Call + Copy)

These can be freely combined with each other.

```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Nossos Canais",
    "description": "Escolha como deseja entrar em contato:",
    "footer": "Empresa XYZ",
    "buttons": [
      {"type": "url", "displayText": "Acessar Site", "url": "https://empresa.com"},
      {"type": "call", "displayText": "Ligar para Nós", "phoneNumber": "+5511999999999"},
      {"type": "copy", "displayText": "Copiar Email", "copyCode": "contato@empresa.com"}
    ]
  }'
```

### Example 3: PIX Button

Must be sent **alone**, without any other buttons.

```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Pagamento PIX",
    "description": "Realize o pagamento via PIX:",
    "buttons": [
      {
        "type": "pix",
        "currency": "BRL",
        "name": "Empresa XYZ LTDA",
        "keyType": "CNPJ",
        "key": "12345678000199"
      }
    ]
  }'
```

---

## Send a List

Sends a message with options organized into sections. The user taps the button to open the list and select an option.

**Endpoint**: `POST /send/list`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Título da Lista",
  "description": "Texto do corpo da mensagem",
  "buttonText": "Texto do botão que abre a lista",
  "footerText": "Texto do rodapé",
  "sections": [
    {
      "title": "Nome da Seção",
      "rows": [
        {
          "title": "Título da Opção",
          "description": "Descrição da opção",
          "rowId": "identificador_unico"
        }
      ]
    }
  ],
  "delay": 1000,
  "quoted": {
    "messageId": "BAE5..."
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `description` | string | ✅ Yes | Message body text |
| `sections` | array | ✅ Yes | Array of sections containing rows |
| `buttonText` | string | ❌ No | Text on the button that opens the list (default: "Ver Menu") |
| `title` | string | ❌ No | Bold title at the top |
| `footerText` | string | ❌ No | Footer text |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `mentionedJid` | string | ❌ No | JID of the user to mention |
| `mentionAll` | bool | ❌ No | Mention everyone (groups only) |
| `formatJid` | bool | ❌ No | Automatically format the number |
| `quoted` | object | ❌ No | Message to quote |

**Section Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Section name |
| `rows` | array | ✅ Yes | Array of section options |

**Row Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `title` | string | ✅ Yes | Option text |
| `description` | string | ❌ No | Option description |
| `rowId` | string | ✅ Yes | Unique ID for click tracking |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Chat": "5511999999999@s.whatsapp.net",
      "Type": "ListMessage",
      "Timestamp": "2026-04-01T18:00:00Z"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "sections are required"
}
```

### Example 1: Digital Menu

```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Cardápio Digital",
    "description": "Escolha um item do nosso cardápio:",
    "buttonText": "Ver Cardápio",
    "footerText": "Restaurante XYZ",
    "sections": [
      {
        "title": "Pratos Principais",
        "rows": [
          {"title": "Filé Mignon", "description": "Com arroz e batata - R$ 45,90", "rowId": "file_mignon"},
          {"title": "Salmão Grelhado", "description": "Com legumes - R$ 52,90", "rowId": "salmao"},
          {"title": "Frango Parmegiana", "description": "Com purê - R$ 35,90", "rowId": "frango"}
        ]
      },
      {
        "title": "Bebidas",
        "rows": [
          {"title": "Suco Natural", "description": "Laranja, Limão ou Maracujá - R$ 8,00", "rowId": "suco"},
          {"title": "Refrigerante", "description": "Lata 350ml - R$ 6,00", "rowId": "refri"},
          {"title": "Água Mineral", "description": "500ml - R$ 4,00", "rowId": "agua"}
        ]
      },
      {
        "title": "Sobremesas",
        "rows": [
          {"title": "Pudim", "description": "R$ 12,00", "rowId": "pudim"},
          {"title": "Petit Gâteau", "description": "R$ 18,00", "rowId": "petit_gateau"}
        ]
      }
    ]
  }'
```

### Example 2: Services Menu

```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "description": "Selecione o serviço desejado:",
    "buttonText": "Ver Serviços",
    "sections": [
      {
        "title": "Atendimento",
        "rows": [
          {"title": "Falar com Atendente", "description": "Atendimento humano", "rowId": "atendente"},
          {"title": "FAQ", "description": "Perguntas frequentes", "rowId": "faq"},
          {"title": "Abrir Ticket", "description": "Registrar ocorrência", "rowId": "ticket"}
        ]
      }
    ]
  }'
```

---

## Send a Carousel

Sends a message with swipeable cards, each with an image, text, footer, and buttons. Ideal for product catalogs, plans, and portfolios.

**Endpoint**: `POST /send/carousel`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```

**Body**:
```json
{
  "number": "5511999999999",
  "body": "Texto do corpo principal",
  "footer": "Texto do rodapé principal",
  "cards": [
    {
      "header": {
        "title": "Título do Card",
        "imageUrl": "https://url-da-imagem.com/foto.jpg"
      },
      "body": "Texto do corpo do card",
      "footer": "Rodapé do card",
      "buttons": [
        {
          "type": "REPLY",
          "displayText": "Texto do Botão",
          "id": "id_rastreio"
        }
      ]
    }
  ],
  "delay": 1000,
  "quoted": {
    "messageId": "BAE5..."
  }
}
```

**Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `number` | string | ✅ Yes | Recipient number |
| `cards` | array | ✅ Yes | Array of cards (minimum 2, maximum ~10) |
| `body` | string | ❌ No | Main body text (above the cards) |
| `footer` | string | ❌ No | Main footer |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `formatJid` | bool | ❌ No | Automatically format the number |
| `quoted` | object | ❌ No | Message to quote |

**Card Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `header` | object | ✅ Yes | Card header (must contain an image) |
| `header.title` | string | ❌ No | Card title |
| `header.subtitle` | string | ❌ No | Card subtitle |
| `header.imageUrl` | string | ✅ Yes* | Card image URL |
| `header.videoUrl` | string | ❌ No | Video URL (alternative to image) |
| `body` | string | ✅ Yes | Card body text |
| `footer` | string | ❌ No | Card footer |
| `buttons` | array | ❌ No | Array of card buttons |

> ⚠️ **Important**: All cards **must** have an image (`imageUrl`) for the carousel to render correctly on all devices. JPEG thumbnails are generated automatically for instant loading.

**Card Button Parameters**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `type` | string | ❌ No | Button type: `REPLY`, `URL`, `CALL`, `COPY` (default: `REPLY`) |
| `displayText` | string | ✅ Yes | Visible button text |
| `id` | string | ✅ Yes* | Tracking ID (reply) or URL/phone number (url/call) |
| `copyCode` | string | ✅ Yes* | Text to copy (`COPY` only) |

**Success Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Chat": "5511999999999@s.whatsapp.net",
      "Type": "InteractiveMessage",
      "Timestamp": "2026-04-01T18:30:00Z"
    }
  }
}
```

**Error Response (400)**:
```json
{
  "error": "cards are required (minimum 1)"
}
```

### Example 1: Product Catalog

```bash
curl -X POST http://localhost:4000/send/carousel \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "body": "Confira nossos produtos em destaque!",
    "footer": "Loja Virtual XYZ",
    "cards": [
      {
        "header": {
          "title": "Smartphone Pro Max",
          "imageUrl": "https://placehold.co/600x400/1a1a2e/white?text=Smartphone"
        },
        "body": "Tela 6.7 AMOLED, 256GB, Câmera 108MP.\nDe R$ 4.999 por R$ 3.799!",
        "footer": "12x sem juros",
        "buttons": [
          {"type": "REPLY", "displayText": "Comprar", "id": "comprar_smartphone"},
          {"type": "URL", "displayText": "Ver Detalhes", "id": "https://loja.com/smartphone"}
        ]
      },
      {
        "header": {
          "title": "Notebook Ultra",
          "imageUrl": "https://placehold.co/600x400/16213e/white?text=Notebook"
        },
        "body": "Intel i7, 16GB RAM, SSD 512GB, Tela 15.6 FHD.\nPor apenas R$ 5.299!",
        "footer": "Frete grátis",
        "buttons": [
          {"type": "REPLY", "displayText": "Comprar", "id": "comprar_notebook"},
          {"type": "URL", "displayText": "Ver Detalhes", "id": "https://loja.com/notebook"}
        ]
      },
      {
        "header": {
          "title": "Fone Bluetooth",
          "imageUrl": "https://placehold.co/600x400/0f3460/white?text=Fone"
        },
        "body": "Cancelamento de ruído ativo, 30h bateria.\nR$ 299,90",
        "footer": "Envio imediato",
        "buttons": [
          {"type": "REPLY", "displayText": "Comprar", "id": "comprar_fone"},
          {"type": "CALL", "displayText": "Ligar p/ Comprar", "id": "+5511999999999"}
        ]
      }
    ]
  }'
```

### Example 2: Service Plans

```bash
curl -X POST http://localhost:4000/send/carousel \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "body": "Conheça nossos planos:",
    "cards": [
      {
        "header": {
          "title": "Plano Básico",
          "imageUrl": "https://placehold.co/600x400/2ecc71/white?text=Basico"
        },
        "body": "Ideal para pequenas empresas.\n- 1.000 mensagens/mês\n- 1 instância\n- Suporte email\n\nR$ 97/mês",
        "buttons": [
          {"type": "REPLY", "displayText": "Contratar Básico", "id": "plano_basico"},
          {"type": "COPY", "displayText": "Copiar Link", "copyCode": "https://planos.com/basico"}
        ]
      },
      {
        "header": {
          "title": "Plano Pro",
          "imageUrl": "https://placehold.co/600x400/3498db/white?text=Pro"
        },
        "body": "Para empresas em crescimento.\n- 10.000 mensagens/mês\n- 5 instâncias\n- Suporte prioritário\n\nR$ 297/mês",
        "buttons": [
          {"type": "REPLY", "displayText": "Contratar Pro", "id": "plano_pro"},
          {"type": "COPY", "displayText": "Copiar Link", "copyCode": "https://planos.com/pro"}
        ]
      },
      {
        "header": {
          "title": "Plano Enterprise",
          "imageUrl": "https://placehold.co/600x400/9b59b6/white?text=Enterprise"
        },
        "body": "Solução completa.\n- Mensagens ilimitadas\n- Instâncias ilimitadas\n- Suporte 24/7\n\nSob consulta",
        "buttons": [
          {"type": "REPLY", "displayText": "Solicitar Orçamento", "id": "plano_enterprise"},
          {"type": "CALL", "displayText": "Falar com Vendas", "id": "+5511999999999"}
        ]
      }
    ]
  }'
```

---

## ButtonClick Event

When a user clicks a button, selects a list item, or interacts with a carousel card, the API sends the `ButtonClick` event to all channels configured for the instance.

### Delivery Channels

- **Webhook** - HTTP callback to the configured URL
- **WebSocket** - Real-time event
- **RabbitMQ** - Queue message
- **NATS** - Topic message

### Requirement

The instance must have the `BUTTON_CLICK` or `MESSAGE` event enabled in its events configuration.

### Event Payload

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "suporte",
    "buttonText": "Suporte Técnico",
    "type": "native_flow_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "João Silva",
    "messageId": "3EB034D434158AD2CC0B9A",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711990500,
    "extraData": {}
  },
  "instanceToken": "token_da_instancia",
  "instanceId": "uuid-da-instancia",
  "instanceName": "nome_da_instancia"
}
```

### Event Fields

| Field | Type | Description |
|-------|------|-------------|
| `buttonId` | string | ID of the clicked button/row (as defined when sending) |
| `buttonText` | string | Text shown on the button/row |
| `type` | string | Response type (see table below) |
| `phone` | string | Number of the user who clicked |
| `jid` | string | Full user JID |
| `pushName` | string | Contact name in WhatsApp |
| `messageId` | string | Response message ID |
| `chat` | string | Chat JID |
| `fromMe` | bool | Whether the message is from you |
| `timestamp` | int64 | Unix timestamp of the click |

### Response Types

| `type` value | Origin |
|--------------|--------|
| `native_flow_response` | Click on a button sent via `/send/button` or `/send/carousel` |
| `list_response` | Selection from a list sent via `/send/list` |
| `buttons_response` | Response to legacy buttons (ButtonsMessage) |
| `template_button_reply` | Response to template buttons |

### Example: Reply Button Clicked

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "vendas",
    "buttonText": "Vendas",
    "type": "native_flow_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "Maria Santos",
    "messageId": "3EB0XXXXXXXXXXXXXX",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711991000
  },
  "instanceToken": "teste123",
  "instanceId": "4ee8ab07-8a67-42a8-a029-f382315912b1",
  "instanceName": "minha_instancia"
}
```

### Example: List Item Selected

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "file_mignon",
    "buttonText": "Filé Mignon",
    "type": "list_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "Pedro Oliveira",
    "messageId": "3EB0XXXXXXXXXXXXXX",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711991500
  },
  "instanceToken": "teste123",
  "instanceId": "4ee8ab07-8a67-42a8-a029-f382315912b1",
  "instanceName": "minha_instancia"
}
```

### Example: Carousel Button Clicked

```json
{
  "event": "ButtonClick",
  "data": {
    "buttonId": "comprar_smartphone",
    "buttonText": "Comprar",
    "type": "native_flow_response",
    "phone": "5511999999999",
    "jid": "5511999999999@s.whatsapp.net",
    "pushName": "Ana Costa",
    "messageId": "3EB0XXXXXXXXXXXXXX",
    "chat": "5511999999999@s.whatsapp.net",
    "fromMe": false,
    "timestamp": 1711992000
  },
  "instanceToken": "teste123",
  "instanceId": "4ee8ab07-8a67-42a8-a029-f382315912b1",
  "instanceName": "minha_instancia"
}
```

---

## Button Types

### Summary by Endpoint

| Type | SendButton | SendCarousel | Required field |
|------|-----------|-------------|----------------|
| Reply | `"reply"` | `"REPLY"` (default) | `displayText`, `id` |
| URL | `"url"` | `"URL"` | `displayText`, `url` or `id` |
| Call | `"call"` | `"CALL"` | `displayText`, `phoneNumber` or `id` |
| Copy | `"copy"` | `"COPY"` | `displayText`, `copyCode` |
| PIX | `"pix"` | N/A | `currency`, `name`, `keyType`, `key` |

### Combination Rules

- **Reply**: Maximum 3 buttons. Cannot be mixed with other types in the same request.
- **PIX**: Must be sent **alone**, without other buttons.
- **URL / Call / Copy**: Can be freely combined with each other.
- **Carousel**: All types (except PIX) can be combined in the same card.
- **List**: Items do not have buttons. Use `rowId` for tracking.

### Structure of Each Type

**Reply** (Quick Response):
```json
{"type": "reply", "displayText": "Suporte", "id": "btn_suporte"}
```

**URL** (Opens a Link):
```json
{"type": "url", "displayText": "Acessar Site", "url": "https://empresa.com"}
```

**Call** (Phone Call):
```json
{"type": "call", "displayText": "Ligar Agora", "phoneNumber": "+5511999999999"}
```

**Copy** (Copy Text):
```json
{"type": "copy", "displayText": "Copiar Código", "copyCode": "DESCONTO20"}
```

**PIX** (Payment):
```json
{
  "type": "pix",
  "currency": "BRL",
  "name": "Empresa XYZ",
  "keyType": "CPF",
  "key": "12345678901"
}
```

---

## Compatibility Notes

### Rules for Working on All Devices

| Rule | Detail |
|------|--------|
| Empty footer | **Do not** send an empty `footer` field. Omit it or provide text |
| Carousel images | **All** cards must have `imageUrl` to render correctly |
| Minimum cards | A carousel requires at least **2 cards** |
| Thumbnails | Generated automatically by the API (72px JPEG) for instant loading |
| Number format | Country code + area code + number, without special characters (`5511999999999`) |
| Groups | Use the group JID (e.g. `120363XXXXX@g.us`) |
| Quoted message | Add `"quoted": {"messageId": "ID"}` to the payload |

### Tested Compatibility

| Message Type | Android | iOS (iPhone) | WhatsApp Web |
|--------------|---------|-------------|--------------|
| Buttons (reply) | ✅ | ✅ | ✅ |
| Buttons (url) | ✅ | ✅ | ✅ |
| Buttons (call) | ✅ | ✅ | ✅ |
| Buttons (copy) | ✅ | ✅ | ✅ |
| Buttons (pix) | ✅ | ✅ | ✅ |
| List | ✅ | ✅ | ✅ |
| Carousel | ✅ | ✅ | ✅ |
