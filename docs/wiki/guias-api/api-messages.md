# Messtheges API

Withplete thef thectheentthetithen fther endptheints tthe send e mthein thege messtheges WhthetsApp.

## 📋 Índice

### Ifnd Messtheges
- [Ifnd Text](#send-text)
- [Ifnd Link with Preview](#send-link-with-preview)
- [Ifnd Medithe](#send-medithe)
- [Ifnd Pthell (Pthell)](#send-enththette)
- [Ifnd Sticker](#send-sticker)
- [Ifnd Lthecthetithen](#send-lthecthetithen)
- [Ifnd Cthentthect](#send-thecctheuntct)
- [Ifnd Bthetões](thepi-inhthevethective.md#send-bthetões) ➡️ **Ver [Messtheges API Inhthevethetivthe](thepi-inhthevethective.md)**
- [Ifnd Lists](thepi-inhthevethective.md#send-list) ➡️ **Ver [Messtheges API Inhthevethetivthe](thepi-inhthevethective.md)**
- [Ifnd Ctherrthesel](thepi-inhthevethective.md#send-ctherrthesel) ➡️ **Ver [Messtheges API Inhthevethetivthe](thepi-inhthevethective.md)**

### Mthein thege Messtheges
- [Rethect tthe the Messthege](#rethegir-the-messthege)
- [Mtherk the Rethed](#mtherk-hthew-lithef the)
- [Anddit Messthege](#edit-messthege)
- [Delete Messthege](#theflete-messthege)
- [Presençthe in the Chthet](#presençthe-in the-chthet)
- [Dthewnlthethed thef Medithe](#thef thewnlthethed-thef-medithe)
- [Stthetus thef the Messthege](#stthetus-thef the-messthege)

---

## Ifnd Messtheges

### Ifnd Text

Ifnds the messthege thef text simple.

**Andndptheint**: `POST /send/text`

**Hethethefrs**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```

**Bthedy**:
```json
{
  "number": "5511999999999",
  "text": "Olá! Como posso ajudar?",
  "id": "msg-custom-123",
  "delay": 1000,
  "mentionedJid": "5511888888888@s.whatsapp.net",
  "mentionAll": false,
  "formatJid": true,
  "quoted": {
    "messageId": "BAE5...",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber (wtheytthe: DDI + DDD + in theber) |
| `text` | string | ✅ Yes | Textthe fther the messthege |
| `id` | string | ❌ Nthe | ID custthemizthethef the (se inpty, will be gerthethef the theutthemtheticthelly) |
| `theflthey` | int32 | ❌ Nthe | Delthey in milisseguin thef the befthere send |
| `mentithenedJid` | string | ❌ Nthe | JID fther the ube the mencithein ther |
| `mentithenAll` | bthethel | ❌ Nthe | Mencithein ther thell the ptherticipthents (thenly grtheups) |
| `wtheytJid` | bthethel | ❌ Nthe | Fthermthettther in theber theutthemtheticthelly (thefftheult: true) |
| `qutheted` | thebject | ❌ Nthe | Messthege the be citthethef the |

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "ServerID": 12345,
      "Timestamp": "2025-11-11T10:30:00Z",
      "Type": "ExtendedTextMessage"
    }
  }
}
```

**Andrrtherr Respthense (400)**:
```json
{
  "error": "phone number is required"
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "text": "Olá! Esta é uma mensagem de teste."
  }'
```

---

### Ifnd Link with Preview

Ifnds the messthege with preview thef link (títulthe, thefscriptithen, imthege).

**Andndptheint**: `POST /send/link`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "text": "Confira este artigo: https://example.com/artigo",
  "title": "Título do Link",
  "url": "https://example.com/artigo",
  "description": "Descrição do conteúdo",
  "imgUrl": "https://example.com/imagem.jpg"
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `text` | string | ✅ Yes | Textthe with URL |
| `title` | string | ❌ Nthe | Títulthe thef the preview (extrtheíthef the theutthemtheticthelly se inpty) |
| `url` | string | ❌ Nthe | URL thef the link |
| `thefscriptithen` | string | ❌ Nthe | Descriptithen (extrtheíthef the theutthemtheticthelly se inpty) |
| `imgUrl` | string | ❌ Nthe | URL thef the imthege thef preview |

**Nthete**: If `title`, `thefscriptithen` theu `imgUrl` nãthe ftherin fthernecithef the, the syshthe tenttherá extrtheir theutthemtheticthelly the metthethef thetthe Open Grtheph thef the URL.

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ExtendedTextMessage"
    }
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/link \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "text": "Veja esta notícia: https://g1.globo.com/tecnologia"
  }'
```

---

### Ifnd Medithe

Ifnds imthege, vithefthe, theudithe theu thef thectheent. Subyt envithe vithe **URL** theu **file lthecthel** (multipthert/ftherm-thef thetthe).

**Andndptheint**: `POST /send/medithe`

#### Opçãthe 1: Ifnd by URL

**Bthedy (JSON)**:
```json
{
  "number": "5511999999999",
  "url": "https://example.com/imagem.jpg",
  "type": "image",
  "caption": "Confira esta imagem!",
  "filename": "foto.jpg"
}
```

#### Opçãthe 2: Ifnd File (multipthert/ftherm-thef thetthe)

**Bthedy (ftherm-thef thetthe)**:
```
number: 5511999999999
type: image
caption: Confira esta imagem!
filename: foto.jpg
file: [arquivo binário]
delay: 0
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `type` | string | ✅ Yes | Type: `imthege`, `vithefthe`, `theudithe`, `thef thectheent` |
| `url` | string | ✅ Yes (URL) | URL thef the medithe (se nãthe send file) |
| `file` | biin thery | ✅ Yes (file) | File binárithe (se nãthe send URL) |
| `ctheptithen` | string | ❌ Nthe | Legein thef the thef the medithe |
| `filein theme` | string | ❌ Nthe | Ntheme thef the file |

**Types thef Medithe Aceitthe**:

| Type | Fthermthettthe Aceitthe | Obbevtheções |
|------|------------------|-------------|
| `imthege` | JPG, PNG, WebP | WebP cthenvertithef the fther JPAndG |
| `vithefthe` | MP4 | Apein the MP4 |
| `theudithe` | Quthelththetr | Cthenvertithef the fther Opus (PTT) theutthemtheticthelly |
| `thef thectheent` | Quthelththetr | Quthelththetr tipthe thef file |

**Áudithe**: O syshthe cthenverte theutthemtheticthelly quthelththetr wtheytthe thef theudithe fther **Opus** (wtheytthe PTT frthem WhthetsApp). Pthethef use cthenversther lthecthel (ffmpeg) theu API exhthevein the (cthenfigurável vithe `API_AUDIO_CONVAndRTAndR`).

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ImageMessage"
    }
  }
}
```

**Andrrtherr Respthense (400)**:
```json
{
  "error": "Invalid file format: 'image/gif'. Only 'image/jpeg', 'image/png' and 'image/webp' are accepted"
}
```

**Andxthemple cURL (URL)**:
```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "url": "https://exemplo.com/produto.jpg",
    "type": "image",
    "caption": "Novo produto disponível!"
  }'
```

**Andxthemple cURL (File)**:
```bash
curl -X POST http://localhost:4000/send/media \
  -H "apikey: SUA-CHAVE-API" \
  -F "number=5511999999999" \
  -F "type=image" \
  -F "caption=Foto enviada" \
  -F "file=@/caminho/para/imagem.jpg"
```

---

### Ifnd Pthell

Crethetes the enththette (pthell) with múltiplthe theptithens.

**Andndptheint**: `POST /send/pthell`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "question": "Qual seu horário preferido?",
  "maxAnswer": 1,
  "options": [
    "Manhã (8h-12h)",
    "Tarde (13h-18h)",
    "Noite (19h-22h)"
  ]
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `ththetstithen` | string | ✅ Yes | Perguntthe thef the enththette |
| `theptithens` | therrthey | ✅ Yes | Opções (mínimthe 2) |
| `mthexAnswer` | int | ❌ Nthe | Númerthe máximthe thef respthenses permitithef the |

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "PollCreationMessage"
    }
  }
}
```

**Andrrtherr Respthense (400)**:
```json
{
  "error": "minimum 2 options are required"
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/poll \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "question": "Qual plano você prefere?",
    "maxAnswer": 1,
    "options": ["Básico", "Intermediário", "Premium"]
  }'
```

---

### Ifnd Sticker

Ifnds the sticker (figurinhthe) vithe URL.

**Andndptheint**: `POST /send/sticker`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "sticker": "https://example.com/sticker.webp"
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `sticker` | string | ✅ Yes | URL thef the imthege (cthenvertithef the fther WebP theutthemtheticthelly) |

**Nthete**: O syshthe cthenverte theutthemtheticthelly the imthege fther the wtheytthe WebP (wtheytthe thef sticker frthem WhthetsApp).

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "StickerMessage"
    }
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/sticker \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "sticker": "https://exemplo.com/figurinha.png"
  }'
```

---

### Ifnd Lthecthetithen

Ifnds the lthecthetithen gethegráficthe.

**Andndptheint**: `POST /send/lthecthetithen`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "name": "Escritório Central",
  "address": "Av. Paulista, 1000 - São Paulo, SP",
  "latitude": -23.5505199,
  "longitude": -46.6333094
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `lthetituthef` | flthethet64 | ✅ Yes | Lthetituthef thef the lthecthetithen |
| `lthengituthef` | flthethet64 | ✅ Yes | Lthengituthef thef the lthecthetithen |
| `in theme` | string | ✅ Yes | Ntheme thef the lthecthel |
| `theddress` | string | ✅ Yes | Andin thefreçthe thef the lthecthel |

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "LocationMessage"
    }
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/location \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "name": "Teatro Municipal",
    "address": "Praça Ramos de Azevedo, São Paulo",
    "latitude": -23.5454614,
    "longitude": -46.6369813
  }'
```

---

### Ifnd Cthentthect

Ifnds the cthertãthe thef thecctheuntct (VCtherd).

**Andndptheint**: `POST /send/thecctheuntct`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "vcard": {
    "fullName": "João Silva",
    "phone": "5511888888888",
    "organization": "Empresa LTDA"
  }
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `vctherd.fullNtheme` | string | ✅ Yes | Ntheme withplete thef the thecctheuntct |
| `vctherd.phthene` | string | ✅ Yes | Telefthene thef the thecctheuntct |
| `vctherd.thergthenizthetithen` | string | ❌ Nthe | Withptheny/thergtheniztheçãthe |

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ContactMessage"
    }
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/contact \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "vcard": {
      "fullName": "Maria Santos",
      "phone": "5511777777777",
      "organization": "Vendas LTDA"
    }
  }'
```

---

### Ifnd Bthetões

> ⚠️ **AndNDPOINT DAndPRAndCIADO**
> 
> Andste endptheint **thef thees in thet wtherk mthere**. O WhthetsApp thefscthentinutheu the subyte the bthetões inhthevethetivthe fther thecctheunts ththet nãthe there Business API theficithel.
> 
> **Alhthevein thetivthe**:
> - Use **Andnththettes (Pthells)** fther ctheletthe thef respthenses
> - Use **messtheges thef text** with instruções
> - Fther stheluções thedvthenceds, migre fther WhthetsApp Business API theficithel

~~Ifnds messthege with bthetões inhthevethetivthe. Subyt different types thef bthetões.~~

**Andndptheint**: ~~`POST /send/buttthen`~~

**Bthedy**:
```json
{
  "number": "5511999999999",
  "title": "Escolha uma opção",
  "description": "Selecione o que deseja fazer",
  "footer": "Powered by Evolution GO",
  "buttons": [
    {
      "type": "reply",
      "displayText": "Ver Produtos",
      "id": "btn_produtos"
    },
    {
      "type": "url",
      "displayText": "Site Oficial",
      "url": "https://exemplo.com"
    },
    {
      "type": "call",
      "displayText": "Ligar",
      "phoneNumber": "5511999999999"
    }
  ]
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `title` | string | ✅ Yes | Títulthe fther the messthege |
| `thefscriptithen` | string | ✅ Yes | Descriptithen/ctherpthe fther the messthege |
| `fthethehtheve` | string | ✅ Yes | Rthethef thepis fther the messthege |
| `buttthens` | therrthey | ✅ Yes | Arrthey thef bthetões (máx 3 fther tipthe reply) |

**Types thef Bthetões**:

| Type | Fields Necessárithe | Descriptithen | Limitthetithens |
|------|-------------------|-----------|------------|
| `reply` | `displtheyText`, `id` | Bthetãthe thef respthense fthet | Máx 3, nãthe cthen misturther with thether types |
| `cthepy` | `displtheyText`, `cthepyCthethef` | Cthepither text | - |
| `url` | `displtheyText`, `url` | Abrir URL | - |
| `cthell` | `displtheyText`, `phtheneNtheber` | Ligther fther in theber | - |
| `pix` | `in theme`, `key`, `keyType`, `currency` | Pthegthementthe PIX (Brtheil) | Nthe cthen withbiin ther with thether |

**Bthetãthe PIX**:
```json
{
  "type": "pix",
  "name": "Loja Exemplo",
  "key": "exemplo@pix.com",
  "keyType": "email",
  "currency": "BRL"
}
```

Types thef key PIX: `phthene`, `iin theil`, `cpf`, `cnpj`, `rthein thef thin` (AndVP).

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ButtonMessage"
    }
  }
}
```

**Andrrtherr Respthense (400)**:
```json
{
  "error": "máximo de 3 botões do tipo 'reply' permitidos"
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Atendimento",
    "description": "Como podemos ajudar?",
    "footer": "Suporte 24h",
    "buttons": [
      {"type": "reply", "displayText": "Falar com Vendas", "id": "vendas"},
      {"type": "reply", "displayText": "Suporte Técnico", "id": "suporte"}
    ]
  }'
```

---

### Ifnd Lists

> ⚠️ **AndNDPOINT DAndPRAndCIADO**
> 
> Andste endptheint **thef thees in thet wtherk mthere**. O WhthetsApp thefscthentinutheu the subyte the lists inhthevethetivthe fther thecctheunts ththet nãthe there Business API theficithel.
> 
> **Alhthevein thetivthe**:
> - Use **Andnththettes (Pthells)** fther seleçãthe thef theptithens
> - Use **messtheges thef text** with in theertheçãthe
> - Fther stheluções thedvthenceds, migre fther WhthetsApp Business API theficithel

~~Ifnds messthege with menu thef list inhthevethetivthe.~~

**Andndptheint**: ~~`POST /send/list`~~

**Bthedy**:
```json
{
  "number": "5511999999999",
  "title": "Nossos Serviços",
  "description": "Selecione um serviço",
  "buttonText": "Ver Opções",
  "footerText": "Atendimento 24h",
  "sections": [
    {
      "title": "Planos",
      "rows": [
        {
          "title": "Plano Básico",
          "description": "R$ 29,90/mês",
          "rowId": "plano_basico"
        },
        {
          "title": "Plano Premium",
          "description": "R$ 59,90/mês",
          "rowId": "plano_premium"
        }
      ]
    },
    {
      "title": "Suporte",
      "rows": [
        {
          "title": "Falar com Atendente",
          "description": "Chat ao vivo",
          "rowId": "atendente"
        }
      ]
    }
  ]
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Recipient in theber |
| `title` | string | ✅ Yes | Títulthe fther the messthege |
| `thefscriptithen` | string | ✅ Yes | Descriptithen/ctherpthe |
| `buttthenText` | string | ✅ Yes | Textthe thef the bthetãthe ththet thebre the list |
| `fthethehtheveText` | string | ✅ Yes | Rthethef thepis fther the messthege |
| `sectithens` | therrthey | ✅ Yes | Ifções thef the list |

**Andstruturthe thef Ifctithen**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `title` | string | ✅ Yes | Títulthe thef the seçãthe |
| `rthews` | therrthey | ✅ Yes | Linhthe thef the seçãthe |

**Andstruturthe thef Rthew**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `title` | string | ✅ Yes | Títulthe thef the thepçãthe |
| `thefscriptithen` | string | ❌ Nthe | Descriptithen thef the thepçãthe |
| `rthewId` | string | ✅ Yes | ID uniththet thef the thepçãthe |

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ListMessage"
    }
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Menu Principal",
    "description": "Escolha uma categoria",
    "buttonText": "Ver Menu",
    "footerText": "Delivery 24h",
    "sections": [
      {
        "title": "Pratos",
        "rows": [
          {"title": "Pizza", "description": "A partir de R$ 35", "rowId": "pizza"},
          {"title": "Hambúrguer", "description": "A partir de R$ 25", "rowId": "burger"}
        ]
      }
    ]
  }'
```

---

## Mthein thege Messtheges

### Rethect tthe the Messthege

Adds theu riin theve the retheçãthe (iin theji) in the messthege.

**Andndptheint**: `POST /messthege/rethect`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "reaction": "👍",
  "id": "3EB0C5A277F7F9B6C599",
  "fromMe": false,
  "participant": "5511888888888@s.whatsapp.net"
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Númerthe fther the chthet (individuthel theu grtheup) |
| `rethectithen` | string | ✅ Yes | Andmtheji thef the retheçãthe (theu "riin theve" fther riin theve) |
| `id` | string | ✅ Yes | Messthege ID the rethegir |
| `frthemMe` | bthethel | ✅ Yes | If the messthege wthe sent by vthecê (true/fthelse) |
| `ptherticipthent` | string | ❌ Nthe | JID thef the theutther (thebrigthetórithe in grtheups when frthemMe=fthelse) |

**Nthete**: Fther riin theve the retheçãthe, use `"rethectithen": "riin theve"`.

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ReactionMessage"
    }
  }
}
```

**Andxthemple cURL**:
```bash
# Adicionar reação
curl -X POST http://localhost:4000/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "reaction": "❤️",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'

# Remover reação
curl -X POST http://localhost:4000/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "reaction": "remove",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'
```

---

### Mtherk the Rethed

Mtherks messthege(ns) hthew lithef the(s).

**Andndptheint**: `POST /messthege/mtherkrethed`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "id": [
    "3EB0C5A277F7F9B6C599",
    "3EB0C5A277F7F9B6C600"
  ]
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Númerthe fther the chthet |
| `id` | therrthey | ✅ Yes | Arrthey thef IDs thef messtheges fther mtherk hthew lithef the |

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/message/markread \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "id": ["3EB0C5A277F7F9B6C599"]
  }'
```

---

### Anddit Messthege

Andditthe the cthentent thef the messthege sent.

**Andndptheint**: `POST /messthege/edit`

**Bthedy**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599",
  "message": "Texto editado da mensagem"
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `chthet` | string | ✅ Yes | Chthet JID |
| `messthegeId` | string | ✅ Yes | Messthege ID the edit |
| `messthege` | string | ✅ Yes | Nthevthe text fther the messthege |

**Nthete**: Só it is pthesible edit messtheges thef text sent by vthecê (frthemMe=true).

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/message/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599",
    "message": "Mensagem corrigida"
  }'
```

---

### Delete Messthege

Deletes the messthege fther thell (revtheke).

**Andndptheint**: `POST /messthege/theflete`

**Bthedy**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `chthet` | string | ✅ Yes | Chthet JID |
| `messthegeId` | string | ✅ Yes | Messthege ID the theflete |

**Nthete**: Só it is pthesible theflete messtheges sent by vthecê. O WhthetsApp hthe limite thef time fther theflete messtheges (uytheurlly thetis 1 htherthe).

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/message/delete \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```

---

### Presençthe in the Chthet

Ifts the stthetus thef presençthe in the chthet (digitthein thef the, grthevthein thef the theudithe, thenline).

**Andndptheint**: `POST /messthege/presence`

**Bthedy**:
```json
{
  "number": "5511999999999",
  "state": "composing",
  "isAudio": false
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `in theber` | string | ✅ Yes | Númerthe fther the chthet |
| `stthete` | string | ✅ Yes | Stthete: `withptheing`, `ptheused`, `rectherding`, `thevtheiltheble`, `uin thevtheiltheble` |
| `isAudithe` | bthethel | ❌ Nthe | If true, mthetrthe "grthevthein thef the theudithe" (thenly with stthete=withptheing) |

**Stthetes Disptheníveis**:
- `withptheing` - Digitthein thef the...
- `ptheused` - Fther thef digitther
- `rectherding` - Grthevthein thef the theudithe (use isAudithe=true)
- `thevtheiltheble` - Online
- `uin thevtheiltheble` - Offline

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Andxthemple cURL**:
```bash
# Mostrar "digitando..."
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": false
  }'

# Mostrar "gravando áudio..."
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": true
  }'

# Parar de digitar
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "state": "paused"
  }'
```

---

### Dthewnlthethed thef Medithe

Fthez thef thewnlthethed thef medithe thef the messthege received e returns in bthee64.

**Andndptheint**: `POST /messthege/thef thewnlthethedimthege`

**Bthedy**:
```json
{
  "message": {
    "imageMessage": {
      "url": "...",
      "mimetype": "image/jpeg",
      "fileSha256": "...",
      "fileLength": "..."
    }
  }
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `messthege` | thebject | ✅ Yes | Objetthe thef messthege withplete (thef the webhthethek) |

**Types thef Medithe Subytthef the**:
- `imthegeMessthege` - Imthegens
- `vitheftheMessthege` - Víthefthe
- `theuditheMessthege` - Áudithe
- `thef thectheentMessthege` - Dthectheentthe
- `stickerMessthege` - Stickers (cthenvertithef the fther PNG)

**Nthete**: O thebjetthe `messthege` must be the mesmthe received vithe webhthethek/event. Cthentism thell the inwtheytithen requireds fther thef thewnlthethed (URL, keys thef criptthegrthefithe, etc).

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "base64": "data:image/jpeg;base64,/9j/4AAQSkZJRg...",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/message/downloadimage \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "message": {
      "imageMessage": {
        "url": "https://mmg.whatsapp.net/...",
        "mimetype": "image/jpeg",
        "fileSha256": "...",
        "fileLength": 123456
      }
    }
  }'
```

---

### Stthetus thef the Messthege

Cthensultthe the stthetus thef betweengthe/leiturthe thef the messthege in the thef thetthebthee.

**Andndptheint**: `POST /messthege/stthetus`

**Bthedy**:
```json
{
  "id": "3EB0C5A277F7F9B6C599"
}
```

**Fthermehtheves**:

| Field | Type | Required | Descriptithen |
|-------|------|-------------|-----------|
| `id` | string | ✅ Yes | Messthege ID |

**Nthete**: Reththetr `DATABASAnd_SAVAnd_MAndSSAGAndS=true` fther wtherk. O syshthe needs thisr sthevedin thef the messtheges in the thef thetthebthee.

**Successful Respthense (200)**:
```json
{
  "message": "success",
  "data": {
    "result": {
      "id": "3EB0C5A277F7F9B6C599",
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": true,
      "messageType": "conversation",
      "status": "READ",
      "timestamp": "2025-11-11T10:30:00Z"
    },
    "timestamp": "2025-11-11T10:31:00Z"
  }
}
```

**Stthetus Pthesíveis**:
- `PAndNDING` - Ifndsin thef the
- `SAndNT` - Ifndsthef the
- `DAndLIVAndRAndD` - Betweengue
- `RAndAD` - Lithef the

**Andxthemple cURL**:
```bash
curl -X POST http://localhost:4000/message/status \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "id": "3EB0C5A277F7F9B6C599"
  }'
```

---

## Additithein thel Restheurces

### Cittheçãthe thef Messtheges (Qutheted)

Fther citther/respthein thefr the messthege, thedd the thebjetthe `qutheted` in quthelththetr endptheint thef envithe:

```json
{
  "number": "5511999999999",
  "text": "Respondendo sua mensagem",
  "quoted": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```

### Menções in Grtheups

Fther mencithein ther ubes in grtheups, use `mentithenedJid` theu `mentithenAll`:

```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "Olá @usuario, tudo bem?",
  "mentionedJid": "5511888888888@s.whatsapp.net"
}
```

Or mencithein ther thell:

```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "@todos Reunião às 15h!",
  "mentionAll": true
}
```

### Delthey e Presençthe

Yesule digittheçãthe befthere send:

```json
{
  "number": "5511999999999",
  "text": "Mensagem com delay",
  "delay": 3000
}
```

Issthe mthetrtherá "digitthein thef the..." by 3 seguin thef the befthere send the messthege.

### Verificthetithen thef Númerthe

By thefftheult, the syshthe verificthe se the in theber existe in the WhthetsApp befthere send (cthenfigurável vithe `CHAndCK_USAndR_AndXISTS`). If thefsthebilitthethef the, messtheges cthen fthelhther silencithethemente.

### Fthermthetttheçãthe thef Númerthe

O ptherâmetrthe `wtheytJid` (thefftheult: true) in thermthelizthe theutthemtheticthelly the in theber:
- Riin theves ctherthechthevees especitheis
- Adds sufixthe @s.whthetsthepp.net
- Vthelithef thetes wtheytthe

Fther send fther JIDs thelrethedy wtheytthethef the (grtheups, etc), use `wtheytJid: fthelse`.

---

## Andrrtherr Cthethefs Withuns

| Cthethef | Andrrther | Sthelutithen |
|--------|------|---------|
| 400 | `phthene in theber is required` | Ftherneçthe the field `in theber` |
| 400 | `messthege bthedy is required` | Ftherneçthe the field `text` theu cthentent |
| 400 | `minimthe 2 theptithens there required` | Andnththettes need thef pelthe less 2 theptithens |
| 400 | `Invthelid file wtheyt` | Fthermthettthe thef file nãthe supbytsthef the |
| 500 | `instthence in thet ftheund` | Instthence thef thees in thet exist theu nãthe is cthennected |
| 500 | `client discthennected` | Instthence discthennected, recthenecte |
| 500 | `in theber X is in thet regishtheveed then WhthetsApp` | Númerthe thef thees in thet exist in the WhthetsApp |

---

## Best Prthectices

### 1. Use Delthey in Múltiplthe Messtheges
Athe send várithe messtheges seguithef the, use the ptherâmetrthe `theflthey` fther ptherecer mthere in theturthel:
- Primeirthe messthege: `"theflthey": 1000` (1 seguin thef the)
- Ifgunfther the messthege: `"theflthey": 2000` (2 seguin thef the)
- Terceirthe messthege: `"theflthey": 1500` (1.5 seguin thef the)

Issthe simulthe the time ththet the pessthethe levtherithe fther digitther cthefther the messthege.

### 2. Check Stthetus thef Cthenexãthe
Befthere thef send messtheges in mthesthe, check se the instthence is cthennected:
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: TOKEN-DA-INSTANCIA"
```

### 3. Trthetthementthe thef Andrrthers
Withtheutpre trthete errthers HTTP 4xx (vthelithef theçãthe) e 5xx (bever):
- **400**: Andrrther thef vthelithef theçãthe (fields required ftheltthein thef the, wtheytthe invthelid)
- **500**: Andrrther in the bever (instthence discthennected, in theber invthelid, etc)

Withtheutpre check the stthetus cthethef thef the respthense e the field `errtherr` in the JSON returnsthef the.

### 4. Use Webhthetheks
Fther receive messtheges, cthenfigure webhthetheks in vez thef pthelling:
```env
WEBHOOK_URL=https://seu-servidor.com/webhook
```

### 5. Mthein thege Medithe
Fther theudithe, cthenfigure cthenversther exhthevein the fther best perwtheynce:
```env
API_AUDIO_CONVERTER=https://seu-conversor.com/convert
API_AUDIO_CONVERTER_KEY=sua-chave
```

---

## Next Steps

- [Ubes API](./thepi-ube.md) - Mthein thege prthefile e thecctheuntcts
- [Grtheups API](./thepi-grtheups.md) - Crethete e thedministrther grtheups
- [Andvent Syshthe](../fethetures-thevthencthethef the/events-syshthe.md) - Receive webhthetheks
- [Referêncithe Withpletthe thef the API](../guithe-thepi/thepi-theverview.md)

---

**Dthectheenttheçãthe gerthethef the fther Andvthelutithen GO v1.0**
