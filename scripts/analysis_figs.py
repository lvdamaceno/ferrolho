# Figures of the technical analysis (inline SVG, theme-aware through CSS variables).
# Every number drawn here comes from the source code or from the measurement described in the text.
import html

FIG_CSS = """
.fig svg{width:100%;height:auto;display:block}
.fig .fb{fill:var(--sf2);stroke:var(--ln);stroke-width:1.2}
.fig .fa{fill:var(--acs);stroke:var(--ac);stroke-width:1.4}
.fig .fd{fill:none;stroke:var(--mu);stroke-width:1.2;stroke-dasharray:5 4}
.fig .fl{stroke:var(--mu);stroke-width:1.5;fill:none}
.fig .fh{fill:var(--mu)}
.fig .ft{fill:var(--tx);font:600 12.5px -apple-system,BlinkMacSystemFont,"Segoe UI",Helvetica,Arial,sans-serif}
.fig .fs{fill:var(--mu);font:11px -apple-system,BlinkMacSystemFont,"Segoe UI",Helvetica,Arial,sans-serif}
.fig .fc{fill:var(--tx);font:11px ui-monospace,SFMono-Regular,Menlo,monospace}
.fig .bar{fill:var(--mu);opacity:.55}.fig .bar.hi{fill:var(--ac);opacity:1}
"""


def esc(s):
    return html.escape(s, quote=False)


def box(x, y, w, h, lines, cls="fb", small=None):
    """A rounded box with centered text lines (first line bold) and optional small lines."""
    out = [f"<rect class='{cls}' x='{x}' y='{y}' width='{w}' height='{h}' rx='9'/>"]
    n = len(lines) + len(small or [])
    y0 = y + h / 2 - (n - 1) * 8 + 4
    for i, t in enumerate(lines):
        out.append(f"<text class='ft' x='{x + w / 2}' y='{y0 + i * 16}' text-anchor='middle'>{esc(t)}</text>")
    for j, t in enumerate(small or []):
        out.append(f"<text class='fs' x='{x + w / 2}' y='{y0 + (len(lines) + j) * 16}' text-anchor='middle'>{esc(t)}</text>")
    return "".join(out)


def arrow(x1, y1, x2, y2, dash=False):
    import math
    a = math.atan2(y2 - y1, x2 - x1)
    hx, hy = x2 - 7 * math.cos(a), y2 - 7 * math.sin(a)
    p1 = (hx + 4 * math.sin(a), hy - 4 * math.cos(a))
    p2 = (hx - 4 * math.sin(a), hy + 4 * math.cos(a))
    d = " class='fl' stroke-dasharray='5 4'" if dash else " class='fl'"
    return (f"<line{d} x1='{x1}' y1='{y1}' x2='{hx:.1f}' y2='{hy:.1f}'/>"
            f"<polygon class='fh' points='{x2},{y2} {p1[0]:.1f},{p1[1]:.1f} {p2[0]:.1f},{p2[1]:.1f}'/>")


def label(x, y, t, anchor="middle", cls="fs"):
    return f"<text class='{cls}' x='{x}' y='{y}' text-anchor='{anchor}'>{esc(t)}</text>"


def svg(w, h, body, title):
    return f"<svg viewBox='0 0 {w} {h}' role='img' aria-label='{html.escape(title)}'>{body}</svg>"


# ---------------------------------------------------------------- figure 1: architecture
def architecture(lang):
    pt = lang == "pt"
    b = []
    clients = [
        (["Navegador / app", "desktop"], ["interface web embutida"], 20),
        (["Linha de comando", "ferrolho"] if pt else ["Command line", "ferrolho"], ["abre o cofre direto"] if pt else ["opens the vault directly"], 205),
        (["Extensão do", "navegador"] if pt else ["Browser", "extension"], ["Chrome/Edge/Brave · Firefox"], 390),
        (["Celular"] if pt else ["Phone"], ["rede local · HTTPS · pareado"] if pt else ["local network · HTTPS · paired"], 575),
    ]
    for lines, small, x in clients:
        b.append(box(x, 14, 165, 62, lines, small=small))
    # server
    b.append(f"<rect class='fa' x='20' y='118' width='720' height='128' rx='12'/>")
    b.append(label(380, 138, "Processo Ferrolho (Go)" if pt else "Ferrolho process (Go)", cls="ft"))
    b.append(box(36, 150, 215, 84, ["internal/web"], small=["servidor HTTP em 127.0.0.1", "Host · Origem · CSRF · sessão · CSP"] if pt else ["HTTP server on 127.0.0.1", "Host · Origin · CSRF · session · CSP"]))
    b.append(box(265, 150, 215, 84, ["internal/vault"], small=["Argon2id · XChaCha20-Poly1305", "DEK/KEK · recuperação · backups"] if pt else ["Argon2id · XChaCha20-Poly1305", "DEK/KEK · recovery · backups"]))
    b.append(box(494, 150, 230, 84, ["share · shamir · connector"], small=["troca segura · divisão da chave", "clientes das APIs de hospedagem"] if pt else ["secure swap · key splitting", "hosting API clients"]))
    # storage
    b.append(box(20, 292, 215, 56, ["Arquivo do cofre" if pt else "Vault file"], small=["totalmente cifrado" if pt else "fully encrypted"]))
    b.append(box(250, 292, 215, 56, ["Backups" if pt else "Backups"], small=["cópias do arquivo cifrado" if pt else "copies of the encrypted file"]))
    b.append(box(480, 292, 260, 56, ["Chaveiro / Hello / FIDO" if pt else "Keychain / Hello / FIDO"], small=["só se o usuário ativar" if pt else "only if the user enables it"]))
    for x in (102, 287, 472, 657):
        b.append(arrow(x, 76, x if x != 287 else 372, 118 if x != 287 else 150))
    b.append(arrow(372, 246, 127, 292))
    b.append(arrow(372, 246, 357, 292))
    b.append(arrow(600, 246, 610, 292, dash=True))
    b.append(label(380, 366, "Conexões externas, apenas por ação do usuário: GitHub (versão), HIBP (vazamentos), APIs dos conectores ativados" if pt else "External connections, only on user action: GitHub (version), HIBP (breaches), APIs of the connectors that were enabled"))
    return svg(760, 376, "".join(b), "Architecture" if not pt else "Arquitetura")


# ---------------------------------------------------------------- figure 2: key hierarchy
def keys(lang):
    pt = lang == "pt"
    b = []
    b.append(box(10, 16, 150, 46, ["Senha mestra" if pt else "Master password"]))
    b.append(box(10, 74, 150, 46, ["Arquivo-chave" if pt else "Key file"], small=["opcional · SHA-256" if pt else "optional · SHA-256"]))
    b.append(box(200, 40, 170, 62, ["Argon2id"], small=["sal de 32 B", "t=3 · 256 MiB · p=4"] if pt else ["32 B salt", "t=3 · 256 MiB · p=4"]))
    b.append(box(405, 40, 110, 62, ["KEK"], small=["256 bits"] if pt else ["256 bits"]))
    b.append(box(550, 40, 200, 62, ["wrapped_key"], small=["DEK cifrada pela KEK", "XChaCha20-Poly1305"] if pt else ["DEK sealed by the KEK", "XChaCha20-Poly1305"]))
    b.append(arrow(160, 39, 200, 62)); b.append(arrow(160, 97, 200, 80))
    b.append(arrow(370, 71, 405, 71)); b.append(arrow(515, 71, 550, 71))
    b.append(box(550, 150, 200, 54, ["DEK"], cls="fa", small=["chave de dados, 256 bits aleatórios" if pt else "data key, 256 random bits"]))
    b.append(arrow(650, 102, 650, 150))
    b.append(box(300, 150, 200, 54, ["data" if pt else "data"], small=["JSON do cofre, cifrado pela DEK" if pt else "vault JSON, sealed by the DEK"]))
    b.append(arrow(550, 177, 500, 177))
    b.append(box(10, 150, 220, 54, ["Cofre aberto na memória" if pt else "Vault open in memory"], small=["apagado ao travar" if pt else "wiped on lock"]))
    b.append(arrow(300, 177, 230, 177))
    # recovery path
    b.append(box(10, 244, 180, 54, ["Chave de recuperação" if pt else "Recovery key"], small=["FRK1-…, 32 B, exibida 1 vez" if pt else "FRK1-…, 32 B, shown once"]))
    b.append(box(225, 244, 170, 54, ["HKDF-SHA256"], small=["info: ferrolho/recovery/v1"]))
    b.append(box(430, 244, 150, 54, ["recovery"], small=["DEK cifrada" if pt else "sealed DEK"]))
    b.append(arrow(190, 271, 225, 271)); b.append(arrow(395, 271, 430, 271)); b.append(arrow(580, 271, 640, 204, dash=True))
    b.append(label(700, 250, "reabre a DEK" if pt else "reopens the DEK", cls="fs"))
    return svg(760, 312, "".join(b), "Key hierarchy" if not pt else "Hierarquia de chaves")


# ---------------------------------------------------------------- figure 3: measured Argon2id cost
BENCH = [("t=1 · 64 MiB", 15), ("t=2 · 64 MiB", 27), ("t=3 · 64 MiB", 40), ("t=3 · 128 MiB", 85), ("t=3 · 256 MiB", 187), ("t=3 · 512 MiB", 389)]


def bench(lang):
    pt = lang == "pt"
    b = []
    mx = 420
    for i, (name, ms) in enumerate(BENCH):
        y = 18 + i * 34
        w = ms / mx * 430
        hi = " hi" if "256" in name else ""
        b.append(f"<text class='fc' x='118' y='{y + 15}' text-anchor='end'>{name}</text>")
        b.append(f"<rect class='bar{hi}' x='128' y='{y}' width='{w:.1f}' height='22' rx='4'/>")
        b.append(f"<text class='ft' x='{128 + w + 8:.1f}' y='{y + 16}'>{ms} ms</text>")
    b.append(label(128, 232, "mediana de 7 execuções, 4 threads, 32 bytes de saída (Apple M1, 8 núcleos, 8 GiB)" if pt else "median of 7 runs, 4 threads, 32-byte output (Apple M1, 8 cores, 8 GiB)", anchor="start"))
    b.append(label(128, 248, "barra destacada = padrão do Ferrolho" if pt else "highlighted bar = Ferrolho default", anchor="start"))
    return svg(640, 258, "".join(b), "Argon2id cost" if not pt else "Custo do Argon2id")


# ---------------------------------------------------------------- figure 4: request pipeline
def pipeline(lang):
    pt = lang == "pt"
    steps = [
        (["1 · Host"], ["endereço exato", "do servidor"] if pt else ["exact address", "of the server"]),
        (["2 · Origem"] if pt else ["2 · Origin"], ["igual ao Host", "(métodos de escrita)"] if pt else ["equals the Host", "(write methods)"]),
        (["3 · X-Ferrolho"], ["cabeçalho", "obrigatório (CSRF)"] if pt else ["required header", "(CSRF)"]),
        (["4 · Sessão"] if pt else ["4 · Session"], ["cookie HttpOnly", "tempo constante"] if pt else ["HttpOnly cookie", "constant time"]),
        (["5 · Reconfirmar"] if pt else ["5 · Reconfirm"], ["senha/biometria", "a cada 5 min"] if pt else ["password/biometrics", "every 5 min"]),
        (["6 · Rota"] if pt else ["6 · Route"], ["lista permitida", "por perfil"] if pt else ["allow-list", "per profile"]),
    ]
    b = []
    for i, (l, s) in enumerate(steps):
        x = 8 + i * 125
        b.append(box(x, 20, 112, 78, l, small=s, cls="fa" if i == 5 else "fb"))
        if i < 5:
            b.append(arrow(x + 112, 59, x + 125, 59))
    b.append(label(380, 128, "Cada camada rejeita sozinha: uma falha em qualquer etapa encerra a requisição antes do código da rota." if pt else "Each layer rejects on its own: a failure at any step ends the request before the route code runs."))
    return svg(760, 142, "".join(b), "Request pipeline" if not pt else "Cadeia de verificação")


# ---------------------------------------------------------------- figure 5: secure swap
def swap(lang):
    pt = lang == "pt"
    b = []
    b.append(f"<rect class='fd' x='8' y='8' width='360' height='214' rx='10'/><rect class='fd' x='392' y='8' width='360' height='214' rx='10'/>")
    b.append(label(188, 28, "Destinatário (quem vai receber)" if pt else "Receiver", cls="ft"))
    b.append(label(572, 28, "Remetente (quem envia)" if pt else "Sender", cls="ft"))
    b.append(box(28, 44, 150, 48, ["chave privada x" if pt else "private key x"], small=["fica no cofre dele" if pt else "stays in its vault"]))
    b.append(box(208, 44, 140, 48, ["endereço A" if pt else "address A"], cls="fa", small=["ferrolho1… (público)" if pt else "ferrolho1… (public)"]))
    b.append(arrow(178, 68, 208, 68))
    b.append(box(412, 44, 150, 48, ["chave efêmera e" if pt else "ephemeral key e"], small=["nova a cada envio" if pt else "new for every send"]))
    b.append(box(592, 44, 140, 48, ["E = e·G"], small=["vai junto da mensagem" if pt else "travels with the message"]))
    b.append(arrow(562, 68, 592, 68))
    b.append(arrow(278, 92, 520, 124, dash=True)); b.append(label(316, 119, "A (copiado por fora)" if pt else "A (copied out of band)"))
    b.append(box(412, 124, 150, 44, ["segredo = X25519(e, A)" if pt else "shared = X25519(e, A)"]))
    b.append(box(592, 124, 140, 44, ["HKDF-SHA256"], small=["sal = E‖A"]))
    b.append(arrow(562, 146, 592, 146))
    b.append(box(412, 178, 320, 38, ["XChaCha20-Poly1305 · AAD = FRS1‖E‖A"]))
    b.append(arrow(662, 168, 662, 178))
    b.append(box(28, 124, 320, 92, ["Abre com x" if pt else "Opens with x"], small=["segredo = X25519(x, E): o mesmo valor" if pt else "shared = X25519(x, E): the same value", "mesma chave derivada → decifra e confere a etiqueta" if pt else "same derived key → decrypts and checks the tag", "texto cifrado blindado (-----BEGIN FERROLHO SECRET-----)" if pt else "armored ciphertext (-----BEGIN FERROLHO SECRET-----)"]))
    return svg(760, 232, "".join(b), "Secure swap" if not pt else "Troca segura")


FIGS = {"arch": architecture, "keys": keys, "bench": bench, "pipe": pipeline, "swap": swap}
