# Changelog (English)

English translation of `CHANGELOG.md`, which is the source text. The app shows these notes when its language is English
(release summary on first open and Version history). Keep the **same versions, dates and number of items** as `CHANGELOG.md`;
a test and `scripts/package.sh` enforce it. What is not released yet stays under a "Next version" section at the top (the app ignores it); rename it to `## X.Y.Z (date)` on release.

## Next version
- **Guide**: new **Technical analysis** tab (pt/en) with the system's architecture and security analysis, and the articles as PDF in the repository's `papers/` folder.
- **Guide**: larger, more comfortable text (16 px in the online guide and a bigger font in the in-app guide); in the technical analysis the text is justified and tables and figures use the same width as the text.

## 0.8.1 (2026-12-11)
- **Phone**: if the automatic rebind after a network change fails, the app retries opening the port for ~2 s and, if it still fails, shows access as off (it used to say "on" with the ports closed) and logs the reason.
- **Phone**: when you return to the app (resumed PWA, reopened tab) the screen now checks whether the vault is still open; if it was locked meanwhile (idle, Mac sleep, another device) it shows the password screen instead of stale content.

## 0.8.0 (2026-12-11)
- **Cleaner top bar**: Audit and Guide moved to the ≡ menu, and the Connectors button now sits on the Projects and Passwords tabs line, on the opposite side. Icons in the ≡ menu no longer repeat.

## 0.7.1 (2026-12-11)
- **Security**: removing a paired device from phone access now takes effect immediately on every system. Before, the list was cached by the file's modification time and, in rare cases (writes very close together, or removal through `ferrolho lan revoke` in another process), a removed device could keep getting in.

## 0.7.0 (2026-12-11)
- **Phone**: the home-screen icon now ships inside the page itself (iOS fetches it outside Safari and, without trusting the certificate, showed just a letter); the pairing page warns when the browser does not trust the certificate yet.
- **Phone**: Passwords tab adapted (sideways-scrolling sub-tabs, cards with the full text and just the copy button) and the unlock screen no longer offers Touch ID, Windows Hello or security key on the phone.
- **Phone**: an already paired device that scans the QR (or opens the pairing page) now goes straight to the app instead of seeing a JSON error; API error messages now declare UTF-8 (correct accents in Safari).
- **Phone**: the Audit shortcut moved from the top bar to the ≡ menu.
- **Secure swap on the phone**: allowed under the restricted access (it only encrypts what the phone sends or saves a received secret; it reads nothing from the vault).
- **A real phone layout**: the app now adapts to the phone screen (two-line top bar with sideways-scrolling shortcuts, two-line lists, full-screen detail, dialogs and menus that slide up from the bottom, 44 px touch targets, 16 px fields that do not zoom on iPhone). On the phone the app hides what the restricted access blocks (import, backups, connectors, etc.).
- **Phone icon**: when added to the home screen through local-network access, the icon is the usual Ferrolho one with a discreet phone badge. Fixed: iPhone did not get the icon because it fetches it without the pairing cookie.
- **Use on your phone**: redesigned phone page (own styles, light/dark, automatic pt/en) with steps for the device's own system only; on iPhone a button installs the certificate through a profile. Fixed: `--lan-port` was ignored when access was turned on from the app.
- **Use on your phone**: if the computer changes Wi-Fi or its IP changes, access rebuilds itself (ports and certificate) and the screen shows the new address; the certificate is now limited to private networks in general, with the current IPs listed.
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
