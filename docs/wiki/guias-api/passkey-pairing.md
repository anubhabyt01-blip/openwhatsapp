# Pairing with a Passkey (Passkey / WebAuthn)

A complete guide to connecting a WhatsApp instance in Evolution GO when the
account requires a **passkey**—the new security step that Meta has started
requiring for some accounts when linking a new device.

---

## 1. Why Passkeys Exist

The classic multi-device flow was: show a rotating QR code → scan it with the
phone → pair. Meta is rolling out **passkey-locked linking** (the protocol that
official clients call **Shortcake** on the web side and **CRSC** on the phone
side): for **some accounts**, the server requires a **WebAuthn passkey assertion**
before linking a new device.

**Who is affected:** this is a **100% server-side, per-account** decision (a
server A/B bucket + whether the account has a passkey + a risk signal). The user
does not choose, and the client cannot trigger or bypass it. You cannot control
whether your account enters this flow.

**Important — there may be no QR code.** For a locked account, the server
responds to pairing with `retry-with-method: shortcake-with-passkeys` and often
**omits `qr-code`**—in other words, **there may be no QR code to scan**. The
passkey prelude may also appear immediately after a **pairing code**. For that
reason, Evolution GO handles a passkey request independently of the QR code.

The hard part: `navigator.credentials.get()` (which triggers biometrics/PIN)
**only works on a page whose domain matches the credential's `rpId`**
(`whatsapp.com`)—that is, it must run inside a real `web.whatsapp.com` tab. **There
is no headless bypass** (confirmed empirically by independent reverse
engineering; see §10): the server validates the signature against the account's
**registered** public key, using a fresh challenge; a forged assertion is
rejected. The ceremony requires the account owner's real authenticator
(Touch ID / Windows Hello / synced passkey).

> **Web only.** An Android companion (`platform_type = 10`) is rejected by the
> server with `463 account_reachout_restricted`. The Shortcake ceremony only
> runs on a web companion.

**Evolution GO solution:** a small browser extension (`tools/passkey-helper`)
runs **only** on `web.whatsapp.com`, performs the WebAuthn ceremony there (where
the `rpId` is accepted), and returns the signature to the Evolution GO API,
which forwards it to WhatsApp through whatsmeow.

> The extension is the only component that runs on the `web.whatsapp.com`
> domain. It does not interact with WhatsApp Web login or collect data—it only
> provides the correct origin for the biometric prompt.

---

## 2. Architecture

```
┌──────────────────────────── Evolution GO (backend) ────────────────────────────┐
│                                                                                 │
│  whatsmeow client ──emits──> events.PairPasskeyRequest / Confirmation / Error   │
│         │                            │                                          │
│         │                            ▼                                          │
│         │                    ceremony.Store (ephemeral token + stage, mutex)    │
│         │                            ▲                                          │
│         ▼                            │                                          │
│  SendPasskeyResponse   ◄──── public API /passkey-ceremony/{token}               │
│  SendPasskeyConfirmation      (CORS allows https://web.whatsapp.com)            │
└─────────────────────────────────────────────────────────────────────────────────┘
              ▲                                          │
              │ POST assertion / confirm                 │ GET challenge
              │                                          ▼
   ┌──────────────────────── Extension (content script) ────────────────────────┐
   │  runs ONLY on https://web.whatsapp.com/*                                    │
   │  reads token+baseUrl from URL hash → GET challenge → navigator.credentials.get │
   │  → POSTs the signature back                                                │
   └─────────────────────────────────────────────────────────────────────────────┘
              ▲
              │ opens https://web.whatsapp.com/#wapk=<payload>
   ┌──────────────────────────────── Manager ────────────────────────────────────┐
   │  QRCodeModal detects passkeyStage while polling QR → "Open WhatsApp Web" button │
   └─────────────────────────────────────────────────────────────────────────────┘
```

**Roles:**

1. **whatsmeow** — emits passkey events and exposes `SendPasskeyResponse` /
   `SendPasskeyConfirmation`.
2. **Evolution GO backend** — stores ceremony state (by ephemeral token) and
   exposes the public API with CORS for `web.whatsapp.com`.
3. **Extension** — the only component on the `web.whatsapp.com` origin; performs
   the WebAuthn ceremony.
4. **Manager** — opens the ceremony URL and polls until connected.

---

## 3. End-to-End Sequence

1. Create the instance and click connect.
   - **Normal account:** the QR code appears, you scan it, and the instance
     connects—the passkey is **never triggered**. This guide does not apply.
   - **Passkey-locked account:** a QR code may appear first (and the passkey
     request may come after scanning), **or there may be no QR code**—the server
     decides. Either way, the next step is the passkey.
2. When the server requests the passkey, whatsmeow emits `PairPasskeyRequest`
   (whether or not there was a QR code). The backend:
   - generates an ephemeral **ceremony token** (32 bytes, 5-minute TTL);
   - stores the WebAuthn challenge (`publicKey`) with that token;
   - logs the ready-to-use `#wapk` URL and exposes it in QR polling.
3. The manager detects `passkeyStage` and shows the passkey panel with the
   **“Open WhatsApp Web”** button (links to
   `https://web.whatsapp.com/#wapk=<payload>`).
4. The extension (in the `web.whatsapp.com` tab) reads the payload, fetches the
   challenge from the API, runs `navigator.credentials.get()` (biometrics/PIN),
   and **POSTs the signature** to `/passkey-ceremony/{token}/response`.
5. The backend calls `SendPasskeyResponse`. The server validates the assertion
   against the registered public key and responds with a **confirmation code**
   → `PairPasskeyConfirmation` → the backend stores the code in ceremony state.
6. The extension displays the code; the user checks it and clicks confirm → the
   extension calls `/passkey-ceremony/{token}/confirm` → the backend calls
   `SendPasskeyConfirmation`.
7. Pairing completes: `PairSuccess` / `Connected`. The backend clears the
   ceremony. The manager, still polling, detects `connected: true`.

> **Note about the confirmation code (handoff).** In some cases, the phone skips
> the code review screen (when valid “handoff proof” is sent). Evolution GO
> **always** requires manual confirmation (`skipHandoffUX=false`)—automatic
> confirmation can desynchronize pairing and trigger WhatsApp anti-abuse (“Could
> not connect the device”).

---

## 4. Required Configuration

### `PASSKEY_PUBLIC_URL`

The extension runs in the browser and needs to call the **Evolution GO API**.
The API base URL must be **reachable from the browser** where WhatsApp Web is
open. Set it in `.env`:

```env
# Public API URL reachable by the browser (web.whatsapp.com tab).
# In production: the public API domain.
# In development: a tunnel (ngrok/cloudflared) OR the machine's LAN IP.
#   Do NOT use localhost if the browser is on another machine.
PASSKEY_PUBLIC_URL=https://your-api.example.com
```

> If `PASSKEY_PUBLIC_URL` is not set, the `#wapk` URL contains the placeholder
> `<SET_PASSKEY_PUBLIC_URL>` and the manager displays a warning with the “Open
> WhatsApp Web” button disabled.

### Install the Extension (Once per Browser)

The extension is in the repository's **`passkey-helper/`** folder (Manifest V3,
Chromium—Chrome/Edge). In the development repository it is at
`tools/passkey-helper/`.

**Chrome:** `chrome://extensions` → enable **Developer mode** → **Load unpacked**
→ select the `passkey-helper` folder.

**Edge:** `edge://extensions` → **Developer mode** → **Load unpacked** → select
the `passkey-helper` folder.

> Use a browser signed in to the same account (Google/iCloud) where the WhatsApp
> passkey is saved, or keep the phone nearby for biometrics.

### CORS

The backend already allows the `https://web.whatsapp.com` origin (current CORS
uses `*`, which covers non-credentialed extension calls). The
`/passkey-ceremony/*` routes are also exempt from the license gate.

---

## 5. Quick Test Guide (Community)

This is a **new feature (0.7.2)** and has **not yet been validated end to end**—
few accounts have been passkey-locked so far. If your account requests a
passkey, follow these steps and report the outcome (whether it worked, where it
stopped, and logs) in a repository issue. That helps a lot.

**How to tell whether you need this:** you try to connect the instance and (a)
the QR code does not complete pairing even after scanning, or (b) no QR code
appears, or (c) the WhatsApp app reports a “passkey” / “could not connect the
device” message. In these cases, the account is probably passkey-locked.

**Prerequisites:**

1. Evolution GO **0.7.2+** running.
2. `PASSKEY_PUBLIC_URL` in `.env` pointing to a **public** API URL reachable by
   the browser (see §4). For local testing, use a tunnel (ngrok / cloudflared)—
   **not** `localhost` if the browser is on another machine.
3. The `tools/passkey-helper` **extension** installed in Chrome/Edge (see §4).
4. The browser is signed in to the same account (Google/iCloud) where the
   WhatsApp passkey is saved, **or** the phone is nearby for biometrics.

**Steps:**

1. In the manager, create the instance and click connect.
2. If a QR code appears, scan it. If the account is locked, the panel changes
   to **“Passkey”** (or no QR code appears and it goes straight to this panel).
3. Click **“Open WhatsApp Web.”** A `web.whatsapp.com` tab opens with the
   extension panel in the corner.
4. In the tab, click **“Authenticate with passkey”** and confirm with
   biometrics/PIN.
5. If a **confirmation code** appears, check that it matches the one on the
   phone and confirm.
6. Return to the manager and wait until the instance is **connected**.

**Without the manager (manual API test):** when a passkey is requested, the
backend logs the ready-to-use `#wapk` URL (look for `Passkey required. Open this
URL...` in the logs). Copy the URL, open it in the browser with the extension,
and complete the ceremony. The endpoints are in §6.

---

## 6. Request Reference

All ceremony routes are **public** (no `apikey`): security comes from the
ceremony token, which is opaque, unpredictable, single-use, and expires. Without
a valid token there is nothing to do, and completing the ceremony still
requires the user's real authenticator.

`{base}` = `PASSKEY_PUBLIC_URL`. `{token}` = ceremony token.

### 6.1 Get Ceremony State

```
GET {base}/passkey-ceremony/{token}
```

Response (200):

```json
{
  "stage": "challenge",
  "publicKey": {
    "challenge": "<base64url>",
    "timeout": 60000,
    "rpId": "whatsapp.com",
    "allowCredentials": [
      { "type": "public-key", "id": "<base64url>", "transports": ["internal"] }
    ],
    "userVerification": "required"
  },
  "skipHandoffUX": false,
  "code": "",
  "error": ""
}
```

- `404` if the token is unknown or expired.

**Stages (`stage`):**

| stage | Meaning |
|-------|---------|
| `challenge` | Challenge is ready; the extension runs `navigator.credentials.get` |
| `awaiting_confirmation` | Signature submitted; waiting for the server's code |
| `confirmation` | Code available (`code`); user must check and confirm |
| `confirmed` | Confirmation submitted; pairing is completing |
| `error` | Failed (see `error`) |

### 6.2 Send the WebAuthn Signature

```
POST {base}/passkey-ceremony/{token}/response
Content-Type: application/json
```

Body (produced by `navigator.credentials.get()`, all values in base64url **without
padding**):

```json
{
  "id": "<credential id>",
  "rawId": "<base64url>",
  "type": "public-key",
  "response": {
    "clientDataJSON": "<base64url>",
    "authenticatorData": "<base64url>",
    "signature": "<base64url>",
    "userHandle": "<base64url|optional>"
  }
}
```

Response: `200 {"ok": true}`. On error: `4xx/5xx {"error": "..."}`.

Internally, this calls `client.SendPasskeyResponse(ctx,
*types.WebAuthnResponse)`. The server then asynchronously emits
`PairPasskeyConfirmation` (code) or `PairPasskeyError`.

### 6.3 Confirm the Code

```
POST {base}/passkey-ceremony/{token}/confirm
```

Response: `200 {"ok": true}`. Calls
`client.SendPasskeyConfirmation(ctx)`; pairing then completes with `PairSuccess`
/ `Connected`.

---

## 7. How the Manager Exposes This

The manager has **no dedicated endpoint**—it reuses the existing QR poll. When a
ceremony is active, the authenticated QR endpoint (`GET /instance/qr`, `apikey`
header) returns:

```json
{
  "message": "success",
  "data": {
    "qrcode": "",
    "code": "",
    "passkeyStage": "challenge",
    "passkeyOpenUrl": "https://web.whatsapp.com/#wapk=...",
    "passkeyCode": ""
  }
}
```

`QRCodeModal` detects `passkeyStage` and shows the passkey panel (the “Open
WhatsApp Web” button → `passkeyOpenUrl`, and `passkeyCode` when available).

> **Important:** the **extension** conducts the entire ceremony (challenge +
> confirmation). The manager only opens the URL and polls. The confirmation code
> is shown in the extension and (optionally) in the manager for comparison.

---

## 8. Implementation Notes (for Backend Changes)

Rules that **must not be violated** (derived from whatsmeow behavior):

- **Do not use `GetQRChannel` during the passkey flow.** In the installed
  whatsmeow version, the `qrChannel` handler (a) auto-confirms
  `PairPasskeyConfirmation` when `SkipHandoffUX` is set, racing with the manual
  flow, and (b) disconnects the socket when QR codes run out. For this reason,
  Evolution GO connects with `client.Connect()` directly and consumes
  `events.QR` in the event handler (`handleQRCodes`), which `pair.go` dispatches
  to all handlers anyway.
- **Never auto-confirm based on `SkipHandoffUX`.** The backend forces
  `skipHandoffUX=false`, so confirmation is always manual (the user checks the
  code). Auto-confirming desynchronizes pairing and triggers WhatsApp anti-abuse.
- **`EnableAutoReconnect = false`** is already set; reconnection is centralized
  by the application.
- **QR rotation pauses during a passkey ceremony.** `handleQRCodes` checks
  `ceremony.Store.HasActiveByInstance()` before any teardown so it does not drop
  the socket while the user completes the ceremony (which is handled by a person
  in the browser and can take longer than the QR rotation window).
- **`PairPasskeyRequest` does NOT call `SendPasskeyResponse`.** At request time,
  only the challenge exists; the signature only exists after the extension runs
  `navigator.credentials.get()`. `SendPasskeyResponse` is called only by the
  `/response` HTTP handler.

Main files:

| File | Responsibility |
|------|----------------|
| `pkg/passkey/ceremony/store.go` | Ceremony state (token → stage), mutex, TTL |
| `pkg/passkey/handler/passkey_handler.go` | The 3 public endpoints |
| `pkg/whatsmeow/service/whatsmeow.go` | `PairPasskey*` events, `handleQRCodes`, bridges |
| `pkg/instance/service/instance_service.go` | `GetQr` exposes ceremony state to the manager |
| `tools/passkey-helper/` | Browser extension (content script + manifest) |

---

## 9. Troubleshooting

| Symptom | Likely cause / fix |
|---------|--------------------|
| “Open WhatsApp Web” button is disabled | `PASSKEY_PUBLIC_URL` is not configured. Set it in `.env` and restart. |
| `web.whatsapp.com` tab does not show the panel | Extension is not installed or this is not a `web.whatsapp.com` tab. Install it and reload the tab. |
| `ceremony not found or expired` (404) | Token expired (5-minute TTL). Generate a new QR code in the manager to restart the ceremony. |
| Extension cannot fetch the challenge (CORS/network) | `PASSKEY_PUBLIC_URL` cannot be reached by the browser. Use a tunnel or the correct LAN IP. |
| “Could not connect the device” | Inappropriate automatic confirmation. Backend forces `skipHandoffUX=false`—confirm manually. |
| WhatsApp rejects the signature | Base64url value includes padding. The extension emits base64url **without** padding (correct). |

---

## 10. Security

- The ceremony token is opaque, single-use, and expires in about 5 minutes.
- Ceremony routes are public by design: without a valid token there is nothing
  to do, and completing the ceremony requires the user's real authenticator.
- The extension does not collect or send data to third parties; it only performs
  the WebAuthn ceremony on the correct origin.
- whatsmeow is licensed under MIT; passkey events and methods are part of the
  official library (`go.mau.fi/whatsmeow`).

---

## 11. References and Known Limits

- **There is no headless bypass.** On a locked account, linking requires an
  assertion from the **account owner's own authenticator**—obtained in their
  browser/device and passed into the flow. This is *using* the real passkey, not
  bypassing it. The server validates the signature against the account's
  registered public key (fresh challenge, no replay); forged assertions are
  silently rejected.
- **Web only.** The Shortcake ceremony only runs on a web companion. An Android
  companion is rejected (`463 account_reachout_restricted`).
- **The server makes the decision.** No client version, flag, or capability
  bypasses the passkey; it is a server-side A/B bucket per account.
- **Protocol reverse engineering:** the Shortcake/CRSC flow (stanzas, ECDH
  commit-reveal cryptography, correlated wire capture) was independently
  documented by the **zapo** project at
  <https://zapo.to/pt-br/reverse-engineering/passkey-linking>—recommended reading
  for anyone who wants to understand the underlying protocol. `zapo` is an
  independent project, not affiliated with WhatsApp/Meta; Evolution GO only uses
  passkey support already implemented in official whatsmeow.
