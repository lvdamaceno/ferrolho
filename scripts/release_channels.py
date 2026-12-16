#!/usr/bin/env python3
"""Propaga uma release já publicada no GitHub para todos os canais de instalação.

Passos (por padrão só mostra o que faria; use --go para executar):
  1. update_packaging.py  → Formula/, bucket/, flake.nix, packaging/{winget,aur,npm}
  2. update_stats.py      → docs/stats.json (números da landing)
  3. commit + push em main (Homebrew, Scoop e Nix passam a enxergar a versão nova)
  4. winget: fork lvdamaceno/winget-pkgs → branch → PR em microsoft/winget-pkgs
  5. npm: NÃO é feito aqui. O workflow publish-npm.yml publica sozinho quando a release sai
     (trusted publishing). Aqui só conferimos o resultado, se já estiver no ar.

Uso:  python3 scripts/release_channels.py vX.Y.Z [--go] [--skip-winget]
Requer: gh autenticado, git, python3. Os commits do fork do winget usam o e-mail noreply do GitHub.
"""
import argparse, os, shutil, subprocess, sys, tempfile

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
OWNER = "lvdamaceno"
ap = argparse.ArgumentParser()
ap.add_argument("tag")
ap.add_argument("--go", action="store_true", help="executa de verdade (sem isso, é simulação)")
ap.add_argument("--skip-winget", action="store_true")
a = ap.parse_args()
TAG = a.tag if a.tag.startswith("v") else "v" + a.tag
V = TAG[1:]


def sh(cmd, cwd=ROOT, check=True, show=True):
    if show:
        print("  $", " ".join(cmd))
    if not a.go and show:  # simulação: só consultas (show=False) rodam; tudo que altera algo só é mostrado
        return ""
    r = subprocess.run(cmd, cwd=cwd, text=True, capture_output=True)
    if check and r.returncode:
        sys.exit(f"falhou: {' '.join(cmd)}\n{r.stdout}{r.stderr}")
    return r.stdout.strip()


print(f"Release {TAG} — {'EXECUTANDO' if a.go else 'simulação (use --go)'}")
if sh(["gh", "release", "view", TAG, "--json", "tagName", "--jq", ".tagName"], show=False, check=False) != TAG:
    sys.exit(f"a release {TAG} não existe no GitHub (publique-a antes)")
if open(os.path.join(ROOT, "VERSION")).read().strip().lstrip("v") != V:
    sys.exit("o arquivo VERSION não bate com a tag")
if sh(["git", "status", "--porcelain"], show=False):
    sys.exit("há mudanças não commitadas; commite ou guarde antes")

print("1) manifestos")
sh(["python3", "scripts/update_packaging.py", V])
print("2) números da landing")
sh(["python3", "scripts/update_stats.py"], check=False)
print("3) commit e push em main")
sh(["git", "add", "Formula", "Casks", "bucket", "flake.nix", "packaging", "docs/stats.json"])
if sh(["git", "status", "--porcelain"], show=False):
    sh(["git", "commit", "-q", "-m", f"Canais de instalação: manifestos da versão {V}\n\nCo-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>"])
    sh(["git", "push", "-q", "origin", "main"])
else:
    print("   (nada mudou)")

if not a.skip_winget:
    print("4) winget")
    manifests = os.path.join(ROOT, "packaging/winget/manifests/l/lvdamaceno/Ferrolho", V)
    if not os.path.isdir(manifests):
        sys.exit("manifestos do winget não foram gerados")
    existing = sh(["gh", "pr", "list", "--repo", "microsoft/winget-pkgs", "--author", OWNER, "--search", f"lvdamaceno.Ferrolho version {V}", "--json", "number", "--jq", ".[0].number"], show=False, check=False)
    if existing:
        print(f"   já existe o PR #{existing}")
    elif a.go:
        sh(["gh", "repo", "fork", "microsoft/winget-pkgs", "--clone=false"], check=False)
        tmp = tempfile.mkdtemp(prefix="wg-")
        try:
            fork = f"https://github.com/{OWNER}/winget-pkgs.git"
            sh(["git", "clone", "-q", "--depth", "1", "--filter=blob:none", "--sparse", fork, tmp + "/wg"])
            wg = tmp + "/wg"
            sh(["git", "sparse-checkout", "set", "manifests/l"], cwd=wg)
            sh(["git", "fetch", "-q", "https://github.com/microsoft/winget-pkgs.git", "master", "--depth", "1"], cwd=wg)
            br = f"lvdamaceno.Ferrolho-{V}"
            sh(["git", "checkout", "-q", "-b", br, "FETCH_HEAD"], cwd=wg)
            dest = os.path.join(wg, "manifests/l/lvdamaceno/Ferrolho")
            os.makedirs(dest, exist_ok=True)
            shutil.copytree(manifests, os.path.join(dest, V))
            sh(["git", "add", "manifests"], cwd=wg)
            kind = "New version" if os.path.isdir(os.path.join(wg, "manifests/l/lvdamaceno/Ferrolho")) and len(os.listdir(dest)) > 1 else "New package"
            title = f"{kind}: lvdamaceno.Ferrolho version {V}"
            sh(["git", "-c", f"user.name={OWNER}", "-c", f"user.email={OWNER}@users.noreply.github.com", "commit", "-q", "-m", title], cwd=wg)
            sh(["git", "push", "-q", "origin", br], cwd=wg)
            body = f"Ferrolho {V}: local, encrypted, open-source vault (CLI + web UI). Portable zips from the official GitHub release; SHA-256 from its SHA256SUMS.txt.\n\nhttps://lvdamaceno.github.io/ferrolho/ — https://github.com/{OWNER}/ferrolho (Apache-2.0)"
            print("  ", sh(["gh", "pr", "create", "--repo", "microsoft/winget-pkgs", "--base", "master", "--head", f"{OWNER}:{br}", "--title", title, "--body", body], cwd=wg))
        finally:
            shutil.rmtree(tmp, ignore_errors=True)
    else:
        print("   (abriria o PR no microsoft/winget-pkgs)")

print("5) npm")
print("   publicado pelo workflow publish-npm.yml (acompanhe em Actions). Conferir depois:  npm view ferrolho version")
print("Pronto." if a.go else "Simulação concluída; rode de novo com --go.")
