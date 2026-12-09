'use strict';
// Ferrolho UI. All DOM is built with createElement/textContent (never innerHTML) to rule out XSS.

// ---------------------------------------------------------------- i18n
const I18N = {
  pt: {
    unlockTitle: 'Destravar cofre', unlockSub: 'Digite sua senha mestra para continuar.',
    setupTitle: 'Bem-vindo ao Ferrolho', setupSub: 'Crie uma senha mestra. Ela protege tudo e não pode ser recuperada se for esquecida. Prefira uma frase longa.',
    password: 'Senha mestra', repeat: 'Repita a senha', createVault: 'Criar cofre', unlock: 'Destravar', touch: 'Usar Touch ID', or: 'ou',
    mismatch: 'As senhas não conferem', reauthTitle: 'Confirme que é você', reauthSub: 'Por segurança, digite a senha mestra para ver valores.', confirm: 'Confirmar', pwWeak: ['Use pelo menos 12 caracteres (de preferência uma frase longa).', 'Misture maiúsculas, minúsculas, números e símbolos, ou use uma frase com 16+ caracteres.', 'Muito repetida ou previsível.', 'Contém uma senha muito comum.'], cancelled: 'Cancelado', idle: 'Cofre travado por inatividade.', locked: 'Cofre travado',
    search: 'Buscar…', importFromRender: 'Importar do Render', projects: 'Projetos', newProject: 'Novo projeto', newEnv: 'Novo ambiente', secretsNotes: 'Segredos e notas',
    lock: 'Travar cofre', audit: 'Auditoria', generator: 'Gerador de senhas', render: 'Render', theme: 'Alternar tema', language: 'English',
    vars: 'variáveis', secretsCount: 'segredos', newVar: 'Nova variável', newSecret: 'Novo segredo', importEnv: 'Importar .env', exportEnv: 'Exportar .env',
    filter: 'Filtrar…', name: 'Nome', value: 'Valor', updated: 'Atualizada', save: 'Salvar', cancel: 'Cancelar', close: 'Fechar', del: 'Excluir',
    edit: 'Editar', copy: 'Copiar', copied: 'Copiado — a área de transferência limpa em 30s', saved: 'Salvo', show: 'Mostrar', hide: 'Ocultar',
    history: 'Histórico', restore: 'Restaurar', versions: 'versões', current: 'atual', details: 'Detalhes', revealHint: 'Mostre o valor para ver o histórico de versões.',
    emptyVars: 'Nada aqui ainda', emptyVarsHelp: 'Adicione um item ou importe de um arquivo .env.', noMatch: 'Nada encontrado',
    welcomeTitle: 'Seu cofre está vazio', welcomeText: 'Conecte sua conta do Render para trazer as variáveis de todos os serviços de uma vez, ou crie um projeto manualmente.',
    connectRender: 'Conectar ao Render', pick: 'Escolha um ambiente na barra lateral', pickHelp: 'Ou use ⌘K para buscar qualquer variável.',
    projectName: 'Nome do projeto', envName: 'Nome do ambiente', create: 'Criar',
    confirmTitle: 'Tem certeza?', confirmDelVar: 'Excluir {name}? Esta ação não pode ser desfeita.', confirmDelEnv: 'Excluir o ambiente {name} e todas as suas variáveis?',
    confirmDelProject: 'Excluir o projeto {name} com todos os ambientes e segredos?', confirmDelKey: 'Remover esta API key do cofre?',
    renderLinked: 'Render', renderNone: 'Não ligado ao Render', link: 'Ligar a serviço', pull: 'Atualizar do Render', push: 'Enviar ao Render', diff: 'Ver diferenças',
    noDiff: 'Sem diferenças — tudo igual ao Render.', diffAdded: 'Novas', diffChanged: 'Alteradas', diffRemoved: 'Serão removidas do Render',
    pushWarn: 'Isto SUBSTITUI todas as variáveis do serviço no Render pelas do cofre. As marcadas em vermelho serão removidas.', pushTarget: 'Destino',
    renderTitle: 'Conexão com o Render', renderHelp: 'No Render, cada API key vale para UM workspace. Se você usa vários, crie uma key por workspace e adicione todas aqui. Ficam guardadas só dentro do cofre criptografado.',
    renderPerms: 'Ao criar a key, escolha o workspace e marque: Services → Read; Environment variables and secret files → Read & write; Projects and environments → Read (para agrupar como no Render). Ou use "All".',
    openRender: 'Abrir página de API keys do Render', renderPermsTitle: 'Permissões necessárias na key', renderPermsOr: 'Ao criar a key no Render, escolha o workspace e marque estas permissões (ou use "All").', keysTitle: 'Keys cadastradas', addKeyTitle: 'Adicionar uma key', servicesTitle: 'Serviços', keyLabel: 'Rótulo (ex.: nome do workspace)', addKey: 'Adicionar key', testKeys: 'Testar e listar serviços',
    noServices: 'Nenhum serviço encontrado. Confira se a key tem Services → Read e se é do workspace certo.', importVars: 'Importar', importAll: 'Importar todos',
    importAllHelp: 'Reproduz a organização do Render: um projeto do Ferrolho para cada projeto do Render, com cada um dos {n} serviços como um ambiente dentro dele (serviços sem projeto ficam num projeto com o nome do workspace). Traz as variáveis de todos. Ambientes já importados são movidos para o lugar certo. Nada é alterado no Render.',
    varsImported: 'variáveis importadas', ignored: 'ignoradas', workspace: 'Workspace', service: 'Serviço', linkHelp: 'Cada ambiente liga a UM serviço de UM workspace.',
    pasteEnv: 'Cole o conteúdo do .env', importTitle: 'Importar .env', exportTitle: 'Exportar .env',
    generate: 'Gerar', length: 'Tamanho', symbols: 'Símbolos', actions: 'Ações', noKeys: 'Nenhuma key cadastrada ainda.',
    strength: ['Muito fraca', 'Fraca', 'Boa', 'Forte'], search2: 'Buscar projetos, ambientes e variáveis…', noResults: 'Nenhum resultado',
    multiline: 'Aceita várias linhas (chaves PEM, certificados, notas).', pushed: 'Enviado ao Render', pulled: 'Variáveis atualizadas',
    linked: 'Ambiente ligado', now: 'agora',
  },
  en: {
    unlockTitle: 'Unlock vault', unlockSub: 'Enter your master password to continue.',
    setupTitle: 'Welcome to Ferrolho', setupSub: 'Create a master password. It protects everything and cannot be recovered if forgotten. A long passphrase works best.',
    password: 'Master password', repeat: 'Repeat password', createVault: 'Create vault', unlock: 'Unlock', touch: 'Use Touch ID', or: 'or',
    mismatch: 'Passwords do not match', reauthTitle: 'Confirm it is you', reauthSub: 'For safety, enter the master password to view values.', confirm: 'Confirm', pwWeak: ['Use at least 12 characters (a long passphrase is best).', 'Mix upper/lower case, numbers and symbols, or use a 16+ character passphrase.', 'Too repetitive or predictable.', 'Contains a very common password.'], cancelled: 'Cancelled', idle: 'Vault locked after inactivity.', locked: 'Vault locked',
    search: 'Search…', importFromRender: 'Import from Render', projects: 'Projects', newProject: 'New project', newEnv: 'New environment', secretsNotes: 'Secrets & notes',
    lock: 'Lock vault', audit: 'Audit log', generator: 'Password generator', render: 'Render', theme: 'Toggle theme', language: 'Português',
    vars: 'variables', secretsCount: 'secrets', newVar: 'New variable', newSecret: 'New secret', importEnv: 'Import .env', exportEnv: 'Export .env',
    filter: 'Filter…', name: 'Name', value: 'Value', updated: 'Updated', save: 'Save', cancel: 'Cancel', close: 'Close', del: 'Delete',
    edit: 'Edit', copy: 'Copy', copied: 'Copied — clipboard clears in 30s', saved: 'Saved', show: 'Show', hide: 'Hide',
    history: 'History', restore: 'Restore', versions: 'versions', current: 'current', details: 'Details', revealHint: 'Show the value to see the version history.',
    emptyVars: 'Nothing here yet', emptyVarsHelp: 'Add an item or import from a .env file.', noMatch: 'Nothing found',
    welcomeTitle: 'Your vault is empty', welcomeText: 'Connect your Render account to pull the variables of all your services at once, or create a project manually.',
    connectRender: 'Connect to Render', pick: 'Pick an environment in the sidebar', pickHelp: 'Or press ⌘K to search any variable.',
    projectName: 'Project name', envName: 'Environment name', create: 'Create',
    confirmTitle: 'Are you sure?', confirmDelVar: 'Delete {name}? This cannot be undone.', confirmDelEnv: 'Delete environment {name} and all its variables?',
    confirmDelProject: 'Delete project {name} with all environments and secrets?', confirmDelKey: 'Remove this API key from the vault?',
    renderLinked: 'Render', renderNone: 'Not linked to Render', link: 'Link to service', pull: 'Update from Render', push: 'Push to Render', diff: 'View differences',
    noDiff: 'No differences — identical to Render.', diffAdded: 'New', diffChanged: 'Changed', diffRemoved: 'Will be removed from Render',
    pushWarn: 'This REPLACES all variables of the service on Render with the vault ones. Red ones will be removed.', pushTarget: 'Target',
    renderTitle: 'Render connection', renderHelp: 'On Render, each API key is scoped to ONE workspace. If you use several, create one key per workspace and add them all here. They are stored only inside the encrypted vault.',
    renderPerms: 'When creating the key, pick the workspace and grant: Services → Read; Environment variables and secret files → Read & write; Projects and environments → Read (to group like Render). Or use "All".',
    openRender: 'Open Render API keys page', renderPermsTitle: 'Permissions needed on the key', renderPermsOr: 'When creating the key on Render, pick the workspace and grant these permissions (or use "All").', keysTitle: 'Stored keys', addKeyTitle: 'Add a key', servicesTitle: 'Services', keyLabel: 'Label (e.g. workspace name)', addKey: 'Add key', testKeys: 'Test & list services',
    noServices: 'No services found. Check the key has Services → Read and belongs to the right workspace.', importVars: 'Import', importAll: 'Import all',
    importAllHelp: 'Mirrors the Render layout: one Ferrolho project per Render project, with each of the {n} services as an environment inside it (services without a project go to a project named after the workspace). Pulls all the variables. Already imported environments are moved to the right place. Nothing is changed on Render.',
    varsImported: 'variables imported', ignored: 'ignored', workspace: 'Workspace', service: 'Service', linkHelp: 'Each environment links to ONE service in ONE workspace.',
    pasteEnv: 'Paste the .env contents', importTitle: 'Import .env', exportTitle: 'Export .env',
    generate: 'Generate', length: 'Length', symbols: 'Symbols', actions: 'Actions', noKeys: 'No keys added yet.',
    strength: ['Very weak', 'Weak', 'Good', 'Strong'], search2: 'Search projects, environments and variables…', noResults: 'No results',
    multiline: 'Multi-line allowed (PEM keys, certificates, notes).', pushed: 'Pushed to Render', pulled: 'Variables updated',
    linked: 'Environment linked', now: 'now',
  },
};

const LS = {
  get(k, d) { try { return localStorage.getItem('ferrolho.' + k) || d; } catch (_) { return d; } },
  set(k, v) { try { localStorage.setItem('ferrolho.' + k, v); } catch (_) { /* ignore */ } },
};
let lang = LS.get('lang', 'pt');
const t = (k, vars) => {
  let s = (I18N[lang] && I18N[lang][k]) ?? I18N.pt[k] ?? k;
  if (vars && typeof s === 'string') for (const [a, b] of Object.entries(vars)) s = s.split('{' + a + '}').join(b);
  return s;
};

function applyTheme() {
  const th = LS.get('theme', 'auto');
  if (th === 'auto') document.documentElement.removeAttribute('data-theme');
  else document.documentElement.dataset.theme = th;
}
applyTheme();
document.documentElement.lang = lang === 'pt' ? 'pt-BR' : 'en';

// ---------------------------------------------------------------- DOM helpers
const SVGNS = 'http://www.w3.org/2000/svg';
const ICONS = {
  lock: 'M7 11V7a5 5 0 0110 0v4M5 11h14v10H5z',
  key: 'M21 2l-2 2m-7.6 7.6a5 5 0 11-7 7 5 5 0 017-7zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4',
  search: 'M21 21l-4.3-4.3M11 18a7 7 0 100-14 7 7 0 000 14z',
  plus: 'M12 5v14M5 12h14',
  eye: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12zM12 15a3 3 0 100-6 3 3 0 000 6z',
  eyeOff: 'M17.9 17.9A10 10 0 0112 19C6 19 2 12 2 12a18 18 0 015-5.9M9.9 4.2A9 9 0 0112 4c6 0 10 8 10 8a18 18 0 01-2.2 3.2M1 1l22 22',
  copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
  trash: 'M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6M10 11v6M14 11v6',
  edit: 'M12 20h9M16.5 3.5a2.1 2.1 0 013 3L7 19l-4 1 1-4z',
  chevR: 'M9 6l6 6-6 6',
  cloud: 'M18 10a6 6 0 00-11.7-1.5A4.5 4.5 0 007 18h11a4 4 0 000-8z',
  upload: 'M12 16V4M7 9l5-5 5 5M4 20h16',
  download: 'M12 4v12M7 11l5 5 5-5M4 20h16',
  refresh: 'M3 12a9 9 0 0115-6.7L21 8M21 3v5h-5M21 12a9 9 0 01-15 6.7L3 16M3 21v-5h5',
  list: 'M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01',
  sparkle: 'M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8zM19 16l.7 2.3L22 19l-2.3.7L19 22l-.7-2.3L16 19l2.3-.7z',
  sun: 'M12 17a5 5 0 100-10 5 5 0 000 10zM12 1v2M12 21v2M4.2 4.2l1.4 1.4M18.4 18.4l1.4 1.4M1 12h2M21 12h2M4.2 19.8l1.4-1.4M18.4 5.6l1.4-1.4',
  x: 'M18 6L6 18M6 6l12 12',
  dots: 'M12 5h.01M12 12h.01M12 19h.01',
  folder: 'M3 7a2 2 0 012-2h4l2 2h8a2 2 0 012 2v9a2 2 0 01-2 2H5a2 2 0 01-2-2z',
  layers: 'M12 2l10 5-10 5L2 7zM2 17l10 5 10-5M2 12l10 5 10-5',
  check: 'M20 6L9 17l-5-5',
  building: 'M4 21V5a2 2 0 012-2h8a2 2 0 012 2v16M16 9h2a2 2 0 012 2v10M3 21h18M8 7h4M8 11h4M8 15h4',
  external: 'M18 13v6H5V6h6M15 3h6v6M10 14L21 3',
  globe: 'M12 21a9 9 0 100-18 9 9 0 000 18zM3 12h18M12 3a14 14 0 010 18M12 3a14 14 0 000 18',
  fingerprint: 'M12 11a2 2 0 00-2 2c0 3-1 5-2 7M12 7a6 6 0 00-6 6c0 2 0 3-.5 5M12 3a10 10 0 00-10 10M17 20c.5-2 1-4 1-7a6 6 0 00-9-5.2M22 13c0 3-.5 5-1 7M12 15c0 3-.5 5-1.5 7',
};
function icon(name, size) {
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', '0 0 24 24');
  s.setAttribute('class', 'i');
  s.setAttribute('aria-hidden', 'true');
  if (size) { s.style.width = size + 'px'; s.style.height = size + 'px'; }
  const p = document.createElementNS(SVGNS, 'path');
  p.setAttribute('d', ICONS[name] || '');
  s.append(p);
  return s;
}

function h(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === undefined || v === null || v === false) continue;
    if (k === 'class') e.className = v;
    else if (k === 'style') e.style.cssText = v; // CSSOM is allowed by CSP; setAttribute('style') is not
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'value') e.value = v;
    else e.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat(Infinity)) if (k !== null && k !== undefined && k !== false) e.append(k.nodeType ? k : document.createTextNode(String(k)));
  return e;
}

function btn(label, opts = {}) {
  const { cls = '', ic, onclick, title, disabled } = opts;
  const b = h('button', { class: 'btn ' + cls, type: 'button', title, 'aria-label': title || label || undefined, disabled }, ic ? icon(ic) : null, label ? h('span', {}, label) : null);
  if (onclick) b.addEventListener('click', onclick);
  return b;
}
const iconBtn = (ic, title, onclick, cls = '') => btn('', { cls: 'icon ' + cls, ic, title, onclick });

function ago(iso) {
  const sec = (Date.now() - new Date(iso).getTime()) / 1000;
  if (!isFinite(sec)) return '';
  if (sec < 45) return t('now');
  const rtf = new Intl.RelativeTimeFormat(lang === 'pt' ? 'pt-BR' : 'en', { numeric: 'auto' });
  for (const [unit, s] of [['year', 31536000], ['month', 2592000], ['day', 86400], ['hour', 3600], ['minute', 60]]) {
    if (sec >= s) return rtf.format(-Math.floor(sec / s), unit);
  }
  return t('now');
}
const fullDate = (iso) => new Date(iso).toLocaleString(lang === 'pt' ? 'pt-BR' : 'en');

// ---------------------------------------------------------------- API / toast / clipboard
const $app = document.getElementById('app');
const toasts = h('div', { class: 'toasts' });
document.body.append(toasts);

function toast(msg, isErr) {
  const el = h('div', { class: 'toast' + (isErr ? ' err' : '') }, isErr ? null : icon('check'), msg);
  toasts.append(el);
  setTimeout(() => el.remove(), isErr ? 5000 : 2600);
}

async function api(path, method = 'GET', body) {
  const opt = { method, headers: { 'X-Ferrolho': '1' }, credentials: 'same-origin' };
  if (body !== undefined) { opt.body = JSON.stringify(body); opt.headers['Content-Type'] = 'application/json'; }
  const r = await fetch('/api/' + path, opt);
  const j = await r.json().catch(() => ({}));
  if (r.status === 401 && !path.startsWith('unlock')) { showAuth({ msg: t('idle') }); throw new Error(t('locked')); }
  if (!r.ok) { const e = new Error(j.error || r.statusText); e.code = j.code; throw e; }
  return j;
}

let clipTimer = null;
async function copyText(text) {
  try { await navigator.clipboard.writeText(text); } catch (_) { toast('Clipboard indisponível', true); return; }
  toast(t('copied'));
  clearTimeout(clipTimer);
  clipTimer = setTimeout(() => navigator.clipboard.writeText('').catch(() => {}), 30000);
}

// ---------------------------------------------------------------- modal / menu / confirm
let modalStack = [];
function modal({ title, body, actions, wide, center }) {
  const ov = h('div', { class: 'overlay' + (center ? ' center' : '') });
  const close = () => { ov.remove(); modalStack = modalStack.filter((m) => m !== close); };
  const foot = actions ? h('div', { class: 'modal-foot' }, actions(close)) : null;
  ov.append(h('div', { class: 'modal' + (wide ? ' wide' : ''), role: 'dialog', 'aria-label': title },
    h('div', { class: 'modal-head' }, h('h3', {}, title), iconBtn('x', t('close'), close)),
    h('div', { class: 'modal-body' }, body), foot));
  ov.addEventListener('mousedown', (e) => { if (e.target === ov) close(); });
  document.body.append(ov);
  modalStack.push(close);
  const f = ov.querySelector('input:not([readonly]):not([type=range]):not([type=checkbox]),textarea:not([readonly])');
  if (f) f.focus();
  return close;
}
const closeAllModals = () => { [...modalStack].forEach((c) => c()); };

function ask(title, message, { ok = t('del'), danger = true } = {}) {
  return new Promise((resolve) => {
    let done = false;
    const fin = (v, close) => { if (done) return; done = true; close(); resolve(v); };
    modal({ title, center: true, body: h('p', { class: 'help' }, message), actions: (close) => [
      btn(t('cancel'), { onclick: () => fin(false, close) }),
      btn(ok, { cls: danger ? 'danger solid' : 'primary', onclick: () => fin(true, close) }),
    ] });
  });
}

let openMenu = null;
function menu(anchor, items) {
  if (openMenu) openMenu();
  const m = h('div', { class: 'menu' }, items.filter(Boolean).map((it) =>
    h('button', { class: it.danger ? 'danger' : '', type: 'button', onclick: () => { close(); it.onclick(); } }, icon(it.icon), it.label)));
  const r = anchor.getBoundingClientRect();
  document.body.append(m);
  m.style.top = Math.max(10, Math.min(r.bottom + 6, window.innerHeight - m.offsetHeight - 10)) + 'px';
  m.style.left = Math.max(10, Math.min(r.right - m.offsetWidth, window.innerWidth - m.offsetWidth - 10)) + 'px';
  const onDoc = (e) => { if (!m.contains(e.target)) close(); };
  function close() { m.remove(); document.removeEventListener('mousedown', onDoc, true); openMenu = null; }
  setTimeout(() => document.addEventListener('mousedown', onDoc, true), 0);
  openMenu = close;
}

document.addEventListener('keydown', (e) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); if (S.unlocked) openPalette(); }
  else if (e.key === 'Escape') {
    if (openMenu) openMenu();
    else if (modalStack.length) modalStack[modalStack.length - 1]();
    else if (S.detail) { S.detail = null; renderDetail(); if (S.redrawRows) S.redrawRows(); }
  }
});

// ---------------------------------------------------------------- state
const S = {
  unlocked: false, tree: [], sel: null, // sel: {project, env} | {project, secrets:true}
  filter: '', side: '', open: new Set(), openGroups: new Set(), detail: null, vals: new Map(), redrawRows: null,
};
const els = {};
const vkey = (ctx, key) => ctx.project + '\u0000' + (ctx.env || '') + '\u0000' + key;
function askReauth() {
  return new Promise((resolve, reject) => {
    let done = false;
    const pw = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('password'), 'aria-label': t('password') });
    const err = h('div', { class: 'err' });
    const fin = (ok, close) => { if (done) return; done = true; close(); ok ? resolve() : reject(new Error(t('cancelled'))); };
    let closeFn = null;
    const go = async (body) => {
      err.textContent = '';
      try { await api('reauth', 'POST', body); pw.value = ''; fin(true, closeFn); } catch (e) { err.textContent = e.message; }
    };
    pw.addEventListener('keydown', (e) => { if (e.key === 'Enter') go({ password: pw.value }); });
    closeFn = modal({ title: t('reauthTitle'), center: true,
      body: h('div', {}, h('p', { class: 'help' }, t('reauthSub')), h('label', { class: 'field' }, h('span', {}, t('password')), pw), err),
      actions: (close) => [
        S.touchid ? btn(t('touch'), { ic: 'fingerprint', onclick: () => go({ touchid: true }) }) : null,
        btn(t('cancel'), { onclick: () => fin(false, close) }),
        btn(t('confirm'), { cls: 'primary', onclick: () => go({ password: pw.value }) }),
      ] });
  });
}
async function withReauth(fn) {
  try { return await fn(); } catch (e) { if (e.code !== 'reauth') throw e; await askReauth(); return fn(); }
}
const reveal = (ctx, key) => withReauth(() => api('reveal?' + new URLSearchParams({ project: ctx.project, env: ctx.env || '', key })));
const curProject = () => S.tree.find((p) => p.name === (S.sel && S.sel.project));
const curEnv = () => { const p = curProject(); return p && S.sel && S.sel.env ? p.envs.find((e) => e.name === S.sel.env) : null; };

function select(sel, detailKey = null) {
  S.sel = sel; S.filter = ''; S.detail = detailKey; S.vals.clear();
  if (sel) { S.open.add(sel.project); const pr = S.tree.find((x) => x.name === sel.project); if (pr && pr.group) S.openGroups.add(pr.group); }
  renderSidebar(); renderContent(); renderDetail();
}

// ---------------------------------------------------------------- auth screen
function weakReason(pw) { // mirrors vault.CheckPassword; returns index into t('pwWeak') or -1
  const r = [...pw];
  if (r.length < 12) return 0;
  if (new Set(r).size < 6) return 2;
  const seq = (st) => r.every((c, i) => i === 0 || c.codePointAt(0) - r[i - 1].codePointAt(0) === st);
  if (seq(0) || seq(1) || seq(-1)) return 2;
  const low = pw.toLowerCase(), letters = low.replace(/[^\p{L}]/gu, '');
  for (const w of ['password', 'senha', 'qwerty', 'qwertyuiop', 'asdfgh', 'letmein', 'welcome', 'admin', 'iloveyou', 'master', 'abc123', '123456', '654321', '111111', '000000', 'ferrolho', 'changeme', 'trustno1', 'dragon', 'football', 'monkey', 'bemvindo', 'mudar123'])
    if (low === w || letters === w || (low.includes(w) && r.length < 20)) return 3;
  const classes = [/\p{Ll}/u, /\p{Lu}/u, /\p{Nd}/u, /[^\p{L}\p{Nd}]/u].filter((re) => re.test(pw)).length;
  if (classes < 3 && r.length < 16) return 1;
  return -1;
}
function strength(pw) {
  let s = 0;
  if (pw.length >= 8) s++;
  if (pw.length >= 12) s++;
  if (/[a-z]/.test(pw) && /[A-Z]/.test(pw) && /\d/.test(pw)) s++;
  if (pw.length >= 16 || (/[^A-Za-z0-9]/.test(pw) && pw.length >= 12)) s++;
  return pw ? Math.max(1, Math.min(4, s)) : 0;
}

// Brand mark: an "F" drawn as a barrel bolt (rod, keeper plate, handle, guide) — same artwork as favicon.svg.
function boltMark() {
  const s = document.createElementNS(SVGNS, 'svg');
  s.setAttribute('viewBox', '0 0 64 64'); s.setAttribute('aria-hidden', 'true');
  s.style.width = '100%'; s.style.height = '100%';
  const add = (tag, attrs) => { const e = document.createElementNS(SVGNS, tag); for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v); s.append(e); };
  add('rect', { x: 15, y: 9, width: 11, height: 46, rx: 5.5, fill: '#fff' });
  add('rect', { x: 15, y: 9, width: 31, height: 11, rx: 5.5, fill: '#fff' });
  add('circle', { cx: 40, cy: 14.5, r: 2.4, fill: '#6d5ae8' });
  add('rect', { x: 15, y: 27, width: 21, height: 8, rx: 4, fill: '#fff' });
  add('circle', { cx: 40, cy: 31, r: 6.5, fill: '#fff' });
  add('rect', { x: 11, y: 41, width: 19, height: 7, rx: 3, fill: '#312e81', 'fill-opacity': '.62', stroke: '#fff', 'stroke-width': 1.6 });
  return s;
}
function logo() { return h('div', { class: 'logo' }, h('div', { class: 'logo-mark' }, boltMark()), 'Ferrolho'); }

function showAuth({ msg, setup, touch } = {}) {
  S.unlocked = false; S.vals.clear(); S.detail = null; closeAllModals();
  const pw = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('password'), 'aria-label': t('password') });
  const pw2 = h('input', { class: 'input', type: 'password', autocomplete: 'off', placeholder: t('repeat') });
  const err = h('div', { class: 'err' }, msg || '');
  const meter = h('div', { class: 'meter' }, h('i'), h('i'), h('i'), h('i'));
  const meterLabel = h('div', { class: 'faint', style: 'font-size:12px;margin-top:4px;min-height:18px' });
  pw.addEventListener('input', () => {
    if (!setup) return;
    const s = strength(pw.value);
    const wr = weakReason(pw.value);
    meter.className = 'meter s' + (wr >= 0 ? Math.min(s, 1) : Math.max(s, 3));
    meterLabel.textContent = pw.value ? (wr >= 0 ? t('pwWeak')[wr] : t('strength')[3]) : '';
  });
  const go = async () => {
    err.textContent = '';
    try {
      if (setup && pw.value !== pw2.value) throw new Error(t('mismatch'));
      if (setup && weakReason(pw.value) >= 0) throw new Error(t('pwWeak')[weakReason(pw.value)]);
      await api(setup ? 'setup' : 'unlock', 'POST', { password: pw.value });
      pw.value = pw2.value = '';
      enterMain();
    } catch (e) { err.textContent = e.message; }
  };
  const onEnter = (e) => { if (e.key === 'Enter') go(); };
  pw.addEventListener('keydown', onEnter); pw2.addEventListener('keydown', onEnter);
  const tryTouch = async () => {
    err.textContent = '';
    try { await api('unlock-touchid', 'POST', {}); enterMain(); } catch (e) { err.textContent = e.message; }
  };
  $app.replaceChildren(h('div', { class: 'auth' }, h('div', { class: 'auth-card' },
    logo(),
    h('h1', {}, setup ? t('setupTitle') : t('unlockTitle')),
    h('p', { class: 'sub' }, setup ? t('setupSub') : t('unlockSub')),
    h('label', { class: 'field' }, h('span', {}, t('password')), pw),
    setup ? [meter, meterLabel, h('label', { class: 'field' }, h('span', {}, t('repeat')), pw2)] : null,
    err,
    h('div', { style: 'margin-top:14px' }, btn(setup ? t('createVault') : t('unlock'), { cls: 'primary block', onclick: go })),
    touch && !setup ? [h('div', { class: 'divider' }, t('or')), btn(t('touch'), { cls: 'block', ic: 'fingerprint', onclick: tryTouch })] : null)));
  pw.focus();
  if (touch && !setup && !msg) tryTouch();
}

async function boot() {
  const s = await api('state');
  S.touchid = !!s.touchid;
  if (s.unlocked) return enterMain();
  showAuth({ setup: !s.exists, touch: s.touchid });
}

// ---------------------------------------------------------------- shell
async function enterMain() {
  S.unlocked = true;
  buildShell();
  await refresh();
}

async function refresh() {
  S.tree = await api('tree');
  if (S.sel && !curProject()) S.sel = null;
  if (S.sel && S.sel.env && !curEnv()) S.sel = { project: S.sel.project, secrets: true };
  renderSidebar(); renderContent(); renderDetail();
}

function buildShell() {
  els.search = h('input', { class: 'input', placeholder: t('search'), 'aria-label': t('search') });
  els.search.addEventListener('input', () => { S.side = els.search.value.trim().toLowerCase(); renderSidebar(); });
  els.tree = h('nav', { class: 'tree' });
  els.content = h('main', { class: 'content' });
  els.detail = h('aside', { class: 'detail' });
  const themeBtn = iconBtn('sun', t('theme'), () => { LS.set('theme', ({ auto: 'dark', dark: 'light', light: 'auto' })[LS.get('theme', 'auto')]); applyTheme(); });
  els.layout = h('div', { class: 'layout' },
    h('aside', { class: 'sidebar' },
      h('div', { class: 'side-top' }, logo(),
        h('div', { class: 'search' }, icon('search'), els.search, h('kbd', {}, '⌘K'))),
      els.tree,
      h('div', { class: 'side-foot' },
        btn(t('render'), { cls: 'ghost sm', ic: 'cloud', onclick: openRenderSettings }),
        h('span', { class: 'grow' }),
        iconBtn('list', t('audit'), openAudit),
        iconBtn('sparkle', t('generator'), openGenerator),
        themeBtn,
        iconBtn('globe', t('language'), () => { LS.set('lang', lang === 'pt' ? 'en' : 'pt'); location.reload(); }),
        iconBtn('lock', t('lock'), async () => { await api('lock', 'POST', {}).catch(() => {}); const s = await api('state'); showAuth({ touch: s.touchid, msg: ' ' }); }))),
    els.content);
  $app.replaceChildren(els.layout);
}

// ---------------------------------------------------------------- sidebar
function renderSidebar() {
  if (!els.tree) return;
  const q = S.side;
  const out = [h('div', { class: 'tree-label' }, h('span', {}, t('projects')), h('span', { class: 'row-flex' }, iconBtn('download', t('importFromRender'), importFromRender), iconBtn('plus', t('newProject'), newProject)))];

  // Parent folders: the Render workspace (Project.group). Projects without a group stay at the root.
  const groups = new Map();
  for (const p of S.tree) { const g = p.group || ''; if (!groups.has(g)) groups.set(g, []); groups.get(g).push(p); }
  const order = [...groups.keys()].sort((a, b) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)));

  const drawProject = (p, lvl) => {
    const pm = !q || p.name.toLowerCase().includes(q) || (p.group || '').toLowerCase().includes(q);
    const envs = p.envs.filter((e) => pm || e.name.toLowerCase().includes(q));
    if (q && !pm && !envs.length) return false;
    const open = S.open.has(p.name) || !!q;
    const cls = lvl ? ' lvl1' : '';
    out.push(h('div', { class: 'group-head' + cls + (open ? ' open' : ''), onclick: () => { if (S.open.has(p.name)) S.open.delete(p.name); else S.open.add(p.name); renderSidebar(); } },
      h('span', { class: 'chev' }, icon('chevR', 14)), icon('folder'),
      h('span', { class: 'name', title: p.name }, p.name),
      h('span', { class: 'slot add' }, iconBtn('plus', t('newEnv'), (e) => { e.stopPropagation(); newEnv(p.name); })),
      h('span', { class: 'count' }, p.envs.length)));
    if (!open) return true;
    for (const e of envs) {
      out.push(h('div', { class: 'nav' + cls + (S.sel && S.sel.project === p.name && S.sel.env === e.name ? ' active' : ''), onclick: () => select({ project: p.name, env: e.name }) },
        icon('layers'), h('span', { class: 'name', title: e.name }, e.name),
        h('span', { class: 'slot ok', title: e.render_service_id ? t('renderLinked') : null }, e.render_service_id ? h('span', { class: 'dot' }) : null),
        h('span', { class: 'count' }, e.vars.length)));
    }
    if (pm) {
      out.push(h('div', { class: 'nav' + cls + (S.sel && S.sel.project === p.name && S.sel.secrets ? ' active' : ''), onclick: () => select({ project: p.name, secrets: true }) },
        icon('key'), h('span', { class: 'name' }, t('secretsNotes')), h('span', { class: 'slot' }), h('span', { class: 'count' }, p.secrets.length)));
    }
    return true;
  };

  for (const g of order) {
    const list = groups.get(g);
    if (!g) { list.forEach((p) => drawProject(p, 0)); continue; }
    const gm = !q || g.toLowerCase().includes(q);
    const open = S.openGroups.has(g) || !!q;
    const mark = out.length;
    out.push(h('div', { class: 'group-head top' + (open ? ' open' : ''), onclick: () => { if (S.openGroups.has(g)) S.openGroups.delete(g); else S.openGroups.add(g); renderSidebar(); } },
      h('span', { class: 'chev' }, icon('chevR', 14)), icon('building'),
      h('span', { class: 'name', title: g }, g),
      h('span', { class: 'slot' }), h('span', { class: 'count' }, list.length)));
    if (!open) continue;
    let shown = 0;
    for (const p of list) if (drawProject(p, 1)) shown++;
    if (q && !gm && !shown) out.length = mark; // nothing matched inside this workspace
  }
  els.tree.replaceChildren(...out);
}

// ---------------------------------------------------------------- content
function renderContent() {
  if (!els.content) return;
  S.redrawRows = null;
  if (!S.tree.length) return els.content.replaceChildren(welcome());
  if (!S.sel) return els.content.replaceChildren(h('div', { class: 'welcome' },
    h('div', { class: 'big' }, icon('layers')), h('h2', {}, t('pick')), h('p', {}, t('pickHelp'))));
  const p = curProject();
  if (!p) return;
  if (S.sel.secrets) return els.content.replaceChildren(listView({ ctx: { project: p.name, env: '' }, title: t('secretsNotes'), items: p.secrets, kind: 'secret', env: null }));
  const e = curEnv();
  if (!e) return;
  els.content.replaceChildren(listView({ ctx: { project: p.name, env: e.name }, title: e.name, items: e.vars, kind: 'var', env: e }));
}

function welcome() {
  return h('div', { class: 'welcome' },
    h('div', { class: 'big' }, icon('lock')),
    h('h2', {}, t('welcomeTitle')), h('p', {}, t('welcomeText')),
    h('div', { class: 'actions' },
      btn(t('connectRender'), { cls: 'primary', ic: 'cloud', onclick: importFromRender }),
      btn(t('newProject'), { ic: 'plus', onclick: newProject })));
}

function listView({ ctx, title, items, kind, env }) {
  const isVar = kind === 'var';
  const rows = h('div', {});
  const filterInput = h('input', { class: 'input', placeholder: t('filter'), 'aria-label': t('filter'), value: S.filter });
  const drawRows = () => {
    const f = S.filter.toLowerCase();
    const list = items.filter((it) => !f || it.key.toLowerCase().includes(f));
    if (!items.length) {
      rows.replaceChildren(h('div', { class: 'empty' }, h('h3', {}, t('emptyVars')), h('p', {}, t('emptyVarsHelp')),
        btn(isVar ? t('newVar') : t('newSecret'), { cls: 'primary', ic: 'plus', onclick: () => editItem(ctx, kind) })));
    } else if (!list.length) {
      rows.replaceChildren(h('div', { class: 'empty' }, h('h3', {}, t('noMatch'))));
    } else rows.replaceChildren(...list.map((it) => itemRow(it, ctx, kind)));
  };
  filterInput.addEventListener('input', () => { S.filter = filterInput.value; drawRows(); });
  drawRows();
  S.redrawRows = drawRows;

  const meta = h('div', { class: 'meta' }, h('span', { class: 'muted' }, items.length + ' ' + (isVar ? t('vars') : t('secretsCount'))));
  if (isVar) {
    meta.append(env.render_service_id
      ? h('span', { class: 'chip ok' }, h('span', { class: 'dot' }), t('renderLinked') + (env.render_workspace ? ' · ' + env.render_workspace : ''))
      : h('span', { class: 'chip' }, icon('cloud', 13), t('renderNone')));
  }
  const more = btn('', { cls: 'icon', ic: 'dots', title: t('actions') });
  more.addEventListener('click', () => menu(more, [
    isVar ? { icon: 'cloud', label: t('link'), onclick: () => linkService(ctx.project, ctx.env) } : null,
    isVar ? { icon: 'download', label: t('importEnv'), onclick: () => importEnv(ctx.project, ctx.env) } : null,
    isVar ? { icon: 'upload', label: t('exportEnv'), onclick: () => exportEnv(ctx.project, ctx.env) } : null,
    { icon: 'trash', label: t('del') + ' ' + (isVar ? ctx.env : ctx.project), danger: true,
      onclick: async () => {
        try {
          if (isVar) {
            if (await ask(t('confirmTitle'), t('confirmDelEnv', { name: ctx.env }))) { await api('env', 'DELETE', { project: ctx.project, env: ctx.env }); S.sel = { project: ctx.project, secrets: true }; refresh(); }
          } else if (await ask(t('confirmTitle'), t('confirmDelProject', { name: ctx.project }))) { await api('env', 'DELETE', { project: ctx.project, env: '' }); S.sel = null; refresh(); }
        } catch (e) { toast(e.message, true); }
      } },
  ]));
  const renderActions = isVar && env.render_service_id
    ? h('div', { class: 'actions' },
      btn(t('diff'), { ic: 'refresh', onclick: () => renderDiff(ctx.project, ctx.env) }),
      btn(t('pull'), { ic: 'download', onclick: () => renderPull(ctx.project, ctx.env) }),
      btn(t('push'), { ic: 'upload', onclick: () => renderPush(ctx.project, ctx.env) }))
    : (isVar ? h('div', { class: 'actions' }, btn(t('link'), { ic: 'cloud', onclick: () => linkService(ctx.project, ctx.env) })) : null);

  return h('div', { class: 'page' },
    h('div', { class: 'crumbs' }, icon('folder', 13), ctx.project),
    h('div', { class: 'page-head' },
      h('div', { class: 'title' }, h('h1', { title }, title), meta),
      h('div', { class: 'actions' }, btn(isVar ? t('newVar') : t('newSecret'), { cls: 'primary', ic: 'plus', onclick: () => editItem(ctx, kind) }), more)),
    h('div', { class: 'toolbar' }, h('div', { class: 'search' }, icon('search'), filterInput), renderActions),
    h('div', { class: 'table' },
      h('div', { class: 'tr head' }, h('span', {}, t('name')), h('span', {}, t('value')), h('span', {}, t('updated')), h('span')),
      rows));
}

function itemRow(it, ctx, kind) {
  const k = vkey(ctx, it.key);
  const val = h('span', { class: 'cell-val' });
  const eyeBtn = iconBtn('eye', t('show'), () => {});
  const paint = () => {
    const v = S.vals.get(k);
    val.className = 'cell-val' + (v !== undefined ? ' shown' : '');
    val.textContent = v !== undefined ? v.replace(/\r?\n/g, ' ↵ ') : '••••••••••••';
    eyeBtn.replaceChildren(icon(v !== undefined ? 'eyeOff' : 'eye'));
    eyeBtn.title = v !== undefined ? t('hide') : t('show');
  };
  eyeBtn.addEventListener('click', async (e) => {
    e.stopPropagation();
    if (S.vals.has(k)) S.vals.delete(k);
    else { try { S.vals.set(k, (await reveal(ctx, it.key)).value); } catch (er) { toast(er.message, true); return; } }
    paint();
    if (S.detail === it.key) renderDetail();
  });
  paint();
  const copyBtn = iconBtn('copy', t('copy'), async (e) => {
    e.stopPropagation();
    try { copyText(S.vals.has(k) ? S.vals.get(k) : (await reveal(ctx, it.key)).value); } catch (er) { toast(er.message, true); }
  });
  return h('div', { class: 'tr body' + (S.detail === it.key ? ' sel' : ''), onclick: () => { S.detail = it.key; renderDetail(); if (S.redrawRows) S.redrawRows(); } },
    h('span', { class: 'cell-key', title: it.key }, it.key), val,
    h('span', { class: 'cell-time', title: fullDate(it.updated_at) }, ago(it.updated_at)),
    h('span', { class: 'cell-act' }, eyeBtn, copyBtn));
}

// ---------------------------------------------------------------- detail panel
function renderDetail() {
  if (!els.layout) return;
  const open = !!S.detail && !!S.sel;
  els.layout.classList.toggle('has-detail', open);
  if (!open) { els.detail.remove(); return; }
  if (!els.detail.isConnected) els.layout.append(els.detail);
  const p = curProject();
  const env = curEnv();
  const items = S.sel.secrets ? (p ? p.secrets : []) : (env ? env.vars : []);
  const it = items.find((x) => x.key === S.detail);
  if (!it) { S.detail = null; els.layout.classList.remove('has-detail'); els.detail.remove(); return; }
  const kind = S.sel.secrets ? 'secret' : 'var';
  const ctx = { project: S.sel.project, env: S.sel.env || '' };
  const k = vkey(ctx, it.key);
  const box = h('div', { class: 'valbox masked' }, '••••••••••••');
  const histBox = h('div', {}, h('p', { class: 'help' }, t('revealHint')));
  const eye = btn('', { ic: 'eye' });
  let data = null;
  const paint = () => {
    const shown = !!data && S.vals.has(k);
    box.className = 'valbox' + (shown ? '' : ' masked');
    box.textContent = shown ? data.value : '••••••••••••';
    eye.replaceChildren(icon(shown ? 'eyeOff' : 'eye'), h('span', {}, shown ? t('hide') : t('show')));
    if (!shown) { histBox.replaceChildren(h('p', { class: 'help' }, t('revealHint'))); return; }
    const old = (data.history || []).slice().reverse();
    histBox.replaceChildren(h('div', { class: 'hist' }, [{ value: data.value, at: data.updated_at, cur: true }, ...old].map((x) => {
      const hv = h('span', { class: 'v' }, '••••••••');
      let on = false;
      return h('div', { class: 'hist-item' },
        h('span', { class: 'd', title: fullDate(x.at) }, ago(x.at) + (x.cur ? ' · ' + t('current') : '')), hv,
        iconBtn('eye', t('show'), () => { on = !on; hv.textContent = on ? x.value.replace(/\r?\n/g, ' ↵ ') : '••••••••'; }),
        iconBtn('copy', t('copy'), () => copyText(x.value)),
        x.cur ? null : btn(t('restore'), { cls: 'sm', onclick: async () => { try { await saveItem(ctx, kind, it.key, x.value); toast(t('saved')); } catch (e) { toast(e.message, true); } } }));
    })));
  };
  eye.addEventListener('click', async () => {
    if (S.vals.has(k)) { S.vals.delete(k); paint(); if (S.redrawRows) S.redrawRows(); return; }
    try { data = await reveal(ctx, it.key); S.vals.set(k, data.value); paint(); if (S.redrawRows) S.redrawRows(); } catch (e) { toast(e.message, true); }
  });
  paint();
  els.detail.replaceChildren(
    h('div', { class: 'detail-head' }, h('h3', { title: it.key }, it.key), iconBtn('x', t('close'), () => { S.detail = null; renderDetail(); if (S.redrawRows) S.redrawRows(); })),
    h('div', { class: 'detail-body' },
      h('div', { class: 'sect', style: 'margin-top:0' }, h('h4', {}, t('value')), box,
        h('div', { class: 'row-flex', style: 'margin-top:10px' }, eye,
          btn(t('copy'), { ic: 'copy', onclick: async () => { try { copyText(data ? data.value : (await reveal(ctx, it.key)).value); } catch (e) { toast(e.message, true); } } }),
          h('span', { class: 'grow' }),
          iconBtn('edit', t('edit'), () => editItem(ctx, kind, it.key)),
          iconBtn('trash', t('del'), async () => {
            if (!(await ask(t('confirmTitle'), t('confirmDelVar', { name: it.key })))) return;
            try {
              await api(kind === 'var' ? 'var' : 'secret', 'DELETE', kind === 'var' ? { project: ctx.project, env: ctx.env, key: it.key } : { project: ctx.project, name: it.key });
              S.detail = null; refresh();
            } catch (e) { toast(e.message, true); }
          }, 'danger'))),
      h('div', { class: 'sect' }, h('h4', {}, t('details')),
        h('div', { class: 'kv' }, h('span', {}, t('updated')), h('b', {}, fullDate(it.updated_at))),
        h('div', { class: 'kv' }, h('span', {}, t('versions')), h('b', {}, it.versions))),
      h('div', { class: 'sect' }, h('h4', {}, t('history')), histBox)));
  if (S.vals.has(k)) reveal(ctx, it.key).then((d) => { data = d; paint(); }).catch(() => {}); // re-fetch history when value already visible
}

// ---------------------------------------------------------------- editors
async function saveItem(ctx, kind, key, value) {
  if (kind === 'var') await api('var', 'POST', { project: ctx.project, env: ctx.env, key, value });
  else await api('secret', 'POST', { project: ctx.project, name: key, value });
  S.vals.delete(vkey(ctx, key));
  await refresh();
}

async function editItem(ctx, kind, key) {
  let initial = '';
  if (key) { try { initial = (await reveal(ctx, key)).value; } catch (e) { toast(e.message, true); return; } }
  const name = h('input', { class: 'input mono', value: key || '', disabled: !!key, placeholder: kind === 'var' ? 'DATABASE_URL' : 'deploy-key' });
  const val = h('textarea', { class: 'textarea', spellcheck: 'false' }); val.value = initial;
  const err = h('div', { class: 'err' });
  modal({
    title: key ? t('edit') + ' · ' + key : (kind === 'var' ? t('newVar') : t('newSecret')),
    body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('name')), name),
      h('label', { class: 'field' }, h('span', {}, t('value')), val),
      kind === 'secret' ? h('p', { class: 'help' }, t('multiline')) : null, err),
    actions: (close) => [
      btn(t('generate'), { ic: 'sparkle', cls: 'ghost', onclick: async () => { try { val.value = (await api('generate?length=32&symbols=0')).password; } catch (e) { err.textContent = e.message; } } }),
      h('span', { class: 'grow' }),
      btn(t('cancel'), { onclick: close }),
      btn(t('save'), { cls: 'primary', onclick: async () => {
        try { const nm = name.value.trim(); await saveItem(ctx, kind, nm, val.value); close(); S.detail = nm; renderDetail(); if (S.redrawRows) S.redrawRows(); toast(t('saved')); }
        catch (e) { err.textContent = e.message; }
      } })],
  });
}

function newProject() {
  const n = h('input', { class: 'input', placeholder: t('projectName') });
  const err = h('div', { class: 'err' });
  const go = async (close) => { try { const nm = n.value.trim(); await api('env', 'POST', { project: nm, env: '' }); S.open.add(nm); S.sel = { project: nm, secrets: true }; S.detail = null; close(); refresh(); } catch (e) { err.textContent = e.message; } };
  modal({ title: t('newProject'), body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('projectName')), n), err),
    actions: (close) => { n.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }); return [btn(t('cancel'), { onclick: close }), btn(t('create'), { cls: 'primary', onclick: () => go(close) })]; } });
}

function newEnv(project) {
  const n = h('input', { class: 'input', placeholder: 'production' });
  const err = h('div', { class: 'err' });
  const go = async (close) => { try { const nm = n.value.trim(); await api('env', 'POST', { project, env: nm }); S.open.add(project); S.sel = { project, env: nm }; S.detail = null; close(); refresh(); } catch (e) { err.textContent = e.message; } };
  modal({ title: t('newEnv') + ' · ' + project, body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('envName')), n), err),
    actions: (close) => { n.addEventListener('keydown', (e) => { if (e.key === 'Enter') go(close); }); return [btn(t('cancel'), { onclick: close }), btn(t('create'), { cls: 'primary', onclick: () => go(close) })]; } });
}

function importEnv(project, env) {
  const ta = h('textarea', { class: 'textarea', placeholder: 'KEY=value\nOTHER="with spaces"', style: 'min-height:220px', spellcheck: 'false' });
  const err = h('div', { class: 'err' });
  modal({ title: t('importTitle'), body: h('div', {}, h('p', { class: 'help' }, t('pasteEnv')), ta, err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importVars'), { cls: 'primary', onclick: async () => {
      try { await api('import', 'POST', { project, env, text: ta.value }); close(); refresh(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
    } })] });
}

async function exportEnv(project, env) {
  try {
    const r = await withReauth(() => api('export?' + new URLSearchParams({ project, env })));
    const ta = h('textarea', { class: 'textarea', readonly: true, style: 'min-height:260px' }); ta.value = r.text;
    modal({ title: t('exportTitle') + ' · ' + project + '/' + env, body: ta, actions: (close) => [btn(t('copy'), { ic: 'copy', onclick: () => copyText(r.text) }), btn(t('close'), { cls: 'primary', onclick: close })] });
  } catch (e) { toast(e.message, true); }
}

// ---------------------------------------------------------------- generator / audit / palette
async function openGenerator() {
  const out = h('input', { class: 'input mono', readonly: true });
  const len = h('input', { type: 'range', min: 8, max: 64, value: 24, style: 'width:100%' });
  const lenLabel = h('b', {}, '24');
  const sym = h('input', { type: 'checkbox', checked: true });
  const gen = async () => {
    lenLabel.textContent = len.value;
    try { out.value = (await api('generate?length=' + len.value + '&symbols=' + (sym.checked ? 1 : 0))).password; } catch (e) { toast(e.message, true); }
  };
  len.addEventListener('input', gen); sym.addEventListener('change', gen);
  await gen();
  modal({ title: t('generator'), body: h('div', {}, out,
    h('label', { class: 'field' }, h('span', {}, t('length') + ': ', lenLabel), len),
    h('label', { class: 'row-flex', style: 'margin-top:12px' }, sym, t('symbols'))),
  actions: (close) => [btn(t('generate'), { ic: 'refresh', onclick: gen }), btn(t('copy'), { ic: 'copy', cls: 'primary', onclick: () => copyText(out.value) }), btn(t('close'), { onclick: close })] });
}

async function openAudit() {
  try {
    const a = await api('audit');
    modal({ title: t('audit'), wide: true, body: h('div', { style: 'max-height:60vh;overflow:auto' }, a.slice(0, 300).map((x) =>
      h('div', { class: 'audit-row' }, h('span', {}, fullDate(x.at)), h('span', {}, x.action), h('span', { title: x.detail }, x.detail)))),
    actions: (close) => [btn(t('close'), { onclick: close })] });
  } catch (e) { toast(e.message, true); }
}

function openPalette() {
  if (document.querySelector('.palette')) return;
  const entries = [];
  for (const p of S.tree) {
    entries.push({ label: p.name, kind: 'folder', path: '', go: () => select({ project: p.name, secrets: true }) });
    for (const e of p.envs) {
      entries.push({ label: e.name, kind: 'layers', path: p.name, go: () => select({ project: p.name, env: e.name }) });
      for (const v of e.vars) entries.push({ label: v.key, kind: 'key', mono: true, path: p.name + ' / ' + e.name, go: () => select({ project: p.name, env: e.name }, v.key) });
    }
    for (const v of p.secrets) entries.push({ label: v.key, kind: 'key', mono: true, path: p.name + ' / ' + t('secretsNotes'), go: () => select({ project: p.name, secrets: true }, v.key) });
  }
  const input = h('input', { class: 'input', placeholder: t('search2'), 'aria-label': t('search2') });
  const list = h('div', { class: 'palette-list' });
  let idx = 0, shown = [];
  const ov = h('div', { class: 'overlay' }, h('div', { class: 'palette' }, input, list));
  const close = () => { ov.remove(); modalStack = modalStack.filter((m) => m !== close); };
  const draw = () => {
    const q = input.value.trim().toLowerCase();
    shown = entries.filter((e) => !q || (e.label + ' ' + e.path).toLowerCase().includes(q)).slice(0, 60);
    idx = Math.min(idx, Math.max(0, shown.length - 1));
    list.replaceChildren(...(shown.length ? shown.map((e, i) => h('div', { class: 'pal-item' + (i === idx ? ' active' : ''), onclick: () => { close(); e.go(); } },
      icon(e.kind), h('span', { class: e.mono ? 'mono' : '' }, e.label), h('span', { class: 'path' }, e.path))) : [h('div', { class: 'empty' }, t('noResults'))]));
    const a = list.querySelector('.active'); if (a && a.scrollIntoView) a.scrollIntoView({ block: 'nearest' });
  };
  input.addEventListener('input', () => { idx = 0; draw(); });
  input.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); idx = Math.min(idx + 1, shown.length - 1); draw(); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); idx = Math.max(idx - 1, 0); draw(); }
    else if (e.key === 'Enter' && shown[idx]) { close(); shown[idx].go(); }
  });
  ov.addEventListener('mousedown', (e) => { if (e.target === ov) close(); });
  document.body.append(ov);
  modalStack.push(close);
  draw();
  input.focus();
}

// ---------------------------------------------------------------- Render
async function openRenderSettings() {
  let st;
  try { st = await api('render/key'); } catch (e) { toast(e.message, true); return; }
  const label = h('input', { class: 'input', placeholder: t('keyLabel'), 'aria-label': t('keyLabel') });
  const key = h('input', { class: 'input', type: 'password', placeholder: 'rnd_…', autocomplete: 'off', 'aria-label': 'API key' });
  const err = h('div', { class: 'err' });
  const report = h('div', { class: 'report' });
  const section = (title, ...kids) => h('section', { class: 'section' }, title ? h('h4', { class: 'section-title' }, title) : null, kids);

  const perms = h('ul', { class: 'perms' }, ['Services → Read', 'Environment variables and secret files → Read & write', 'Projects and environments → Read']
    .map((x) => h('li', {}, icon('check'), x)));
  const keyList = st.labels.length
    ? h('div', { class: 'list flat' }, st.labels.map((l) => h('div', { class: 'svc' }, icon('key'), h('span', { class: 'nm grow' }, l),
      iconBtn('trash', t('del'), async () => { if (await ask(t('confirmTitle'), t('confirmDelKey'))) { try { await api('render/key', 'DELETE', { label: l }); closeAllModals(); openRenderSettings(); } catch (e) { toast(e.message, true); } } }, 'danger'))))
    : h('p', { class: 'hint' }, t('noKeys'));
  const run = async () => {
    report.replaceChildren(h('p', { class: 'hint' }, '…'));
    try { report.replaceChildren(servicesReport(await api('render/services'), true, false)); } catch (e) { report.replaceChildren(h('div', { class: 'callout danger' }, e.message)); }
  };
  const addKey = async () => {
    try { await api('render/key', 'POST', { label: label.value.trim(), key: key.value }); closeAllModals(); openRenderSettings(); toast(t('saved')); } catch (e) { err.textContent = e.message; }
  };
  key.addEventListener('keydown', (e) => { if (e.key === 'Enter') addKey(); });

  modal({
    title: t('renderTitle'), wide: true, center: true,
    body: h('div', {},
      section(null, h('div', { class: 'callout info' }, t('renderHelp'))),
      section(t('renderPermsTitle'), h('p', { class: 'hint' }, t('renderPermsOr')), perms,
        h('a', { class: 'btn', href: 'https://dashboard.render.com/u/settings?add-api-key', target: '_blank', rel: 'noopener noreferrer' }, icon('external'), h('span', {}, t('openRender')))),
      section(t('keysTitle'), keyList),
      section(t('addKeyTitle'),
        h('div', { class: 'form-grid' },
          h('label', { class: 'field flat' }, h('span', {}, t('keyLabel')), label),
          h('label', { class: 'field flat' }, h('span', {}, 'API key'), key),
          btn(t('addKey'), { cls: 'primary', ic: 'plus', onclick: addKey })),
        err),
      st.labels.length ? section(t('servicesTitle'),
        h('div', { class: 'row-flex wrap' },
          btn(t('importAll'), { cls: 'primary', ic: 'download', onclick: () => { closeAllModals(); importFromRender(); } }),
          btn(t('testKeys'), { ic: 'refresh', onclick: run })),
        report) : null),
    actions: (close) => [btn(t('close'), { onclick: close })],
  });
}

// Group services like the Render dashboard: Workspace › Project.
function groupServices(services) {
  const groups = {};
  for (const x of services) { const k = x.workspace + (x.project ? ' › ' + x.project : ''); (groups[k] = groups[k] || []).push(x); }
  return Object.entries(groups);
}

function servicesReport(r, canImport, offerAll = true) {
  const parts = [];
  if (r.errors.length) parts.push(h('div', { class: 'callout danger' }, r.errors.map((e) => h('div', {}, '⚠ ' + e))));
  if (!r.services.length) { parts.push(h('p', { class: 'help' }, t('noServices'))); return h('div', {}, parts); }
  if (canImport && offerAll) parts.push(h('div', { style: 'margin:12px 0 0' }, btn(t('importAll') + ' (' + r.services.length + ')', { cls: 'primary', ic: 'download', onclick: () => importAll(r.services.length) })));
  parts.push(h('div', { class: 'list' }, groupServices(r.services).map(([ws, list]) => [
    h('div', { class: 'group-title' }, ws),
    list.map((x) => h('div', { class: 'svc' }, icon('cloud'), h('span', { class: 'nm grow' }, x.name), h('span', { class: 'faint' }, (x.environment ? x.environment + ' · ' : '') + x.type),
      canImport ? btn(t('importVars'), { cls: 'sm', onclick: () => importService(x) }) : null)),
  ])));
  return h('div', {}, parts);
}

// One-click entry point: list what the stored keys can see, then offer to import everything.
async function importFromRender() {
  let st;
  try { st = await api('render/key'); } catch (e) { toast(e.message, true); return; }
  if (!st.labels.length) { openRenderSettings(); return; }
  try {
    const r = await api('render/services');
    if (!r.services.length) { modal({ title: t('importAll'), body: servicesReport(r, false), actions: (c) => [btn(t('close'), { onclick: c })] }); return; }
    importAll(r.services.length, r.errors);
  } catch (e) { toast(e.message, true); }
}

function importAll(n, warnings = []) {
  const err = h('div', { class: 'err' });
  modal({ title: t('importAll'), body: h('div', {}, warnings.map((w) => h('div', { class: 'callout warn' }, '⚠ ' + w)), h('p', { class: 'help' }, t('importAllHelp', { n })), err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importAll'), { cls: 'primary', onclick: async (ev) => {
      const b = ev.currentTarget; b.disabled = true;
      try {
        const r = await api('render/import-all', 'POST', {});
        closeAllModals();
        await refresh();
        modal({ title: t('importAll'), wide: true,
          body: h('div', {}, r.errors.map((e) => h('div', { class: 'callout danger' }, '⚠ ' + e)),
            h('div', { class: 'list' }, r.results.map((x) => h('div', { class: 'svc' }, icon(x.error ? 'x' : 'check'), h('span', { class: 'nm grow' }, x.project || x.service),
              h('span', { class: x.error ? 'err' : 'faint', style: 'margin:0' }, x.error ? x.error : x.count + ' ' + t('varsImported') + (x.skipped ? ' · ' + x.skipped + ' ' + t('ignored') : '')))))),
          actions: (c) => [btn(t('close'), { cls: 'primary', onclick: c })] });
      } catch (e) { err.textContent = e.message; b.disabled = false; }
    } })] });
}

function importService(x) {
  const clean = (v) => v.replace(/[^\p{L}\p{N}._ -]/gu, '-').replace(/^[ ._-]+/, '').slice(0, 64);
  const pj = h('input', { class: 'input', value: clean(x.project || 'Sem projeto') });
  const en = h('input', { class: 'input', value: clean(x.name) });
  const err = h('div', { class: 'err' });
  modal({ title: t('importVars') + ' · ' + x.name,
    body: h('div', {}, h('label', { class: 'field' }, h('span', {}, t('projectName')), pj), h('label', { class: 'field' }, h('span', {}, t('envName')), en), err),
    actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('importVars'), { cls: 'primary', onclick: async () => {
      try {
        const r = await api('render/import', 'POST', { project: pj.value.trim(), env: en.value.trim(), service_id: x.id, workspace: x.workspace, key_label: x.key_label });
        closeAllModals(); S.open.add(pj.value.trim()); S.sel = { project: pj.value.trim(), env: en.value.trim() }; S.detail = null;
        await refresh(); toast(r.imported + ' ' + t('varsImported'));
      } catch (e) { err.textContent = e.message; }
    } })] });
}

async function linkService(project, env) {
  let r;
  try { r = await api('render/services'); } catch (e) { toast(e.message, true); return; }
  if (!r.services.length) { modal({ title: t('link'), body: servicesReport(r, false), actions: (c) => [btn(t('close'), { onclick: c })] }); return; }
  const close = modal({ title: t('link') + ' · ' + project + '/' + env, wide: true,
    body: h('div', {}, h('p', { class: 'help' }, t('linkHelp')),
      h('div', { class: 'list' }, groupServices(r.services).map(([ws, list]) => [
        h('div', { class: 'group-title' }, ws),
        list.map((x) => h('div', { class: 'svc pick', onclick: async () => {
          try { await api('render/link', 'POST', { project, env, service_id: x.id, workspace: x.workspace, key_label: x.key_label }); close(); await refresh(); toast(t('linked')); } catch (e) { toast(e.message, true); }
        } }, icon('cloud'), h('span', { class: 'nm grow' }, x.name), h('span', { class: 'faint' }, (x.environment ? x.environment + ' · ' : '') + x.type))),
      ]))),
    actions: (c) => [btn(t('cancel'), { onclick: c })] });
}

function diffBody(d) {
  if (!d.added.length && !d.changed.length && !d.removed.length) return h('div', { class: 'callout info' }, t('noDiff'));
  const sec = (title, cls, sign, arr) => arr.length ? h('div', { class: 'sect' }, h('h4', {}, title + ' (' + arr.length + ')'), arr.map((k) => h('div', { class: 'diff-row ' + cls }, h('span', {}, sign), k))) : null;
  return h('div', {}, sec(t('diffAdded'), 'add', '+', d.added), sec(t('diffChanged'), 'chg', '~', d.changed), sec(t('diffRemoved'), 'rem', '−', d.removed));
}

async function renderDiff(project, env) {
  try {
    const d = await api('render/diff?' + new URLSearchParams({ project, env }));
    modal({ title: t('diff'), body: diffBody(d), actions: (c) => [btn(t('close'), { onclick: c })] });
  } catch (e) { toast(e.message, true); }
}

async function renderPull(project, env) {
  try { await api('render/pull', 'POST', { project, env }); await refresh(); toast(t('pulled')); } catch (e) { toast(e.message, true); }
}

async function renderPush(project, env) {
  try {
    const d = await api('render/diff?' + new URLSearchParams({ project, env }));
    const info = curEnv();
    modal({ title: t('push'), wide: true,
      body: h('div', {}, h('div', { class: 'row-flex' }, h('b', {}, t('pushTarget') + ':'), h('span', { class: 'chip ok' }, h('span', { class: 'dot' }), (info && info.render_workspace ? info.render_workspace + ' · ' : '') + (info ? info.render_service_id : ''))),
        h('div', { class: 'callout ' + (d.removed.length ? 'danger' : 'warn') }, t('pushWarn')), diffBody(d)),
      actions: (close) => [btn(t('cancel'), { onclick: close }), btn(t('push'), { cls: 'primary', ic: 'upload', onclick: async () => {
        try { await api('render/push', 'POST', { project, env, confirm: true }); close(); toast(t('pushed')); } catch (e) { toast(e.message, true); }
      } })] });
  } catch (e) { toast(e.message, true); }
}

boot().catch((e) => $app.replaceChildren(h('p', { class: 'err', style: 'padding:24px' }, e.message)));
