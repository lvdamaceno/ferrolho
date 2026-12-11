# Changelog (English)

English translation of `CHANGELOG.md`, which is the source text. The app shows these notes when its language is English
(release summary on first open and Version history). Keep the **same versions, dates and number of items** as `CHANGELOG.md`;
a test and `scripts/package.sh` enforce it. What is not released yet stays under a "Next version" section at the top (the app ignores it); rename it to `## X.Y.Z (date)` on release.

## Next version
- **Use on your phone**: the screen also shows a QR of the access address (to open the page on the phone without typing) and the text makes clear nothing is installed on the phone.
- **One-click update**: when a newer version exists, clicking the version tag downloads the package for your system to the Downloads folder, checks its SHA-256 against the release's `SHA256SUMS.txt` (discarded if it does not match) and shows the file. You install it; the app does not replace itself.

## 0.6.0 (2026-12-11)
- **Use on your phone** (optional, off by default): *Menu → Use on your phone* turns on access over your home Wi-Fi, HTTPS only with its own certificate, and pairs the phone with a **QR code**; no third-party software. Also available with `ferrolho ui --lan`. Restricted profile (no export, backup, extension or security settings). Optional: access through Tailscale. **Not tested on a real phone yet.**
- **Installable as an app (PWA)** on the phone: manifest and icons.
- **Import**: recognizes the same account (site + user) even under another name, asks what to do when the password differs (update, keep both or skip; the old one goes to the history) and has `--dry-run`. Render and connectors no longer overwrite variables silently.
- **Security**: cost limit for Argon2id when opening vaults and backups; recovery key and shares typed without echo; size limit for the secure-exchange file in the CLI and the API.
- **Extension** with a Firefox package (temporary install, in testing); manifest version aligned with the app's.
- **What's new and version history**: the first open of each version shows its summary, and the menu has the full history.

## 0.5.0 (2026-12-10)
- **Unlock without typing the password**: **Windows Hello** (fingerprint, face or PIN) on Windows and **security key/passkey FIDO2** (WebAuthn + PRF) in Chrome, Edge and Brave. Turn it on in Settings → Security; the master password keeps working and changing it turns the shortcuts off.
- Windows Hello is new and has not been tested on real Windows PCs yet.

## 0.4.0 (2026-12-10)
- **Browser extension** (Chrome, Edge, Brave; manual install): fills username and password, copies/fills the 2FA code and saves new logins or updates passwords. Pairing with a one-time code; the password only leaves if the site address matches the saved one.
- **Passwords**: sub-tabs Accounts, Wi-Fi, Cards and Notes and documents; Wi-Fi QR Code generated locally; button to copy the 2FA code on cards; password health warning (weak, reused, old).
- **Import** from Chrome/Edge/Brave, Bitwarden, 1Password, LastPass and KeePass straight into the Passwords tab, choosing the category.
- **Partial hand-over**: hand over just one project or just the passwords of one category, without the rest of the vault.
- The development version now shows as `dev` (it used to show 0.1.0).

## 0.3.12 (2026-12-10)
- Passwords tab with categories and offline brand icons; trash fixed.

## 0.3.11 (2026-12-10)
- Workspaces: rename, undo, delete and move project; connector label.

## 0.3.10 (2026-12-10)
- Workspace when creating a project, collapse/expand, hamburger menu on the landing page (phone).

## 0.3.9 (2026-12-10)
- Windows tray icon; Lucide icons on the landing page; Password generator.

## 0.3.8 (2026-12-10)
- Mac app with a real run loop (fixes "not responding"); Dock icon with Quit.

## 0.3.7 (2026-12-10)
- Per-vault backups; vault hand-over; corner menu; vault name in the bar.
