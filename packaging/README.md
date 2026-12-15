# Instalação pelo terminal: canais e como publicar

Tudo aqui é gerado a partir de uma release publicada (`SHA256SUMS.txt` é a fonte única de versão e hashes).

```bash
python3 scripts/update_packaging.py            # versão do arquivo VERSION, hashes da release via `gh`
git diff && git commit                         # Formula/, bucket/, flake.nix e packaging/ passam a apontar para a nova versão
```

## Canais que funcionam só com o que está neste repositório

| Canal | Comando do usuário | Arquivo | O que fazer a cada release |
|---|---|---|---|
| Script (macOS/Linux) | `curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh \| sh` | `docs/install.sh` | nada (pega a última release) |
| Script (Windows) | `irm https://lvdamaceno.github.io/ferrolho/install.ps1 \| iex` | `docs/install.ps1` | nada |
| Homebrew | `brew tap lvdamaceno/ferrolho https://github.com/lvdamaceno/ferrolho && brew trust lvdamaceno/ferrolho && brew install ferrolho` | `Formula/ferrolho.rb` | rodar o `update_packaging.py` e commitar |
| Scoop | `scoop bucket add ferrolho https://github.com/lvdamaceno/ferrolho` e `scoop install ferrolho` | `bucket/ferrolho.json` | idem (o `autoupdate` do Scoop também funciona) |
| Go | `go install github.com/lvdamaceno/ferrolho/cmd/ferrolho@latest` | — | nada (a tag da release basta); sem Touch ID |
| Nix | `nix run github:lvdamaceno/ferrolho -- ui` | `flake.nix` | rodar o `update_packaging.py` e commitar |
| mise | `mise use -g github:lvdamaceno/ferrolho` | — | nada (lê os assets da release) — **não testado** |

## Canais que exigem publicar fora do GitHub (ação externa, com a sua conta)

- **npm** (`npx ferrolho ui` / `npm i -g ferrolho`): `cd packaging/npm && npm publish --access public` (precisa de `npm login`; 2FA recomendado; use `--provenance` se publicar por CI). O pacote não tem `postinstall`: baixa o binário na primeira execução e confere o SHA-256 contra o `checksums.json` do próprio pacote.
- **winget**: copie `packaging/winget/manifests/` para um fork de `microsoft/winget-pkgs` e abra um PR (`wingetcreate` ou à mão). Depois: `winget install lvdamaceno.Ferrolho`.
- **AUR** (`ferrolho-bin`): `git clone ssh://aur@aur.archlinux.org/ferrolho-bin.git`, copie `packaging/aur/ferrolho-bin/{PKGBUILD,.SRCINFO}`, commit e push (precisa de conta e chave SSH no AUR).
- **.deb / .rpm / .apk**: `scripts/package.sh && scripts/build_linux_packages.sh` (precisa do `nfpm`), anexe os arquivos à release e gere o `SHA256SUMS.txt` de novo. Para um repositório apt/yum de verdade, seria preciso hospedar um (ex.: Cloudsmith/packagecloud), o que não está configurado.

## O que foi testado

Testado de verdade (macOS, release v0.8.1): `docs/install.sh`, o launcher do npm e a sintaxe do Ruby da fórmula.
**Não testado** (sem a ferramenta aqui): `install.ps1`, Scoop, winget, AUR, Nix, nfpm e o mise. Confira cada um no primeiro uso real.
