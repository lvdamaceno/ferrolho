#!/usr/bin/env python3
"""Gera os manifestos de instalação pelo terminal a partir de uma release publicada.

Fonte única de versão e hashes: o SHA256SUMS.txt da release vX.Y.Z (ou um arquivo local).
Gera/atualiza:
  Formula/ferrolho.rb                      Homebrew (tap neste repositório)
  Casks/ferrolho-app.rb                    Homebrew Cask (app de duplo clique; brew install --cask ferrolho-app)
  bucket/ferrolho.json                     Scoop (bucket neste repositório)
  flake.nix                                Nix (nix run github:lvdamaceno/ferrolho)
  packaging/winget/manifests/...           winget (para enviar ao microsoft/winget-pkgs)
  packaging/aur/ferrolho-bin/              AUR (PKGBUILD + .SRCINFO)
  packaging/npm/package.json + checksums   npm (pacote `ferrolho`)

Uso:  python3 scripts/update_packaging.py              # versão do arquivo VERSION, hashes via `gh`
      python3 scripts/update_packaging.py 0.8.1 --sums caminho/SHA256SUMS.txt
Depois de gerar: revise `git diff`, commite e siga packaging/README.md para publicar nos canais externos.
"""
import argparse, base64, json, os, re, subprocess, sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
REPO = "lvdamaceno/ferrolho"
HOME = "https://lvdamaceno.github.io/ferrolho/"
DESC_PT = "Cofre local, criptografado e open source para variáveis de ambiente, chaves e senhas"
DESC_EN = "Local, encrypted, open-source vault for environment variables, keys and passwords"

ap = argparse.ArgumentParser()
ap.add_argument("version", nargs="?")
ap.add_argument("--sums", help="SHA256SUMS.txt local (senão baixa da release com o gh)")
a = ap.parse_args()
V = (a.version or open(os.path.join(ROOT, "VERSION")).read()).strip().lstrip("v")
if not re.fullmatch(r"\d+\.\d+\.\d+", V):
    sys.exit(f"versão inválida: {V}")
if a.sums:
    text = open(a.sums, encoding="utf-8").read()
else:
    text = subprocess.run(["gh", "release", "download", f"v{V}", "--repo", REPO, "-p", "SHA256SUMS.txt", "-O", "-"],
                          check=True, capture_output=True, text=True).stdout
H = {}
for line in text.splitlines():
    m = re.fullmatch(r"([0-9a-f]{64})\s+\*?(\S+)", line.strip())
    if m:
        H[m.group(2)] = m.group(1)
NEED = ["Ferrolho-macos.zip", "ferrolho-linux-amd64.tar.gz", "ferrolho-linux-arm64.tar.gz",
        "ferrolho-windows-amd64.zip", "ferrolho-windows-arm64.zip"]
missing = [n for n in NEED if n not in H]
if missing:
    sys.exit(f"SHA256SUMS.txt sem: {', '.join(missing)}")
BASE = f"https://github.com/{REPO}/releases/download/v{V}"
U = lambda n: f"{BASE}/{n}"
sri = lambda hx: "sha256-" + base64.b64encode(bytes.fromhex(hx)).decode()


def w(rel, content, mode=None):
    p = os.path.join(ROOT, rel)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, "w", encoding="utf-8").write(content)
    if mode:
        os.chmod(p, mode)
    print("  ", rel)


# ---------------------------------------------------------------- Homebrew
w("Formula/ferrolho.rb", f'''class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "{HOME}"
  url "{U("Ferrolho-macos.zip")}"
  sha256 "{H["Ferrolho-macos.zip"]}"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "{U("ferrolho-linux-arm64.tar.gz")}"
      sha256 "{H["ferrolho-linux-arm64.tar.gz"]}"
    end
    on_intel do
      url "{U("ferrolho-linux-amd64.tar.gz")}"
      sha256 "{H["ferrolho-linux-amd64.tar.gz"]}"
    end
  end

  def install
    # No macOS o zip traz o app e o binario na raiz; no Linux o Homebrew entra na pasta unica do tar.
    bin.install "ferrolho"
  end

  def caveats
    <<~EOS
      Abra a interface no navegador com:  ferrolho ui
      Open the web interface with:        ferrolho ui
    EOS
  end

  test do
    assert_match "ferrolho v#{{version}}", shell_output("#{{bin}}/ferrolho version")
  end
end
''')

# Cask: o app de duplo clique (o mesmo zip da fórmula). Token «ferrolho-app» para não colidir com a fórmula.
# Sem `zap`: nunca apagar ~/.ferrolho (é o cofre da pessoa). Sem remover a quarentena: o app ainda não é
# assinado, então o Gatekeeper avisa; a decisão de contorná-lo fica com quem instala (ver caveats).
w("Casks/ferrolho-app.rb", f'''cask "ferrolho-app" do
  version "{V}"
  sha256 "{H["Ferrolho-macos.zip"]}"

  url "https://github.com/lvdamaceno/ferrolho/releases/download/v#{{version}}/Ferrolho-macos.zip"
  name "Ferrolho"
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"

  # Um comando só: instalar o app traz também o `ferrolho` do terminal (a fórmula), sem disputar o mesmo arquivo.
  depends_on formula: "lvdamaceno/ferrolho/ferrolho"
  depends_on :macos

  app "Ferrolho.app"

  caveats <<~EOS
    O app ainda não é assinado pela Apple. Se o macOS bloquear a primeira abertura:
    Ajustes do Sistema > Privacidade e Segurança > "Abrir mesmo assim", ou rode:
      xattr -dr com.apple.quarantine /Applications/Ferrolho.app
    The app is not Apple-signed yet. If macOS blocks the first launch:
    System Settings > Privacy & Security > "Open Anyway", or run the command above.
    O comando `ferrolho` (terminal) vem junto, pela fórmula. / The `ferrolho` terminal command comes along, via the formula.
    Seu cofre fica em ~/.ferrolho e não é apagado ao desinstalar.
  EOS
end
''')

# ---------------------------------------------------------------- Scoop
scoop = {
    "version": V,
    "description": DESC_EN,
    "homepage": HOME,
    "license": "Apache-2.0",
    "architecture": {
        "64bit": {"url": U("ferrolho-windows-amd64.zip"), "hash": H["ferrolho-windows-amd64.zip"]},
        "arm64": {"url": U("ferrolho-windows-arm64.zip"), "hash": H["ferrolho-windows-arm64.zip"]},
    },
    "bin": "cli\\ferrolho.exe",
    "shortcuts": [["Ferrolho.exe", "Ferrolho"]],
    "checkver": {"github": f"https://github.com/{REPO}"},
    "autoupdate": {
        "architecture": {
            "64bit": {"url": f"https://github.com/{REPO}/releases/download/v$version/ferrolho-windows-amd64.zip"},
            "arm64": {"url": f"https://github.com/{REPO}/releases/download/v$version/ferrolho-windows-arm64.zip"},
        },
        "hash": {"url": f"https://github.com/{REPO}/releases/download/v$version/SHA256SUMS.txt"},
    },
}
w("bucket/ferrolho.json", json.dumps(scoop, indent=4, ensure_ascii=False) + "\n")

# ---------------------------------------------------------------- Nix
w("flake.nix", f'''{{
  description = "{DESC_EN}";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = {{ self, nixpkgs }}:
    let
      version = "{V}";
      sources = {{
        x86_64-linux = {{ url = "{U("ferrolho-linux-amd64.tar.gz")}"; hash = "{sri(H["ferrolho-linux-amd64.tar.gz"])}"; }};
        aarch64-linux = {{ url = "{U("ferrolho-linux-arm64.tar.gz")}"; hash = "{sri(H["ferrolho-linux-arm64.tar.gz"])}"; }};
        aarch64-darwin = {{ url = "{U("Ferrolho-macos.zip")}"; hash = "{sri(H["Ferrolho-macos.zip"])}"; }};
        x86_64-darwin = {{ url = "{U("Ferrolho-macos.zip")}"; hash = "{sri(H["Ferrolho-macos.zip"])}"; }};
      }};
      forAll = f: nixpkgs.lib.genAttrs (builtins.attrNames sources) (system: f nixpkgs.legacyPackages.${{system}} system);
    in {{
      packages = forAll (pkgs: system: {{
        default = pkgs.stdenvNoCC.mkDerivation {{
          pname = "ferrolho";
          inherit version;
          src = pkgs.fetchurl sources.${{system}};
          nativeBuildInputs = pkgs.lib.optionals pkgs.stdenv.isDarwin [ pkgs.unzip ];
          sourceRoot = ".";
          installPhase = ''
            install -Dm755 ${{if pkgs.stdenv.isDarwin then "ferrolho" else "ferrolho-v${{version}}/ferrolho"}} $out/bin/ferrolho
          '';
          meta = {{
            description = "{DESC_EN}";
            homepage = "{HOME}";
            license = pkgs.lib.licenses.asl20;
            mainProgram = "ferrolho";
            platforms = builtins.attrNames sources;
          }};
        }};
      }});

      apps = forAll (pkgs: system: {{
        default = {{ type = "app"; program = "${{self.packages.${{system}}.default}}/bin/ferrolho"; }};
      }});
    }};
}}
''')

# ---------------------------------------------------------------- winget
PID = "lvdamaceno.Ferrolho"
wd = f"packaging/winget/manifests/l/lvdamaceno/Ferrolho/{V}"
w(f"{wd}/{PID}.yaml", f'''# yaml-language-server: $schema=https://aka.ms/winget-manifest.version.1.6.0.schema.json
PackageIdentifier: {PID}
PackageVersion: {V}
DefaultLocale: en-US
ManifestType: version
ManifestVersion: 1.6.0
''')
inst = ""
for arch, name in (("x64", "ferrolho-windows-amd64.zip"), ("arm64", "ferrolho-windows-arm64.zip")):
    inst += f'''  - Architecture: {arch}
    InstallerUrl: {U(name)}
    InstallerSha256: {H[name].upper()}
'''
w(f"{wd}/{PID}.installer.yaml", f'''# yaml-language-server: $schema=https://aka.ms/winget-manifest.installer.1.6.0.schema.json
PackageIdentifier: {PID}
PackageVersion: {V}
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
  - RelativeFilePath: cli\\ferrolho.exe
    PortableCommandAlias: ferrolho
Commands:
  - ferrolho
Installers:
{inst}ManifestType: installer
ManifestVersion: 1.6.0
''')
w(f"{wd}/{PID}.locale.en-US.yaml", f'''# yaml-language-server: $schema=https://aka.ms/winget-manifest.defaultLocale.1.6.0.schema.json
PackageIdentifier: {PID}
PackageVersion: {V}
PackageLocale: en-US
Publisher: lvdamaceno
PublisherUrl: https://github.com/lvdamaceno
PackageName: Ferrolho
PackageUrl: {HOME}
License: Apache-2.0
LicenseUrl: https://github.com/{REPO}/blob/main/LICENSE
ShortDescription: {DESC_EN}
Description: Ferrolho keeps passwords, Wi-Fi, cards and environment variables in an encrypted vault on your computer. No account, no server, no telemetry. Run `ferrolho ui` to open the interface in your browser.
Moniker: ferrolho
Tags:
  - vault
  - password-manager
  - secrets
  - environment-variables
  - open-source
ReleaseNotesUrl: https://github.com/{REPO}/releases/tag/v{V}
ManifestType: defaultLocale
ManifestVersion: 1.6.0
''')

# ---------------------------------------------------------------- AUR
w("packaging/aur/ferrolho-bin/PKGBUILD", f'''# Maintainer: lvdamaceno
pkgname=ferrolho-bin
pkgver={V}
pkgrel=1
pkgdesc="{DESC_EN}"
arch=('x86_64' 'aarch64')
url="{HOME}"
license=('Apache-2.0')
provides=('ferrolho')
conflicts=('ferrolho')
source_x86_64=("ferrolho-$pkgver-amd64.tar.gz::https://github.com/{REPO}/releases/download/v$pkgver/ferrolho-linux-amd64.tar.gz")
source_aarch64=("ferrolho-$pkgver-arm64.tar.gz::https://github.com/{REPO}/releases/download/v$pkgver/ferrolho-linux-arm64.tar.gz")
sha256sums_x86_64=('{H["ferrolho-linux-amd64.tar.gz"]}')
sha256sums_aarch64=('{H["ferrolho-linux-arm64.tar.gz"]}')

package() {{
  install -Dm755 "$srcdir/ferrolho-v$pkgver/ferrolho" "$pkgdir/usr/bin/ferrolho"
}}
''')
w("packaging/aur/ferrolho-bin/.SRCINFO", f'''pkgbase = ferrolho-bin
	pkgdesc = {DESC_EN}
	pkgver = {V}
	pkgrel = 1
	url = {HOME}
	arch = x86_64
	arch = aarch64
	license = Apache-2.0
	provides = ferrolho
	conflicts = ferrolho
	source_x86_64 = ferrolho-{V}-amd64.tar.gz::https://github.com/{REPO}/releases/download/v{V}/ferrolho-linux-amd64.tar.gz
	sha256sums_x86_64 = {H["ferrolho-linux-amd64.tar.gz"]}
	source_aarch64 = ferrolho-{V}-arm64.tar.gz::https://github.com/{REPO}/releases/download/v{V}/ferrolho-linux-arm64.tar.gz
	sha256sums_aarch64 = {H["ferrolho-linux-arm64.tar.gz"]}

pkgname = ferrolho-bin
''')

# ---------------------------------------------------------------- npm
pj_path = os.path.join(ROOT, "packaging/npm/package.json")
pj = json.load(open(pj_path, encoding="utf-8"))
pj["version"] = V
w("packaging/npm/package.json", json.dumps(pj, indent=2, ensure_ascii=False) + "\n")
w("packaging/npm/checksums.json", json.dumps({"version": V, "assets": {n: H[n] for n in NEED}}, indent=2) + "\n")

print(f"\nOK: manifestos da v{V} gerados. Próximo passo: packaging/README.md")
