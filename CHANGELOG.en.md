# Changelog (English)

English translation of `CHANGELOG.md`, which is the source text. The app shows these notes when its language is English
(release summary on first open and Version history). Keep the **same versions, dates and number of items** as `CHANGELOG.md`;
a test and `scripts/package.sh` enforce it. What is not released yet stays under a "Next version" section at the top (the app ignores it); rename it to `## X.Y.Z (date)` on release.

## Next version
- **Windows tray menu**: the icon becomes the Ferrolho tower (solid when the vault is locked, outline when open), with a vault summary (never values), "Lock now" and "Generate and copy password" (cleared after 45 s and kept out of the clipboard history). The Windows app no longer quits by itself after hours without use.
- **English**: connector descriptions and the suggested import project no longer show up in Portuguese.
- **New screenshots** in the in-app guide and on the website.

## 0.14.0 (2026-12-30)
- **Mac menu bar icon**: in the app, the Ferrolho tower (solid when the vault is locked, outline when open) gives a summary (counts and alerts, never values), "Lock now", "Generate and copy password" (cleared after 45 s) and "Quit". The Mac app no longer quits by itself after hours without use; auto-lock is unchanged. When the vault is locked, the screen open in the browser closes by itself within 2 seconds.
- **New orange look**: the logo (app, extension, phone and website) moves from purple to an orange gradient, same artwork, and buttons and highlights in the app, guide and secure swap follow.
- **Redesigned website**: built mobile first; on wide screens a fixed orange panel holds the introduction and menu while the content scrolls.
- **Secure swap page (website) like the app's**: no tabs; the **My receiving address** block on top, **Send** on the left and **Receive** on the right (stacked on narrow screens). With no tabs, the received key and value go away with **Hide** or **Clear**.

## 0.13.0 (2026-12-15)
- **Secure swap page (website)**: **Send** and **Receive** are the two main buttons; **Create my address** left the tabs and sits right below the security notice, for people who don't have an address yet.
- **Secure swap is now a page**: instead of a floating window with everything together, it is its own screen, with your address on top, **Send** on the left and **Receive** on the right (stacked on narrow screens). The check-before-saving flow is unchanged.
- **Receive with a check, and no accidental overwrite**: when receiving a secret (app and `ferrolho receive`), Ferrolho first shows the **name and destination** and warns that the **author is not verified**; it only saves after you confirm. If an item with the same name exists, nothing is replaced without your say-so: you can **rename**, **replace** (the old value goes to its history) or **cancel**. The collision is checked again at write time, so a change made in between is also blocked. In the terminal, in scripts, a collision is an error unless you use `--name` or `--overwrite`; `--yes` skips the question. New route `/api/share/preview` and a `replaceat` option on `/api/share/receive` (409 on collision).
- **Secure swap, private key backup**: on the page, the newly generated secret key stays hidden until **Show key**, and the default way to keep it is now the **password-protected backup** (Argon2id with 64 MiB of memory, which makes offline GPU attacks expensive, + XChaCha20-Poly1305, password of at least 10 characters), with a **Generate strong password** button (24 random characters, 120 bits) and a weak-password warning. The page now loads a third script, `share-kdf.js` (Argon2id from the @noble/hashes library, with SRI and included in the offline package), restorable in the Open tab. Plain-text export remains, behind a notice about the scope of exposure. Existing keys keep opening messages as before.
- **Secure swap, less exposure on receive**: on the page, the received value and note stay hidden until you click **Show** (and go away on hide, clear or **switching tabs**); copying does not display the value. In the app, the sender's note only shows through the «Show the sender's note» button. In the terminal, `ferrolho receive` no longer prints the note by default: use `--show-note`.
- **Secure swap, encrypted file limit**: the page now also limits the encrypted text it accepts to open (~1.4 MiB, the same limit as the CLI and the API), refuses a larger paste or chosen file with a readable error and without reading it, and a test checks the JavaScript limit equals Go's. Also fixed an error that stopped the page from sealing a secret near 1 MiB («Maximum call stack size exceeded»).
- **npm**: the package script no longer has the download address written in its code (it uses `repository` from `package.json`), which removes the only Socket alert («URL strings»). No behaviour change: the download still checks the SHA-256.
- **Secure swap, leak tests**: CI now opens the swap page (and the offline package) in a real Chrome, exercises generating an identity, sealing, opening, copying and errors with fictional secrets, and watches network, policy (CSP), console and storage; it also checks the script hashes and that a tampered script is refused. The test found, and we fixed, two blocks the page's own policy caused: the share button (inline script) and the app manifest. Also: «Clear» now erases the name, note and date of the opened secret, a copy without permission no longer leaves an unhandled error, and the offline package now includes the page icon.
- **Secure swap, offline package with verifiable provenance**: each release now carries `ferrolho-troca-segura.zip` (the swap page and its scripts) built by the `share-bundle.yml` workflow with a GitHub (Sigstore) provenance attestation, with no private key kept by anyone. You can check it with `gh attestation verify` and open it straight from disk, with no network; changing any byte breaks the verification. The steps are in the package's `LEIA-ME.txt` and in the guide.
- **Homebrew**: `brew install --cask lvdamaceno/ferrolho/ferrolho-app` now also installs the `ferrolho` terminal command (the cask depends on the formula), in one command. To update: `brew upgrade ferrolho` (terminal) and `brew upgrade --cask ferrolho-app` (app).

## 0.12.0 (2026-12-15)
- **Backups, terminal**: `ferrolho backup rehearse FILE [QUERY] [--recovery]` rehearses recovering a backup from the terminal: it opens the file in memory only, shows the counts and the names matching the query (never values) and writes or restores nothing.
- **Update notice**: if Ferrolho is updated on disk (brew, npm, in-app update) while an old window stays open, a bar asks you to close and open it again.
- **Homebrew Cask**: `brew install --cask lvdamaceno/ferrolho/ferrolho-app` installs the Mac app (the same zip as the release). The app is not signed yet, so macOS warns on first open; the vault in `~/.ferrolho` is never deleted on uninstall.

## 0.11.0 (2026-12-15)
- **Extension**: new **Update password after changing it on the site** button. The extension reads the page password fields, tells current, new and confirmation apart (it asks you to pick the field when it cannot be sure), shows the site and lets you **choose the account** to update; the site's other accounts do not change. If the current password typed is not the one stored for that account, it warns before saving. Needs the new `ferrolho-extension.zip`.
- **2FA recovery codes**: each account can keep the site's list of single-use codes in the encrypted vault. Import by pasting the list, see how many are left and reveal **one at a time** (asks for your password again). Showing or copying does **not use up** a code: only **Mark as used**, once the site accepts it, removes it from the next pick (undo is possible). The values never appear in the tree, in the item reveal or in the audit log.
- **Login screen**: shows the Ferrolho version in use (for example, «Ferrolho v0.10.0») below the card, before unlocking.
- **Extension**: each paired browser is now identified in the list: the name comes from the browser (Chrome, Edge, Brave, Firefox...), repeated names get «(2)», you can **rename** it («Work Chrome») and the list shows its type, when it was paired and its **last use** (or «not used yet»), which is now saved in the vault and survives restarting the app. **Remove** revokes only that browser: it is refused from then on and the others keep working.
- **Backups**: **Verify** is now **Rehearse recovery**: it opens a copy of the backup in memory only, with the password, key file or recovery key it requires, and shows how many projects, environments, variables and items it holds. You can look for a known item (names only, never values). Nothing is written: the backup and the active vault stay intact and the opened data is discarded from memory.
- **Secure swap**: new «Generate a new password to send» option: the password is created and encrypted in the app, with the length and symbols you choose, and never shows on screen or goes through the clipboard. A copy stays here only with «Also keep a copy in my vault»; without it, cancelling or finishing creates no local item.
- **Quit from the browser**: the ≡ menu → «Quit Ferrolho» now also appears when you open from the terminal (`ferrolho ui`), and stops the server like Ctrl+C. It does not exist on the phone.

## 0.10.0 (2026-12-15)
- **Linux packages**: the `.tar.gz` files no longer carry macOS extended attributes, so extracting on Linux no longer prints «Ignoring unknown extended header keyword» warnings.
- **Local network**: `GET` on `/api/lan/enable` and `/api/lan/code` now answers `405 Method Not Allowed` (only `POST` is accepted).
- **Local network, security**: a wrong password typed on the phone no longer locks the vault open on the computer; the phone can no longer trigger the computer's Touch ID or permanently delete trash items; the certificate now covers only the current (/24) subnet (applies from the next renewal); the pairing code counts attempts per origin (plus an overall cap), so an intruder cannot invalidate it for you.
- **Local network, devices**: the list shows when each device was last seen; a device unused for 90 days stops working and must be paired again (`ferrolho lan devices` shows it too); simultaneous pairing and removal no longer overwrite each other.
- **Local network, certificate**: the app shows until when the certificate is valid and warns 60 days before expiry that, once renewed, each phone must trust it again.
- **Android**: the app installed on the home screen now has an adaptive (`maskable`) icon, with no white frame or cropped badge.
- **«What can leave this computer?» panel**: new item in the ≡ menu (works offline) showing what stays on the computer and network (extension, phone, remote access), which external services the app can talk to and what each receives (enabled connectors, Render, breached-password check, update check), and the external operations already made. The log lives inside the encrypted vault and keeps only service, action, time, who started it and result (never passwords, tokens, values or addresses); it is not included in handover copies and does not exist on the phone.
- **Internal**: app and server code split by responsibility with no behavior change, and many more tests (web server, connectors, Render, Windows Hello).

## 0.9.0 (2026-12-15)
- **Guide**: new **Technical analysis** tab (pt/en) with the system's architecture and security analysis, and the articles as PDF in the repository's `papers/` folder.
- **Guide**: larger, more comfortable text (16 px in the online guide and a bigger font in the in-app guide); in the technical analysis the text is justified and tables and figures use the same width as the text.
- **Terminal install**: `curl … | sh` (macOS/Linux) and `irm … | iex` (Windows) with SHA-256 check, Homebrew (`brew tap`), Scoop, Nix, npm (`npx ferrolho ui`) and `go install`; `go install` now reports the right version. Manifests generated by `scripts/update_packaging.py`.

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
