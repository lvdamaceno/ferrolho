#!/usr/bin/env bash
# Builds distributable packages into dist/:
#   (file names carry no version so releases/latest/download/<name> stays stable)
#   Ferrolho-macos.zip          Ferrolho.app (double-click) + `ferrolho` CLI, universal (Apple Silicon + Intel)
#   ferrolho-windows-*.zip     Ferrolho.exe (double-click, no console) + ferrolho.exe (CLI)
#   ferrolho-linux-*.tar.gz   ferrolho (CLI + `ferrolho app`) + .desktop launcher + icon
#   ferrolho-extension.zip      browser extension (Chrome/Edge/Brave), load unpacked
#   ferrolho-extension-firefox.zip  same extension for Firefox (temporary install or AMO signing)
# Run on a Mac with the Xcode Command Line Tools (needed for the Touch ID build).
set -euo pipefail
cd "$(dirname "$0")/.."
# Version: argument, else the VERSION file (single source of truth, semver).
VERSION="${1:-v$(tr -d '[:space:]' < VERSION)}"
case "$VERSION" in v[0-9]*.[0-9]*.[0-9]*) ;; *) echo "versão inválida: $VERSION (use vMAJOR.MINOR.PATCH)"; exit 1;; esac
FILEV="v$(tr -d '[:space:]' < VERSION)"
[ "$VERSION" = "$FILEV" ] || { echo "aviso: o arquivo VERSION diz $FILEV mas você pediu $VERSION"; }
# Cada lançamento precisa de uma entrada datada no CHANGELOG.md (o app mostra essas notas).
for f in CHANGELOG.md CHANGELOG.en.md; do
  grep -Eq "^## ${VERSION#v} \([0-9]{4}-[0-9]{2}-[0-9]{2}\)\s*$" "$f" || { echo "erro: $f não tem a entrada \"## ${VERSION#v} (AAAA-MM-DD)\""; exit 1; }
done
LD="-s -w -X main.version=${VERSION}"
OUT=dist; rm -rf "$OUT"; mkdir -p "$OUT/tmp"
T="$OUT/tmp"

echo "== macOS (universal)"
for arch in arm64 amd64; do
  carch=$([ "$arch" = amd64 ] && echo x86_64 || echo arm64)
  CGO_ENABLED=1 GOOS=darwin GOARCH=$arch CC="clang -arch $carch" go build -trimpath -ldflags "$LD" -o "$T/ferrolho-$arch" ./cmd/ferrolho
  CGO_ENABLED=1 GOOS=darwin GOARCH=$arch CC="clang -arch $carch" go build -trimpath -ldflags "$LD -X main.defaultApp=1" -o "$T/app-$arch" ./cmd/ferrolho
done
lipo -create -output "$T/ferrolho-mac" "$T/ferrolho-arm64" "$T/ferrolho-amd64"
lipo -create -output "$T/app-mac" "$T/app-arm64" "$T/app-amd64"
APP="$T/mac/Ferrolho.app"; mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$T/app-mac" "$APP/Contents/MacOS/Ferrolho"
cp assets/Ferrolho.icns "$APP/Contents/Resources/Ferrolho.icns"
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Ferrolho</string>
<key>CFBundleDisplayName</key><string>Ferrolho</string>
<key>CFBundleIdentifier</key><string>io.github.lvdamaceno.ferrolho</string>
<key>CFBundleExecutable</key><string>Ferrolho</string>
<key>CFBundleIconFile</key><string>Ferrolho</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>${VERSION}</string>
<key>CFBundleVersion</key><string>${VERSION}</string>
<key>LSMinimumSystemVersion</key><string>11.0</string>
<key>NSHighResolutionCapable</key><true/>
<key>NSFaceIDUsageDescription</key><string>Destravar o cofre com Touch ID</string>
</dict></plist>
PLIST
codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || echo "(aviso: codesign ad-hoc falhou)"
cp "$T/ferrolho-mac" "$T/mac/ferrolho"
cat > "$T/mac/LEIA-ME.txt" <<TXT
Ferrolho ${VERSION} (macOS)

COMO INSTALAR E ABRIR O APP
1. Arraste Ferrolho.app para a pasta Aplicativos.
   (Se o Finder disser que o item "está em uso", saia do Ferrolho primeiro:
   abra o app, clique no menu (três linhas, canto direito) > Sair do Ferrolho. Depois copie de novo.)
2. Dê duplo clique em Ferrolho.app. O navegador abre sozinho com o cofre.

SE O MAC AVISAR QUE NÃO PODE ABRIR (app "não assinado")
O Ferrolho é gratuito e open source e ainda não tem a assinatura paga da Apple,
então o macOS bloqueia a primeira abertura. Isso é esperado e acontece só uma vez.
Faça assim:
1. Dê duplo clique no Ferrolho.app e, no aviso, clique em OK (ou Concluído).
2. Abra Ajustes do Sistema > Privacidade e Segurança.
3. Role até a seção "Segurança". Aparece a mensagem sobre o "Ferrolho" ter sido
   bloqueado: clique em "Abrir mesmo assim" e confirme com sua senha ou Touch ID.
4. Abra o Ferrolho de novo. Nas próximas vezes abre normalmente.
(Em versões mais antigas do macOS: clique com o botão direito no app > Abrir > Abrir.)
Alternativa pelo Terminal, se preferir:
   xattr -dr com.apple.quarantine /Applications/Ferrolho.app

COMO ENCERRAR E COMO VOLTAR
O Ferrolho continua aberto mesmo depois de você fechar a aba do navegador (ele tem um
ícone no Dock). Para voltar à interface, clique no ícone do Ferrolho no Dock ou abra o
app de novo. Para fechar de verdade: botão direito no ícone do Dock > Sair, ou Cmd+Q
com o app em primeiro plano, ou o menu (três linhas) dentro do app > Sair do Ferrolho.

COMO USAR O FERROLHO PELO TERMINAL (opcional)
O arquivo "ferrolho" (ao lado do app) é a linha de comando. Serve para scripts e
automação, e usa o mesmo cofre do app.
1. Abra o Terminal na pasta onde você descompactou o zip.
2. Libere o arquivo (mesmo aviso de "não assinado"):
   xattr -d com.apple.quarantine ferrolho
   chmod +x ferrolho
3. Instale para usar de qualquer pasta:
   sudo mkdir -p /usr/local/bin
   sudo cp ferrolho /usr/local/bin/ferrolho
4. Teste:
   ferrolho version
   ferrolho help
Comandos úteis:
   ferrolho ui                 abre a interface no navegador (sem o app)
   ferrolho gen 24             gera uma senha forte de 24 caracteres
   ferrolho get PROJETO/AMBIENTE CHAVE      mostra o valor de uma variável
   ferrolho run PROJETO/AMBIENTE -- comando   roda um programa com as variáveis
                               do ambiente, sem gravar arquivo .env no disco
   ferrolho send --to ENDERECO --name "nome"   cria um segredo criptografado para enviar
O cofre fica em ~/.ferrolho/vault.db e a senha mestra é pedida no terminal.
Guia completo: https://lvdamaceno.github.io/ferrolho/guide.html
TXT
(cd "$T/mac" && zip -qry "../../Ferrolho-macos.zip" Ferrolho.app ferrolho LEIA-ME.txt)

echo "== Windows"
scripts/winres.sh "$VERSION"
for arch in amd64 arm64; do
  d="$T/win-$arch"; mkdir -p "$d/cli"
  CGO_ENABLED=0 GOOS=windows GOARCH=$arch go build -trimpath -ldflags "$LD" -o "$d/cli/ferrolho.exe" ./cmd/ferrolho
  CGO_ENABLED=0 GOOS=windows GOARCH=$arch go build -trimpath -ldflags "$LD -H=windowsgui -X main.defaultApp=1" -o "$d/Ferrolho.exe" ./cmd/ferrolho
  cat > "$d/LEIA-ME.txt" <<TXT
Ferrolho ${VERSION} (Windows)
- Ferrolho.exe : duplo clique abre o aplicativo (sem janela de terminal; o navegador abre sozinho).
  O app fica na bandeja do sistema (ícone do Ferrolho perto do relógio; se não aparecer, clique na seta ^).
  Fechar a aba do navegador não encerra o app: clique no ícone da bandeja para voltar à interface.
  Para encerrar: botão direito no ícone da bandeja > Sair do Ferrolho (ou menu três linhas > Sair do Ferrolho no app).
  Para atualizar: encerre o app antes de substituir o Ferrolho.exe (se o Windows disser que o arquivo está em uso,
  encerre "Ferrolho" no Gerenciador de Tarefas, aba Processos).
- cli\\ferrolho.exe : linha de comando (abra o PowerShell na pasta cli e rode: .\\ferrolho.exe help).
Se o Windows SmartScreen avisar, clique em "Mais informações" > "Executar assim mesmo" (o programa não é assinado).
Touch ID/biometria não estão disponíveis no Windows nesta versão.
TXT
  (cd "$d" && zip -qr "../../ferrolho-windows-$arch.zip" .)
done

echo "== Linux"
for arch in amd64 arm64; do
  d="$T/linux-$arch/ferrolho-${VERSION}"; mkdir -p "$d"
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "$LD" -o "$d/ferrolho" ./cmd/ferrolho
  cp assets/icon-512.png "$d/ferrolho.png"
  cat > "$d/ferrolho.desktop" <<DESK
[Desktop Entry]
Type=Application
Name=Ferrolho
Comment=Cofre local para variáveis e segredos
Exec=ferrolho app
Icon=ferrolho
Terminal=false
Categories=Utility;Security;
DESK
  cat > "$d/install.sh" <<'INST'
#!/bin/sh
# Installs for the current user: ~/.local/bin/ferrolho + launcher + icon.
set -e
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p ~/.local/bin ~/.local/share/applications ~/.local/share/icons/hicolor/512x512/apps
install -m 755 "$here/ferrolho" ~/.local/bin/ferrolho
install -m 644 "$here/ferrolho.png" ~/.local/share/icons/hicolor/512x512/apps/ferrolho.png
sed "s|^Exec=.*|Exec=$HOME/.local/bin/ferrolho app|" "$here/ferrolho.desktop" > ~/.local/share/applications/ferrolho.desktop
echo "Instalado. Procure 'Ferrolho' no menu de aplicativos, ou rode: ferrolho help (garanta que ~/.local/bin está no PATH)."
INST
  chmod +x "$d/install.sh"
  # Sem atributos estendidos do macOS: senão o tar do Linux avisa "Ignoring unknown extended header keyword" ao extrair.
  COPYFILE_DISABLE=1 tar --no-xattrs --no-mac-metadata -C "$T/linux-$arch" -czf "$OUT/ferrolho-linux-$arch.tar.gz" "ferrolho-${VERSION}"
done

echo "== browser extension"
# manifest.json in the repo must carry the app version, so the two never drift apart
MV="$(python3 -c 'import json;print(json.load(open("extension/manifest.json"))["version"])')"
[ "$MV" = "${VERSION#v}" ] || { echo "erro: extension/manifest.json está na versão $MV, mas o app é ${VERSION#v}"; exit 1; }
X="$T/ferrolho-extension"; mkdir -p "$X"
cp -R extension/. "$X/"
( cd "$T" && zip -qr "../ferrolho-extension.zip" ferrolho-extension )

echo "== browser extension (Firefox)"
XF="$T/ferrolho-extension-firefox"; mkdir -p "$XF"
cp -R extension/. "$XF/"
python3 - "$XF/manifest.json" <<'PY'
import json, sys
p = sys.argv[1]
m = json.load(open(p))
m.pop("minimum_chrome_version", None)
m["browser_specific_settings"] = {"gecko": {
    "id": "ferrolho@lvdamaceno.github.io",
    "strict_min_version": "115.0",
    "data_collection_permissions": {"required": ["none"]},
}}
json.dump(m, open(p, "w"), indent=2, ensure_ascii=False)
PY
( cd "$T" && zip -qr "../ferrolho-extension-firefox.zip" ferrolho-extension-firefox )

rm -rf "$T"
( cd "$OUT" && shasum -a 256 * > SHA256SUMS.txt )
ls -la "$OUT"
