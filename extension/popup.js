'use strict';
// Ferrolho extension popup. It talks only to the Ferrolho app on this computer
// (http://127.0.0.1:47821). Nothing is ever sent anywhere else.
const DEFAULT_BASE = 'http://127.0.0.1:47821';
const pt = (navigator.language || 'pt').toLowerCase().startsWith('pt');
const T = pt ? {
  upT: 'Atualizar senha depois de trocar no site', upNoField: 'Não encontrei campos de senha preenchidos nesta página. Troque a senha no site e, antes de enviar, abra a extensão.', upAmb: 'Não deu para saber qual é a nova senha. Escolha o campo:', upField: 'Campo {n} ({c} caracteres)', upMismatch: 'A confirmação da nova senha não é igual à nova senha.', upWhich: 'Qual conta atualizar em {h}?', upGo: 'Atualizar senha', upGoFor: 'Atualizar senha de {u}', upCurBad: 'A senha atual digitada no site não é a guardada nesta conta. Escolheu a conta certa?', upForce: 'Atualizar mesmo assim', upDone: 'Senha atualizada no Ferrolho.', upSame: 'A senha guardada já é essa.', upPick: 'Escolha uma conta.', upBack: 'Cancelar',
  offlineT: 'O Ferrolho não está aberto', offline: 'Abra o aplicativo Ferrolho neste computador e clique no ícone da extensão de novo.',
  lockedT: 'Cofre travado', locked: 'Destrave o cofre no aplicativo Ferrolho para usar as senhas.',
  pairT: 'Parear com o Ferrolho', pair: 'No app: menu ≡ → Extensão do navegador → Gerar código. Digite o código aqui.', pairBtn: 'Parear', pairing: 'Pareando…',
  noSite: 'Abra uma página de login', noSiteTxt: 'Esta aba não é um site (https) onde dê para preencher senhas.',
  none: 'Nenhuma senha salva para este site', noneTxt: 'Salve a senha na aba Senhas do Ferrolho, com o endereço (URL) do site.',
  fill: 'Preencher', done: 'Preenchido.', userOnly: 'Usuário preenchido. Na próxima etapa, abra a extensão de novo.', noFields: 'Não encontrei campos de login nesta página.',
  unpair: 'Desparear', forSite: 'Senhas para', code2fa: 'Código 2FA', code2faDone: 'Código 2FA preenchido.', code2faCopied: 'Código 2FA copiado (cole no campo).', saveT: 'Salvar login desta página', saveBtn: 'Salvar no Ferrolho', saved: 'Salvo no Ferrolho.', same: 'Este login já está salvo.', updAsk: 'Já existe um login com este usuário e outra senha.', updBtn: 'Atualizar senha', updated: 'Senha atualizada.', noForm: 'Digite o usuário e a senha na página e abra a extensão de novo para salvar.', bad: 'Código inválido ou expirado.', err: 'Erro',
} : {
  upT: 'Update password after changing it on the site', upNoField: 'I found no filled password fields on this page. Change the password on the site and, before submitting, open the extension.', upAmb: 'I could not tell which one is the new password. Pick the field:', upField: 'Field {n} ({c} characters)', upMismatch: 'The new password confirmation does not match the new password.', upWhich: 'Which account to update on {h}?', upGo: 'Update password', upGoFor: 'Update password of {u}', upCurBad: 'The current password typed on the site is not the one stored in this account. Did you pick the right account?', upForce: 'Update anyway', upDone: 'Password updated in Ferrolho.', upSame: 'The stored password is already this one.', upPick: 'Pick an account.', upBack: 'Cancel',
  offlineT: 'Ferrolho is not open', offline: 'Open the Ferrolho app on this computer and click the extension icon again.',
  lockedT: 'Vault locked', locked: 'Unlock the vault in the Ferrolho app to use your passwords.',
  pairT: 'Pair with Ferrolho', pair: 'In the app: menu ≡ → Browser extension → Generate code. Type the code here.', pairBtn: 'Pair', pairing: 'Pairing…',
  noSite: 'Open a login page', noSiteTxt: 'This tab is not a website (https) where passwords can be filled.',
  none: 'No saved password for this site', noneTxt: 'Save the password in the Passwords tab of Ferrolho, with the site address (URL).',
  fill: 'Fill', done: 'Filled.', userOnly: 'Username filled. On the next step, open the extension again.', noFields: 'I could not find login fields on this page.',
  unpair: 'Unpair', forSite: 'Passwords for', code2fa: '2FA code', code2faDone: '2FA code filled.', code2faCopied: '2FA code copied (paste it in the field).', saveT: 'Save the login on this page', saveBtn: 'Save to Ferrolho', saved: 'Saved to Ferrolho.', same: 'This login is already saved.', updAsk: 'A login with this username already exists with another password.', updBtn: 'Update password', updated: 'Password updated.', noForm: 'Type the username and password on the page, then open the extension again to save.', bad: 'Invalid or expired code.', err: 'Error',
};
const $ = (id) => document.getElementById(id);
const main = $('main'), foot = $('foot');

function el(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) { if (k === 'class') e.className = v; else if (k.startsWith('on')) e.addEventListener(k.slice(2), v); else e.setAttribute(k, v); }
  for (const k of kids.flat()) if (k != null) e.append(k.nodeType ? k : document.createTextNode(String(k)));
  return e;
}
const show = (...n) => main.replaceChildren(...n);
const info = (title, text) => show(el('h2', {}, title), el('p', {}, text));

async function base() { const s = await chrome.storage.local.get('base'); return s.base || DEFAULT_BASE; }
async function call(path, body, auth = true) {
  const { token } = await chrome.storage.local.get('token');
  const headers = { 'Content-Type': 'application/json', 'X-Ferrolho': '1' };
  if (auth && token) headers.Authorization = 'Bearer ' + token;
  const r = await fetch((await base()) + path, { method: 'POST', headers, body: JSON.stringify(body || {}) });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw Object.assign(new Error(j.error || r.statusText), { status: r.status });
  return j;
}

// Runs inside the page (top frame only). Finds the visible password field and the
// text field right before it, and fills them the way a person typing would.
function fillForm(user, pass) {
  const visible = (e) => { const r = e.getBoundingClientRect(), c = getComputedStyle(e); return r.width > 0 && r.height > 0 && c.visibility !== 'hidden' && c.display !== 'none' && !e.disabled && !e.readOnly; };
  const set = (e, v) => { Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(e, v); e.dispatchEvent(new Event('input', { bubbles: true })); e.dispatchEvent(new Event('change', { bubbles: true })); };
  const inputs = [...document.querySelectorAll('input')].filter(visible);
  const textual = (i) => ['text', 'email', 'tel', ''].includes(i.type || '');
  const pw = inputs.find((i) => i.type === 'password');
  let un = null;
  if (pw) { for (let k = inputs.indexOf(pw) - 1; k >= 0; k--) if (textual(inputs[k])) { un = inputs[k]; break; } }
  else un = inputs.find((i) => textual(i) && /user|e-?mail|login|account|usuario|cpf/i.test((i.name || '') + (i.id || '') + (i.autocomplete || '') + (i.placeholder || ''))) || inputs.find((i) => i.type === 'email') || null;
  if (user && un) set(un, user);
  if (pw) set(pw, pass);
  return { user: !!(user && un), password: !!pw };
}

// Runs inside the page: reads what the person typed (visible password field and the
// text field before it). Nothing is filled or changed.
function readForm() {
  const visible = (e) => { const r = e.getBoundingClientRect(), c = getComputedStyle(e); return r.width > 0 && r.height > 0 && c.visibility !== 'hidden' && c.display !== 'none'; };
  const inputs = [...document.querySelectorAll('input')].filter(visible);
  const pw = inputs.filter((i) => i.type === 'password' && i.value).pop();
  if (!pw) return null;
  let un = null;
  for (let k = inputs.indexOf(pw) - 1; k >= 0; k--) if (['text', 'email', 'tel', ''].includes(inputs[k].type || '') && inputs[k].value) { un = inputs[k]; break; }
  return { user: un ? un.value : '', password: pw.value };
}

// Runs inside the page: lists the visible password fields with what identifies them. Nothing is changed.
function readPasswordFields() {
  return [...document.querySelectorAll('input[type=password]')].filter((e) => { const r = e.getBoundingClientRect(), c = getComputedStyle(e); return r.width > 0 && r.height > 0 && c.visibility !== 'hidden' && c.display !== 'none'; })
    .map((e) => ({ auto: (e.autocomplete || '').toLowerCase(), hint: ((e.name || '') + ' ' + (e.id || '') + ' ' + (e.placeholder || '') + ' ' + (e.getAttribute('aria-label') || '')).toLowerCase(), value: e.value }));
}

// Decides which field is the current password, the new one and the confirmation. Uses the autocomplete
// attribute, then the field names, then the number of fields. When it is not clear it does NOT guess:
// returns { ambiguous: true } and the popup asks the person to pick the new password before saving.
function classifyPasswordFields(fields) {
  const role = fields.map((f) => f.auto === 'current-password' ? 'cur' : f.auto === 'new-password' ? 'new' : /confirm|repet|retype|again|repita|verify/.test(f.hint) ? 'conf' : /atual|current|old|antiga/.test(f.hint) ? 'cur' : /\bnov[ao]\b|\bnew\b|nova-?senha|new-?pass/.test(f.hint) ? 'new' : '');
  // two "new-password" fields: the second one is the confirmation
  let seenNew = false;
  role.forEach((r, i) => { if (r === 'new') { if (seenNew) role[i] = 'conf'; seenNew = true; } });
  if (role.some((r) => !r)) {
    const named = role.filter(Boolean).length;
    if (named === 0 && fields.length === 3) role.splice(0, 3, 'cur', 'new', 'conf');
    else if (named === 0 && fields.length === 2 && fields[0].value && fields[0].value === fields[1].value) role.splice(0, 2, 'new', 'conf');
  }
  const at = (r) => { const i = role.indexOf(r); return i < 0 ? null : fields[i].value; };
  const next = at('new'), conf = at('conf'), cur = at('cur');
  if (role.some((r) => !r) || !next) return { ambiguous: true };
  if (conf !== null && conf !== next) return { mismatch: true };
  return { ambiguous: false, cur: cur || '', next };
}

// Runs inside the page: puts a 2FA code into a one-time-code field, if there is one.
function fillOtp(code) {
  const el = [...document.querySelectorAll('input')].find((i) => { const r = i.getBoundingClientRect(); return r.width > 0 && r.height > 0 && !i.disabled && (i.autocomplete === 'one-time-code' || /otp|2fa|totp|token|code|codigo|verif/i.test((i.name || '') + (i.id || '') + (i.placeholder || ''))); });
  if (!el) return false;
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, code);
  el.dispatchEvent(new Event('input', { bubbles: true })); el.dispatchEvent(new Event('change', { bubbles: true }));
  return true;
}

// Nome com que este navegador aparece na lista de extensões pareadas do app (dá para renomear lá).
function browserName() {
  const ua = navigator.userAgent || '';
  if (/Firefox\//.test(ua)) return 'Firefox';
  if (/Edg\//.test(ua)) return 'Edge';
  if (/OPR\//.test(ua)) return 'Opera';
  if (navigator.brave) return 'Brave';
  if (/Chrome\//.test(ua)) return 'Chrome';
  return 'Navegador';
}

async function pairView() {
  const code = el('input', { inputmode: 'numeric', maxlength: '9', placeholder: '0000 0000', autocomplete: 'off', 'aria-label': T.pairT });
  const msg = el('div');
  const go = el('button', { class: 'pri', type: 'button' }, T.pairBtn);
  const run = async () => {
    msg.replaceChildren(); go.disabled = true; go.textContent = T.pairing;
    try {
      const r = await call('/ext/pair', { code: code.value.replace(/\D/g, ''), name: browserName() }, false);
      await chrome.storage.local.set({ token: r.token });
      start();
    } catch (e) { go.disabled = false; go.textContent = T.pairBtn; msg.replaceChildren(el('div', { class: 'msg err' }, e.status === 403 ? T.bad : e.message)); }
  };
  go.addEventListener('click', run);
  code.addEventListener('keydown', (e) => { if (e.key === 'Enter') run(); });
  show(el('h2', {}, T.pairT), el('p', {}, T.pair), code, go, msg);
  code.focus();
}

async function loginsView() {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true });
  let host = '';
  try { const u = new URL(tab.url); if (u.protocol === 'https:' || (u.protocol === 'http:' && ['localhost', '127.0.0.1'].includes(u.hostname))) host = u.hostname; } catch (_) { /* not a web page */ }
  if (!host) return info(T.noSite, T.noSiteTxt);
  const { logins } = await call('/ext/logins', { url: tab.url });
  const status = el('div');
  const saveBox = el('div');
  const saveBtn = el('button', { class: 'sec', type: 'button' }, T.saveT);
  const doSave = async (update) => {
    try {
      const cur = await chrome.tabs.get(tab.id);
      if (cur.url !== tab.url) throw new Error('A página mudou.');
      const [res] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: readForm });
      const f = res && res.result;
      if (!f) { status.replaceChildren(el('div', { class: 'msg err' }, T.noForm)); return; }
      const r = await call('/ext/save', { url: tab.url, user: f.user, password: f.password, update });
      if (r.status === 'exists') {
        const up = el('button', { class: 'pri', type: 'button' }, T.updBtn); up.addEventListener('click', () => doSave(true));
        status.replaceChildren(el('div', { class: 'msg err' }, T.updAsk), up);
      } else { status.replaceChildren(el('div', { class: 'msg ok' }, r.status === 'same' ? T.same : r.status === 'updated' ? T.updated : T.saved)); if (r.status !== 'same') setTimeout(start, 900); }
    } catch (e) { status.replaceChildren(el('div', { class: 'msg err' }, e.message)); }
  };
  saveBtn.addEventListener('click', () => doSave(false));
  saveBox.append(saveBtn);
  if (!logins.length) return show(el('h2', {}, T.none), el('p', {}, T.noneTxt), saveBox, status);
  // Atualizar a senha de uma conta existente depois de trocá-la no site (a pessoa escolhe a conta).
  const sameDoc = async () => { const cur = await chrome.tabs.get(tab.id); if (cur.url !== tab.url) throw new Error('A página mudou.'); };
  const updBox = el('div');
  const updBtn = el('button', { class: 'sec', type: 'button' }, T.upT);
  const chooseAccount = (found) => {
    let picked = logins.length === 1 ? logins[0].key : null;
    const go = el('button', { class: 'pri', type: 'button' }, T.upGo);
    go.disabled = !picked;
    const finish = (r) => { found.next = found.cur = ''; status.replaceChildren(el('div', { class: 'msg ok' }, r.status === 'same' ? T.upSame : T.upDone)); updBox.replaceChildren(); setTimeout(start, 900); };
    const send = async (force) => {
      try {
        await sameDoc();
        const r = await call('/ext/update', { url: tab.url, key: picked, password: found.next, current: found.cur, force });
        if (r.status === 'mismatch') {
          const f = el('button', { class: 'sec', type: 'button' }, T.upForce); f.addEventListener('click', () => send(true));
          status.replaceChildren(el('div', { class: 'msg err' }, T.upCurBad), f);
        } else finish(r);
      } catch (e) { status.replaceChildren(el('div', { class: 'msg err' }, e.message)); }
    };
    go.addEventListener('click', () => send(false));
    const cancel = el('button', { class: 'sec', type: 'button' }, T.upBack); cancel.addEventListener('click', () => { found.next = found.cur = ''; updBox.replaceChildren(updBtn); status.replaceChildren(); });
    const opts = logins.map((l) => {
      const r = el('input', { type: 'radio', name: 'acct' }); r.checked = l.key === picked;
      r.addEventListener('change', () => { picked = l.key; go.disabled = false; go.textContent = T.upGoFor.replace('{u}', l.user || l.key); });
      return el('label', { class: 'card' }, r, el('div', { class: 'meta' }, el('b', {}, l.user || l.key), el('span', {}, l.key)));
    });
    if (picked) go.textContent = T.upGoFor.replace('{u}', logins[0].user || logins[0].key);
    updBox.replaceChildren(el('p', {}, T.upWhich.replace('{h}', host)), ...opts, go, cancel);
  };
  updBtn.addEventListener('click', async () => {
    status.replaceChildren();
    try {
      await sameDoc();
      const [res] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: readPasswordFields });
      const fields = ((res && res.result) || []).filter((f) => f.value);
      if (!fields.length) { status.replaceChildren(el('div', { class: 'msg err' }, T.upNoField)); return; }
      const c = classifyPasswordFields((res.result || []));
      if (c.mismatch) { status.replaceChildren(el('div', { class: 'msg err' }, T.upMismatch)); return; }
      if (!c.ambiguous) return chooseAccount({ cur: c.cur, next: c.next });
      // ambiguity: the person picks which field holds the new password, before anything is saved
      const opts = fields.map((f, n) => { const b = el('button', { class: 'sec', type: 'button' }, T.upField.replace('{n}', n + 1).replace('{c}', f.value.length)); b.addEventListener('click', () => { status.replaceChildren(); chooseAccount({ cur: '', next: f.value }); }); return b; });
      updBox.replaceChildren(el('p', {}, T.upAmb), ...opts);
    } catch (e) { status.replaceChildren(el('div', { class: 'msg err' }, e.message)); }
  });
  updBox.append(updBtn);
  const rows = logins.map((l) => {
    const btn = el('button', { class: 'pri', type: 'button' }, T.fill);
    btn.addEventListener('click', async () => {
      btn.disabled = true; status.replaceChildren();
      try {
        const cur = await chrome.tabs.get(tab.id);
        if (cur.url !== tab.url) throw new Error('A página mudou.'); // never fill a different page than the one matched
        const { user, password } = await call('/ext/fill', { key: l.key, url: tab.url });
        const [res] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: fillForm, args: [user, password] });
        const r = (res && res.result) || {};
        if (r.password) { status.replaceChildren(el('div', { class: 'msg ok' }, T.done)); setTimeout(() => window.close(), 700); }
        else if (r.user) status.replaceChildren(el('div', { class: 'msg ok' }, T.userOnly));
        else status.replaceChildren(el('div', { class: 'msg err' }, T.noFields));
      } catch (e) { status.replaceChildren(el('div', { class: 'msg err' }, e.message)); }
      btn.disabled = false;
    });
    const tf = l.totp ? el('button', { class: 'sec', type: 'button', title: T.code2fa }, '2FA') : null;
    if (tf) tf.addEventListener('click', async () => {
      try {
        const { code } = await call('/ext/totp', { key: l.key, url: tab.url });
        const [res] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: fillOtp, args: [code] });
        if (res && res.result) { status.replaceChildren(el('div', { class: 'msg ok' }, T.code2faDone)); setTimeout(() => window.close(), 700); }
        else { await navigator.clipboard.writeText(code); status.replaceChildren(el('div', { class: 'msg ok' }, T.code2faCopied)); }
      } catch (e) { status.replaceChildren(el('div', { class: 'msg err' }, e.message)); }
    });
    return el('div', { class: 'card' }, el('div', { class: 'av' }, (l.key[0] || '?').toUpperCase()), el('div', { class: 'meta' }, el('b', {}, l.key), el('span', {}, l.user || host)), tf, btn);
  });
  show(el('p', {}, T.forSite + ' ' + host), ...rows, saveBox, updBox, status);
}

async function start() {
  foot.replaceChildren();
  let st;
  try { st = await call('/ext/status', {}); } catch (_) { return info(T.offlineT, T.offline); }
  $('vault').textContent = st.vault || '';
  if (!st.unlocked) return info(T.lockedT, T.locked);
  if (!st.paired) { await chrome.storage.local.remove('token'); return pairView(); }
  foot.append(el('span', {}, 'v' + (st.version || '').replace(/^v/, '')), el('button', { type: 'button', onclick: async () => { await chrome.storage.local.remove('token'); start(); } }, T.unpair));
  try { await loginsView(); } catch (e) { if (e.status === 401) { await chrome.storage.local.remove('token'); return start(); } info(T.err, e.message); }
}
start();
