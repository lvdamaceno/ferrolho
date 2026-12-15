#!/bin/sh
# Instalador do Ferrolho (CLI) para macOS e Linux. / Ferrolho (CLI) installer for macOS and Linux.
#   curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh | sh
#   curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh | sh -s -- --version v0.8.1 --prefix ~/bin
# Baixa o pacote da release do GitHub, confere o SHA-256 (SHA256SUMS.txt) e instala só o binário `ferrolho`.
# Downloads the package from the GitHub release, verifies its SHA-256 (SHA256SUMS.txt) and installs only the `ferrolho` binary.
set -eu

REPO="lvdamaceno/ferrolho"
PREFIX="${FERROLHO_PREFIX:-$HOME/.local/bin}"
VERSION="${FERROLHO_VERSION:-}"

case "${LC_ALL:-${LANG:-}}" in pt*) PT=1 ;; *) PT=0 ;; esac
say() { if [ "$PT" = 1 ]; then printf '%s\n' "$1"; else printf '%s\n' "$2"; fi; }
die() { printf 'ferrolho: ' >&2; if [ "$PT" = 1 ]; then printf '%s\n' "$1" >&2; else printf '%s\n' "$2" >&2; fi; exit 1; }

usage() {
  say "Uso: install.sh [--version vX.Y.Z] [--prefix PASTA]   (padrão: última versão, ~/.local/bin)" \
      "Usage: install.sh [--version vX.Y.Z] [--prefix DIR]   (default: latest version, ~/.local/bin)"
  exit 0
}

while [ $# -gt 0 ]; do
  case "$1" in
    --version) [ $# -ge 2 ] || die "falta o valor de --version" "missing value for --version"; VERSION="$2"; shift 2 ;;
    --prefix)  [ $# -ge 2 ] || die "falta o valor de --prefix" "missing value for --prefix"; PREFIX="$2"; shift 2 ;;
    -h|--help) usage ;;
    *) die "opção desconhecida: $1" "unknown option: $1" ;;
  esac
done

command -v curl >/dev/null 2>&1 || die "precisa do curl" "curl is required"

# --- sistema e arquitetura
os=$(uname -s); arch=$(uname -m)
case "$arch" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) die "arquitetura não suportada: $arch" "unsupported architecture: $arch" ;; esac
case "$os" in
  Darwin) asset="Ferrolho-macos.zip"; kind=zip; command -v unzip >/dev/null 2>&1 || die "precisa do unzip" "unzip is required" ;;
  Linux)  asset="ferrolho-linux-$arch.tar.gz"; kind=tar; command -v tar >/dev/null 2>&1 || die "precisa do tar" "tar is required" ;;
  *) die "use o Scoop/winget no Windows (veja https://lvdamaceno.github.io/ferrolho/)" "on Windows use Scoop/winget (see https://lvdamaceno.github.io/ferrolho/)" ;;
esac

# --- versão
if [ -z "$VERSION" ]; then
  VERSION=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest") || die "não consegui descobrir a última versão" "could not find the latest version"
  VERSION=${VERSION##*/}
fi
case "$VERSION" in v[0-9]*.[0-9]*.[0-9]*) ;; *) die "versão inválida: $VERSION (use vX.Y.Z)" "invalid version: $VERSION (use vX.Y.Z)" ;; esac
base="https://github.com/$REPO/releases/download/$VERSION"

# --- ferramenta de SHA-256
if command -v sha256sum >/dev/null 2>&1; then sha() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then sha() { shasum -a 256 "$1" | cut -d' ' -f1; }
elif command -v openssl >/dev/null 2>&1; then sha() { openssl dgst -sha256 "$1" | sed 's/^.*= //'; }
else die "precisa do sha256sum, shasum ou openssl" "sha256sum, shasum or openssl is required"; fi

tmp=$(mktemp -d 2>/dev/null || mktemp -d -t ferrolho)
trap 'rm -rf "$tmp"' EXIT INT TERM

say "Baixando $asset ($VERSION)…" "Downloading $asset ($VERSION)…"
curl -fsSL -o "$tmp/$asset" "$base/$asset" || die "falha ao baixar $base/$asset" "failed to download $base/$asset"
curl -fsSL -o "$tmp/SHA256SUMS.txt" "$base/SHA256SUMS.txt" || die "falha ao baixar o SHA256SUMS.txt" "failed to download SHA256SUMS.txt"

want=$(awk -v a="$asset" '$2==a || $2=="*"a {print $1; exit}' "$tmp/SHA256SUMS.txt")
[ -n "$want" ] || die "$asset não consta no SHA256SUMS.txt" "$asset is not listed in SHA256SUMS.txt"
got=$(sha "$tmp/$asset")
[ "$want" = "$got" ] || die "SHA-256 não confere (esperado $want, recebido $got). Nada foi instalado." "SHA-256 mismatch (expected $want, got $got). Nothing was installed."
say "SHA-256 conferido." "SHA-256 verified."

mkdir "$tmp/x"
if [ "$kind" = zip ]; then unzip -q "$tmp/$asset" -d "$tmp/x"; src="$tmp/x/ferrolho"
else tar -xzf "$tmp/$asset" -C "$tmp/x"; src=""; for f in "$tmp"/x/ferrolho-*/ferrolho; do src=$f; break; done; fi
[ -f "$src" ] || die "binário não encontrado no pacote" "binary not found in the package"

mkdir -p "$PREFIX"
cp "$src" "$PREFIX/ferrolho.new" && chmod 755 "$PREFIX/ferrolho.new" && mv -f "$PREFIX/ferrolho.new" "$PREFIX/ferrolho"
say "Instalado em $PREFIX/ferrolho" "Installed at $PREFIX/ferrolho"

case ":$PATH:" in
  *":$PREFIX:"*) ;;
  *) say "Atenção: $PREFIX não está no seu PATH. Adicione ao seu shell:  export PATH=\"$PREFIX:\$PATH\"" \
         "Note: $PREFIX is not in your PATH. Add it to your shell:  export PATH=\"$PREFIX:\$PATH\"" ;;
esac
say "Pronto! Abra a interface no navegador com:  ferrolho ui" "Done! Open the web interface with:  ferrolho ui"
