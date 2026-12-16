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
| Homebrew Cask (app do Mac) | `brew install --cask lvdamaceno/ferrolho/ferrolho-app` (mesmo zip do app; depende da fórmula, então instala também o terminal; sem `zap`, o cofre nunca é apagado; sem remover quarentena) | `Casks/ferrolho-app.rb` | gerado pelo `update_packaging.py` junto com a fórmula |
| Scoop | `scoop bucket add ferrolho https://github.com/lvdamaceno/ferrolho` e `scoop install ferrolho` | `bucket/ferrolho.json` | idem (o `autoupdate` do Scoop também funciona) |
| Go | `go install github.com/lvdamaceno/ferrolho/cmd/ferrolho@latest` | — | nada (a tag da release basta); sem Touch ID |
| Nix | `nix run github:lvdamaceno/ferrolho -- ui` | `flake.nix` | rodar o `update_packaging.py` e commitar |
| mise | `mise use -g github:lvdamaceno/ferrolho` | — | nada (lê os assets da release) — **não testado** |

## Canais que exigem publicar fora do GitHub (ação externa, com a sua conta)

- **npm** (`npx ferrolho ui` / `npm i -g ferrolho`): `cd packaging/npm && npm publish --access public` (precisa de `npm login`; 2FA recomendado; use `--provenance` se publicar por CI). O pacote não tem `postinstall`: baixa o binário na primeira execução e confere o SHA-256 contra o `checksums.json` do próprio pacote.
- **winget**: copie `packaging/winget/manifests/` para um fork de `microsoft/winget-pkgs` e abra um PR (`wingetcreate` ou à mão). Depois: `winget install lvdamaceno.Ferrolho`.
- **AUR** (`ferrolho-bin`): `git clone ssh://aur@aur.archlinux.org/ferrolho-bin.git`, copie `packaging/aur/ferrolho-bin/{PKGBUILD,.SRCINFO}`, commit e push (precisa de conta e chave SSH no AUR).
- **.deb / .rpm / .apk**: `scripts/package.sh && scripts/build_linux_packages.sh` (precisa do `nfpm`), anexe os arquivos à release e gere o `SHA256SUMS.txt` de novo. Para um repositório apt/yum de verdade, seria preciso hospedar um (ex.: Cloudsmith/packagecloud), o que não está configurado.

## Release em um comando

Depois de publicar a release no GitHub: `python3 scripts/release_channels.py vX.Y.Z` (simulação) e, se estiver certo, com `--go`.
Ele atualiza os manifestos, a `stats.json`, faz commit e push em `main` e abre o PR do winget. O **npm** é publicado sozinho pelo workflow `publish-npm.yml` (trusted publishing, sem token). Configuração única no npmjs.com: pacote `ferrolho` → *Settings* → *Trusted Publisher* → GitHub Actions, owner `lvdamaceno`, repo `ferrolho`, workflow `publish-npm.yml`.

## O que foi testado (v0.8.1, em containers Linux arm64 e no macOS)

Testado de ponta a ponta: `install.sh` (Ubuntu, Debian, Alpine, Fedora), Homebrew no Linux (`brew install`, `brew test`, `brew audit --strict`), Nix (`nix run`), npm (`npx` e `npm i -g`), `go install`, `.deb` (Ubuntu), `.rpm` (Fedora), `.apk` (Alpine) e AUR (`makepkg` + `pacman -U` no Arch, amd64 emulado).
**Não testado** (precisa de Windows): `install.ps1`, Scoop e a instalação do winget (a Microsoft valida no PR). O `brew install` no macOS não rodou aqui por causa do Command Line Tools desatualizado desta máquina.
