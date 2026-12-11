#!/usr/bin/env bash
# Assina um binário ou .app do Ferrolho no macOS com um certificado local, para que
# o Keychain reconheça todo build como o mesmo programa (o Touch ID não pede a
# senha de login de novo depois de recompilar).
#
# Uso: scripts/sign-macos.sh CAMINHO [IDENTIDADE]
#   CAMINHO     binário (./ferrolho) ou bundle (Ferrolho.app)
#   IDENTIDADE  nome do certificado (padrão: $FERROLHO_SIGN_IDENTITY ou "Ferrolho Local")
#
# Crie o certificado uma vez: Acesso às Chaves > Assistente de Certificado >
# Criar um Certificado… > Tipo: Assinatura de Código (nome: Ferrolho Local).
# Só funciona no macOS; em outros sistemas o build segue sem assinatura.
set -euo pipefail

if [ "$(uname -s)" != "Darwin" ]; then
  echo "sign-macos.sh só se aplica ao macOS; nada a fazer." >&2
  exit 0
fi
if [ $# -lt 1 ] || [ ! -e "$1" ]; then
  echo "uso: $0 CAMINHO [IDENTIDADE]" >&2
  exit 2
fi
target="$1"
identity="${2:-${FERROLHO_SIGN_IDENTITY:-Ferrolho Local}}"

if ! security find-identity -p codesigning | grep -Fq "\"$identity\""; then
  echo "Certificado de assinatura \"$identity\" não encontrado no Keychain." >&2
  echo "Crie-o em Acesso às Chaves > Assistente de Certificado > Criar um Certificado…" >&2
  echo "(Tipo: Assinatura de Código) ou informe outro nome como segundo argumento." >&2
  exit 1
fi

codesign --force --sign "$identity" --identifier io.github.lvdamaceno.ferrolho "$target"
codesign --verify --verbose=2 "$target"
echo "Requisito designado (deve citar o certificado, não só o cdhash):"
codesign -d -r- "$target" 2>&1 | grep -i "designated" || true
