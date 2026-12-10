#!/usr/bin/env bash
# Builds distributable packages into dist/:
#   (file names carry no version so releases/latest/download/<name> stays stable)
#   Ferrolho-macos.zip          Ferrolho.app (double-click) + `ferrolho` CLI, universal (Apple Silicon + Intel)
#   ferrolho-windows-*.zip     Ferrolho.exe (double-click, no console) + ferrolho.exe (CLI)
#   ferrolho-linux-*.tar.gz   ferrolho (CLI + `ferrolho app`) + .desktop launcher + icon
# Run on a Mac with the Xcode Command Line Tools (needed for the Touch ID build).
set -euo pipefail
cd "$(dirname "$0")/.."
VERSION="${1:-$(git describe --tags --always 2>/dev/null || echo 0.1.0)}"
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
<key>LSUIElement</key><true/>
<key>NSHighResolutionCapable</key><true/>
<key>NSFaceIDUsageDescription</key><string>Destravar o cofre com Touch ID</string>
</dict></plist>
PLIST
codesign --force --deep --sign - "$APP" >/dev/null 2>&1 || echo "(aviso: codesign ad-hoc falhou)"
cp "$T/ferrolho-mac" "$T/mac/ferrolho"
cat > "$T/mac/LEIA-ME.txt" <<TXT
Ferrolho ${VERSION} (macOS)
1. Arraste Ferrolho.app para a pasta Aplicativos e abra com duplo clique (o navegador abre sozinho).
   Na primeira vez, se o macOS avisar que o app é de um desenvolvedor não identificado: clique com o botão
   direito > Abrir > Abrir (ou Ajustes do Sistema > Privacidade e Segurança > Abrir mesmo assim).
2. Para encerrar: Configurações > Sair do Ferrolho.
3. Linha de comando (opcional): copie o arquivo "ferrolho" para /usr/local/bin e use "ferrolho help".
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
  Para encerrar: Configurações > Sair do Ferrolho.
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
  tar -C "$T/linux-$arch" -czf "$OUT/ferrolho-linux-$arch.tar.gz" "ferrolho-${VERSION}"
done

rm -rf "$T"
( cd "$OUT" && shasum -a 256 * > SHA256SUMS.txt )
ls -la "$OUT"
