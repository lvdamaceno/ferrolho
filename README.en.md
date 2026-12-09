<p align="center"><img src="assets/icon-512.png" width="120" alt="Ferrolho"></p>

# Ferrolho

**A local, encrypted, open-source vault for environment variables, keys and secrets.**
Everything stays **on your machine** (nothing goes to the cloud), with a **browser UI** and a **command line**, in a single dependency-free program. Built to manage the environment variables of many [Render](https://render.com) services without spreadsheets, scattered `.env` files or passwords in chat — but it works as a vault for any project.

> 🇧🇷 Versão em português: [README.md](README.md)

---

## Contents
- [Who it's for](#who-its-for) · [Features](#features) · [Install](#install) · [Getting started](#getting-started)
- [Web UI guide](#web-ui-guide) · [CLI guide](#cli-guide) · [Render integration](#render-integration)
- [Touch ID (macOS)](#touch-id-macos) · [Where data lives, backup & restore](#where-data-lives-backup--restore)
- [Security](#security) · [Troubleshooting](#troubleshooting) · [Development](#development) · [License](#license)

## Who it's for
- **Non-technical users:** open the UI, create a master password and use it like a password manager organized by projects. No terminal needed beyond one command to open it.
- **Engineers:** a complete, scriptable CLI (`get`, `set`, `run`, `export --json`…), injection of variables into processes without writing to disk, Render sync (diff/pull/push) and an audit log.

## Features
- 🔐 **Strong encryption:** Argon2id + XChaCha20-Poly1305. Even project and variable *names* are encrypted in the file.
- 🏠 **100% local:** no account, no server, no telemetry. The UI only listens on `127.0.0.1`.
- 🗂 **Tree organization:** Workspace → Project → Environment (or service) → variables; plus per-project "Secrets & notes" (tokens, SSH/PEM keys, multi-line notes).
- 🕘 **Version history** for every value, with restore.
- 🔎 **Global search** with `⌘K` / `Ctrl+K`.
- ☁️ **Render integration:** import all services at once (grouped like the Render dashboard), diff, pull and push variables, with multiple keys (one per workspace).
- 👆 Optional **Touch ID** on macOS.
- 🧾 **Audit log** of reads and changes (never stores values).
- 🌗 Light/dark theme and **Portuguese + English** UI.
- 📦 **Single binary**, no runtime dependencies.

## Install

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

## Web UI guide

### Sidebar
- **Tree:** **workspace** folders (when coming from Render) containing **projects**, which contain **environments/services**. Each project also has **Secrets & notes**. Numbers on the right are counts; the green dot marks environments linked to a Render service.
- **Search:** filters the tree. To search *everything* (including variable names) use **⌘K** (Mac) or **Ctrl+K**.
- **New project (+)** and **Import from Render (⬇)** are next to the "Projects" title. Hover a project to see the **+** for a new environment.
- **Footer:** Render, Audit log, Password generator, Theme, Language and Lock.

### Variables of an environment
- The table shows the **name**, **value (hidden)**, **last updated** and quick actions (👁 show/hide, copy).
- **Copy** clears the clipboard automatically after 30 seconds.
- Use the **Filter** box to find variables by name.
- **New variable** opens an editor (*Generate* creates a strong random value). Multi-line values are supported.
- The **⋯** menu has: Link to Render service, **Import .env**, **Export .env** and Delete environment.

### Details panel
Click a variable to open the right-hand panel: value (show/copy), dates, version count and **History**, where each older version can be viewed, copied or **restored**. History appears only after you reveal the value.

### Secrets & notes
Inside each project, store anything that isn't an environment variable: tokens, SSH keys, PEM certificates, dashboard passwords, notes. Works like variables (show, copy, history).

### Other
- **Password generator:** length 8–64, with or without symbols.
- **Audit log:** who/when read, changed, imported or pushed (never the values).
- **Lock vault:** wipes the key from memory. It also locks itself after **10 minutes** idle.
- **Theme & language:** the theme button cycles auto/light/dark; the language button switches Portuguese/English.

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

## Touch ID (macOS)
```bash
ferrolho touchid on       # confirm the master password once; it is stored in the Keychain
ferrolho touchid status
ferrolho touchid off      # remove it from the Keychain
```
Once enabled, the CLI and the web UI unlock with **Touch ID** (or your Mac login password); the master password always keeps working.

**Trade-off:** more convenient, less secure than typing the password — anyone using your unlocked Mac who passes biometrics can open the vault. If the vault *file* leaks on its own, it is still protected by the master password.

Ferrolho isn't signed by Apple, so **after rebuilding**, macOS may ask for your login password and an "Allow" when accessing the Keychain. Click **Always Allow**.

## Where data lives, backup & restore
- **Vault file:** `~/.ferrolho/vault.db` (mode `0600`). Change it with `--vault PATH` or the `FERROLHO_VAULT` variable. You can keep **several vaults** in different files.
- **Backup:** `ferrolho backup ~/ferrolho-backup.db`, or just copy the file — it is already encrypted. Keep copies in more than one place.
- **Restore:** copy the file back to the vault path. You'll need that vault's master password.
- **Change master password:** `ferrolho passwd`.
- **Forgot the password?** There is no recovery. Without the password the data is unrecoverable (that is how the vault protects you).
- **Never commit `vault.db` or backups to repositories** — the project's `.gitignore` already ignores them.

## Security
Summary (details and limits in [SECURITY.md](SECURITY.md)):
- Master password → **Argon2id** (3 passes, 256 MiB, 4 threads, 32-byte salt) → key that wraps a random 256-bit data key → **XChaCha20-Poly1305** encrypts all content. Tampering is detected.
- Local server only on `127.0.0.1`, with CSRF, *DNS rebinding* and XSS protection (strict CSP, no external resources); `HttpOnly` + `SameSite=Strict` session cookie; idle lock; growing delay after wrong passwords.
- **Strong master password required:** at least 12 characters; repeated, sequential and common passwords are rejected. A long passphrase is best.
- **Locks itself** when the Mac screen locks, the Mac sleeps, or after 10 idle minutes.
- **Re-confirmation before viewing values:** even with the vault open, showing, copying or exporting values asks for the master password (or Touch ID) again after 5 minutes (`ferrolho ui --reauth 2m`; `0` disables).
- No telemetry. The only external connection is Render's API, and only if you configure a key.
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
```
The UI is plain JavaScript with no build step or CDN (the server's security policy forbids inline scripts/styles and external resources). Contributions are welcome: open an issue describing the idea before a large PR.

## License
[Apache-2.0](LICENSE).
