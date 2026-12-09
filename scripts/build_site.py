#!/usr/bin/env python3
"""Builds docs/index.html (the GitHub Pages guide) from scripts/guide_content.py."""
import html, json, os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
import guide_content as g


def inline(x):
    x = html.escape(x, quote=False)
    x = re.sub(r"\*\*([^*]+)\*\*", r"<b>\1</b>", x)
    x = re.sub(r"`([^`]+)`", r"<code>\1</code>", x)
    x = re.sub(r"(?<!\*)\*([^*\s][^*]*)\*(?!\*)", r"<em>\1</em>", x)
    return x


def block(it, lang):
    k = it["t"]
    if k == "p":
        return f"<p>{inline(it['x'])}</p>"
    if k == "tip":
        return f"<div class='tip'>💡 {inline(it['x'])}</div>"
    if k == "code":
        return f"<pre><code>{html.escape(it['x'])}</code></pre>"
    if k == "img":
        s = f"screenshots/{lang}-{it['src']}.jpg"
        return (f"<figure><a href='{s}'><img loading='lazy' src='{s}' alt='{html.escape(it['alt'])}'></a>"
                f"<figcaption>{html.escape(it['alt'])}</figcaption></figure>")
    rows = "".join(f"<div class='row'><code>{html.escape(a)}</code><span>{inline(b)}</span></div>" for a, b in it["rows"])
    return f"<div class='tbl'>{rows}</div>"


def pane(lang, tab, secs):
    toc = "".join(f"<a href='#{lang}-{tab}-{s['id']}'>{i}. {html.escape(s['title'])}</a>" for i, s in enumerate(secs, 1))
    body = "".join(
        f"<section id='{lang}-{tab}-{s['id']}'><h2>{i}. {html.escape(s['title'])}</h2>"
        f"{''.join(block(it, lang) for it in s['items'])}</section>" for i, s in enumerate(secs, 1))
    return f"<div class='pane' data-lang='{lang}' data-tab='{tab}'><aside><nav>{toc}</nav></aside><div class='main'>{body}</div></div>"


TX = {
    "pt": ["Guia do Ferrolho", "Cofre local, criptografado e open source para variáveis, chaves e segredos.",
           "Interface (com imagens)", "Linha de comando (CLI)", "Código-fonte e downloads"],
    "en": ["Ferrolho guide", "A local, encrypted, open-source vault for environment variables, keys and secrets.",
           "Interface (with pictures)", "Command line (CLI)", "Source code and downloads"],
}
panes = "".join(pane("pt", "ui", g.ui_pt) + pane("pt", "cli", g.pt) + pane("en", "ui", g.ui_en) + pane("en", "cli", g.en))

CSS = """
:root{--bg:#f6f7f9;--sf:#fff;--sf2:#eef0f4;--tx:#101828;--mu:#667085;--ln:#e4e7ec;--ac:#4f46e5;--acs:#eef0ff}
@media (prefers-color-scheme:dark){:root{--bg:#0c0e13;--sf:#14171e;--sf2:#1b1f28;--tx:#eceef3;--mu:#9aa3b2;--ln:#262b36;--ac:#8b85ff;--acs:#1e2040}}
*{box-sizing:border-box}body{margin:0;font:15px/1.65 -apple-system,BlinkMacSystemFont,"Segoe UI",Inter,sans-serif;background:var(--bg);color:var(--tx)}
header{display:flex;align-items:center;gap:14px;padding:14px 24px;border-bottom:1px solid var(--ln);background:var(--sf);position:sticky;top:0;z-index:5;flex-wrap:wrap}
header img{width:38px;height:38px;border-radius:9px}header h1{font-size:17px;margin:0}header .sp{flex:1}
.btn{border:1px solid var(--ln);background:var(--sf);color:var(--tx);padding:6px 12px;border-radius:8px;font:inherit;font-size:13px;cursor:pointer;text-decoration:none}.btn.on{background:var(--acs);color:var(--ac);border-color:var(--ac)}
.hero{max-width:1180px;margin:30px auto 8px;padding:0 24px}.hero h1{margin:0;font-size:30px;letter-spacing:-.02em}.hero p{color:var(--mu);margin:6px 0 16px;font-size:16px}
.tabs{display:flex;gap:6px;margin:0 0 18px;border-bottom:1px solid var(--ln)}.tabs button{border:0;background:none;color:var(--mu);padding:10px 14px;font:600 14px inherit;cursor:pointer;border-bottom:2px solid transparent;margin-bottom:-1px}.tabs button.on{color:var(--ac);border-color:var(--ac)}
.pane{display:none;max-width:1180px;margin:0 auto;padding:0 24px 80px;grid-template-columns:240px minmax(0,1fr);gap:40px}.pane.show{display:grid}
aside nav{position:sticky;top:76px;display:flex;flex-direction:column;gap:2px;max-height:calc(100vh - 100px);overflow:auto}aside a{color:var(--mu);text-decoration:none;font-size:13px;padding:6px 10px;border-radius:8px}aside a:hover{background:var(--sf2);color:var(--tx)}
section{margin-bottom:42px;scroll-margin-top:76px}h2{font-size:22px;letter-spacing:-.01em;margin:0 0 14px}
code{font:12.5px ui-monospace,SFMono-Regular,Menlo,monospace;background:var(--sf2);border:1px solid var(--ln);border-radius:6px;padding:1px 6px}
pre{margin:0 0 16px;padding:14px;background:var(--sf2);border:1px solid var(--ln);border-radius:10px;overflow:auto}pre code{background:none;border:0;padding:0;font-size:13px;line-height:1.6}
.tip{background:var(--acs);border-radius:10px;padding:12px 14px;margin:0 0 16px}
.tbl{border:1px solid var(--ln);border-radius:10px;background:var(--sf);margin:0 0 16px;overflow:hidden}.row{display:grid;grid-template-columns:minmax(150px,2fr) 3fr;gap:14px;padding:10px 14px;border-top:1px solid var(--ln);font-size:14px}.row:first-child{border:0}.row code{color:var(--ac);background:none;border:0;word-break:break-word}
figure{margin:6px 0 20px}figure img{width:100%;height:auto;display:block;border:1px solid var(--ln);border-radius:12px;box-shadow:0 8px 28px rgba(0,0,0,.2)}figcaption{text-align:center;color:var(--mu);font-size:13px;margin-top:8px}
@media (max-width:860px){.pane.show{display:block}aside{display:none}.row{grid-template-columns:1fr}}
"""

JS = """
var TX=__TX__;
var L=(navigator.language||'pt').toLowerCase().indexOf('pt')===0?'pt':'en',B='ui';
function show(){
  document.documentElement.lang=L==='pt'?'pt-BR':'en';
  var x=TX[L];document.getElementById('t').textContent=x[0];document.getElementById('s').textContent=x[1];
  document.getElementById('tui').textContent=x[2];document.getElementById('tcli').textContent=x[3];document.getElementById('repo').textContent=x[4];
  document.querySelectorAll('.pane').forEach(function(p){p.classList.toggle('show',p.dataset.lang===L&&p.dataset.tab===B)});
  document.querySelectorAll('[data-l]').forEach(function(b){b.classList.toggle('on',b.dataset.l===L)});
  document.querySelectorAll('[data-t]').forEach(function(b){b.classList.toggle('on',b.dataset.t===B)});
}
document.querySelectorAll('[data-l]').forEach(function(b){b.onclick=function(){L=b.dataset.l;show()}});
document.querySelectorAll('[data-t]').forEach(function(b){b.onclick=function(){B=b.dataset.t;show()}});
show();
""".replace("__TX__", json.dumps(TX, ensure_ascii=False))

page = f"""<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Ferrolho — Guia / Guide</title>
<meta name="description" content="Guia do Ferrolho: cofre local e open source para variáveis de ambiente e segredos.">
<link rel="icon" href="icon.png"><style>{CSS}</style></head><body>
<header><img src="icon.png" alt="Ferrolho"><h1>Ferrolho</h1><span class="sp"></span>
<button class="btn on" data-l="pt">Português</button><button class="btn" data-l="en">English</button>
<a class="btn" id="repo" href="https://github.com/lvdamaceno/ferrolho">GitHub</a></header>
<div class="hero"><h1 id="t"></h1><p id="s"></p>
<div class="tabs"><button class="on" data-t="ui" id="tui"></button><button data-t="cli" id="tcli"></button></div></div>
{panes}
<script>{JS}</script></body></html>"""

out = os.path.join(here, "..", "docs", "index.html")
open(out, "w", encoding="utf-8").write(page)
print("wrote", os.path.normpath(out), len(page) // 1024, "KB")
