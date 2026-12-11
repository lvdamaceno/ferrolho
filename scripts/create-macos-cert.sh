#!/usr/bin/env bash
# Cria, uma única vez, o certificado de assinatura de código local "Ferrolho Local"
# no chaveiro login, sem depender do Acesso às Chaves (removido do macOS recente).
# O macOS abrirá uma janela pedindo sua senha ou Touch ID para confiar no certificado.
# Uso: scripts/create-macos-cert.sh [NOME]
set -euo pipefail

[ "$(uname -s)" = "Darwin" ] || { echo "Só se aplica ao macOS." >&2; exit 0; }
name="${1:-Ferrolho Local}"
kc="$HOME/Library/Keychains/login.keychain-db"

if security find-identity -v -p codesigning | grep -Fq "\"$name\""; then
  echo "O certificado \"$name\" já existe e é válido; nada a fazer."
  exit 0
fi

d="$(mktemp -d)"
trap 'rm -rf "$d"' EXIT
umask 077
cat > "$d/cs.cnf" <<CNF
[req]
distinguished_name=dn
x509_extensions=ext
prompt=no
[dn]
CN=$name
[ext]
basicConstraints=critical,CA:false
keyUsage=critical,digitalSignature
extendedKeyUsage=critical,codeSigning
CNF
pw="$(openssl rand -hex 12)"
openssl req -x509 -newkey rsa:2048 -nodes -keyout "$d/k.pem" -out "$d/c.pem" -days 3650 -config "$d/cs.cnf" 2>/dev/null
# -legacy: o macOS não aceita o MAC padrão do OpenSSL 3 (LibreSSL não tem a flag).
openssl pkcs12 -export -legacy -inkey "$d/k.pem" -in "$d/c.pem" -out "$d/c.p12" -name "$name" -passout "pass:$pw" 2>/dev/null \
  || openssl pkcs12 -export -inkey "$d/k.pem" -in "$d/c.pem" -out "$d/c.p12" -name "$name" -passout "pass:$pw"
security import "$d/c.p12" -k "$kc" -P "$pw" -T /usr/bin/codesign >/dev/null
security add-trusted-cert -r trustRoot -p codeSign -k "$kc" "$d/c.pem"
security find-identity -v -p codesigning | grep -F "\"$name\"" && echo "Pronto. Assine com: scripts/sign-macos.sh ./ferrolho"
