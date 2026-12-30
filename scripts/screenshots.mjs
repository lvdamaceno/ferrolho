#!/usr/bin/env node
// Refaz docs/screenshots/{pt,en}-*.jpg com um cofre de demonstração (dados fictícios) numa pasta temporária.
// Não usa o seu cofre. Requer macOS (sips), Google Chrome, Go e Node 22+.
// Uso: node scripts/screenshots.mjs   (depois: python3 scripts/build_site.py, que leva as imagens ao guia do app)
import { execFileSync, spawn } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const out = join(root, 'docs', 'screenshots');
const tmp = mkdtempSync(join(tmpdir(), 'ferrolho-shots-'));
const CHROME = process.env.CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
const PORT = 47998, DEBUG = 9337, URL_ = `http://127.0.0.1:${PORT}/`;
const MASTER = 'trovao-caneta-9-lagoa-azul';
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const procs = [];

const bin = join(tmp, 'ferrolho');
const version = 'v' + readFileSync(join(root, 'VERSION'), 'utf8').trim();
execFileSync('go', ['build', '-ldflags', `-X main.version=${version}`, '-o', bin, './cmd/ferrolho'], { cwd: root, stdio: 'ignore' });

async function waitFor(fn, what) {
  for (let i = 0; i < 100; i++) { try { const v = await fn(); if (v) return v; } catch { /* ainda subindo */ } await sleep(100); }
  throw new Error('tempo esgotado: ' + what);
}

async function browser() {
  const p = spawn(CHROME, ['--headless=new', '--disable-gpu', '--hide-scrollbars', `--user-data-dir=${join(tmp, 'chrome')}`, `--remote-debugging-port=${DEBUG}`, 'about:blank'], { stdio: 'ignore' });
  procs.push(p);
  const page = await waitFor(async () => (await (await fetch(`http://127.0.0.1:${DEBUG}/json`)).json()).find((x) => x.type === 'page'), 'Chrome');
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r, j) => { ws.onopen = r; ws.onerror = j; });
  let id = 0; const pending = new Map();
  ws.onmessage = (e) => { const m = JSON.parse(e.data); if (pending.has(m.id)) { pending.get(m.id)(m); pending.delete(m.id); } };
  const send = (method, params = {}) => new Promise((resolve, reject) => {
    pending.set(++id, (m) => (m.error ? reject(new Error(method + ': ' + m.error.message)) : resolve(m.result)));
    ws.send(JSON.stringify({ id, method, params }));
  });
  const js = async (expr) => {
    const r = await send('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true });
    if (r.exceptionDetails) throw new Error(expr.slice(0, 80) + ' → ' + (r.exceptionDetails.exception?.description || r.exceptionDetails.text));
    return r.result.value;
  };
  return { send, js, close: () => ws.close() };
}

// ---------- demonstração ----------
async function seed(js, pt) {
  const L = (a, b) => (pt ? a : b);
  const post = (path, body) => js(`api(${JSON.stringify(path)}, 'POST', ${JSON.stringify(body)}).then(() => true)`);
  const company = L('Minha Empresa', 'My Company'), personal = L('Projetos Pessoais', 'Personal Projects');
  const shop = L('loja-online', 'online-store'), pay = L('api-pagamentos', 'payments-api'), blog = L('blog-pessoal', 'personal-blog');
  for (const [project, env, workspace] of [[pay, '', company], [pay, 'prod', company], [shop, '', company], [shop, 'prod', company], [shop, 'staging', company], [blog, '', personal], [blog, 'prod', personal]]) {
    await post('env', { project, env, workspace });
  }
  const vars = [[pay, 'prod', ['DATABASE_URL', 'STRIPE_SECRET_KEY']], [shop, 'prod', ['DATABASE_URL', 'JWT_SECRET', 'REDIS_URL', 'SENTRY_DSN', 'SMTP_PASSWORD', 'STRIPE_SECRET_KEY']],
    [shop, 'staging', ['DATABASE_URL', 'JWT_SECRET']], [blog, 'prod', ['API_TOKEN']]];
  for (const [project, env, keys] of vars) for (const key of keys) await post('var', { project, env, key, value: 'demo-' + key.toLowerCase() + '-7Hq2xK9' });

  const item = async (project, name, value, meta) => {
    await post('secret', { project, name, value });
    await post('meta', { project, env: '', key: name, meta: { fields: [], tags: [], favorite: false, ...meta } });
  };
  const field = (name, value, secret = false) => ({ name, value, secret });
  await item(pay, L('Chave SSH deploy', 'Deploy SSH key'), 'demo-ssh-key-material', { kind: 'ssh' });
  await item(pay, L('Licença JetBrains', 'JetBrains license'), 'DEMO-7H2K-9QXM-4TRB', { kind: 'license' });
  await item(pay, L('Painel Stripe', 'Stripe dashboard'), 'Vx9#mQ2p!Lr7zTa4', { kind: 'login', tags: [L('produção', 'production')], fields: [field('usuário', 'ana@acme.example'), field('URL', 'https://dashboard.stripe.com'), field('PIN', '4821', true)], totp: 'JBSWY3DPEHPK3PXP' });

  const cats = [['E-mail', 'mail', '#2563eb'], [L('Redes sociais', 'Social networks'), 'users', '#db2777'],
    [L('Ferramentas internas', 'Internal tools'), 'terminal', '#c2410c'], [L('Compras e lazer', 'Shopping and leisure'), 'star', '#0891b2']]
    .map(([name, icon, color]) => ({ name, icon, color }));
  await post('categories', { list: cats });
  const cat = (i) => cats[i].name;
  const login = (name, value, user, url, c, favorite = false) => item('Senhas', name, value, { kind: 'login', favorite, category: cat(c), fields: [field('usuário', user), field('URL', url)] });
  await login('Gmail', 'Rk4!vPq8#sZm2Wd', 'ana.silva@gmail.com', 'https://mail.google.com', 0, true);
  await login('Outlook', 'Ht7@nLc3$yBf9Jx', 'ana.silva@outlook.com', 'https://outlook.live.com', 0);
  await login('Instagram', 'Qm2%dWs6&kPz8Vr', '@ana.silva', 'https://instagram.com', 1);
  await login('LinkedIn', 'Zp9*gTf4!hNc5Ly', 'ana.silva@gmail.com', 'https://linkedin.com', 1);
  await login('X Twitter', 'Bv5#jRm1@xKs7Qd', '@anasilva', 'https://x.com', 1);
  await login('GitHub', 'Wn3$cYh8%tLq2Fm', 'anasilva', 'https://github.com', 2);
  await login(L('Painel interno', 'Admin panel'), 'Dx6&fJv9*rGb4Tn', 'ana', 'https://admin.acme.example', 2);
  await login('Amazon', 'Kc8!pXw2#mHz6Rs', 'ana.silva@gmail.com', 'https://amazon.com', 3);
  await login('Netflix', 'Kc8!pXw2#mHz6Rs', 'ana.silva@gmail.com', 'https://netflix.com', 3);
  const wifi = (name, ssid, sec, favorite = false) => item('Senhas', name, 'rede-demo-' + ssid.toLowerCase(), { kind: 'wifi', favorite, fields: [field('SSID', ssid), field('Segurança', sec)] });
  await wifi(L('Wi-Fi de casa', 'Home Wi-Fi'), 'CasaAna_5G', 'WPA2/WPA3', true);
  await wifi(L('Wi-Fi de visitantes', 'Guest Wi-Fi'), L('Casa-Visitas', 'Home-Guests'), 'WPA2');
  await wifi(L('Wi-Fi do escritório', 'Office Wi-Fi'), L('Empresa-Corp', 'Acme-Corp'), 'WPA2');
  for (const [name, num, date] of [[L('Cartão Visa', 'Visa card'), '4111 1111 1111 1111', '08/29'], [L('Cartão Mastercard', 'Mastercard'), '5555 5555 5555 4444', '03/28']]) {
    await item('Senhas', name, num, { kind: 'card', fields: [field('titular', 'ANA SILVA'), field('validade', date)] });
  }
  await item('Senhas', L('Nota do cofre', 'Safe note'), L('Combinação do cofre: 00-00-00', 'Safe combination: 00-00-00'), { kind: 'note' });
  await item('Senhas', L('Passaporte', 'Passport'), 'XX000000', { kind: 'identity' });
  await item('Senhas', L('Conta antiga', 'Old account'), 'demo-conta-antiga-9Xq', { kind: 'login' });
  await js(`api('secret', 'DELETE', ${JSON.stringify({ project: 'Senhas', name: L('Conta antiga', 'Old account') })}).then(() => true)`);
  await post('backups', { action: 'now' }).catch(() => {});
  return { shop, pay, stripe: L('Painel Stripe', 'Stripe dashboard') };
}

// ---------- capturas ----------
async function run(lang) {
  const pt = lang === 'pt';
  const dir = join(tmp, lang);
  const server = spawn(bin, ['ui', '--port', String(PORT), '--no-open', '--idle', '1h'], { env: { ...process.env, FERROLHO_VAULT: join(dir, (pt ? 'Pessoal' : 'Personal') + '.db') }, stdio: 'ignore' });
  procs.push(server);
  await waitFor(async () => (await fetch(URL_ + 'api/state')).ok, 'servidor');
  const b = await browser();
  const { send, js } = b;
  const viewport = async (width, height) => send('Emulation.setDeviceMetricsOverride', { width, height, deviceScaleFactor: 2, mobile: false });
  const load = async () => { await send('Page.navigate', { url: URL_ }); await sleep(900); };

  const shot = async (name, w, h, clip) => {
    await sleep(600);
    await js(`document.querySelectorAll('.toast').forEach((e) => e.remove()); document.activeElement && !document.querySelector('.auth-card') && document.activeElement.blur(); true`);
    const { data } = await send('Page.captureScreenshot', { format: 'png', ...(clip ? { clip: { ...clip, scale: 1 } } : {}) });
    const png = join(tmp, 'shot.png');
    writeFileSync(png, Buffer.from(data, 'base64'));
    execFileSync('sips', ['-z', String(h), String(w), '-s', 'format', 'jpeg', '-s', 'formatOptions', '85', png, '--out', join(out, `${lang}-${name}.jpg`)], { stdio: 'ignore' });
    console.log(`${lang}-${name}`);
  };

  await viewport(1200, 800);
  await load();
  await js(`localStorage.clear(); localStorage.setItem('ferrolho.lang', '${lang}'); true`);
  // Recorta a faixa em volta do cartão de entrada, sem cortar o título.
  const authShot = async (name) => {
    await sleep(400);
    const r = await js(`(() => { const e = document.querySelector('.auth-card') || document.querySelector('#app > * > *'); const b = e.getBoundingClientRect(); return { y: b.y, h: b.height }; })()`);
    const h = Math.max(520, Math.ceil(r.h) + 40);
    await shot(name, 1200, h, { x: 0, y: Math.max(0, r.y - (h - r.h) / 2), width: 1200, height: h });
  };
  await load();
  await authShot('setup');
  await js(`api('setup', 'POST', { password: '${MASTER}' }).then(() => true)`);
  await load();
  const names = await seed(js, pt);
  // A tela de desbloqueio é desenhada a partir do estado: mostra Touch ID e arquivo-chave sem mexer no Keychain.
  await js(`showAuth({ state: { exists: true, unlocked: false, touchid: true, keyfile: true, vaults: [], vault: '${pt ? 'Pessoal' : 'Personal'}' } }); true`);
  await authShot('unlock');
  await js(`api('unlock', 'POST', { password: '${MASTER}' }).then(() => true)`);
  await js(`localStorage.setItem('ferrolho.seen', '1'); true`);

  // Volta à tela inicial limpa (sem janelas) no tamanho pedido.
  const home = async (w = 1100, h = 673, tab = 'projects', sub = 'logins') => {
    await viewport(w, h);
    await js(`localStorage.setItem('fl-home', '${tab}'); localStorage.setItem('fl-pwsub', '${sub}'); true`);
    await load();
    await js(`closeAllModals(); true`);
    await sleep(200);
  };
  const open = async (name, call, tab, w = 1100, h = 673) => {
    await home(w, h, tab);
    await js(`Promise.resolve(${call}).then(() => true)`);
    await shot(name, w, h);
  };

  await home(1400, 820); await shot('home', 2800, 1640);
  await home(1100, 673, 'passwords'); await shot('passwords', 1100, 673);
  await home(1100, 673, 'passwords', 'wifi'); await shot('wifi', 1100, 673);
  await home(1100, 673, 'passwords', 'cards'); await shot('cards', 1100, 673);
  await home(); await js(`select({ project: '${names.shop}', env: 'prod' }); true`); await shot('project', 1100, 673);
  await home(); await js(`select({ project: '${names.pay}', secrets: true }); true`); await shot('secrets', 1100, 673);
  await home(); await js(`select({ project: 'Senhas', secrets: true }, 'Gmail'); true`); await shot('pwdetail', 1100, 673);
  await home(1200, 737); await js(`select({ project: '${names.pay}', secrets: true }); editMeta({ project: '${names.pay}', env: '' }, curProject().secrets.find((i) => i.key === '${names.stripe}')); true`); await shot('edit', 1200, 737);
  await open('import', 'openImportFrom()', 'projects', 1200, 737);
  await open('pwimport', 'openImportFrom()', 'passwords');
  await open('audit', 'openAudit()');
  await open('conn', 'openConnectors()');
  await open('generator', 'openGenerator()');
  await open('palette', 'openPalette()');
  await open('settings', 'openSettings()');
  await open('trash', 'openTrash()');
  await open('health', 'openHealth()');
  await open('handover', 'openHandover()');
  await home();
  await js(`openExtensions().then(() => true)`);
  await sleep(500);
  await js(`[...document.querySelectorAll('.modal button')].find((e) => e.textContent.includes(t('extGen'))).click(); true`);
  await shot('extension', 1100, 673);
  await open('share', 'openShare()');
  await home();
  await js(`openBackups().then(() => true)`);
  await sleep(500);
  await js(`document.querySelectorAll('.modal *').forEach((e) => e.childNodes.forEach((n) => { if (n.nodeType === 3) n.textContent = n.textContent.split(${JSON.stringify(dir)}).join('~/.ferrolho'); })); true`);
  await shot('backups', 1100, 673);
  await home(390, 844); await shot('phone', 560, 1212);

  b.close();
  procs.forEach((p) => p.kill());
  await sleep(1000);
}

try {
  for (const lang of ['pt', 'en']) await run(lang);
} finally {
  procs.forEach((p) => p.kill());
  await sleep(500);
  rmSync(tmp, { recursive: true, force: true, maxRetries: 5 });
}
