# Renders scripts/analysis_content.py to HTML: as a tab of the guide (docs/guide.html) and as a printable paper.
import html, re, sys, os

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
import analysis_content as ac
import analysis_figs as af


def inline(x):
    x = html.escape(x, quote=False)
    x = re.sub(r"\*\*([^*]+)\*\*", r"<b>\1</b>", x)
    x = re.sub(r"`([^`]+)`", r"<code>\1</code>", x)
    x = re.sub(r"(?<!\*)\*([^*\s][^*]*)\*(?!\*)", r"<em>\1</em>", x)
    x = re.sub(r"(https://[A-Za-z0-9./_-]+[A-Za-z0-9/_-])", r"<a href='\1'>\1</a>", x)
    return x


def tx(v, lang):
    return v[0 if lang == "pt" else 1] if isinstance(v, tuple) else v


def block(it, lang):
    k = it["t"]
    if k == "p":
        return f"<p>{inline(tx(it['x'], lang))}</p>"
    if k == "h3":
        return f"<h3>{inline(tx(it['x'], lang))}</h3>"
    if k == "ul":
        return "<ul>" + "".join(f"<li>{inline(tx(i, lang))}</li>" for i in it["x"]) + "</ul>"
    if k == "note":
        return f"<div class='note'>{inline(tx(it['x'], lang))}</div>"
    if k == "fig":
        return f"<figure class='fig'>{af.FIGS[it['k']](lang)}<figcaption>{inline(tx(it['x'], lang))}</figcaption></figure>"
    if k == "tbl":
        cols = it.get("cols")
        cg = "<colgroup>" + "".join(f"<col style='width:{c}%'>" for c in cols) + "</colgroup>" if cols else ""
        head = "".join(f"<th>{inline(tx(h, lang))}</th>" for h in it["head"])
        rows = "".join("<tr>" + "".join(f"<td>{inline(tx(c, lang))}</td>" for c in r) + "</tr>" for r in it["rows"])
        return (f"<figure class='tw'><figcaption class='tcap'>{inline(tx(it['x'], lang))}</figcaption>"
                f"<table>{cg}<thead><tr>{head}</tr></thead><tbody>{rows}</tbody></table></figure>")
    raise ValueError(k)


def sections(lang):
    """[(id, title, html)] including the final references section."""
    out = []
    for s in ac.SECTIONS:
        out.append((s["id"], tx(s["title"], lang), "".join(block(i, lang) for i in s["items"])))
    refs = "<ol class='refs'>" + "".join(f"<li>{inline(r)}</li>" for r in ac.REFS) + "</ol>"
    note = ("Lista das fontes citadas. Padrões e artigos publicados; nenhum dado de terceiros foi usado como resultado deste trabalho."
            if lang == "pt" else "List of cited sources. Published standards and papers; no third-party data was used as a result of this work.")
    out.append(("refs", "Referências" if lang == "pt" else "References", f"<p>{note}</p>{refs}"))
    return out


SITE_CSS = af.FIG_CSS + """
.pane[data-tab=tec] h3{font-size:17.5px;margin:26px 0 8px}
.pane[data-tab=tec] p,.pane[data-tab=tec] li{max-width:none;text-align:justify;text-justify:inter-word;hyphens:auto;-webkit-hyphens:auto;line-height:1.7}
.pane[data-tab=tec] .note,.pane[data-tab=tec] .abs p,.pane[data-tab=tec] ol.refs li{text-align:justify;text-justify:inter-word}
.pane[data-tab=tec] .abs p{text-align:justify}
.pane[data-tab=tec] ul{margin:0 0 16px;padding-left:22px}.pane[data-tab=tec] li{margin:0 0 8px}
.pane[data-tab=tec] .note{background:var(--sf2);border-left:3px solid var(--ac);border-radius:8px;padding:12px 14px;margin:0 0 16px}
.pane[data-tab=tec] figure.fig{margin:6px 0 22px;border:1px solid var(--ln);border-radius:12px;background:var(--sf);padding:14px}
.pane[data-tab=tec] figcaption{color:var(--mu);font-size:14px;text-align:justify;margin-top:8px}
.pane[data-tab=tec] figure.tw{margin:6px 0 22px;overflow:auto}
.pane[data-tab=tec] .tcap{color:var(--mu);font-size:14px;margin:0 0 8px;text-align:justify}
.pane[data-tab=tec] table{width:100%;border-collapse:collapse;font-size:14.5px;background:var(--sf);border:1px solid var(--ln)}
.pane[data-tab=tec] th{background:var(--sf2);text-align:left;font-weight:700}
.pane[data-tab=tec] th,.pane[data-tab=tec] td{border:1px solid var(--ln);padding:8px 10px;vertical-align:top}
.pane[data-tab=tec] .abs{border:1px solid var(--ln);border-radius:12px;background:var(--sf);padding:14px 18px;margin:0 0 30px}
.pane[data-tab=tec] .abs h2{font-size:15px;text-transform:uppercase;letter-spacing:.06em;color:var(--mu);margin:0 0 6px}
.pane[data-tab=tec] .abs .kw{color:var(--mu);font-size:14.5px}
.pane[data-tab=tec] .pdf{margin:0 0 22px;font-size:15px}
.pane[data-tab=tec] ol.refs{padding-left:22px}.pane[data-tab=tec] ol.refs li{margin:0 0 8px;font-size:15px}
"""


def site_pane(lang):
    secs = sections(lang)
    toc = "<a href='#%s-tec-top'>%s</a>" % (lang, "Resumo" if lang == "pt" else "Abstract") + "".join(
        f"<a href='#{lang}-tec-{i}'>{n}. {html.escape(t)}</a>" for n, (i, t, _) in enumerate(secs, 1))
    pdf = ("Versão para publicação (PDF) no repositório: <a href='https://github.com/lvdamaceno/ferrolho/tree/main/papers'>github.com/lvdamaceno/ferrolho/papers</a>. Documento referente à versão %s, de %s."
           if lang == "pt" else "Publication version (PDF) in the repository: <a href='https://github.com/lvdamaceno/ferrolho/tree/main/papers'>github.com/lvdamaceno/ferrolho/papers</a>. Document for version %s, dated %s.") % (ac.VERSION, ac.DATE)
    i = 0 if lang == "pt" else 1
    head = (f"<section id='{lang}-tec-top'><h1 style='font-size:26px;letter-spacing:-.02em;margin:0 0 10px'>{html.escape(ac.TITLE[i])}</h1>"
            f"<p class='pdf'>{pdf}</p><div class='abs'><h2>{'Resumo' if lang == 'pt' else 'Abstract'}</h2><p>{inline(ac.ABSTRACT[i])}</p>"
            f"<p class='kw'><b>{'Palavras-chave' if lang == 'pt' else 'Keywords'}:</b> {html.escape(ac.KEYWORDS[i])}</p></div></section>")
    body = head + "".join(f"<section id='{lang}-tec-{i_}'><h2>{n}. {html.escape(t)}</h2>{h}</section>" for n, (i_, t, h) in enumerate(secs, 1))
    return f"<div class='pane' data-lang='{lang}' data-tab='tec'><aside><nav>{toc}</nav></aside><div class='main'>{body}</div></div>"


PAPER_CSS = af.FIG_CSS + """
:root{--bg:#fff;--sf:#fff;--sf2:#f1f3f7;--tx:#14171f;--mu:#555d6e;--ln:#c9ced9;--ac:#3730a3;--acs:#eceaff}
@page{size:A4;margin:22mm 20mm 24mm;@bottom-center{content:counter(page);font:9pt Georgia,serif;color:#555}}
*{box-sizing:border-box}html{font-size:10.6pt}
body{margin:0;font-family:Georgia,"Times New Roman",serif;line-height:1.5;color:var(--tx);background:#fff;text-align:justify;hyphens:auto}
header.t{text-align:center;margin:0 0 14pt}
header.t h1{font-size:19pt;line-height:1.2;margin:0 0 6pt;font-weight:700}
header.t .meta{font:9.5pt/1.4 -apple-system,Helvetica,Arial,sans-serif;color:var(--mu)}
.abs{margin:0 0 14pt;padding:9pt 12pt;border-top:1px solid var(--ln);border-bottom:1px solid var(--ln);font-size:9.6pt}
.abs h2{font:700 9pt -apple-system,Helvetica,Arial,sans-serif;text-transform:uppercase;letter-spacing:.08em;margin:0 0 4pt;border:0;padding:0}
.abs p{margin:0 0 5pt}
h2{font:700 13pt -apple-system,Helvetica,Arial,sans-serif;margin:20pt 0 6pt;break-after:avoid;border-bottom:.6pt solid var(--ln);padding-bottom:2pt}
h3{font:700 10.6pt -apple-system,Helvetica,Arial,sans-serif;margin:13pt 0 4pt;break-after:avoid}
p{margin:0 0 7pt;orphans:3;widows:3}ul,ol{margin:0 0 7pt;padding-left:16pt}li{margin:0 0 3pt}
code{font:8.7pt ui-monospace,Menlo,Consolas,monospace;background:#f1f3f7;border-radius:2pt;padding:0 2pt;hyphens:none;word-break:break-word}
a{color:var(--ac);text-decoration:none}
.note{border-left:2.5pt solid var(--ac);background:var(--acs);padding:6pt 9pt;margin:0 0 8pt;font-size:9.8pt;break-inside:avoid}
figure{margin:0 0 9pt;break-inside:avoid}figure.fig{border:.6pt solid var(--ln);padding:7pt;border-radius:3pt}
figcaption{font:8.8pt/1.35 -apple-system,Helvetica,Arial,sans-serif;color:var(--mu);margin-top:4pt;text-align:justify}
.tcap{font:8.8pt/1.35 -apple-system,Helvetica,Arial,sans-serif;color:var(--mu);margin:0 0 3pt;text-align:justify}
table{width:100%;border-collapse:collapse;font:8.6pt/1.35 -apple-system,Helvetica,Arial,sans-serif;text-align:left;hyphens:none}
th,td{border:.5pt solid var(--ln);padding:3pt 5pt;vertical-align:top}th{background:var(--sf2)}tr{break-inside:avoid}
li{text-align:justify}ol.refs{font-size:9.2pt;padding-left:18pt}ol.refs li{margin:0 0 3pt}
.foot{margin-top:18pt;font:8.6pt -apple-system,Helvetica,Arial,sans-serif;color:var(--mu);text-align:center}
"""


def paper(lang):
    i = 0 if lang == "pt" else 1
    secs = sections(lang)
    body = "".join(f"<section><h2>{n}. {html.escape(t)}</h2>{h}</section>" for n, (_, t, h) in enumerate(secs, 1))
    meta = (f"Ferrolho · versão {ac.VERSION} · {ac.DATE} · Licença Apache 2.0 · https://github.com/lvdamaceno/ferrolho"
            if lang == "pt" else f"Ferrolho · version {ac.VERSION} · {ac.DATE} · Apache 2.0 licence · https://github.com/lvdamaceno/ferrolho")
    absl, kwl = ("Resumo", "Palavras-chave") if lang == "pt" else ("Abstract", "Keywords")
    return (f"<!DOCTYPE html><html lang='{'pt-BR' if lang == 'pt' else 'en'}'><head><meta charset='utf-8'>"
            f"<title>{html.escape(ac.TITLE[i])}</title><style>{PAPER_CSS}</style></head><body>"
            f"<header class='t'><h1>{html.escape(ac.TITLE[i])}</h1><div class='meta'>{inline(meta)}</div></header>"
            f"<div class='abs'><h2>{absl}</h2><p>{inline(ac.ABSTRACT[i])}</p><p><b>{kwl}:</b> {html.escape(ac.KEYWORDS[i])}</p></div>"
            f"{body}</body></html>")
