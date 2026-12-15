#!/usr/bin/env bash
# Gera .deb, .rpm e .apk do CLI para amd64 e arm64 a partir dos tarballs de dist/ (saída de scripts/package.sh).
# Precisa do nfpm: https://nfpm.goreleaser.com  (brew install nfpm)  -- sem ele, o script avisa e sai.
# Uso: scripts/build_linux_packages.sh [vX.Y.Z]   -> dist/ferrolho_<versão>_<arch>.{deb,rpm,apk}
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-v$(tr -d '[:space:]' < VERSION)}"
V="${VERSION#v}"
command -v nfpm >/dev/null 2>&1 || { echo "nfpm não encontrado (brew install nfpm ou veja https://nfpm.goreleaser.com)"; exit 1; }
for arch in amd64 arm64; do
  tgz="dist/ferrolho-linux-$arch.tar.gz"
  [ -f "$tgz" ] || { echo "falta $tgz (rode scripts/package.sh antes)"; exit 1; }
  work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
  tar -xzf "$tgz" -C "$work"
  bin=""; for f in "$work"/ferrolho-*/ferrolho; do bin=$f; break; done
  [ -f "$bin" ] || { echo "binário não encontrado em $tgz"; exit 1; }
  mkdir -p dist/pkgroot && cp "$bin" dist/pkgroot/ferrolho
  for fmt in deb rpm apk; do
    NFPM_ARCH="$arch" NFPM_VERSION="$V" \
      nfpm package --packager "$fmt" --config packaging/nfpm.yaml --target "dist/ferrolho_${V}_${arch}.${fmt}"
  done
done
echo "ok: pacotes em dist/ (anexe-os à release do GitHub e gere o SHA256SUMS.txt de novo)"
