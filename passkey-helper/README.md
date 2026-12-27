# Evolution Passkey Helper

A browser extension that completes **passkey** pairing from WhatsApp Web to Evolution GO.

Since WhatsApp started requiring a passkey when linking a new device, the QR code
alone is not enough for some accounts: a WebAuthn ceremony
(`navigator.credentials.get`) must be performed, and the browser only allows this
when the code runs on the relying party origin — `whatsapp.com`. This extension
runs **only** on `web.whatsapp.com` and provides the correct origin context for
biometric/PIN authentication. It does **not** interact with WhatsApp
Web login and does **not** collect or send data to third parties.

## How it works

1. Scan the QR code as usual in Evolution (manager). If the account requires a
   passkey, the connection panel displays the **"Open WhatsApp Web"** button.
2. The button opens `https://web.whatsapp.com/#wapk=<payload>`, where `payload` is
   a base64url value of `{ "t": "<instance token>", "b": "<API base URL>" }`.
3. The content script reads this payload, checks the ceremony status through the
   API, performs the WebAuthn ceremony on the `whatsapp.com` origin, and sends the
   signature back to Evolution.
4. If pairing requires manual code confirmation, the panel displays the code
   and a **"Confirm code"** button. In most cases (when the QR code was scanned
   first), Evolution confirms automatically and you only need to return to the manager.

No `host_permission` is required: requests originate from `web.whatsapp.com`,
and the Evolution backend already allows CORS for this origin.

## Endpoints used (Evolution GO)

- `GET  {base}/passkey-ceremony/{token}` — ceremony status/challenge
- `POST {base}/passkey-ceremony/{token}/response` — sends the WebAuthn assertion
- `POST {base}/passkey-ceremony/{token}/confirm` — confirms the code (when applicable)

Here, `base` is the URL of your Evolution API and `token` is the instance token.

## Install in Google Chrome

1. Download/unzip this folder (the one containing `manifest.json`).
2. Open `chrome://extensions`.
3. Enable **Developer mode** (top-right corner).
4. Click **Load unpacked**.
5. Select this folder.
6. Return to Evolution and click **"Open WhatsApp Web"**.

## Install in Microsoft Edge

1. Download/unzip this folder (the one containing `manifest.json`).
2. Open `edge://extensions`.
3. Enable **Developer mode** (bottom-left corner).
4. Click **Load unpacked**.
5. Select this folder.
6. Return to Evolution and click **"Open WhatsApp Web"**.

## Tips

- Use a browser signed in to the same account (Google/iCloud) where your
  WhatsApp passkey is saved, or keep your phone nearby for biometric authentication.
- The ceremony expires quickly. If it expires, generate a new QR code in Evolution.

## Whitelabel

The extension is generic: no URL or token is embedded in the code — everything
comes from the URL `payload`. To customize the name/icon, edit `manifest.json`
and the panel title/description in `content.js`.
