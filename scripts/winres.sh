#!/usr/bin/env bash
# Gera os recursos de versão do Windows (nome do produto, versão, ícone) como
# cmd/ferrolho/resource_windows_{amd64,arm64}.syso; o Go os inclui sozinho no
# build para Windows. Uso: scripts/winres.sh v0.3.0
# Usa a ferramenta goversioninfo, baixada em versão fixa só durante o build
# (não entra no go.mod do projeto).
set -euo pipefail
cd "$(dirname "$0")/.."
V="${1:-0.0.0}"; V="${V#v}"; BASE="${V%%-*}"
[[ "$BASE" =~ ^[0-9]+(\.[0-9]+){0,2}$ ]] || BASE=0.0.0   # ex.: "main" em execução manual
IFS=. read -r MA MI PA <<<"$BASE"; MA=${MA:-0}; MI=${MI:-0}; PA=${PA:-0}
cat > cmd/ferrolho/versioninfo.json <<JSON
{
  "FixedFileInfo": {
    "FileVersion": {"Major": $MA, "Minor": $MI, "Patch": $PA, "Build": 0},
    "ProductVersion": {"Major": $MA, "Minor": $MI, "Patch": $PA, "Build": 0},
    "FileFlagsMask": "3f", "FileFlags ": "00", "FileOS": "040004", "FileType": "01", "FileSubType": "00"
  },
  "StringFileInfo": {
    "CompanyName": "Ferrolho",
    "FileDescription": "Ferrolho - local encrypted vault",
    "FileVersion": "$BASE",
    "InternalName": "ferrolho",
    "LegalCopyright": "Apache-2.0",
    "OriginalFilename": "ferrolho.exe",
    "ProductName": "Ferrolho",
    "ProductVersion": "$BASE"
  },
  "IconPath": "../../assets/icon.ico",
  "VarFileInfo": {"Translation": {"LangID": "0409", "CharsetID": "04B0"}}
}
JSON
GV=github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1
(cd cmd/ferrolho && go run "$GV" -64 -o resource_windows_amd64.syso versioninfo.json && go run "$GV" -arm -o resource_windows_arm64.syso versioninfo.json)
