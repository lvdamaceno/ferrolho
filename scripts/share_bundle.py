#!/usr/bin/env python3
"""Gera o pacote offline da Troca segura (docs/share.html + scripts), para abrir do disco, sem rede.

Por que existe: na página hospedada, a política (CSP) e os hashes SRI dos scripts vêm no mesmo HTML que
eles protegem. Quem quiser conferir de forma independente baixa este pacote, verifica a PROCEDÊNCIA dele
(atestado de build do GitHub, feito pelo workflow share-bundle.yml, sem chave privada guardada por ninguém)
e abre o share.html direto do disco.

Uso:  python3 scripts/share_bundle.py [--out dist] [--version X.Y.Z]

Gera, em --out, ferrolho-troca-segura.zip: pasta ferrolho-troca-segura/ com share.html, share.js,
share-kdf.js, share-crypto.js, SHA256SUMS e LEIA-ME.txt. O conteúdo é determinístico (mesma entrada = mesmos arquivos e mesmo SHA256SUMS). O share.html do
pacote difere do hospedado só no que impede abrir de file:// (SRI/crossorigin, manifest e o script
inline); a política CSP é a mesma.

Verificação de procedência (resumo; passo a passo no LEIA-ME.txt do pacote):
  gh attestation verify ferrolho-troca-segura.zip --repo lvdamaceno/ferrolho \\
      --signer-workflow lvdamaceno/ferrolho/.github/workflows/share-bundle.yml
"""
import argparse, base64, hashlib, os, re, sys, zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DOCS = os.path.join(ROOT, "docs")
FOLDER = "ferrolho-troca-segura"
FILES = ["share.html", "share-kdf.js", "share-crypto.js", "share.js", "icon.png"]  # icon.png: a página o usa (<img> e ícone da aba)
FIXED_TIME = (2026, 1, 1, 0, 0, 0)  # data fixa: o zip é reprodutível

README = """FERROLHO · TROCA SEGURA · PACOTE OFFLINE v{v}
=========================================================

Este pacote tem a página de Troca segura (share.html) e os três scripts que ela usa.
Serve para você conferir, de forma independente do site, que o código foi gerado pelo
projeto, e para usar a troca sem rede.

COMO ABRIR
  Dê duplo clique em share.html (abre no navegador). Nada é enviado à rede: a página tem
  uma política que proíbe qualquer conexão (connect-src 'none').

COMO VERIFICAR ANTES DE ABRIR (recomendado)
  O pacote é gerado pelo workflow do GitHub Actions do projeto, que registra um ATESTADO de
  procedência (Sigstore): prova que este arquivo exato saiu daquele workflow, deste repositório,
  sem nenhuma chave privada guardada por alguém. Você precisa do GitHub CLI (https://cli.github.com):
    1. Baixe ferrolho-troca-segura.zip da página de versões do projeto (ainda sem descompactar).
    2. Rode:
         gh attestation verify ferrolho-troca-segura.zip --repo lvdamaceno/ferrolho \\
             --signer-workflow lvdamaceno/ferrolho/.github/workflows/share-bundle.yml
       Deve terminar com «Verification succeeded!». Qualquer outra resposta significa que o
       arquivo NÃO foi gerado pelo projeto (ou foi alterado): não abra.
    3. Só então descompacte. Dentro, SHA256SUMS lista o hash de cada arquivo:
         shasum -a 256 -c SHA256SUMS
  Também dá para gerar o pacote você mesmo, a partir do código-fonte da versão (python3 scripts/share_bundle.py),
  e comparar o SHA256SUMS dele com o do pacote baixado (o conteúdo é determinístico).

IMPORTANTE
  Mudar qualquer byte do .zip invalida a verificação. O atestado prova de onde o pacote veio,
  não que ele não tem bugs: o código é aberto, em https://github.com/lvdamaceno/ferrolho.
  A confiança fica no GitHub (identidade do workflow); isso é diferente de uma chave sua.

----------------------------------------------------------------------------------------

FERROLHO · SECURE SWAP · OFFLINE PACKAGE v{v}

This package holds the Secure swap page (share.html) and the three scripts it uses. Use it to
check, independently of the website, that the code was built by the project, and to use the swap
with no network.

OPEN: double-click share.html. Nothing is sent over the network (the page's policy forbids any
connection: connect-src 'none').

VERIFY BEFORE OPENING (recommended): the package is built by the project's GitHub Actions workflow,
which records a provenance ATTESTATION (Sigstore): proof that this exact file came out of that
workflow, from this repository, with no private key kept by anyone. You need the GitHub CLI:
  1. Download ferrolho-troca-segura.zip from the project's releases page (do not unzip yet).
  2. Run:
       gh attestation verify ferrolho-troca-segura.zip --repo lvdamaceno/ferrolho \\
           --signer-workflow lvdamaceno/ferrolho/.github/workflows/share-bundle.yml
     It must end with "Verification succeeded!". Anything else means the file was NOT built by the
     project (or was changed): do not open it.
  3. Only then unzip. Inside, SHA256SUMS lists each file's hash:  shasum -a 256 -c SHA256SUMS
You can also build the package yourself from the version's source (python3 scripts/share_bundle.py)
and compare its SHA256SUMS with the downloaded package's (the content is deterministic).

Changing any byte of the .zip breaks the verification. The attestation proves where the package
came from, not that it has no bugs: the code is open at https://github.com/lvdamaceno/ferrolho.
Trust rests on GitHub (the workflow identity), which is different from a key of the maintainer's.
"""


def sha256(b):
    return hashlib.sha256(b).hexdigest()


def offline_html(html):
    """Ajusta o share.html para abrir direto do disco (file://). Lá o navegador trata cada arquivo como origem
    «null» e bloqueia scripts com SRI/crossorigin (exigem CORS), então no pacote a integridade vem da assinatura
    do zip e do SHA256SUMS, e não do SRI. Também tira o <link rel=manifest> e o apple-touch-icon (inexistentes no pacote) e o
    script inline do botão de compartilhar (a política da página já o bloqueia). A política (CSP) não muda."""
    html = re.sub(r'( integrity="[^"]*")|( crossorigin="[^"]*")', "", html)
    html = re.sub(r'<link rel="(?:manifest|apple-touch-icon)"[^>]*>', "", html)
    html = re.sub(r"<script>(?:(?!</script>).)*</script>", "", html, flags=re.S)
    if re.search(r"integrity=|crossorigin=|<script>|rel=\"manifest\"|apple-touch-icon", html):
        sys.exit("share.html: sobrou algo que quebra a abertura offline")
    return html


def build(out, version):
    os.makedirs(out, exist_ok=True)
    blobs = {}
    for f in FILES:
        with open(os.path.join(DOCS, f), "rb") as fh:
            blobs[f] = fh.read()
    # o pacote só vale se a página ainda referencia os hashes SRI corretos dos scripts
    html = blobs["share.html"].decode()
    for f in ("share-kdf.js", "share-crypto.js", "share.js"):
        want = "sha384-" + base64.b64encode(hashlib.sha384(blobs[f]).digest()).decode()
        m = re.search(r'<script src="%s" integrity="([^"]+)"' % re.escape(f), html)
        if not m or m.group(1) != want:
            sys.exit(f"docs/share.html não tem o SRI atual de {f}: rode scripts/share-sri.sh antes")
    blobs["share.html"] = offline_html(html).encode()
    sums = "".join(f"{sha256(blobs[f])}  {f}\n" for f in FILES).encode()
    readme = README.format(v=version).encode()
    zpath = os.path.join(out, FOLDER + ".zip")
    with zipfile.ZipFile(zpath, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for name, data in sorted({**blobs, "SHA256SUMS": sums, "LEIA-ME.txt": readme}.items()):
            zi = zipfile.ZipInfo(f"{FOLDER}/{name}", FIXED_TIME)
            zi.compress_type = zipfile.ZIP_DEFLATED
            zi.external_attr = 0o644 << 16
            z.writestr(zi, data)
    return zpath


if __name__ == "__main__":
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--out", default=os.path.join(ROOT, "dist"))
    ap.add_argument("--version", default=open(os.path.join(ROOT, "VERSION")).read().strip())
    a = ap.parse_args()
    z = build(a.out, a.version)
    print("pacote:", z)
