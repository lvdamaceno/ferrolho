#!/usr/bin/env python3
"""Grava docs/stats.json com números públicos do GitHub (downloads, versões, estrelas).

A landing lê só esse arquivo (mesma origem): o visitante não chama nenhum serviço externo.
Uso: python3 scripts/update_stats.py   (precisa do `gh` autenticado). Rode depois de publicar uma versão.
"""
import json, os, subprocess, datetime

here = os.path.dirname(os.path.abspath(__file__))
def gh(*a):
    return subprocess.run(["gh", *a], check=True, capture_output=True, text=True).stdout

repo = gh("repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner").strip()
rows = [json.loads(l) for l in gh("api", "--paginate", f"repos/{repo}/releases",
        "--jq", ".[] | select(.draft|not) | {d:([.assets[].download_count]|add // 0)}").splitlines() if l.strip()]
info = json.loads(gh("api", f"repos/{repo}"))
out = {"downloads": sum(r["d"] for r in rows), "releases": len(rows),
       "stars": info["stargazers_count"], "updated": datetime.date.today().isoformat()}
path = os.path.join(here, "..", "docs", "stats.json")
open(path, "w").write(json.dumps(out, indent=2) + "\n")
print(out)
