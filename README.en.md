<p align="center"><img src="assets/icon-512.png" width="120" alt="Ferrolho"></p>

# Ferrolho

<p align="center">
<a href="https://github.com/lvdamaceno/ferrolho/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/lvdamaceno/ferrolho?label=release&color=6366f1"></a>
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/github/license/lvdamaceno/ferrolho?color=22c55e"></a>
<a href="https://github.com/lvdamaceno/ferrolho/actions/workflows/windows-build.yml"><img alt="Build" src="https://img.shields.io/github/actions/workflow/status/lvdamaceno/ferrolho/windows-build.yml?label=build"></a>
<a href="https://github.com/lvdamaceno/ferrolho/releases"><img alt="Downloads" src="https://img.shields.io/github/downloads/lvdamaceno/ferrolho/total?label=downloads&color=0ea5e9"></a>
<a href="https://github.com/lvdamaceno/ferrolho/actions/workflows/govulncheck.yml"><img alt="govulncheck" src="https://img.shields.io/github/actions/workflow/status/lvdamaceno/ferrolho/govulncheck.yml?label=govulncheck"></a>
<a href="https://github.com/lvdamaceno/ferrolho/commits/main"><img alt="Last commit" src="https://img.shields.io/github/last-commit/lvdamaceno/ferrolho?color=64748b"></a>
<a href="https://socket.dev/npm/package/ferrolho"><img alt="Socket" src="https://badge.socket.dev/npm/package/ferrolho"></a>
<a href="https://github.com/sponsors/lvdamaceno"><img alt="Sponsors" src="https://img.shields.io/badge/sponsor-%E2%99%A5-db2777"></a>
</p>
<p align="center">
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/go.mod"><img alt="Go" src="https://img.shields.io/github/go-mod/go-version/lvdamaceno/ferrolho?logo=go&logoColor=white&color=00ADD8"></a>
<a href="#"><img alt="Argon2id" src="https://img.shields.io/badge/KDF-Argon2id-4f46e5"></a>
<a href="#"><img alt="XChaCha20-Poly1305" src="https://img.shields.io/badge/cipher-XChaCha20--Poly1305-4f46e5"></a>
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/go.mod"><img alt="Dependencies" src="https://img.shields.io/badge/deps-golang.org%2Fx%20only-0f766e"></a>
<a href="#"><img alt="Offline" src="https://img.shields.io/badge/100%25%20local%20%C2%B7%20offline-0f766e"></a>
<a href="#"><img alt="Telemetry" src="https://img.shields.io/badge/no%20telemetry-0f766e"></a>
<a href="#"><img alt="Platforms" src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-334155"></a>
<a href="https://github.com/lvdamaceno/ferrolho/blob/main/SECURITY.md"><img alt="Security policy" src="https://img.shields.io/badge/security%20policy-SECURITY.md-b91c1c"></a>
</p>
<p align="center">
<a href="https://github.com/lvdamaceno/ferrolho/releases/latest"><img alt="Download" src="https://img.shields.io/badge/download-app%20%2B%20CLI-6366f1?style=for-the-badge&logo=github&logoColor=white"></a>
<a href="https://www.npmjs.com/package/ferrolho"><img alt="npm" src="https://img.shields.io/npm/v/ferrolho?style=for-the-badge&logo=npm&logoColor=white&label=npm&color=cb3837"></a>
<a href="#install"><img alt="Homebrew" src="https://img.shields.io/badge/brew-tap-fbb040?style=for-the-badge&logo=homebrew&logoColor=white"></a>
<a href="#install"><img alt="Scoop" src="https://img.shields.io/badge/scoop-bucket-4f46e5?style=for-the-badge"></a>
<a href="#install"><img alt="Go install" src="https://img.shields.io/badge/go%20install-ferrolho-00ADD8?style=for-the-badge&logo=go&logoColor=white"></a>
<a href="#install"><img alt="Nix" src="https://img.shields.io/badge/nix%20run-ferrolho-5277C3?style=for-the-badge&logo=nixos&logoColor=white"></a>
</p>
<p align="center"><a href="https://lvdamaceno.github.io/ferrolho/">🌐 Website</a> · <a href="https://lvdamaceno.github.io/ferrolho/guide.html">📖 Guides</a> · <a href="https://lvdamaceno.github.io/ferrolho/guide.html#cli">⌨️ Install from the terminal</a> · <a href="https://lvdamaceno.github.io/ferrolho/share.html">🔁 Secure swap</a> · <a href="https://github.com/lvdamaceno/ferrolho/blob/main/CHANGELOG.en.md">📝 Changelog</a></p>

**A local, encrypted, open-source vault for environment variables, keys and secrets.**
The vault is stored **on your computer**. You can create, unlock and use it offline through the browser UI or the CLI. Built to manage the environment variables of many hosting services ([Render](https://render.com), Vercel, Netlify, Heroku, Railway and more) without spreadsheets, scattered `.env` files or passwords in chat — and as a full password manager too (logins, cards, SSH keys, 2-step codes).

> 🇧🇷 Versão em português: [README.md](README.md)
>
> ♥ **Enjoying Ferrolho? Help keep it growing:** [sponsor on GitHub Sponsors](https://github.com/sponsors/lvdamaceno)
>
> 🌐 **Website:** https://lvdamaceno.github.io/ferrolho/ · 📖 **Online guides:** https://lvdamaceno.github.io/ferrolho/guide.html

<p align="center"><img src="docs/screenshots/en-home.jpg" alt="Ferrolho home screen with project cards" width="860"></p>

<p align="center">
<img src="docs/screenshots/en-project.jpg" alt="Variables of an environment" width="420">
<img src="docs/screenshots/en-secrets.jpg" alt="Secrets with types, tags and 2-step codes" width="420">
</p>

---

## Contents
- [Who it's for](#who-its-for) · [Features](#features) · [Install](#install) · [Getting started](#getting-started)
- [Step-by-step CLI guide](#step-by-step-cli-guide)
- [Interface guide (with pictures)](#interface-guide-with-pictures) · [Passwords, Wi-Fi and cards](#passwords-wi-fi-and-cards) · [Browser extension](#browser-extension) · [Use it from your phone](#use-it-from-your-phone) · [CLI guide](#cli-guide) · [Render integration](#render-integration)
- [Hosting connectors](#hosting-connectors) · [Send and receive secrets securely](#send-and-receive-secrets-securely) · [Organization and advanced security](#organization-and-advanced-security)
- [Touch ID (macOS)](#touch-id-macos) · [Where data lives, backup & restore](#where-data-lives-backup--restore)
- [Security](#security) · [Troubleshooting](#troubleshooting) · [Development](#development) · [License](#license)

## Why Ferrolho exists
Ferrolho was created for people who are tired of handing their data over to third-party systems and paying a subscription just to store their own passwords and environment variables. Here everything lives in an encrypted file on **your** computer, it is **free**, needs no **account** or internet, and the file is yours to take anywhere. If that sounds like you, it was made for you.

## Who it's for
- **Non-technical users:** open the UI, create a master password and use it like a password manager organized by projects. No terminal needed beyond one command to open it.
- **Engineers:** a complete, scriptable CLI (`get`, `set`, `run`, `export --json`…), injection of variables into processes without writing to disk, Render sync (diff/pull/push) and an audit log.

## Features
- 🔐 **Strong encryption:** Argon2id + XChaCha20-Poly1305. Even project and variable *names* are encrypted in the file.
- 🏠 **Local storage:** no account required. The UI listens on `127.0.0.1`. Optional online features include hosting connectors, breach checks and release checks.
- 🗂 **Projects as cards:** a home screen with one card per project, grouped by workspace; inside a project, tabs per environment/service and "Secrets & notes".
- 🕘 **Version history** for every value, with restore.
- 🔎 **Global search** with `⌘K` / `Ctrl+K`.
- ☁️ **Hosting connectors (you choose which to enable):** Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io and GitHub Actions. Import everything in one click, diff, pull and push variables.
- 🗝 **App and site passwords:** a **Passwords** tab on the home screen, apart from projects, with cards grouped by category (Email, Social networks, Internal tools, Banks, plus your own), username and site visible, one-click copy and open site. Brand icons (offline), copy password and **2FA code**, and a password health notice (weak, reused, old).
- 📶 **Wi-Fi, cards and notes next to your passwords:** **Wi-Fi** sub-tab (with a **QR code** made on your computer so guests can connect), **Cards**, and **Notes & documents** (secure notes, documents, SSH keys, licenses).
- 🧩 **Browser extension** (Chrome, Edge and Brave): fills usernames and passwords, fills/copies the 2FA code and saves new logins. It only talks to the app on your computer and offers logins based on the saved site. See [Browser extension](#browser-extension).
- 🔑 **Item types:** login, card, identity, SSH key, license and secure note, with custom fields, **tags**, **favorites**, **attachments** and **2-step codes (TOTP)**.
- 🩺 **Vault health:** weak, reused, old and expiring passwords; breach check (Have I Been Pwned) only when you ask; rotation reminders.
- 📥 **Import from other managers:** Bitwarden, 1Password, Chrome/Edge/Brave, LastPass and KeePass, straight into the Passwords tab with the category you choose.
- 🗄 **More than one vault, safely:** keep work and personal life in independent vaults, each with its **own master password and backups** (the open vault's name is always visible). To **hand a vault over to someone else** (e.g. when leaving a company), the wizard builds a **copy with a new password**, without history, audit log or tokens, and without touching your other vaults. See [Separate vaults and handing over a vault](#separate-vaults-and-handing-over-a-vault).
- 🗑 **Trash** (30 days) and **automatic backups** with verification.
- 🛡 **Advanced security:** mandatory strong master password, **key file** (second factor), **recovery key** splittable among people (Shamir), password prompt before showing values, screen-lock detection on macOS builds with cgo, configurable clipboard clearing.
- 📨 **Send and receive encrypted secrets** (to exchange with your team without pasting them into WhatsApp).
- 👆 **Sign in without typing the password (optional):** Touch ID on macOS, **Windows Hello** (fingerprint, face or PIN) on Windows and **FIDO2 security key/passkey** (YubiKey 5 and similar) in Chrome, Edge and Brave. The master password always keeps working.
- 📖 **In-app guide** (interface with pictures, and command line).
- 🧾 **Audit log** of reads and changes (never stores values).
- 🌗 Light/dark theme and **Portuguese + English** UI.
- 🖥 **Desktop app** for macOS, Windows and Linux (double-click), plus the CLI.
- 📦 **Single binary**, no runtime dependencies.

## Install

### Ready-made app (no compiling)
**Direct download:** [macOS](https://github.com/lvdamaceno/ferrolho/releases/latest/download/Ferrolho-macos.zip) · [Windows](https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-windows-amd64.zip) · [Linux](https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-linux-amd64.tar.gz) (all versions under [Releases](https://github.com/lvdamaceno/ferrolho/releases)). Or build the packages with `./scripts/package.sh <version>` (output in `dist/`):
- **macOS:** `Ferrolho-macos.zip` → drag `Ferrolho.app` to *Applications* and double-click (universal: Apple Silicon and Intel). The app is not signed yet: if macOS blocks it, go to *System Settings → Privacy & Security → Open Anyway* (see issue #1). **To avoid this warning, install from the terminal** (below).
- **Windows:** `ferrolho-windows-amd64.zip` (or `arm64`) → double-click `Ferrolho.exe`, no terminal. If SmartScreen warns: *More info → Run anyway*.
- **Linux:** `ferrolho-linux-amd64.tar.gz` (or `arm64`) → run `./install.sh` to install into `~/.local/bin` and add the menu launcher.

**From the terminal** (installs the command line; then `ferrolho ui` opens the interface in your browser):

| Channel | Command |
|---|---|
| macOS / Linux | `curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh \| sh` |
| Windows | `irm https://lvdamaceno.github.io/ferrolho/install.ps1 \| iex` |
| Homebrew | `brew tap lvdamaceno/ferrolho https://github.com/lvdamaceno/ferrolho && brew trust lvdamaceno/ferrolho && brew install ferrolho` |
| npm | `npx ferrolho ui` or `npm i -g ferrolho` |
| Go | `go install github.com/lvdamaceno/ferrolho/cmd/ferrolho@latest` |
| Scoop | `scoop bucket add ferrolho https://github.com/lvdamaceno/ferrolho && scoop install ferrolho` |
| Nix | `nix run github:lvdamaceno/ferrolho -- ui` |

Manifests live in `Formula/`, `bucket/`, `flake.nix` e `packaging/` (winget, AUR, npm, .deb/.rpm); see `packaging/README.md`.

The app opens the UI in your browser and reuses an already-running instance. Closing the browser tab does **not** quit the app: it keeps an icon in the Dock on macOS and in the system tray on Windows (click it to get the interface back). To quit: *Menu ≡ → Quit Ferrolho*, or Dock → Quit / `Cmd+Q` on a Mac (it also exits after 2 h idle). **The CLI is still there:** every package ships `ferrolho` (in `cli/` on Windows), and `ferrolho app` does what the double-click does. Touch ID is macOS-only.

### Requirements
- [Go](https://go.dev/dl/) **1.26 or newer** (build only).
- **macOS:** Command Line Tools (`xcode-select --install`) — needed for Touch ID (cgo). Without them, build with `CGO_ENABLED=0` (Touch ID unavailable).
- Linux and Windows work without Touch ID.

### Build from source
```bash
git clone https://github.com/lvdamaceno/ferrolho.git   # replace if you use a fork
cd ferrolho
go build -o ferrolho ./cmd/ferrolho
```

### Use it from anywhere
```bash
cp ferrolho /usr/local/bin/        # may need sudo; or any folder on your PATH
# or: go install ./cmd/ferrolho    # installs to ~/go/bin (add it to your PATH)
```
Then run `ferrolho help`. Examples below use `ferrolho`; use `./ferrolho` if running from the project folder.

## Getting started
```bash
ferrolho ui
```
Opens your browser at a local address (`http://127.0.0.1:<port>`). On first run you create the **master password**:

- It protects everything and **cannot be recovered** if forgotten. Use a long passphrase and store it safely.
- Aim for 12+ characters. The screen shows a strength meter.

Prefer the terminal? `ferrolho init` creates the vault and asks for the password. The vault lives at `~/.ferrolho/vault.db`.

## Interface guide (with pictures)

The same guide is inside the app, under the **Guide** button in the top bar (*Interface* tab).

### 1. First access: creating and opening the vault

The first time you open Ferrolho you create the vault. The **master password** protects everything and **cannot be recovered** if forgotten (unless you create a recovery key, see section 10). Prefer a **long phrase**: the meter shows its strength and Ferrolho **refuses weak passwords**.

<p align="center"><img src="docs/screenshots/en-setup.jpg" alt="Vault creation screen" width="820"></p>

Tick **Require a key file** for a second factor: besides the password, the vault only opens with a file that Ferrolho generates and downloads for you. Keep that file somewhere else.

Next time you see the unlock screen. Type the password (and choose the key file, if any) or use **Touch ID** on a Mac. If you have more than one vault, pick which to open in the selector. **I forgot the password** leads to key recovery.

<p align="center"><img src="docs/screenshots/en-unlock.jpg" alt="Unlock screen with key file and Touch ID" width="820"></p>

> 💡 The vault **locks itself** after 10 minutes idle, and also when the Mac screen locks or the computer sleeps.

### 2. Home: your projects as cards

Each **project** is a card showing the number of environments, variables and secrets, with a green badge when there are environments **connected to a host**. Projects that come from Render or connectors are grouped by **workspace**.

<p align="center"><img src="docs/screenshots/en-home.jpg" alt="Home screen with project cards" width="820"></p>

At the top: **New project** creates an empty project, and **Import** brings in the services of every active connector (see section 6). The always-visible top bar leads to **Connectors, Share, Audit, Generator, Guide, Settings** and **Lock**. Search filters the cards; to search inside everything use **⌘K**.

### 3. Inside a project

Click a card. The **environments** (or services) and **Secrets & notes** are **tabs**; **New environment** sits to the right of the tabs. The breadcrumb at the top (*Projects › Workspace › Project*) goes back home.

<p align="center"><img src="docs/screenshots/en-project.jpg" alt="List of an environment's variables with the details panel" width="820"></p>

Each row shows the **name**, the **hidden value** and when it changed. 👁 shows or hides the value, and the copy icon copies it (the open UI attempts to clear the clipboard after the delay set in Settings). **Filter** searches by name. **New variable** opens the editor, with a *Generate* button for a strong value; multi-line values are accepted.

The environment's **⋯** menu has: link to a host, import `.env`, export `.env` and delete. When the environment is linked to a host, **View differences**, **Update from host** and **Push to host** appear.

### 4. Details panel and history

Clicking a row opens the panel on the right: the value (show/copy), the **type**, dates and number of versions. After showing the value the **History** appears, where each old version can be viewed, copied or **restored**. ✏️ edits and the bin deletes (the item goes to the Trash for 30 days).

> 💡 Showing a sensitive value may ask for your password again, even with the vault open. It protects against someone sitting at an unlocked computer.

### 5. Secrets & notes: types, tags, 2-step codes and attachments

**Secrets & notes** holds everything that is not an environment variable. Each item has a **type**: Login, Card, Identity, SSH key, License or Secure note. Each type comes with ready-made fields (username, URL, expiry…), and you can add your own, including **hidden fields**.

<p align="center"><img src="docs/screenshots/en-secrets.jpg" alt="Secrets with types, favorites, tags, fields and 2-step code" width="820"></p>

⭐ **Favorites** stay at the top of the list. **Tags** (e.g. *finance*, *infra*) help filtering; the Filter box also searches tags and type. An orange **!** warns that the item is due for change or about to expire.

To edit all this, click **Details** in the panel:

<p align="center"><img src="docs/screenshots/en-edit.jpg" alt="Item details editor" width="820"></p>

Here you choose the **type** and **tags**, mark it as a **favorite**, edit the **fields**, paste the authenticator key in **TOTP** (the 6-digit code shows in the panel with a countdown), set **Remind to change every N days** and an **expiry** date. **Attachments** (up to 5 files of 1 MiB per item) are added in the details panel.

### 6. Hosting connectors and importing

In **Connectors** you choose which platforms Ferrolho may access: Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io and GitHub Actions. A **disabled connector never connects**. To enable one, open its card, create the token on the platform (the button takes you there) and paste it into Ferrolho; the token stays **inside the vault**, encrypted.

<p align="center"><img src="docs/screenshots/en-conn.jpg" alt="Connectors screen" width="820"></p>

With the account added you can **list services** and **import everything** (except Fly.io and GitHub Actions, which only accept sending). To link an environment to a service, use the environment's **⋯** menu. Then the cycle is always the same: **View differences** (key names only), **Update** (bring into the vault) and **Push** (send to the service; on the newer connectors it only adds and changes, on Render it replaces everything).

The **Import** button on the home screen imports from every active connector at once:

<p align="center"><img src="docs/screenshots/en-import.jpg" alt="Import from active connectors" width="820"></p>

There is also importing from **other managers** (Bitwarden, 1Password, Chrome/Edge/Brave, LastPass, KeePass) under **Menu ≡ → Import from another manager**: pick the format (or let it detect), paste or choose the file and name the project for items without a folder. Duplicates are skipped. Delete the exported file afterwards: it holds plain-text passwords.

### 7. Sending and receiving secrets safely

To exchange a secret without exposing it on WhatsApp or email, click **Share** in the top bar. The secret travels **encrypted inside a file** that only the recipient can open.

<p align="center"><img src="docs/screenshots/en-share.jpg" alt="Send and receive secrets" width="820"></p>

**To receive:** copy your **address** (`ferrolho1…`, can go over WhatsApp) and send it to the sender. When the file arrives, paste its content (or choose the file), name the project and click Receive.

**To send:** paste the recipient's address, give a name and the value, and download or copy the encrypted file. You do not even need a vault to send, and you can add a note.

### 8. Vault health and reminders

Under **Menu ≡ → Vault health** Ferrolho lists, **without showing values**, the **weak** passwords, those **reused** across items, the **old** ones (not changed for a long time) and items **expiring**. Clicking an item takes you to it.

<p align="center"><img src="docs/screenshots/en-health.jpg" alt="Vault health report" width="820"></p>

**Check for breaches** queries Have I Been Pwned. Only the first 5 characters of each password hash leave the computer, and the check runs only when you click. It tests **Login** items.

### 9. Trash and backups

Everything you delete goes to the **Trash** for 30 days. Under **Menu ≡ → Trash** you can **restore**, delete permanently or empty it.

<p align="center"><img src="docs/screenshots/en-trash.jpg" alt="Trash" width="820"></p>

**Automatic backups** are encrypted copies of the vault in `~/.ferrolho/backups` with rotation (by default every 24 h, keeping the last 10; adjustable). **Back up now** makes one immediately and **Verify** proves a backup opens with the password, changing nothing.

<p align="center"><img src="docs/screenshots/en-backups.jpg" alt="Backups" width="820"></p>

### 10. Settings, security and multiple vaults

<p align="center"><img src="docs/screenshots/en-settings.jpg" alt="Settings screen" width="820"></p>

**Appearance:** theme (auto, light, dark) and language (Portuguese/English). **Clipboard:** after how many seconds to clear what you copied (10, 30, 60 or never).

**Vaults:** switch between vaults (`.db` files in `~/.ferrolho/`) or create a new one by giving it a name.

**Security:** enable or disable the **key file** (second factor) and manage the **recovery key**: a long key (`FRK1-…`) shown **only once** for you to print and keep away from the computer. If you lose the password or key file, it reopens the vault (*I forgot the password* on the unlock screen). It can also be **split among trusted people**: out of N shares, any K recover the vault.

> 💡 Without the password, the key file and the recovery key, nobody can open the vault, not even us. Keep at least one of the alternatives safe.

### 11. Global search, generator and audit

**⌘K** (Mac) or **Ctrl+K** opens global search: projects, environments and variable names. Arrows navigate and Enter opens.

<p align="center"><img src="docs/screenshots/en-palette.jpg" alt="Global search" width="820"></p>

The **Generator** creates strong passwords (length 8 to 64, with or without symbols) and copies with one click.

<p align="center"><img src="docs/screenshots/en-generator.jpg" alt="Password generator" width="820"></p>

The **Audit** shows who did what and when: reads, changes, imports and sends. **It never records values.**

<p align="center"><img src="docs/screenshots/en-audit.jpg" alt="Audit log" width="820"></p>

## Passwords, Wi-Fi and cards

The **Passwords** tab keeps your digital life apart from projects. Everything stays encrypted in the same vault.

<p align="center"><img src="docs/screenshots/en-passwords.jpg" alt="Passwords tab with categories and brand icons" width="820"></p>

- **Accounts:** logins by category, with the brand icon (built into the app, nothing is downloaded), username, site, 2FA code and favorites. A notice at the top sums up weak, reused and old passwords and opens the full report.
- **Wi-Fi:** network name (SSID), security type and password. The QR button shows a code your phone can scan to connect; it is made on your computer and is neither saved nor sent.
- **Cards** and **Notes & documents:** card (holder, expiry, CVV), secure notes, documents, SSH keys and licenses.

<p align="center"><img src="docs/screenshots/en-wifi.jpg" alt="Saved Wi-Fi networks" width="820"></p>

**Import:** Menu ≡ → *Import from another manager*. Pick the format (or leave it on automatic), paste or upload the file and use **Senhas** as the destination so everything lands in the Passwords tab, with the category you choose.

**Hand over only a part:** Menu ≡ → *Hand over vault* lets you hand over the whole vault, **just one project**, or **just the passwords of one category**. When you pick a part, the rest of the vault, trash, audit log and connectors stay out.

<p align="center"><img src="docs/screenshots/en-handover.jpg" alt="Hand over vault" width="820"></p>

## Browser extension

The extension fills usernames and passwords on websites using the Ferrolho that is open on your computer. It works on **Chrome, Edge and Brave** and, in testing, on **Firefox**. **Safari** has no ready-made version yet. For now it is installed manually (it is not on an extension store).

**Install**
1. Download `ferrolho-extension.zip` from the [releases page](https://github.com/lvdamaceno/ferrolho/releases/latest) and unzip it.
2. Open `chrome://extensions` (or `edge://extensions`, `brave://extensions`) and turn on **Developer mode**.
3. Click **Load unpacked** and choose the unzipped folder.

**Firefox (testing):** download `ferrolho-extension-firefox.zip` and unzip it. Open `about:debugging#/runtime/this-firefox`, click **Load Temporary Add-on** and choose the `manifest.json` file. Because the package is not yet signed by Mozilla, Firefox removes the extension when it closes and you must load it again (and pair again). Requires Firefox 115 or newer.

**Pair** (once)
1. In Ferrolho, open Menu ≡ → **Browser extension** → **Generate pairing code**.
2. Click the Ferrolho icon in the browser and type the code. It lasts 2 minutes and works only once.

<p align="center"><img src="docs/screenshots/en-extension.jpg" alt="Extension pairing" width="820"></p>

**Use:** open a login page, click the icon and **Fill**. For 2-step sites, the **2FA** button fills the code (or copies it). To save a new login, type it on the site, open the extension and click **Save the login on this page**; if the same username already exists with another password, it asks before updating. The app must be open and the vault unlocked.

**How it protects you**
- It only talks to `127.0.0.1:47821` (the app); it has no internet access of its own and uses no servers.
- Pairing uses a one-time code (5 tries, 2 minutes). The app keeps only a hash of the token, bound to the extension's identity, and you can remove paired extensions from the same menu.
- A saved domain can also match its subdomains. Check the hostname before filling. The extension fills the main page over HTTPS and also supports HTTP on `localhost` and `127.0.0.1`.
- Every use shows up in the audit log (never the values).

## Use it from your phone

The vault stays on your computer; the phone only opens the interface while Ferrolho is running and the computer is on. Nothing from the vault is stored on the phone. There are two ways, both off by default.

### On the same Wi-Fi (no third-party software)

**In the app:** *Menu ≡ → Use on your phone → Turn on phone access*. The screen shows the address (with a QR to open it on the phone without typing), the certificate fingerprint and a **pairing QR**: scan it with the phone camera and the code comes pre-filled. It also lists paired devices and lets you remove them. **From the terminal:** `ferrolho ui --lan`, which prints the same data and an 8-digit code.

```bash
ferrolho ui --lan
```

Ferrolho also starts listening on the computer's private addresses (port 47822), **HTTPS only**, and prints the addresses, the certificate fingerprint and a **pairing code** in the terminal. On the phone:

1. Open the printed address (`https://NAME.local:47822/lan.html`). The browser warns the certificate is not trusted: expected, continue only to download the certificate.
2. Download `ferrolho.crt`. On **iPhone**: *Settings → Profile Downloaded → Install*, then *Settings → General → About → Certificate Trust Settings → enable* “Ferrolho (local network)”. On **Android**: *Settings → Security → Install certificate → CA certificate*. **Check** that the installed certificate's SHA-256 fingerprint equals the terminal's.
3. Scan the app's **QR** (or reload the page and type the **8-digit code**): valid 2 minutes, single use, 5 tries (Enter in the terminal makes another). Name the device.
4. Sign in with your master password. In the browser, use *Add to Home Screen* to install it as an app (PWA).

Paired devices: in the app, or `ferrolho lan devices` and `ferrolho lan revoke ID` (effective immediately). When Ferrolho quits (or you turn access off), the network listener ends.

**How this protects you**
- Before pairing, a device only reaches the pairing page and the certificate; every other route answers 403.
- The certificate is generated on your computer (key in `~/.ferrolho/lan/key.pem`, mode 0600) and is valid **only** for this computer's name and IPs (name constraints). If the name or network changes, or after 1 year, it is regenerated and the phone must trust it again.
- Once paired, a **restricted profile** applies: search, reveal with re-authentication, copy and edit. **Blocked:** export, backups, hand-over, browser extension, biometrics, recovery, connectors and security settings. Secure exchange works on the phone.
- The master password, attempt limit, idle lock and re-authentication to reveal values still apply. Cookies are `Secure` and `HttpOnly`.
- Any device on the Wi-Fi can reach the pairing screen (not the contents). Use it only on networks you control, not on public Wi-Fi.
- If the `.local` name does not open (common on Android), the QR can also use the IP address; pick it on the screen.

### Away from home (Tailscale, optional)

To reach it from outside your network without opening ports on the router. Ferrolho **does not** open ports on your network: it keeps listening on `127.0.0.1` only, and [Tailscale](https://tailscale.com) (free for personal use) bridges it over a private, encrypted network with HTTPS.

**Set up (once)**
1. Install Tailscale on the computer and on the phone and sign in with the **same account**. Turn on two-step verification at your login provider (Google, Apple…), because whoever gets into that account can reach your computer.
2. In the [Tailscale admin console](https://login.tailscale.com/admin/dns), enable **MagicDNS** and **HTTPS Certificates** and note the computer's name (`NAME.tailnet.ts.net`, also shown by `tailscale status`).
3. Start Ferrolho telling it which name to accept and, preferably, which account:
   ```bash
   FERROLHO_REMOTE_HOST=NAME.tailnet.ts.net FERROLHO_REMOTE_LOGIN=you@example.com ferrolho app
   ```
   (the app uses port 47821; with `ferrolho ui`, pass `--port 47821`).
4. Publish it on your private network: `tailscale serve --bg 47821`.
5. On the phone, open `https://NAME.tailnet.ts.net`, sign in with your master password and use **Add to Home Screen** in the browser to install it as an app (PWA). Nothing from the vault is stored on the phone.

**Turn off:** `tailscale serve reset` (and start Ferrolho without the variables).

**Security limits**
- **Never use `tailscale funnel`:** it publishes to the open internet. Ferrolho refuses Funnel requests.
- Without `FERROLHO_REMOTE_HOST` nothing changes: remote access is off and the `.ts.net` name is refused.
- From the phone you get everyday use (search, reveal with re-authentication, copy, edit). **Blocked:** export, backups, hand-over, browser extension, biometrics, recovery, connectors and security settings. Secure exchange works on the phone. Use the computer for those.
- The master password, attempt limit, idle lock and re-authentication to reveal values still apply. The session cookie is sent as `Secure`.
- A lost phone that is still signed in to Tailscale can reach the vault's login screen (not its contents). Remove it in the Tailscale console and change your password if in doubt.
- The computer's Tailscale name appears in the HTTPS certificate, which is public (certificate transparency log). No data of yours.

### How it looks on the phone

The interface adapts to the phone screen (two-line top bar, compact lists, full-screen detail, dialogs and menus that slide up from the bottom). Under the restricted access the app hides what is blocked (import, backups, connectors, etc.). With *Add to Home Screen* the icon is the Ferrolho one with a discreet phone badge. The certificate and the paired devices are kept next to the vault and stay valid when you update Ferrolho.

### What's new and updating

On the first open of each version the app shows a summary of what changed, and *Menu → Version history* lists them all (the notes come from [`CHANGELOG.en.md`](CHANGELOG.en.md)). When the version tag says a newer version exists, clicking it downloads the package for your system to the Downloads folder and checks its SHA-256 hash against the release; installing is still up to you.

## CLI guide

```
ferrolho [--vault PATH] <command> [arguments]
```
`TARGET` means `project/environment` (e.g. `myapp/production`); with only a project, the `default` environment is used. The password is requested in the terminal (or Touch ID, if enabled).

| Command | What it does |
|---|---|
| `init` | Create the vault (asks for the master password) |
| `ui [--port N] [--no-open] [--idle 10m]` | Open the web UI (localhost only) |
| `set TARGET KEY [VALUE]` | Store a variable. Without `VALUE`: hidden prompt. `-` reads stdin |
| `get TARGET KEY` | Print the value |
| `ls [TARGET\|PROJECT] [--show] [--json]` | List projects, environments or variables (values hidden unless `--show`) |
| `rm TARGET KEY` | Remove a variable |
| `rmenv TARGET` | Remove an environment (or the whole project if only `PROJECT`); asks to confirm |
| `run TARGET -- cmd args…` | Run a command with the variables in the process environment (nothing written to disk) |
| `import TARGET file.env` | Import a `.env` file |
| `export TARGET [--json]` | Write the `.env` (or JSON) to stdout |
| `secret set\|get\|ls\|rm PROJECT [NAME] [VALUE]` | Free-form secrets per project |
| `gen [LENGTH] [--no-symbols]` | Generate a strong password |
| `passwd` | Change the master password |
| `backup FILE` | Copy the vault (already encrypted) |
| `share address` | Show your receiving address |
| `send --to ADDRESS [--name N] [--note T] [--out FILE]` | Create a file only the address owner can open (no vault needed) |
| `receive FILE PROJECT [--env ENV] [--name N]` | Open a received file and store it in the vault |
| `audit` | Show the action history |
| `touchid on\|off\|status` | Touch ID (macOS) |
| `render …` | Render integration (below) |
| `version` / `help` | Version / help |

### Examples
```bash
ferrolho set myapp/production DATABASE_URL            # hidden prompt for the value
ferrolho get myapp/production DATABASE_URL
ferrolho ls myapp/production --show

ferrolho import myapp/production .env
ferrolho run myapp/production -- npm start

ferrolho export myapp/production --json | jq 'keys'
echo "$TOKEN" | ferrolho set myapp/production API_TOKEN -

ferrolho secret set myapp deploy-key - < ~/.ssh/id_ed25519
ferrolho gen 32 --no-symbols
```

> 💡 Avoid passing sensitive values as arguments (`ferrolho set TARGET KEY value`): they end up in your shell history. Omit the value (hidden prompt) or use `-` with stdin.

## Step-by-step CLI guide

This guide explains the command line from scratch, with examples. It is also inside the app, under the **Guide** button in the top bar (*Command line* tab).

### 1. Before you start

Ferrolho has two ways to use the **same vault**: the interface (`ferrolho ui` or the app) and the command line (CLI). Whatever you save in one shows up in the other.

**Opening a terminal:** on a Mac, the *Terminal* app; on Windows, *PowerShell*; on Linux, your distribution's terminal. You type the commands below there and press Enter. If `ferrolho` is not found, run it from the folder where it lives (`./ferrolho` on Mac/Linux, `.\ferrolho.exe` on Windows) or see *Use it from anywhere* under installation.

**A command always looks like:** `ferrolho COMMAND ARGUMENTS`. Many commands take a **TARGET**, which is `project/environment` (e.g. `myapp/production`). If you give only the project, the environment is `default`.

**Master password:** asked in the terminal for commands that unlock the vault (or Touch ID, if enabled). What you type does not appear on screen, which is normal. For safety there is no environment variable holding the password.

**A different vault:** put `--vault PATH` before the command, or set `FERROLHO_VAULT`. The default vault is `~/.ferrolho/vault.db`.

```bash
ferrolho --vault ~/work.db ls
```

### 2. First steps in 2 minutes

1. Create the vault (first time only). It asks for and confirms the master password:

```bash
ferrolho init
```

2. Store your first variable. With no value in the command, Ferrolho asks for it without echoing:

```bash
ferrolho set myapp/production DATABASE_URL
```

3. Read it back and list things:

```bash
ferrolho get myapp/production DATABASE_URL
ferrolho ls                      # projects
ferrolho ls myapp                # environments of the project
ferrolho ls myapp/production     # variables (values hidden)
```

4. Prefer the interface? `ferrolho ui` opens it in the browser (or use the double-click app).

### 3. Everyday variables

| Command | What it does |
|---|---|
| `set TARGET KEY [VALUE]` | Create or update. Without VALUE it asks hidden; `-` reads from standard input |
| `get TARGET KEY` | Print the value |
| `ls [TARGET\|PROJECT]` | List projects, environments or variables. `--show` reveals values; `--json` is for scripts |
| `rm TARGET KEY` | Remove a variable (goes to the trash) |
| `rmenv TARGET` | Remove an environment, or the whole project if only PROJECT; asks to confirm |

```bash
ferrolho set shop/staging API_KEY            # asks for the value, hidden
ferrolho ls shop/staging --show              # check the values
ferrolho rm shop/staging API_KEY
```

> 💡 Avoid typing the value in the command (`ferrolho set TARGET KEY secret`): it is kept in your terminal history. Omit the value or use `-` with standard input.

### 4. Using the variables in your programs

**`run`** starts a program already carrying the environment's variables, **without writing any `.env` file to disk**. It is the safest way to use them:

```bash
ferrolho run myapp/production -- npm start
ferrolho run myapp/production -- python manage.py migrate
```

Everything after `--` is the command to run. If you already have a `.env`, import it once and then delete the file:

```bash
ferrolho import myapp/production .env
ferrolho export myapp/production > .env        # writes .env (careful: plain text)
ferrolho export myapp/production --json        # JSON, good for scripts
```

In scripts, standard input avoids exposing the value:

```bash
echo "$TOKEN" | ferrolho set myapp/production API_TOKEN -
ferrolho export myapp/production --json | jq 'keys'
```

> 💡 Commands need the master password, so fully unattended scripts (nobody typing) are intentionally unsupported: that is what keeps the vault safe.

### 5. Free-form secrets: tokens, keys and notes

For things that are not "environment variables" (SSH keys, certificates, tokens, multi-line notes) use `secret`, which is per **project**:

```bash
ferrolho secret set myapp deploy-key - < ~/.ssh/id_ed25519   # read from a file
ferrolho secret get myapp deploy-key
ferrolho secret ls myapp
ferrolho secret rm myapp deploy-key
```

For items with fields (login, card…), attachments and 2-step codes use the interface. On the CLI, the 2-step code comes from `ferrolho totp PROJECT NAME`.

### 6. Generating passwords and changing the master password

```bash
ferrolho gen                 # strong 24-character password
ferrolho gen 32 --no-symbols   # 32 characters, letters and digits only
ferrolho passwd                # change the master password
```

The new master password must be strong (Ferrolho refuses weak ones).

### 7. Render and hosting connectors

Store the platform token once; it lives **inside the vault**, encrypted:

```bash
ferrolho render key "My Workspace"       # paste the Render API key
ferrolho render import-all                 # bring in every service (does not change Render)
ferrolho render import-all --on-conflict update   # variable already exists with another value: keep (default) | update; in a terminal, it asks
```

```bash
ferrolho connector list                  # Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io, GitHub Actions
ferrolho connector token vercel "My account"
ferrolho connector services vercel
ferrolho connector link myapp/production vercel my-site
```

Once an environment is linked to a service the cycle is always the same: **compare**, **pull** or **push**:

```bash
ferrolho render diff myapp/production     # key names only, never values
ferrolho render pull myapp/production     # Render → vault
ferrolho render push myapp/production     # vault → Render (REPLACES the service's variables)
ferrolho connector push myapp/production  # only adds and changes, never deletes
```

> 💡 Always run `diff` before `push`. On Render `push` replaces everything there; other connectors only add and change.

### 8. Sending and receiving secrets safely

To ask for or send a secret without exposing it on WhatsApp or email, it travels **encrypted inside a file** that only the recipient can open:

**The recipient** shows their own address and sends it (the address is public and can go over WhatsApp):

```bash
ferrolho share address        # prints something like ferrolho1abc…
```

**The sender** creates the file for that address (no vault needed) and sends the file:

```bash
ferrolho send --to ferrolho1abc… --name BANK_PASSWORD --note "for Ana" --out secret.ferrolho
```

**The recipient** opens the file and stores it in the vault:

```bash
ferrolho receive secret.ferrolho myapp --name BANK_PASSWORD
```

### 9. Extra security

| Command | What it does |
|---|---|
| `keyfile new FILE \| enable FILE \| disable` | Key file: a second factor besides the password. Afterwards use `--keyfile FILE` (or `FERROLHO_KEYFILE`) on commands |
| `recovery create \| remove` | Recovery key to print and keep away from the computer |
| `recovery split N K` | Split the key (prompted, no echo) into N shares; any K recover the vault |
| `recover \| recovery-combine` | Regain access (with the key or K shares) and set a new password |
| `touchid on\|off\|status` | Unlock with Touch ID (macOS) |
| `trash list\|restore ID\|purge ID\|empty` | Trash: deleted items stay 30 days |
| `health` | Weak, reused, old and expiring passwords (values never shown) |
| `audit` | Action history (never records values) |

> 💡 Keep the recovery key away from the computer. Without the password, the key file and the recovery key, nobody can open the vault, not even us.

### 10. Backups and importing from other managers

```bash
ferrolho backup ~/Dropbox/vault.bak          # copy (already encrypted) wherever you like
ferrolho backup now                         # backup into ~/.ferrolho/backups
ferrolho backup list
ferrolho backup verify ~/Dropbox/vault.bak  # proves it opens with the password
```

```bash
ferrolho import-from bitwarden.json --project Imported
ferrolho import-from --format csv passwords.csv
ferrolho import-from passwords.csv --dry-run                  # only shows new, identical and conflicting items
ferrolho import-from passwords.csv --on-duplicate update      # keep (keeps both) | skip | update
# without --on-duplicate, in a terminal, Ferrolho asks for each different password: update, keep both or skip (the old password goes to the history)
```

> 💡 After importing, delete the exported file: it holds the passwords in plain text.

### 11. Common problems

| Command | What it does |
|---|---|
| `command not found: ferrolho` | The program is not on your PATH. Run it from its folder (`./ferrolho`) or copy it to a PATH folder |
| `wrong password` | Type slowly (nothing shows on screen). Many attempts in a row trigger a wait |
| `asks for a key file` | The vault requires the second factor: `ferrolho --keyfile FILE command` |
| `vault not found` | Run `ferrolho init`, or point to the right vault with `--vault` |
| `I deleted by mistake` | `ferrolho trash list` then `ferrolho trash restore ID` (30 days) |

To see every command at any time: `ferrolho help`.

## Render integration

Ferrolho reads and writes your services' **environment variables** through Render's official API. *Secret files* are not supported yet.

### 1. Create an API key on Render
On Render: **Account Settings → API Keys → Create API key**.
- Pick the **workspace** (each key is scoped to **one** workspace; if you use several, create **one key per workspace**).
- Grant these permissions:
  - **Services → Read**
  - **Environment variables and secret files → Read & write** (read for `diff`/`pull`; write for `push`)
  - **Projects and environments → Read** (to group like the Render dashboard)
  - or simply **All**.

> Older keys (created before per-workspace keys) can see all your workspaces.

### 2. Add the key to Ferrolho
- **Web:** sidebar → **Render** → *Add a key* (a label such as the workspace name + the key).
- **CLI:** `ferrolho render key "My Workspace"` (paste the key; it is not echoed). Reusing the **same label** replaces the previous key.

The key is stored **inside the encrypted vault**, never in plain text.

### 3. Import everything
- **Web:** the ⬇ icon next to "Projects" (or **Render → Import all**).
- **CLI:** `ferrolho render import-all`

The layout mirrors Render: **workspace** (folder) → **project** → **service** (environment). Services outside any project go under "Sem projeto" ("No project"). If a Render project has several environments (production/staging), the service name gets an environment prefix (`production - api`). Importing again **updates** values and **moves** existing items to the right place without duplicating. **Nothing is changed on Render.**

### 4. Sync one environment
```bash
ferrolho render services                      # list visible services (by workspace)
ferrolho render link myapp/production "My Workspace/api"   # link an environment to a service
ferrolho render diff myapp/production         # compare (variable names only)
ferrolho render pull myapp/production         # Render → vault
ferrolho render push myapp/production         # vault → Render
```
In the UI these are the **View differences**, **Update from Render** and **Push to Render** buttons.

> ⚠️ **`push` REPLACES all variables of the service** on Render with the vault's. Variables that exist only on Render will be **removed**. That's why Ferrolho always shows the target and the diff and asks for confirmation (`--yes` skips the prompt on the CLI). Run `diff` first.

More: `ferrolho render keys` (list labels) and `ferrolho render key-rm LABEL`.

## Hosting connectors
Besides Render, Ferrolho connects to other platforms. **You choose which ones to enable**: a disabled connector never makes a network connection. Open **Connectors** in the sidebar (or run `ferrolho connector list`).

| Connector | Import (read) | Push | Notes |
|---|---|---|---|
| Render | ✔ | ✔ (replaces all, with diff) | workspaces and projects |
| Vercel | ✔ | ✔ | production and preview; *sensitive* variables cannot be read |
| Netlify | ✔ | ✔ | per site; secret ones cannot be read |
| Heroku | ✔ | ✔ | config vars |
| Railway | ✔ | ✔ | per project, environment and service |
| DigitalOcean App Platform | ✔ | ✔ | app and components; SECRET cannot be read; pushing triggers a deploy |
| Cloudflare Pages | ✔ | ✔ | production and preview (not Workers) |
| Fly.io | ✘ | ✔ | Fly never returns secrets |
| GitHub Actions | ✘ | ✔ | secrets are sent already encrypted (libsodium) |

**UI:** Connectors → *Configure* → open the link to create the token, paste it (with a label, e.g. "Company") → **Import all**. Each account/team can have its own token. To sync an existing environment: menu **⋯ → Link to service**, then **View differences / Update / Push**.

**CLI:**
```bash
ferrolho connector token vercel Company      # stores the token (hidden) and enables the connector
ferrolho connector services vercel
ferrolho connector import-all vercel
ferrolho connector import-all vercel --on-conflict update   # keep (default) | update; in a terminal, it asks
ferrolho connector link myapp/production vercel "Company/site"
ferrolho connector diff myapp/production
ferrolho connector push myapp/production
ferrolho connector disable vercel
```
> When pushing, connectors **only add and update** variables: nothing is deleted on the platform (unlike Render, which replaces everything). Tokens live inside the encrypted vault. Create tokens with the **least scope possible** and an expiry date.

## Send and receive secrets securely
To exchange a password or key with someone **without leaving it exposed on WhatsApp**, Ferrolho uses public-key encryption (like an open padlock):

1. **The receiver** (you) gets the **receiving address**: in the UI, the share icon (⬆) in the sidebar → *My address*; on the CLI, `ferrolho share address`. It looks like `ferrolho1yus4bj…`. You can send it over any channel: it can only **lock**, never unlock. The secret key stays inside your vault.
2. **The sender** creates the encrypted file:
   - UI: *Send a secret* → paste the address, type the secret → **Encrypt** → copy the text or download the `.ferrolho` file;
   - CLI (no vault needed): `ferrolho send --to ferrolho1… --name "db key" --out secret.ferrolho` (the secret is typed hidden, or piped in).
3. The file (or text) goes over WhatsApp. Anyone intercepting it cannot read it.
4. **You** open it: UI → *Receive a secret* (paste the text or choose the file, set the project); CLI: `ferrolho receive secret.ferrolho MyProject` (use `--env production` to store it as a variable).

**Verify the recipient:** each address has a short *fingerprint* (e.g. `RG6C-2WB5`). Confirm by voice or another channel that the address really belongs to the person, so nobody swaps it on the way. Only the address owner can open the file; any modification is detected. Technical: X25519 + HKDF-SHA256 + XChaCha20-Poly1305, with an ephemeral key per message.

Anyone with your public address can create a valid message for you. Verify the sender separately and check the destination name before importing. A matching name can update an existing secret.

The [browser sharing page](https://lvdamaceno.github.io/ferrolho/share.html) loads from GitHub Pages and encrypts and decrypts locally. If you generate an identity there, its downloadable private key is a plain-text file. Anyone with that key can open messages saved for that address.

## Touch ID (macOS)
```bash
ferrolho touchid on       # confirm the master password once; it is stored in the Keychain
ferrolho touchid status
ferrolho touchid off      # remove it from the Keychain
```
Once enabled, the CLI and the web UI unlock with **Touch ID** (or your Mac login password); the master password always keeps working.

**Trade-off:** more convenient, less secure than typing the password — anyone using your unlocked Mac who passes biometrics can open the vault. If the vault *file* leaks on its own, it is still protected by the master password.

Ferrolho isn't signed by Apple, so **after rebuilding**, macOS may ask for your login password and an "Allow" when accessing the Keychain. Click **Always Allow**.

Signing with a local self-signed certificate does **not** avoid this prompt: the Keychain records each build by its binary hash, and only an Apple Developer ID signature (which carries a Team ID) would fix it.

## Where data lives, backup & restore
- **Vault file:** `~/.ferrolho/vault.db` (mode `0600`). Change it with `--vault PATH` or the `FERROLHO_VAULT` variable. You can keep **several vaults** in different files.
- **Backup:** `ferrolho backup ~/ferrolho-backup.db`, or just copy the file — it is already encrypted. Keep copies in more than one place.
- **Restore:** copy the file back to the vault path. You'll need that vault's master password.
- **Change master password:** `ferrolho passwd`.
- **Forgot the password?** There is no recovery. Without the password the data is unrecoverable (that is how the vault protects you).
- **Never commit `vault.db` or backups to repositories** — the project's `.gitignore` already ignores them.

## Separate vaults and handing over a vault
Want to keep work and personal things apart? Use **two vaults**: each is its own `.db` file with its **own master password**, and the vault name is shown in the top bar so you always know which one is open.

1. **Create the personal vault:** *Settings → Vaults*, type a name (e.g. `personal`) and *Create vault*. Use a master password **different** from the work vault's.
2. **Import:** the import window shows the **destination** vault (*Destination: vault "name"*). Switch vaults first, in *Settings → Vaults*, if it is another one.
3. **Backups:** each vault has its own backups in `~/.ferrolho/backups/` (`vault-…` for `vault.db`, `personal-…` for `personal.db`).

### Handing a vault over to someone else (e.g. when leaving a company)
Use **Menu ≡ → Hand over vault**. Instead of giving away your original file, Ferrolho builds a **new copy** protected by a **new password** you choose for the recipient. Your vault, your password and your other vaults are not changed.

1. Open the vault to hand over (its name is in the top bar).
2. **Menu ≡ → Hand over vault.**
3. Choose what is **left out** of the copy: version history, audit log, trash and, if you want, hosting tokens (Render, Vercel, etc.). The copy **never** includes your key for receiving secrets, the key file or the recovery key.
4. Set the **new password** (at least 12 characters) and click *Generate handover copy*. A `<vault>-entrega.db` file is downloaded.
5. Hand over **only that file**, never the `~/.ferrolho` folder (your other vaults and backups live there).
6. Send the **password through a different channel** (e.g. the file by email, the password by message).
7. Afterwards, **rotate the API keys and passwords** you do not want the person to keep using: they remain valid inside the copy.

Copying the file and changing the password with `ferrolho passwd` also works, but it carries over the history, the audit log, the tokens and your key for receiving secrets: prefer the wizard.

## Organization and advanced security
- **Item types:** when creating a secret pick *Login, Card, Identity, SSH key, License or Secure note*. Each type comes with ready-made fields (username, URL, expiry…), and you can add your own (hidden or not). **Details** opens the editor for type, tags, fields, TOTP, deadlines and attachments.
- **Workspaces:** group projects (e.g. company, personal). When creating a project pick or create a workspace; the **⋯** menu of each workspace lets you **rename** (merging with one of the same name), **dissolve** (projects stay under *No workspace*) or **delete** it with its projects (they go to the trash for 30 days). On any project, *Move to another workspace*. Each group can be collapsed and expanded.
- **Favorites and tags:** ⭐ marks favorites (listed first); tags help filtering (the filter also searches tags and type).
- **2-step codes (TOTP):** paste the authenticator key (or the `otpauth://` link) in the item; the 6-digit code shows with a countdown. CLI: `ferrolho totp PROJECT NAME`.
- **Attachments:** up to 5 files of 1 MiB per item (certificates, keys…), stored encrypted in the vault.
- **Trash:** anything you delete stays 30 days in *Menu ≡ → Trash* and can be restored (`ferrolho trash list|restore|purge|empty`).
- **Vault health:** *Menu ≡ → Vault health* (or `ferrolho health`) lists weak, reused and old passwords and expiring items, never showing values. **Rotation reminders:** set "change every N days" and/or an expiry date on the item. Optional: *Check for breaches* queries Have I Been Pwned sending only 5 hash characters (runs only when you click).
- **Import from other managers:** Bitwarden (JSON or CSV), 1Password, Chrome/Edge/Brave, LastPass and KeePass (CSV): `ferrolho import-from FILE` or *Menu ≡ → Import*. Duplicates are skipped. **Delete the exported file afterwards: it holds plain-text passwords.**
- **Multiple vaults:** *Settings → Vaults* switches between `.db` files in `~/.ferrolho/` and creates new ones.
- **Key file (second factor):** besides the password, the vault only opens with a file. Enable it in *Settings → Security* (or when creating the vault); CLI: `ferrolho keyfile new FILE`, `ferrolho keyfile enable FILE`, and pass `--keyfile FILE` (or `FERROLHO_KEYFILE`) to commands. Keep separate copies.
- **Recovery key:** a long key (`FRK1-…`) to print and keep away from the computer; if you lose the password or key file it reopens the vault (*I forgot the password* on the unlock screen, or `ferrolho recover`). It can be **split among trusted people** (`ferrolho recovery split 5 3`: 5 shares, any 3 recover; `ferrolho recovery-combine`). Without the password, key file and recovery key, the data cannot be recovered. The CLI asks for the key and shares without echo, so they stay out of your shell history.
- **Automatic backups:** encrypted copies in `~/.ferrolho/backups/` (every 24 h, keeping the last 10; adjustable). *Verify* proves a backup opens with the password. CLI: `ferrolho backup now|list|verify FILE`.
- **Clipboard:** choose in *Settings* after how many seconds to clear it (10/30/60/never).

## Security
Summary (details and limits in [SECURITY.md](SECURITY.md)):
- Master password → **Argon2id** (3 passes, 256 MiB, 4 threads, 32-byte salt) → key that wraps a random 256-bit data key → **XChaCha20-Poly1305** encrypts all content. Tampering is detected.
- Local server only on `127.0.0.1`, with CSRF, *DNS rebinding* and XSS protection (strict CSP, no external resources); `HttpOnly` + `SameSite=Strict` session cookie; idle lock; growing delay after wrong passwords.
- **Strong master password required:** at least 12 characters; repeated, sequential and common passwords are rejected. A long passphrase is best.
- **Locks itself** when the Mac screen locks, the Mac sleeps, or after 10 idle minutes.
- **Re-confirmation before viewing values:** even with the vault open, showing, copying or exporting values asks for the master password (or Touch ID) again after 5 minutes (`ferrolho ui --reauth 2m`; `0` disables).
- Hosting connectors authenticate to the selected provider and a push sends the selected environment’s values. A breach check sends Have I Been Pwned the first five hexadecimal characters of each queried password’s SHA-1 hash. Clicking the version tag contacts GitHub to check for a release.
- **Limits:** it doesn't protect against an already-compromised computer (malware with access to your session while the vault is open) nor against a weak master password.

Found a vulnerability? See how to report it in [SECURITY.md](SECURITY.md).

## Troubleshooting
| Symptom | What to do |
|---|---|
| macOS asks for the Keychain password after Touch ID | Normal after rebuilding the (unsigned) binary. Enter your login password and click **Always Allow**. |
| `não foi possível ler a senha (rode em um terminal interativo)` | The CLI needs a terminal to ask for the password (or Touch ID enabled). |
| Render returns `403 … projects.read` | The key lacks **Projects and environments → Read**. Edit the key on Render (gear icon) or create another, update it in Ferrolho and import again. |
| Render returns `401` | Wrong/blank-padded key, or revoked. |
| "No services found" | The key lacks **Services → Read** or belongs to another workspace. |
| UI shows "Vault locked" | It locked after inactivity (10 min). Unlock again. |
| Port in use | Use `ferrolho ui --port 0` (random) or another port. |
| Two `ferrolho ui` open | Avoid it: each keeps a copy of the vault in memory and the last writer wins. |

## Versions

The version number lives in the `VERSION` file and follows [semantic versioning](https://semver.org/). History is in [CHANGELOG.md](CHANGELOG.md).

## Development
```bash
go test ./...
go vet ./...
go build -o ferrolho ./cmd/ferrolho
./ferrolho ui --static-dir internal/web/static   # edit HTML/CSS/JS and just refresh the page
```
Layout:
```
cmd/ferrolho/          CLI (entry point)
internal/vault/        encryption, file format, data model
internal/web/          local server + UI (static/: dependency-free HTML, CSS, JS)
internal/render/       Render API client
internal/renderimport/ organizing/importing Render services
internal/touchid/      Touch ID + Keychain (macOS; stub elsewhere)
assets/                project icon
scripts/package.sh     builds macOS/Windows/Linux packages into dist/
docs/                  website (GitHub Pages): hand-written index.html; guide.html generated by scripts/build_site.py
docs/stats.json        public GitHub numbers (downloads, releases); refresh with scripts/update_stats.py
docs/depoimentos.json  website testimonials (with permission); empty = section hidden
```
The UI is plain JavaScript with no build step or CDN (the server's security policy forbids inline scripts/styles and external resources). Contributions are welcome: open an issue describing the idea before a large PR.

## License
[Apache-2.0](LICENSE).
