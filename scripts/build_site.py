#!/usr/bin/env python3
"""Builds docs/index.html (the GitHub Pages guide) from scripts/guide_content.py."""
import html, json, os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
import guide_content as g
import analysis_render as ar


def inline(x):
    x = html.escape(x, quote=False)
    x = re.sub(r"\*\*([^*]+)\*\*", r"<b>\1</b>", x)
    x = re.sub(r"`([^`]+)`", r"<code>\1</code>", x)
    x = re.sub(r"(?<!\*)\*([^*\s][^*]*)\*(?!\*)", r"<em>\1</em>", x)
    return x


def jpg_size(path):
    """Width/height of a JPEG (so <img> reserves its space and anchors do not jump)."""
    import struct
    with open(path, "rb") as f:
        f.read(2)
        while True:
            b = f.read(1)
            while b and b != b"\xff":
                b = f.read(1)
            m = f.read(1)
            while m == b"\xff":
                m = f.read(1)
            if m and 0xC0 <= m[0] <= 0xCF and m[0] not in (0xC4, 0xC8, 0xCC):
                f.read(3)
                h, w = struct.unpack(">HH", f.read(4))
                return w, h
            n = struct.unpack(">H", f.read(2))[0]
            f.seek(n - 2, 1)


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
        w, h = jpg_size(os.path.join(here, "..", "docs", s))
        return (f"<figure><a href='{s}'><img loading='lazy' src='{s}' width='{w}' height='{h}' alt='{html.escape(it['alt'])}'></a>"
                f"<figcaption>{html.escape(it['alt'])}</figcaption></figure>")
    rows = "".join(f"<div class='row'><code>{html.escape(a)}</code><span>{inline(b)}</span></div>" for a, b in it["rows"])
    return f"<div class='tbl'>{rows}</div>"


def pane(lang, tab, secs):
    toc = "".join(f"<a href='#{lang}-{tab}-{s['id']}'>{i}. {html.escape(s['title'])}</a>" for i, s in enumerate(secs, 1))
    body = "".join(
        f"<section id='{lang}-{tab}-{s['id']}'><h2>{i}. {html.escape(s['title'])}</h2>"
        f"{''.join(block(it, lang) for it in s['items'])}</section>" for i, s in enumerate(secs, 1))
    return f"<div class='pane' data-lang='{lang}' data-tab='{tab}'><aside><nav>{toc}</nav></aside><div class='main'>{body}</div></div>"


THEME_JS = "try{var th=localStorage.getItem('ft')||'light';document.documentElement.dataset.theme=th}catch(e){}"
TX = {
    "pt": ["Guia do Ferrolho", "Cofre local, criptografado e open source para variáveis, chaves e segredos.",
           "Interface (com imagens)", "Linha de comando (CLI)", "Código-fonte e downloads", "Análise técnica"],
    "en": ["Ferrolho guide", "A local, encrypted, open-source vault for environment variables, keys and secrets.",
           "Interface (with pictures)", "Command line (CLI)", "Source code and downloads", "Technical analysis"],
}
panes = "".join(pane("pt", "ui", g.ui_pt) + pane("pt", "cli", g.pt) + ar.site_pane("pt") + pane("en", "ui", g.ui_en) + pane("en", "cli", g.en) + ar.site_pane("en"))

CSS = ar.SITE_CSS + """
:root{color-scheme:light;--bg:#f6f7f9;--sf:#fff;--sf2:#eef0f4;--tx:#101828;--mu:#667085;--ln:#e4e7ec;--ac:#c8370d;--acs:#fdeee8}
:root[data-theme=dark]{color-scheme:dark;--bg:#0c0e13;--sf:#14171e;--sf2:#1b1f28;--tx:#eceef3;--mu:#9aa3b2;--ln:#262b36;--ac:#ff8a63;--acs:#3a1e14}
*{box-sizing:border-box}body{margin:0;font:16px/1.7 -apple-system,BlinkMacSystemFont,"Segoe UI",Inter,sans-serif;background:var(--bg);color:var(--tx)}
.btn{border:1px solid var(--ln);background:var(--sf);color:var(--tx);padding:6px 12px;border-radius:8px;font:inherit;font-size:13px;cursor:pointer;text-decoration:none}.btn.on{background:var(--acs);color:var(--ac);border-color:var(--ac)}
.hero{max-width:1180px;margin:30px auto 8px;padding:0 24px}.hero h1{margin:0;font-size:30px;letter-spacing:-.02em}.hero p{color:var(--mu);margin:6px 0 16px;font-size:16px}
.tabs{display:flex;gap:6px;margin:0 0 18px;border-bottom:1px solid var(--ln)}.tabs button{border:0;background:none;color:var(--mu);padding:10px 14px;font:600 15px inherit;cursor:pointer;border-bottom:2px solid transparent;margin-bottom:-1px}.tabs button.on{color:var(--ac);border-color:var(--ac)}
.pane{display:none;max-width:1180px;margin:0 auto;padding:0 24px 80px;grid-template-columns:240px minmax(0,1fr);gap:40px}.pane.show{display:grid}
aside nav{position:sticky;top:76px;display:flex;flex-direction:column;gap:2px;max-height:calc(100vh - 100px);overflow:auto}aside a{color:var(--mu);text-decoration:none;font-size:14px;padding:6px 10px;border-radius:8px}aside a:hover{background:var(--sf2);color:var(--tx)}
section{margin-bottom:42px;scroll-margin-top:76px}h2{font-size:22px;letter-spacing:-.01em;margin:0 0 14px}
code{font:13.5px ui-monospace,SFMono-Regular,Menlo,monospace;background:var(--sf2);border:1px solid var(--ln);border-radius:6px;padding:1px 6px}
pre{margin:0 0 16px;padding:14px;background:var(--sf2);border:1px solid var(--ln);border-radius:10px;overflow:auto}pre code{background:none;border:0;padding:0;font-size:14px;line-height:1.6}
.tip{background:var(--acs);border-radius:10px;padding:12px 14px;margin:0 0 16px}
.tbl{border:1px solid var(--ln);border-radius:10px;background:var(--sf);margin:0 0 16px;overflow:hidden}.row{display:grid;grid-template-columns:minmax(150px,2fr) 3fr;gap:14px;padding:10px 14px;border-top:1px solid var(--ln);font-size:15px}.row:first-child{border:0}.row code{color:var(--ac);background:none;border:0;word-break:break-word}
figure{margin:6px 0 20px}figure img{width:100%;height:auto;display:block;border:1px solid var(--ln);border-radius:12px;box-shadow:0 8px 28px rgba(0,0,0,.2)}figcaption{text-align:center;color:var(--mu);font-size:14px;margin-top:8px}
@media (max-width:860px){.pane.show{display:block}aside{display:none}.row{grid-template-columns:1fr}}
.tools{display:flex;align-items:center;gap:10px}.i{width:1em;height:1em;fill:none;stroke:currentColor;stroke-width:2;stroke-linecap:round;stroke-linejoin:round;vertical-align:-.125em}
.ibtn{display:inline-grid;place-items:center;width:36px;height:36px;border-radius:10px;border:1px solid var(--ln);background:var(--sf2);color:var(--tx);font-size:16px;cursor:pointer;text-decoration:none;padding:0}.ibtn:hover{border-color:var(--ac)}
.seg{display:inline-flex;height:36px;padding:3px;border-radius:10px;background:var(--sf2);border:1px solid var(--ln)}.seg button{border:0;background:transparent;color:var(--mu);font:700 12px inherit;letter-spacing:.04em;padding:0 11px;border-radius:7px;cursor:pointer}.seg button.on{background:var(--sf);color:var(--ac);box-shadow:0 1px 3px rgba(0,0,0,.12)}
body[data-l=pt] .en,body[data-l=en] .pt{display:none!important}
nav.top .brand{display:flex;align-items:center;gap:11px;font-weight:700;text-decoration:none;font-size:18px}nav.top img{width:36px;height:36px;border-radius:10px}nav.top .sp{flex:1}
header.nav{position:sticky;top:0;z-index:20;background:color-mix(in srgb,var(--bg) 72%,transparent);backdrop-filter:blur(14px) saturate(1.4);border-bottom:1px solid color-mix(in srgb,var(--ln) 70%,transparent)}
nav.top{display:flex;align-items:center;gap:6px;max-width:1180px;margin:0 auto;padding:10px 24px;min-height:64px}
nav.top .links{display:flex;gap:2px;margin-left:18px}nav.top .links a .nv{margin-right:7px;flex:none}@media(min-width:981px) and (max-width:1100px){nav.top .links a .nv{display:none}nav.top .links a{padding:0 10px}}nav.top .links a{white-space:nowrap;display:inline-flex;align-items:center;height:36px;padding:0 14px;border-radius:10px;font:600 14px inherit;color:var(--mu);text-decoration:none;transition:background .15s,color .15s}nav.top .links a:hover{background:var(--sf2);color:var(--tx)}
nav.top .tools{display:flex;align-items:center;gap:10px}
.nbtn{display:inline-flex;align-items:center;gap:6px;height:36px;padding:0 16px;border-radius:10px;font:700 14px inherit;text-decoration:none;color:#fff;background:linear-gradient(135deg,#e8481c,#a92e08);box-shadow:0 4px 14px rgba(217,72,15,.3);transition:transform .15s}.nbtn:hover{transform:translateY(-1px)}
.mt{position:absolute;opacity:0;pointer-events:none;width:0;height:0}.mbtn{display:none;cursor:pointer}.mbtn .m2{display:none}.mt:checked ~ .tools .mbtn .m1{display:none}.mt:checked ~ .tools .mbtn .m2{display:inline}.mt:focus-visible ~ .tools .mbtn{outline:2px solid var(--ac);outline-offset:2px}
@media(max-width:980px){nav.top{position:relative}.mbtn{display:inline-grid}nav.top .nbtn span.long{display:none}nav.top .links{display:none;position:absolute;left:0;right:0;top:100%;flex-direction:column;gap:2px;margin:0;padding:8px 14px 14px;background:var(--bg);border-bottom:1px solid var(--ln);box-shadow:0 20px 30px rgba(0,0,0,.14)}.mt:checked ~ .links{display:flex}nav.top .links a{height:44px;font-size:15px;padding:0 12px}}
nav.top .links a.onlym{display:none}@media(max-width:620px){nav.top .nbtn{display:none}nav.top .links a.onlym{display:inline-flex;color:#db2777}}
nav.top .links a.share{display:none}@media(max-width:620px){nav.top .links a.share{display:inline-flex;align-items:center;gap:8px;color:var(--ac);font-weight:600}}nav.top .links a.ghl{display:none}.tools a.ibtn{text-decoration:none}@media(max-width:620px){nav.top .links a.ghl{display:inline-flex}}nav.top .links a.ctl{display:none}@media(max-width:620px){nav.top .links a.ctl{display:inline-flex}}nav.top .tools a.shr{display:none}@media(max-width:620px){nav.top .tools a.shr{display:inline-grid}nav.top .tools{gap:6px}}@media(max-width:420px){nav.top .brand{font-size:0;gap:0}}.nbtn.dlnav{background:linear-gradient(135deg,var(--ac),var(--ac2,#c2300a));box-shadow:0 6px 18px rgba(232,72,28,.3);margin-right:6px;color:#fff}nav.top .links a.on{color:var(--tx);background:var(--sf2)}nav.top .brand{color:var(--tx)}nav.top .tools .mbtn{align-self:center;line-height:1;padding:0;margin:0}
.nbtn.dlnav{background:linear-gradient(135deg,var(--ac),var(--ac2,#c2300a));box-shadow:0 6px 18px rgba(232,72,28,.3);margin-right:6px;color:#fff}nav.top .links a.on{color:var(--tx);background:var(--sf2)}nav.top .brand{color:var(--tx)}nav.top .tools .mbtn{align-self:center;line-height:1;padding:0;margin:0}
.ibtn.shr{display:none}@media (max-width:620px){.ibtn.shr{display:inline-grid}.tools{gap:6px}}
"""

JS = """
var TX=__TX__;
var L=localStorage.getItem('fl')||((navigator.language||'pt').toLowerCase().indexOf('pt')===0?'pt':'en'),B='ui';
function hb(){var h=(location.hash||'').slice(1);if(h==='ui'||h==='cli'||h==='tec')B=h}hb();addEventListener('hashchange',function(){hb();show()});
function show(){
  document.documentElement.lang=L==='pt'?'pt-BR':'en';document.body.dataset.l=L==='pt'?'pt':'en';
  var x=TX[L];document.getElementById('t').textContent=x[0];document.getElementById('s').textContent=x[1];
  document.getElementById('tui').textContent=x[2];document.getElementById('tcli').textContent=x[3];document.getElementById('ttec').textContent=x[5];
  document.querySelectorAll('.pane').forEach(function(p){p.classList.toggle('show',p.dataset.lang===L&&p.dataset.tab===B)});
  document.querySelectorAll('[data-l]').forEach(function(b){b.classList.toggle('on',b.dataset.l===L)});
  document.querySelectorAll('[data-t]').forEach(function(b){b.classList.toggle('on',b.dataset.t===B)});
}
document.querySelectorAll('[data-l]').forEach(function(b){b.onclick=function(){L=b.dataset.l;try{localStorage.setItem('fl',L)}catch(e){}show()}});
document.querySelectorAll('[data-t]').forEach(function(b){b.onclick=function(){B=b.dataset.t;show()}});
show();
function tg(){var d=document.documentElement;var n=d.dataset.theme==='dark'?'light':'dark';d.dataset.theme=n;try{localStorage.setItem('ft',n)}catch(e){}}document.querySelectorAll('[data-theme-btn]').forEach(function(x){x.onclick=tg});
(function(){var b=document.querySelector('[data-share]');if(!b)return;var U='https://lvdamaceno.github.io/ferrolho/';
var T={pt:['Ferrolho: cofre de senhas local e open source','Conheça o Ferrolho: guarde senhas, Wi-Fi, cartões e variáveis de ambiente em um cofre criptografado no seu computador. Sem conta, sem nuvem, sem telemetria.','Link copiado!'],en:['Ferrolho: a local, open-source password vault','Meet Ferrolho: keep passwords, Wi-Fi, cards and environment variables in an encrypted vault on your computer. No account, no cloud, no telemetry.','Link copied!']};
b.addEventListener('click',function(e){e.preventDefault();var l=T[L==='en'?'en':'pt'];
if(navigator.share){navigator.share({title:l[0],text:l[1],url:U}).catch(function(){})}
else if(navigator.clipboard){navigator.clipboard.writeText(l[1]+' '+U).then(function(){alert(l[2])})}else{prompt('',U)}})})();
""".replace("__TX__", json.dumps(TX, ensure_ascii=False))

page = f"""<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Ferrolho — Guia / Guide</title>
<meta name="description" content="Guia do Ferrolho: cofre local e open source para variáveis de ambiente e segredos.">
<link rel="icon" href="icon.png"><link rel="apple-touch-icon" href="apple-touch-icon.png"><link rel="manifest" href="manifest.webmanifest"><meta name="theme-color" content="#e8481c"><meta name="apple-mobile-web-app-title" content="Ferrolho"><meta name="apple-mobile-web-app-capable" content="yes"><meta name="mobile-web-app-capable" content="yes"><meta name="apple-mobile-web-app-status-bar-style" content="default"><script>{THEME_JS}</script><style>{CSS}</style></head><body data-l="pt">
<header class="nav"><svg width="0" height="0" class="spr" aria-hidden="true" style="position:absolute"><defs><symbol id="i-book" viewBox="0 0 24 24"><path d="M12 7v14"/><path d="M3 18a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h5a4 4 0 0 1 4 4 4 4 0 0 1 4-4h5a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1h-6a3 3 0 0 0-3 3 3 3 0 0 0-3-3z"/></symbol><symbol id="i-grid" viewBox="0 0 24 24"><rect width="7" height="7" x="3" y="3" rx="1"/><rect width="7" height="7" x="14" y="3" rx="1"/><rect width="7" height="7" x="14" y="14" rx="1"/><rect width="7" height="7" x="3" y="14" rx="1"/></symbol><symbol id="i-steps" viewBox="0 0 24 24"><path d="M10 12h11"/><path d="M10 18h11"/><path d="M10 6h11"/><path d="M4 10h2"/><path d="M4 6h1v4"/><path d="M6 18H4c0-1 2-2 2-3s-1-1.5-2-1"/></symbol><symbol id="i-spark" viewBox="0 0 24 24"><path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z"/><path d="M20 3v4"/><path d="M22 5h-4"/><path d="M4 17v2"/><path d="M5 18H3"/></symbol><symbol id="i-help" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.82 1c0 2-3 3-3 3"/><path d="M12 17h.01"/></symbol><symbol id="i-download" viewBox="0 0 24 24"><path d="M12 15V3"/><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/></symbol><symbol id="i-github" viewBox="0 0 24 24"><path d="M15 22v-4a4.8 4.8 0 0 0-1-3.5c3 0 6-2 6-5.5.08-1.25-.27-2.48-1-3.5.28-1.15.28-2.35 0-3.5 0 0-1 0-3 1.5-2.64-.5-5.36-.5-8 0C6 2 5 2 5 2c-.3 1.15-.3 2.35 0 3.5A5.403 5.403 0 0 0 4 9c0 3.5 3 5.5 6 5.5-.39.49-.68 1.05-.85 1.65-.17.6-.22 1.23-.15 1.85v4"/><path d="M9 18c-4.51 2-5-2-7-2"/></symbol><symbol id="i-mail" viewBox="0 0 24 24"><path d="m22 7-8.991 5.727a2 2 0 0 1-2.009 0L2 7" /> <rect x="2" y="4" width="20" height="16" rx="2" /></symbol><symbol id="i-share" viewBox="0 0 24 24"><circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><line x1="8.59" x2="15.42" y1="13.51" y2="17.49"/><line x1="15.41" x2="8.59" y1="6.51" y2="10.49"/></symbol></defs></svg><nav class="top"><input type="checkbox" id="mt" class="mt" aria-label="Menu"><a class="brand" href="index.html"><img src="icon.png" alt="">Ferrolho</a>
<div class="links"><a href="index.html#recursos"><svg class="i nv"><use href="#i-grid"/></svg><span class='pt'>Recursos</span><span class='en'>Features</span></a><a href="index.html#como"><svg class="i nv"><use href="#i-steps"/></svg><span class='pt'>Como funciona</span><span class='en'>How it works</span></a><a href="index.html#novidades"><svg class="i nv"><use href="#i-spark"/></svg><span class='pt'>Novidades</span><span class='en'>News</span></a><a href="index.html#faq"><svg class="i nv"><use href="#i-help"/></svg><span class='pt'>Dúvidas</span><span class='en'>FAQ</span></a><a class="on" href="guide.html"><svg class="i nv"><use href="#i-book"/></svg><span class='pt'>Guia</span><span class='en'>Guide</span></a><a class="onlym" href="index.html#download"><svg class="i nv"><use href="#i-download"/></svg><span class='pt'>Baixar</span><span class='en'>Download</span></a></div>
<span class="sp"></span><a class="nbtn dlnav" href="index.html#download"><svg class="i"><use href="#i-download"/></svg> <span class='pt'>Baixar</span><span class='en'>Download</span></a>
<div class="tools"><a class="ibtn" href="https://github.com/lvdamaceno/ferrolho" target="_blank" rel="noopener noreferrer" title="GitHub" aria-label="GitHub"><svg class="i"><use href="#i-github"/></svg></a><a class="ibtn" href="index.html#contato" title="Contato / Contact" aria-label="Contato / Contact"><svg class="i"><use href="#i-mail"/></svg></a><a class="ibtn shr" href="#" data-share title="Compartilhar / Share" aria-label="Compartilhar / Share"><svg class="i"><use href="#i-share"/></svg></a><div class="seg" role="group" aria-label="Language"><button class="on" data-l="pt">PT</button><button data-l="en">EN</button></div><button class="ibtn" data-theme-btn title="Light / Dark" aria-label="Light / Dark">◐</button><label class="ibtn mbtn" for="mt" aria-label="Menu"><span class="m1">☰</span><span class="m2">✕</span></label></div></nav></header>
<div class="hero"><h1 id="t"></h1><p id="s"></p>
<div class="tabs"><button class="on" data-t="ui" id="tui"></button><button data-t="cli" id="tcli"></button><button data-t="tec" id="ttec"></button></div></div>
{panes}
<script>{JS}</script></body></html>"""

out = os.path.join(here, "..", "docs", "guide.html")
open(out, "w", encoding="utf-8").write(page)
print("wrote", os.path.normpath(out), len(page) // 1024, "KB")

# ---- the in-app guide: same content (scripts/guide_content.py) and same pictures
import shutil
root = os.path.normpath(os.path.join(here, ".."))
appjs = os.path.join(root, "internal", "web", "static", "app.js")
data = json.dumps({"pt": {"cli": g.pt, "ui": g.ui_pt}, "en": {"cli": g.en, "ui": g.ui_en}}, ensure_ascii=False)
src = open(appjs, encoding="utf-8").read()
src2, n = re.subn(r"const CLI_GUIDE = \{.*?\};\n", lambda m: "const CLI_GUIDE = " + data + ";\n", src, count=1, flags=re.S)
assert n == 1, "CLI_GUIDE not found in app.js"
open(appjs, "w", encoding="utf-8").write(src2)
shots = set()
for lang, secs in (("pt", g.ui_pt), ("en", g.ui_en)):
    for sec in secs:
        for it in sec["items"]:
            if it["t"] == "img":
                shots.add(f"{lang}-{it['src']}.jpg")
dst = os.path.join(root, "internal", "web", "static", "guide")
os.makedirs(dst, exist_ok=True)
for f in sorted(shots):
    shutil.copyfile(os.path.join(root, "docs", "screenshots", f), os.path.join(dst, f))
print("app guide:", len(shots), "pictures synced")
if "--landing" not in sys.argv:
    sys.exit(0)  # the landing page (docs/index.html) is maintained by hand now


# ------------------------------------------------------------------ landing page
SHOTS = {"pt": ("pt-home", "pt-project", "pt-secrets"), "en": ("en-home", "en-project", "en-secrets")}
FEATURES = [
 ("🔐", "Criptografia forte", "Strong encryption", "Argon2id + XChaCha20-Poly1305. Até os nomes de projetos e variáveis ficam cifrados.", "Argon2id + XChaCha20-Poly1305. Even project and variable names are encrypted."),
 ("🏠", "100% local", "100% local", "Sem conta, sem servidor, sem telemetria. Seus dados nunca saem do seu computador.", "No account, no server, no telemetry. Your data never leaves your computer."),
 ("☁️", "Conectores de hospedagem", "Hosting connectors", "Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io e GitHub Actions. Você escolhe quais ativar.", "Render, Vercel, Netlify, Heroku, Railway, DigitalOcean, Cloudflare Pages, Fly.io and GitHub Actions. You choose which to enable."),
 ("🗂", "Projetos em cards", "Projects as cards", "Workspaces, projetos e ambientes organizados, com histórico de versões e busca global (⌘K).", "Workspaces, projects and environments organized, with version history and global search (⌘K)."),
 ("🔑", "Mais que variáveis", "More than variables", "Logins, cartões, chaves SSH, licenças e notas, com etiquetas, anexos e códigos de 2 etapas (TOTP).", "Logins, cards, SSH keys, licenses and notes, with tags, attachments and 2-step codes (TOTP)."),
 ("🩺", "Saúde do cofre", "Vault health", "Senhas fracas, repetidas, antigas e expirando. Verificação de vazamentos só quando você pedir.", "Weak, reused, old and expiring passwords. Breach check only when you ask."),
 ("🛡", "Segurança avançada", "Advanced security", "Arquivo-chave, chave de recuperação dividida entre pessoas, Touch ID e trava automática.", "Key file, recovery key split among people, Touch ID and automatic lock."),
 ("📨", "Envio criptografado", "Encrypted sharing", "Troque segredos com a equipe sem colar senhas no WhatsApp: vai tudo dentro de um arquivo cifrado.", "Exchange secrets with your team without pasting passwords into chat: it all travels in an encrypted file."),
 ("💻", "App e CLI", "App and CLI", "App de duplo clique para macOS, Windows e Linux, e uma linha de comando completa para scripts.", "A double-click app for macOS, Windows and Linux, plus a full command line for scripting."),
]
STEPS = [("1", "Crie o cofre", "Create the vault", "Defina uma senha mestra forte. Opcional: arquivo-chave e Touch ID.", "Set a strong master password. Optional: key file and Touch ID."),
         ("2", "Organize ou importe", "Organize or import", "Crie projetos ou importe da sua hospedagem e de outros gerenciadores.", "Create projects or import from your host and other managers."),
         ("3", "Use com segurança", "Use it safely", "Rode programas com as variáveis sem gravar .env em disco e sincronize com a hospedagem.", "Run programs with your variables without writing .env to disk, and sync with your host.")]

def both(pt, en, tag="span"):
    return f"<{tag} class='pt'>{pt}</{tag}><{tag} class='en'>{en}</{tag}>"

feat = "".join(f"<div class='card'><div class='ic'>{i}</div><h3>{both(a, b)}</h3><p>{both(c, d)}</p></div>" for i, a, b, c, d in FEATURES)
steps = "".join(f"<div class='step'><b>{n}</b><h3>{both(a, b)}</h3><p>{both(c, d)}</p></div>" for n, a, b, c, d in STEPS)

LCSS = """
:root{color-scheme:light;--bg:#f6f7fb;--sf:#fff;--sf2:#eef0f6;--tx:#0e1220;--mu:#5b6478;--ln:#e3e6ef;--ac:#c8370d;--ac2:#c2300a;--glow:rgba(232,72,28,.25)}
:root[data-theme=dark]{color-scheme:dark;--bg:#07080d;--sf:#0f1219;--sf2:#161a24;--tx:#eef0f6;--mu:#98a1b3;--ln:#232836;--ac:#ff7a4d;--ac2:#ff9a76;--glow:rgba(255,122,77,.35)}
*{box-sizing:border-box}html{scroll-behavior:smooth}body{margin:0;font:16px/1.65 -apple-system,BlinkMacSystemFont,"Segoe UI",Inter,sans-serif;background:var(--bg);color:var(--tx);overflow-x:hidden}
body[data-l=pt] .en,body[data-l=en] .pt{display:none!important}
a{color:inherit}
.bg{position:fixed;inset:0;z-index:-1;background:radial-gradient(60% 50% at 50% -10%,var(--glow),transparent 70%),radial-gradient(40% 40% at 90% 20%,rgba(255,154,118,.18),transparent 70%)}
nav.top{display:flex;align-items:center;gap:14px;max-width:1180px;margin:0 auto;padding:18px 24px}
nav.top .brand{display:flex;align-items:center;gap:11px;font-weight:700;text-decoration:none;font-size:18px}nav.top img{width:36px;height:36px;border-radius:10px}nav.top .sp{flex:1}
.pill{border:1px solid var(--ln);background:color-mix(in srgb,var(--sf) 80%,transparent);color:var(--tx);padding:7px 14px;border-radius:99px;font:600 13px inherit;cursor:pointer;text-decoration:none;backdrop-filter:blur(8px)}.pill.on{border-color:var(--ac);color:var(--ac)}.pill.spon{color:#db2777;border-color:color-mix(in srgb,#db2777 40%,var(--ln))}.btn.heart{background:linear-gradient(135deg,#e8481c,#a92e08)}
.hero{max-width:1000px;margin:0 auto;padding:56px 24px 40px;text-align:center}
.badge{display:inline-flex;align-items:center;gap:8px;border:1px solid var(--ln);background:color-mix(in srgb,var(--sf) 70%,transparent);padding:6px 14px;border-radius:99px;font-size:13px;color:var(--mu);backdrop-filter:blur(8px)}.badge i{width:8px;height:8px;border-radius:50%;background:#34d399;box-shadow:0 0 10px #34d399}
h1.title{font-size:clamp(38px,6.5vw,72px);line-height:1.04;letter-spacing:-.035em;margin:22px 0 18px;font-weight:800}
.grad{background:linear-gradient(120deg,var(--ac),var(--ac2) 60%,#ffd0a8);-webkit-background-clip:text;background-clip:text;color:transparent}
.lead{font-size:clamp(17px,2.2vw,21px);color:var(--mu);max-width:720px;margin:0 auto 30px}
.cta{display:flex;gap:12px;justify-content:center;flex-wrap:wrap}
.btn{display:inline-flex;align-items:center;gap:9px;padding:14px 24px;border-radius:14px;font:700 16px inherit;text-decoration:none;border:1px solid var(--ln);background:var(--sf);color:var(--tx);transition:transform .15s,box-shadow .15s}
.btn:hover{transform:translateY(-2px)}.btn.primary{background:linear-gradient(135deg,var(--ac),var(--ac2));color:#fff;border:0;box-shadow:0 10px 30px var(--glow)}
.promise{margin:22px 0 0;color:var(--mu);font-size:14px;letter-spacing:.01em}.shot{max-width:1100px;margin:34px auto 0;padding:0 24px}.frame{border-radius:18px;border:1px solid var(--ln);background:var(--sf);padding:10px;box-shadow:0 30px 80px rgba(0,0,0,.45),0 0 0 1px rgba(255,255,255,.03) inset}
.frame img{display:block;width:100%;height:auto;border-radius:10px}
section.blk{max-width:1180px;margin:0 auto;padding:84px 24px 0}.blk h2{font-size:clamp(28px,4vw,40px);letter-spacing:-.025em;text-align:center;margin:0 0 12px}.blk .sub{text-align:center;color:var(--mu);max-width:640px;margin:0 auto 42px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:18px}
.card{background:color-mix(in srgb,var(--sf) 85%,transparent);border:1px solid var(--ln);border-radius:18px;padding:24px;transition:transform .2s,border-color .2s;backdrop-filter:blur(6px)}.card:hover{transform:translateY(-4px);border-color:var(--ac)}
.card .ic{width:46px;height:46px;border-radius:13px;display:grid;place-items:center;font-size:22px;background:linear-gradient(135deg,color-mix(in srgb,var(--ac) 22%,transparent),color-mix(in srgb,var(--ac2) 18%,transparent));margin-bottom:14px}
.card h3{margin:0 0 6px;font-size:18px}.card p{margin:0;color:var(--mu);font-size:15px}
.steps{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:18px}.step{padding:6px 8px}.step b{display:grid;place-items:center;width:40px;height:40px;border-radius:50%;background:linear-gradient(135deg,var(--ac),var(--ac2));color:#fff;margin-bottom:12px}.step h3{margin:0 0 6px}.step p{margin:0;color:var(--mu)}
.duo{display:grid;grid-template-columns:repeat(auto-fit,minmax(320px,1fr));gap:20px;margin-top:8px}
.oss{max-width:1180px;margin:84px auto 0;padding:0 24px}.ossbox{border:1px solid var(--ln);border-radius:24px;padding:44px 28px;text-align:center;background:radial-gradient(70% 120% at 50% 0%,var(--glow),transparent 70%),var(--sf)}
.ossbox h2{margin:0 0 10px;font-size:clamp(26px,3.6vw,36px);letter-spacing:-.02em}.ossbox p{color:var(--mu);max-width:640px;margin:0 auto 24px}
.whybox{position:relative;overflow:hidden;display:grid;grid-template-columns:1.15fr 1fr;gap:44px;align-items:center;border-radius:32px;padding:56px 52px;color:#f3f4fb;background:radial-gradient(80% 90% at 0% 0%,rgba(255,122,77,.45),transparent 60%),radial-gradient(60% 80% at 100% 100%,rgba(236,72,153,.28),transparent 60%),#0d0f1f;border:1px solid rgba(255,255,255,.08);box-shadow:0 30px 80px rgba(20,20,60,.35)}
.whybox .grad{background:linear-gradient(120deg,#ffb59a,#ffd0a8 70%);-webkit-background-clip:text;background-clip:text;color:transparent}
.eyebrow{display:inline-block;font:700 12px inherit;letter-spacing:.14em;text-transform:uppercase;color:#ffb59a;margin-bottom:16px}
.whybox h2{text-align:left;margin:0 0 20px;font-size:clamp(28px,3.8vw,44px);line-height:1.12;letter-spacing:-.03em;color:#fff}
.story{font-size:17px;line-height:1.7;color:#c4c8dc;margin:0 0 26px;max-width:560px}
.strikes{display:flex;flex-wrap:wrap;gap:10px;align-items:center}.strikes s{padding:6px 14px;border-radius:99px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.1);color:#9aa0bb;font-size:14px;text-decoration-color:#f472b6;text-decoration-thickness:2px}
.strikes b{padding:6px 16px;border-radius:99px;background:linear-gradient(135deg,#e8481c,#d9480f);color:#fff;font-size:14px;box-shadow:0 8px 24px rgba(232,72,28,.5)}
.why-r{display:flex;flex-direction:column;gap:14px}
.wcard{display:flex;gap:16px;align-items:flex-start;padding:20px;border-radius:20px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.1);backdrop-filter:blur(10px);transition:transform .2s,background .2s}.wcard:hover{transform:translateX(6px);background:rgba(255,255,255,.09)}
.wcard i{flex:none;width:46px;height:46px;border-radius:14px;display:grid;place-items:center;font-size:22px;font-style:normal;background:rgba(255,255,255,.08)}
.wcard b{display:block;color:#fff;font-size:16px;margin-bottom:3px}.wcard span{color:#b4b9d0;font-size:14.5px;line-height:1.55}
@media (max-width:900px){.whybox{grid-template-columns:1fr;padding:36px 24px;gap:30px}}
.dls{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:18px}
.dl{display:flex;flex-direction:column;align-items:flex-start;gap:10px;padding:26px;border-radius:20px;border:1px solid var(--ln);background:color-mix(in srgb,var(--sf) 88%,transparent);transition:transform .2s,border-color .2s,box-shadow .2s}
.dl i{font-size:30px;font-style:normal}.dl h3{margin:0;font-size:20px}.dl p{margin:0 0 8px;color:var(--mu);font-size:15px;flex:1}
.dl .btn{padding:11px 18px;font-size:15px}.dl .alt{font-size:13px;color:var(--mu)}
.dl.me{border-color:var(--ac);box-shadow:0 14px 40px var(--glow);transform:translateY(-4px)}.dl.me::after{font:700 11px inherit;letter-spacing:.08em;text-transform:uppercase;color:var(--ac)}body[data-l=pt] .dl.me::after{content:attr(data-me-pt)}body[data-l=en] .dl.me::after{content:attr(data-me-en)}
.dlnote{text-align:center;color:var(--mu);font-size:13.5px;max-width:760px;margin:22px auto 0}.dlnote a{color:var(--ac)}
footer{max-width:1180px;margin:70px auto 0;padding:26px 24px 50px;border-top:1px solid var(--ln);color:var(--mu);font-size:14px;display:flex;gap:16px;flex-wrap:wrap;justify-content:space-between}
@media (prefers-reduced-motion:no-preference){.hero>*{animation:up .7s both}.hero>*:nth-child(2){animation-delay:.08s}.hero>*:nth-child(3){animation-delay:.16s}.hero>*:nth-child(4){animation-delay:.24s}@keyframes up{from{opacity:0;transform:translateY(14px)}to{opacity:1;transform:none}}}
"""
LJS = """
var L=localStorage.getItem('fl')||((navigator.language||'pt').toLowerCase().indexOf('pt')===0?'pt':'en');
function set(){document.body.dataset.l=L;document.documentElement.lang=L==='pt'?'pt-BR':'en';document.querySelectorAll('[data-l-btn]').forEach(function(b){b.classList.toggle('on',b.dataset.lBtn===L)})}
(function(){var u=navigator.userAgent,o=/Mac/.test(u)&&!/iPhone|iPad/.test(u)?'mac':/Win/.test(u)?'win':/Linux|X11/.test(u)&&!/Android/.test(u)?'linux':'';var e=document.querySelector('.dl[data-os="'+o+'"]');if(e){e.classList.add('me');e.dataset.mePt='Recomendado para você';e.dataset.meEn='Recommended for you'}})();
document.querySelectorAll('[data-l-btn]').forEach(function(b){b.onclick=function(){L=b.dataset.lBtn;try{localStorage.setItem('fl',L)}catch(e){}set()}});set();
function tg(){var d=document.documentElement;var n=d.dataset.theme==='dark'?'light':'dark';d.dataset.theme=n;try{localStorage.setItem('ft',n)}catch(e){}}document.querySelectorAll('[data-theme-btn]').forEach(function(x){x.onclick=tg});
"""
def shots(lang):
    a, b, c = SHOTS[lang]
    return (f"<div class='shot {lang}'><div class='frame'><img src='screenshots/{a}.jpg' alt='Ferrolho'></div></div>")
land = f"""<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Ferrolho — cofre local e open source para segredos</title>
<meta name="description" content="Ferrolho: cofre local, criptografado e open source para variáveis de ambiente, chaves e senhas. Interface no navegador, linha de comando e conectores de hospedagem.">
<meta property="og:title" content="Ferrolho"><meta property="og:description" content="Local, encrypted, open-source vault for environment variables, keys and secrets.">
<link rel="icon" href="icon.png"><link rel="apple-touch-icon" href="apple-touch-icon.png"><link rel="manifest" href="manifest.webmanifest"><meta name="theme-color" content="#e8481c"><meta name="apple-mobile-web-app-title" content="Ferrolho"><meta name="apple-mobile-web-app-capable" content="yes"><meta name="mobile-web-app-capable" content="yes"><meta name="apple-mobile-web-app-status-bar-style" content="default"><script>{THEME_JS}</script><style>{LCSS}</style></head>
<body data-l="pt"><div class="bg"></div>
<nav class="top"><a class="brand" href="./"><img src="icon.png" alt="">Ferrolho</a><span class="sp"></span>
<button class="pill" data-l-btn="pt">PT</button><button class="pill" data-l-btn="en">EN</button><button class="pill" data-theme-btn title="Light / Dark">◐</button>
<a class="pill" href="#download">{both("Download", "Download")}</a><a class="pill spon" href="https://github.com/sponsors/lvdamaceno">♥ {both("Apoiar", "Sponsor")}</a><a class="pill" href="https://github.com/lvdamaceno/ferrolho">GitHub</a></nav>

<header class="hero">
<span class="badge"><i></i>{both("Open source · Apache-2.0", "Open source · Apache-2.0")}</span>
<h1 class="title">{both("Seus segredos, <span class='grad'>trancados</span><br>na sua máquina.", "Your secrets, <span class='grad'>locked</span><br>on your machine.")}</h1>
<p class="lead">{both("O Ferrolho é um cofre local, criptografado e open source para variáveis de ambiente, chaves e senhas. Sem nuvem, sem conta, sem telemetria.", "Ferrolho is a local, encrypted, open-source vault for environment variables, keys and passwords. No cloud, no account, no telemetry.")}</p>
<div class="cta"><a class="btn primary" href="guide.html">{both("Abrir os guias →", "Open the guides →")}</a>
<a class="btn" href="https://github.com/lvdamaceno/ferrolho">{both("Ver no GitHub", "View on GitHub")}</a></div>
<p class="promise">{both("Grátis · Sem conta · Seus dados nunca saem do seu computador", "Free · No account · Your data never leaves your computer")}</p>
</header>
{shots("pt")}{shots("en")}

<section class="blk why"><div class="whybox">
<div class="why-l">
<span class="eyebrow">{both("Por que o Ferrolho existe", "Why Ferrolho exists")}</span>
<h2>{both("Seus dados não deveriam ser <span class='grad'>o preço</span> de guardar suas senhas.", "Your data shouldn't be <span class='grad'>the price</span> of storing your passwords.")}</h2>
<p class="story">{both("O Ferrolho foi criado para quem está cansado de entregar seus dados para sistemas de terceiros e de pagar mensalidade só para guardar as próprias senhas e variáveis de ambiente. Se você se identifica, ele foi feito para você.", "Ferrolho was created for people who are tired of handing their data over to third-party systems and paying a subscription just to store their own passwords and environment variables. If that sounds like you, it was made for you.")}</p>
<div class="strikes"><s>{both("Cadastro", "Sign-up")}</s><s>{both("Nuvem de terceiros", "Third-party cloud")}</s><s>{both("Mensalidade", "Subscription")}</s><b>✓ Ferrolho</b></div>
</div>
<div class="why-r">
<div class="wcard"><i>🔒</i><div><b>{both("Seus dados, sua máquina", "Your data, your machine")}</b><span>{both("Tudo fica num arquivo criptografado no seu computador. Nada vai para servidores de ninguém.", "Everything lives in an encrypted file on your computer. Nothing goes to anyone's servers.")}</span></div></div>
<div class="wcard"><i>🆓</i><div><b>{both("Sem mensalidade", "No subscription")}</b><span>{both("Gratuito e open source. Sem plano, sem limite de itens, sem cobrança por usuário.", "Free and open source. No plan, no item limits, no per-seat fees.")}</span></div></div>
<div class="wcard"><i>🧳</i><div><b>{both("Sem conta, sem dependência", "No account, no lock-in")}</b><span>{both("Não precisa de cadastro nem de internet para usar. O arquivo é seu e você leva para onde quiser.", "No sign-up and no internet needed. The file is yours and you can take it anywhere.")}</span></div></div>
</div></div></section>

<section class="blk"><h2>{both("Tudo o que um cofre de equipe precisa", "Everything a team vault needs")}</h2>
<p class="sub">{both("Pensado para quem cuida de vários serviços de hospedagem e não quer planilhas, .env espalhados ou senhas no chat.", "Built for people who run several hosting services and want no spreadsheets, scattered .env files or passwords in chat.")}</p>
<div class="grid">{feat}</div></section>

<section class="blk"><h2>{both("Como funciona", "How it works")}</h2><p class="sub">{both("Do zero ao uso diário em poucos minutos.", "From zero to daily use in a few minutes.")}</p>
<div class="steps">{steps}</div></section>

<section class="blk"><h2>{both("Interface moderna e CLI completa", "Modern interface and full CLI")}</h2>
<p class="sub">{both("Use pelo navegador ou pelo terminal: os dois mexem no mesmo cofre.", "Use it from the browser or the terminal: both work on the same vault.")}</p>
<div class="duo pt"><div class="frame"><img loading="lazy" src="screenshots/pt-project.jpg" alt="" width="1100" height="673"></div><div class="frame"><img loading="lazy" src="screenshots/pt-secrets.jpg" alt="" width="1100" height="673"></div></div>
<div class="duo en"><div class="frame"><img loading="lazy" src="screenshots/en-project.jpg" alt="" width="1100" height="673"></div><div class="frame"><img loading="lazy" src="screenshots/en-secrets.jpg" alt="" width="1100" height="673"></div></div></section>

<section class="blk" id="download"><h2>{both("Baixe o Ferrolho", "Download Ferrolho")}</h2>
<p class="sub">{both("Escolha o seu sistema, abra o arquivo e pronto: sem instalador e sem terminal.", "Pick your system, open the file and you're done: no installer and no terminal.")}</p>
<div class="dls">
<div class="dl" data-os="mac"><i>🍎</i><h3>macOS</h3><p>{both("Apple Silicon e Intel. Arraste o Ferrolho.app para Aplicativos.", "Apple Silicon and Intel. Drag Ferrolho.app to Applications.")}</p><a class="btn primary" href="https://github.com/lvdamaceno/ferrolho/releases/latest/download/Ferrolho-macos.zip">{both("Baixar para macOS", "Download for macOS")}</a></div>
<div class="dl" data-os="win"><i>🪟</i><h3>Windows</h3><p>{both("Duplo clique em Ferrolho.exe, sem janela de terminal.", "Double-click Ferrolho.exe, no terminal window.")}</p><a class="btn primary" href="https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-windows-amd64.zip">{both("Baixar para Windows", "Download for Windows")}</a><a class="alt" href="https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-windows-arm64.zip">ARM64</a></div>
<div class="dl" data-os="linux"><i>🐧</i><h3>Linux</h3><p>{both("Extraia e rode ./install.sh para criar o atalho no menu.", "Extract and run ./install.sh to add the menu launcher.")}</p><a class="btn primary" href="https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-linux-amd64.tar.gz">{both("Baixar para Linux", "Download for Linux")}</a><a class="alt" href="https://github.com/lvdamaceno/ferrolho/releases/latest/download/ferrolho-linux-arm64.tar.gz">ARM64</a></div>
</div>
<p class="dlnote">{both("O app ainda não é assinado: o macOS e o Windows podem pedir uma confirmação na primeira abertura (no Mac: Ajustes do Sistema → Privacidade e Segurança → Abrir mesmo assim; no Windows: Mais informações → Executar assim mesmo). No Mac, para evitar o aviso, instale pelo Terminal: curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh | sh. Todos os pacotes incluem também a linha de comando.", "The app is not signed yet: macOS and Windows may ask you to confirm the first time (on Mac: System Settings → Privacy & Security → Open Anyway; on Windows: More info → Run anyway). On Mac, to avoid the warning, install from Terminal: curl -fsSL https://lvdamaceno.github.io/ferrolho/install.sh | sh. Every package also includes the command line.")} <a href="https://github.com/lvdamaceno/ferrolho/releases">{both("Todas as versões", "All versions")}</a></p></section>

<section class="oss"><div class="ossbox"><h2>{both("Livre, auditável e seu", "Free, auditable and yours")}</h2>
<p>{both("O código é aberto sob a licença Apache-2.0: leia, audite, modifique e contribua. Seus dados ficam em um arquivo criptografado no seu computador.", "The code is open under the Apache-2.0 license: read, audit, modify and contribute. Your data lives in an encrypted file on your computer.")}</p>
<div class="cta"><a class="btn primary" href="guide.html">{both("Abrir os guias →", "Open the guides →")}</a><a class="btn" href="https://github.com/lvdamaceno/ferrolho">{both("Código-fonte e instalação", "Source code and install")}</a></div></div></section>

<section class="oss"><div class="ossbox spons"><h2>{both("Curtiu o Ferrolho? Ajude a mantê-lo crescendo.", "Enjoying Ferrolho? Help keep it growing.")}</h2>
<p>{both("O Ferrolho é gratuito e open source, feito com cuidado e no tempo livre. Se ele te poupou dor de cabeça, um apoio mensal ou único paga o café que vira novos recursos, correções e conectores.", "Ferrolho is free and open source, built with care in spare time. If it saved you a headache, a monthly or one-time sponsorship buys the coffee that becomes new features, fixes and connectors.")}</p>
<div class="cta"><a class="btn primary heart" href="https://github.com/sponsors/lvdamaceno">♥ {both("Apoiar o projeto", "Sponsor the project")}</a></div></div></section>

<footer><span>Ferrolho · Apache-2.0</span><span>{both("Feito para rodar 100% local.", "Built to run 100% local.")}</span></footer>
<script>{LJS}</script></body></html>"""
open(os.path.join(here, "..", "docs", "index.html"), "w", encoding="utf-8").write(land)
print("wrote landing", len(land) // 1024, "KB")
