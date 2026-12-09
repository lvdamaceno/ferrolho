---
title: "macOS: sign the binary with a stable identity so Keychain stops re-prompting after rebuilds"
labels: [enhancement, macos, touch-id]
---

## Problem
With Touch ID enabled, the master password is stored in the macOS Keychain (item service `ferrolho-vault`).
The `ferrolho` binary is **unsigned**, so every rebuild is a *different program* in the eyes of macOS.
After unlocking with the fingerprint, macOS asks for the **login keychain password** again:

> ferrolho wants to use your confidential information stored in "ferrolho-vault" in your keychain.

Clicking **Always Allow** only trusts the current build; the prompt returns after the next rebuild/update.

## Proposal
Make the Keychain recognize every build as the same program:

1. **Document/automate local signing** with a self-signed code-signing certificate
   (e.g. a `make sign` / `scripts/sign-macos.sh` that runs `codesign --force --sign "Ferrolho Local" ./ferrolho`),
   plus a short README section on creating the certificate in Keychain Access (Certificate Assistant → Code Signing).
2. Make sure the item's access control is tied to the **certificate-based designated requirement**
   (not the per-build cdhash), so an update keeps access.
3. (Optional, for releases) Sign + notarize with a Developer ID certificate in CI, so downloaded binaries work without Gatekeeper warnings.
4. Consider a graceful fallback message in the CLI/UI when Keychain access is denied.

## Acceptance criteria
- After `touchid on`, rebuilding + re-signing with the same identity does **not** trigger the Keychain password prompt.
- README documents the one-time certificate setup and the signing command.
- `make build` (or equivalent) works unsigned on CI and Linux/Windows (signing is macOS-only and optional).

## Notes
- Related code: `internal/touchid/touchid_darwin.m` (Keychain item creation, `tid_store`/`tid_load`).
- The Touch ID prompt itself (LocalAuthentication) is separate from this Keychain ACL prompt.
