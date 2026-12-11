#!/usr/bin/env bash
# Gera o projeto Xcode da extensão para o Safari a partir de extension/.
# Requer o Xcode completo (não só as Command Line Tools). NÃO TESTADO: preparado
# para quando houver Xcode; rodar o app resultante exige assinar com uma conta
# de desenvolvedor da Apple. Uso: scripts/safari-extension.sh [PASTA_DE_SAIDA]
set -euo pipefail
cd "$(dirname "$0")/.."
OUT="${1:-dist/safari}"
if ! xcrun --find safari-web-extension-converter >/dev/null 2>&1; then
  echo "safari-web-extension-converter não encontrado: instale o Xcode e rode" >&2
  echo "  sudo xcode-select -s /Applications/Xcode.app/Contents/Developer" >&2
  exit 1
fi
mkdir -p "$OUT"
xcrun safari-web-extension-converter extension \
  --project-location "$OUT" --app-name Ferrolho \
  --bundle-identifier io.github.lvdamaceno.ferrolho.safari \
  --no-open --no-prompt --copy-resources
echo "Projeto gerado em $OUT. Abra no Xcode, escolha sua equipe de assinatura e rode."
