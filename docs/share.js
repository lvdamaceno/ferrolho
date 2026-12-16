// Ferrolho — envio/recebimento de segredos no navegador. Compatível com internal/share (Go).
// Tudo roda localmente: a página tem CSP connect-src 'none' (não consegue enviar nada para a rede).
(function () {
  'use strict';
  var C = FerrolhoCrypto, enc = new TextEncoder(), dec = new TextDecoder();
  var MAGIC = 'FRS1', ADDR = 'ferrolho1', SK = 'ferrolhosk1';
  var BEGIN = '-----BEGIN FERROLHO SECRET-----', END = '-----END FERROLHO SECRET-----';
  var MAX_ARMORED = 1442981; // igual a share.MaxArmoredSize (Go): maior texto cifrado aceito (1 MiB de carga útil em Base64 com quebras)
  var A32 = 'abcdefghijklmnopqrstuvwxyz234567';

  function b32e(b) { var o = '', bits = 0, v = 0; for (var i = 0; i < b.length; i++) { v = (v << 8) | b[i]; bits += 8; while (bits >= 5) { o += A32[(v >>> (bits - 5)) & 31]; bits -= 5; } v &= (1 << bits) - 1; } if (bits) o += A32[(v << (5 - bits)) & 31]; return o; }
  function b32d(s) { var bits = 0, v = 0, o = []; for (var i = 0; i < s.length; i++) { var k = A32.indexOf(s[i]); if (k < 0) throw 0; v = (v << 5) | k; bits += 5; if (bits >= 8) { o.push((v >>> (bits - 8)) & 255); bits -= 8; v &= (1 << bits) - 1; } } return new Uint8Array(o); }
  function cat() { var n = 0, i, a = arguments; for (i = 0; i < a.length; i++) n += a[i].length; var o = new Uint8Array(n), p = 0; for (i = 0; i < a.length; i++) { o.set(a[i], p); p += a[i].length; } return o; }
  function eq(a, b) { if (a.length !== b.length) return false; var d = 0; for (var i = 0; i < a.length; i++) d |= a[i] ^ b[i]; return d === 0; }
  function rnd(n) { return crypto.getRandomValues(new Uint8Array(n)); }
  function clean(s) { return s.replace(/\s+/g, '').toLowerCase(); }

  function encodeKey(prefix, raw) { return prefix + b32e(cat(raw, C.sha256(raw).slice(0, 2))); }
  function decodeKey(prefix, s, what) {
    s = clean(s);
    if (s.indexOf(prefix) !== 0) throw new Error(what + ' inválido / invalid');
    var raw; try { raw = b32d(s.slice(prefix.length)); } catch (e) { throw new Error(what + ' inválido / invalid'); }
    if (raw.length !== 34 || !eq(raw.slice(32), C.sha256(raw.slice(0, 32)).slice(0, 2))) throw new Error(what + ' incompleto ou com erro de cópia / incomplete or mistyped');
    return raw.slice(0, 32);
  }
  function fingerprint(pub) { var s = b32e(C.sha256(pub)).slice(0, 8).toUpperCase(); return s.slice(0, 4) + '-' + s.slice(4); }
  function deriveKey(shared, eph, rcpt) { return C.hkdf(C.sha256, shared, cat(eph, rcpt), enc.encode('ferrolho/send/v1'), 32); }

  function newIdentity() { var priv = rnd(32), pub = C.x25519.getPublicKey(priv); return { secret: encodeKey(SK, priv), address: encodeKey(ADDR, pub), fingerprint: fingerprint(pub) }; }

  // Base64 em blocos: String.fromCharCode.apply com ~1 MiB de argumentos estoura a pilha ("Maximum call stack size exceeded").
  function toB64(bytes) { var s = ''; for (var i = 0; i < bytes.length; i += 8192) s += String.fromCharCode.apply(null, bytes.subarray(i, i + 8192)); return btoa(s); }

  function seal(address, name, value, note) {
    var rcpt = decodeKey(ADDR, address, 'Endereço');
    if (!value) throw new Error('O segredo está vazio / The secret is empty');
    var p = { name: name, value: value }; if (note) p.note = note; p.at = new Date().toISOString();
    var plain = enc.encode(JSON.stringify(p));
    if (plain.length > 1 << 20) throw new Error('Segredo grande demais / Secret too large (1 MiB)');
    var eph = rnd(32), ephPub = C.x25519.getPublicKey(eph);
    var key = deriveKey(C.x25519.getSharedSecret(eph, rcpt), ephPub, rcpt);
    var nonce = rnd(24), hdr = cat(enc.encode(MAGIC), ephPub, rcpt);
    var ct = C.xchacha20poly1305(key, nonce, hdr).encrypt(plain);
    var b64 = toB64(cat(enc.encode(MAGIC), ephPub, nonce, ct));
    return BEGIN + '\n' + b64.match(/.{1,64}/g).join('\n') + '\n' + END + '\n';
  }

  var TOO_BIG = 'Mensagem cifrada grande demais / Encrypted message too large (máx. ~1,4 MiB)';
  function open(secretKey, text) {
    if (text.length > MAX_ARMORED) throw new Error(TOO_BIG);
    var priv = decodeKey(SK, secretKey, 'Chave secreta');
    var i = text.indexOf(BEGIN), j = text.indexOf(END);
    if (i < 0 || j < i) throw new Error('Não parece um segredo do Ferrolho / Not a Ferrolho secret');
    var blob; try { blob = Uint8Array.from(atob(text.slice(i + BEGIN.length, j).replace(/\s+/g, '')), function (c) { return c.charCodeAt(0); }); } catch (e) { throw new Error('Texto corrompido / Corrupted text'); }
    if (blob.length < 4 + 32 + 24 + 16 || dec.decode(blob.slice(0, 4)) !== MAGIC) throw new Error('Não parece um segredo do Ferrolho / Not a Ferrolho secret');
    var eph = blob.slice(4, 36), nonce = blob.slice(36, 60), ct = blob.slice(60), rcpt = C.x25519.getPublicKey(priv);
    try {
      var key = deriveKey(C.x25519.getSharedSecret(priv, eph), eph, rcpt);
      return JSON.parse(dec.decode(C.xchacha20poly1305(key, nonce, cat(enc.encode(MAGIC), eph, rcpt)).decrypt(ct)));
    } catch (e) { throw new Error('Não foi possível abrir: não é para esta chave, ou foi alterado / Cannot open: not for this key, or tampered with'); }
  }

  window.FerrolhoShare = { newIdentity: newIdentity, seal: seal, open: open, fingerprint: function (a) { return fingerprint(decodeKey(ADDR, a, 'Endereço')); } };
  if (typeof document === 'undefined' || !document.getElementById('app-share')) return;

  // ---- UI ----

  // lang + theme (mesmo padrão do site)
  var L = localStorage.getItem('fl') || ((navigator.language || 'pt').toLowerCase().indexOf('pt') === 0 ? 'pt' : 'en');
  function setL() { document.body.dataset.l = L; document.documentElement.lang = L === 'pt' ? 'pt-BR' : 'en'; document.querySelectorAll('[data-l-btn]').forEach(function (b) { b.classList.toggle('on', b.dataset.lBtn === L); }); }
  document.querySelectorAll('[data-l-btn]').forEach(function (b) { b.onclick = function () { L = b.dataset.lBtn; try { localStorage.setItem('fl', L); } catch (e) {} setL(); }; });
  setL();
  document.documentElement.dataset.theme = localStorage.getItem('ft') || 'light';
  document.querySelector('[data-theme-btn]').onclick = function () { var d = document.documentElement, n = d.dataset.theme === 'dark' ? 'light' : 'dark'; d.dataset.theme = n; try { localStorage.setItem('ft', n); } catch (e) {} };
  var $ = function (id) { return document.getElementById(id); };
  function msg(id, text, ok) { var e = $(id); e.textContent = text || ''; e.className = 'msg ' + (ok ? 'ok' : 'err'); }
  function copy(text, btn) { navigator.clipboard.writeText(text).then(function () { var o = btn.innerHTML; btn.textContent = '✓'; setTimeout(function () { btn.innerHTML = o; }, 1200); }, function () { var o = btn.innerHTML; btn.textContent = '✗'; setTimeout(function () { btn.innerHTML = o; }, 1200); }); }
  function download(name, text) { var a = document.createElement('a'); a.href = URL.createObjectURL(new Blob([text], { type: 'text/plain' })); a.download = name; a.click(); setTimeout(function () { URL.revokeObjectURL(a.href); }, 1000); }
  function guard(id, fn) { return function () { try { fn(); } catch (e) { msg(id, e.message, false); } }; }

  document.querySelectorAll('[data-tab]').forEach(function (b) { b.onclick = function () { document.querySelectorAll('[data-tab]').forEach(function (x) { x.classList.toggle('on', x === b); }); document.querySelectorAll('.pane').forEach(function (p) { p.hidden = p.id !== b.dataset.tab; }); clearOpened(); $('s-val').value = ''; $('s-note').value = ''; genShown = false; paintGen(); ['g-bpw', 'g-bpw2', 'o-bk', 'o-bpw'].forEach(function (i) { $(i).value = ''; }); $('g-bpw').type = $('g-bpw2').type = 'password'; $('g-bstr').textContent = ''; }; });

  // ---- Backup da chave secreta protegido por senha: Argon2id (share-kdf.js) + XChaCha20-Poly1305.
  // Formato FKB1: "FKB1" | salt(16) | t(1) | memória em KiB(4, BE) | p(1) | nonce(24) | texto cifrado; o cabeçalho (até p) é autenticado.
  // Argon2id exige memória por tentativa, o que encarece ataques offline com GPU (o PBKDF2 não exige).
  var KB_BEGIN = '-----BEGIN FERROLHO KEY BACKUP-----', KB_END = '-----END FERROLHO KEY BACKUP-----';
  var KB_T = 3, KB_M = 65536, KB_P = 1, KB_MIN_PW = 10; // 64 MiB, 3 passes (RFC 9106, 2ª opção recomendada)
  var KB_LIM = { tMin: 2, tMax: 10, mMin: 19456, mMax: 262144, pMin: 1, pMax: 4 }; // rejeita backups com parâmetros fracos ou abusivos
  function kdf(pw, salt, t, m, p) {
    return FerrolhoKDF.argon2idAsync(enc.encode(pw), salt, { t: t, m: m, p: p, dkLen: 32, asyncTick: 10 });
  }
  function makeKeyBackup(secret, address, pw) {
    decodeKey(SK, secret, 'Chave secreta');
    if (pw.length < KB_MIN_PW) return Promise.reject(new Error('Senha curta demais (mínimo ' + KB_MIN_PW + ') / Password too short (minimum ' + KB_MIN_PW + ')'));
    var salt = rnd(16), hdr = cat(enc.encode('FKB1'), salt, new Uint8Array([KB_T, KB_M >>> 24, (KB_M >>> 16) & 255, (KB_M >>> 8) & 255, KB_M & 255, KB_P]));
    return kdf(pw, salt, KB_T, KB_M, KB_P).then(function (key) {
      var nonce = rnd(24), ct = C.xchacha20poly1305(key, nonce, hdr).encrypt(enc.encode(secret));
      return 'Ferrolho · backup da chave secreta (protegido por senha) / secret key backup (password-protected)\nEndereço / Address: ' + address + '\n\n' +
        KB_BEGIN + '\n' + toB64(cat(hdr, nonce, ct)).match(/.{1,64}/g).join('\n') + '\n' + KB_END + '\n';
    });
  }
  function restoreKeyBackup(text, pw) {
    var bad = 'Não parece um backup de chave do Ferrolho / Not a Ferrolho key backup';
    var i = text.indexOf(KB_BEGIN), j = text.indexOf(KB_END);
    if (text.length > 4096 || i < 0 || j < i) return Promise.reject(new Error(bad));
    var blob; try { blob = Uint8Array.from(atob(text.slice(i + KB_BEGIN.length, j).replace(/\s+/g, '')), function (c) { return c.charCodeAt(0); }); } catch (e) { return Promise.reject(new Error('Texto corrompido / Corrupted text')); }
    if (blob.length < 26 + 24 + 16 || dec.decode(blob.slice(0, 4)) !== 'FKB1') return Promise.reject(new Error(bad));
    var salt = blob.slice(4, 20), t = blob[20], m = ((blob[21] << 24) | (blob[22] << 16) | (blob[23] << 8) | blob[24]) >>> 0, p = blob[25], hdr = blob.slice(0, 26), nonce = blob.slice(26, 50), ct = blob.slice(50);
    if (t < KB_LIM.tMin || t > KB_LIM.tMax || m < KB_LIM.mMin || m > KB_LIM.mMax || p < KB_LIM.pMin || p > KB_LIM.pMax) return Promise.reject(new Error('Backup com parâmetros inválidos / Backup with invalid parameters'));
    return kdf(pw, salt, t, m, p).then(function (key) {
      var plain; try { plain = dec.decode(C.xchacha20poly1305(key, nonce, hdr).decrypt(ct)); } catch (e) { throw new Error('Senha errada ou backup alterado / Wrong password or tampered backup'); }
      decodeKey(SK, plain, 'Chave secreta');
      return plain;
    });
  }

  // Senha forte gerada aqui (crypto.getRandomValues): 24 caracteres de um alfabeto de 32 símbolos sem ambiguidade = 120 bits.
  var PW_ALPHA = 'abcdefghijkmnpqrstuvwxyz23456789'; // 32 símbolos (sem l, o, 0, 1): `& 31` não tem viés
  function genPassword() {
    var raw = rnd(24), out = [];
    for (var i = 0; i < raw.length; i++) out.push(PW_ALPHA[raw[i] & 31]);
    return out.join('').match(/.{1,6}/g).join('-');
  }
  // Estimativa grosseira (só orienta; a regra é o mínimo de 10): tamanho × classes de caracteres, sem contar repetições.
  function pwBits(pw) {
    var n = 0; if (/[a-z]/.test(pw)) n += 26; if (/[A-Z]/.test(pw)) n += 26; if (/[0-9]/.test(pw)) n += 10; if (/[^A-Za-z0-9]/.test(pw)) n += 20;
    var uniq = {}; for (var i = 0; i < pw.length; i++) uniq[pw[i]] = 1;
    return n ? Math.min(pw.length, Object.keys(uniq).length * 2) * Math.log2(n) : 0;
  }
  function pwLabel(pw) {
    if (!pw) return '';
    var b = pwBits(pw);
    return b < 64 ? 'Fraca: um atacante com o arquivo poderia descobri-la. Use «Gerar senha forte». / Weak: someone with the file could guess it. Use «Generate strong password».'
      : b < 90 ? 'Razoável. Para um backup que pode ficar guardado por anos, prefira «Gerar senha forte». / Fair. For a backup kept for years, prefer «Generate strong password».' : 'Forte. / Strong.';
  }
  $('g-bpw').oninput = function () { $('g-bstr').textContent = pwLabel(this.value); };
  $('g-bgen').onclick = function () {
    var pw = genPassword(); $('g-bpw').type = $('g-bpw2').type = 'text'; $('g-bpw').value = $('g-bpw2').value = pw;
    $('g-bstr').textContent = 'Senha gerada (120 bits). Anote-a ou guarde no seu gerenciador de senhas ANTES de baixar o backup: sem ela o arquivo não abre. / Generated (120 bits). Save it in your password manager BEFORE downloading the backup: without it the file does not open.';
  };

  // A chave secreta recém-gerada fica só nesta variável: só aparece na tela por ação explícita («Mostrar chave»).
  var genSk = '', genShown = false;
  function paintGen() { $('g-sk').value = genShown ? genSk : ''; $('g-show').firstChild.textContent = genShown ? 'Ocultar chave' : 'Mostrar chave'; $('g-show').lastChild.textContent = genShown ? 'Hide key' : 'Show key'; }
  $('g-show').onclick = function () { if (!genSk) return; genShown = !genShown; paintGen(); };
  $('g-bdl').onclick = function () {
    var pw = $('g-bpw').value;
    if (!genSk) return;
    if (pw !== $('g-bpw2').value) { msg('m-bk', 'As senhas não conferem / Passwords do not match', false); return; }
    msg('m-bk', 'Protegendo (Argon2id, alguns segundos)… / Protecting (Argon2id, a few seconds)…', true);
    makeKeyBackup(genSk, $('g-addr').value, pw).then(function (t) { download('ferrolho-chave-protegida.txt', t); $('g-bpw').value = $('g-bpw2').value = ''; $('g-bpw').type = $('g-bpw2').type = 'password'; $('g-bstr').textContent = ''; msg('m-bk', 'Backup baixado. Teste a restauração na aba Abrir. / Backup downloaded. Test the restore in the Open tab.', true); }, function (e) { msg('m-bk', e.message, false); });
  };
  $('o-bkfile').onchange = function () { var f = this.files[0]; if (!f) return; if (f.size > 4096) { this.value = ''; msg('m-rbk', 'Arquivo grande demais para um backup de chave / File too large for a key backup', false); return; } f.text().then(function (t) { $('o-bk').value = t; msg('m-rbk', ''); }); };
  $('o-brestore').onclick = function () {
    msg('m-rbk', 'Restaurando (Argon2id, alguns segundos)… / Restoring (Argon2id, a few seconds)…', true);
    restoreKeyBackup($('o-bk').value, $('o-bpw').value).then(function (sk) {
      $('o-sk').value = sk; $('o-bk').value = ''; $('o-bpw').value = '';
      msg('m-rbk', 'Chave restaurada (impressão digital ' + fingerprint(C.x25519.getPublicKey(decodeKey(SK, sk, 'Chave secreta'))) + '). Confira com a original. / Key restored. Check it against the original.', true);
    }, function (e) { msg('m-rbk', e.message, false); });
  };

  $('gen').onclick = guard('m-gen', function () {
    var id = newIdentity(); $('g-addr').value = id.address; genSk = id.secret; genShown = false; paintGen(); $('g-bpw').value = $('g-bpw2').value = ''; msg('m-bk', ''); $('g-fp').textContent = id.fingerprint; $('g-out').hidden = false; msg('m-gen', '');
  });
  $('g-copy-addr').onclick = function () { copy($('g-addr').value, this); };
  $('g-copy-sk').onclick = function () { if (genSk) copy(genSk, this); };
  $('g-dl').onclick = function () { if (genSk) download('ferrolho-chave-secreta.txt', 'Ferrolho — CHAVE SECRETA (não compartilhe / do not share)\n' + genSk + '\n\nEndereço / Address (pode compartilhar / safe to share)\n' + $('g-addr').value + '\nImpressão digital / Fingerprint: ' + $('g-fp').textContent + '\n'); };

  $('s-addr').oninput = function () { try { $('s-fp').textContent = FerrolhoShare.fingerprint(this.value); $('s-fp').className = 'fp'; } catch (e) { $('s-fp').textContent = this.value.trim() ? e.message : ''; $('s-fp').className = 'fp bad'; } };
  $('seal').onclick = guard('m-seal', function () {
    var out = seal($('s-addr').value, $('s-name').value.trim(), $('s-val').value, $('s-note').value.trim());
    $('s-out').value = out; $('s-res').hidden = false; $('s-val').value = ''; msg('m-seal', 'Pronto: criptografado neste navegador. / Done: encrypted in this browser.', true);
  });
  $('s-copy').onclick = function () { copy($('s-out').value, this); };
  $('s-dl').onclick = function () { download('segredo.ferrolho', $('s-out').value); };

  // O valor e a observação recebidos ficam só nesta variável e só aparecem na tela por ação explícita («Mostrar»).
  var opened = null, shown = false;
  function paintOpened() {
    $('r-val').value = opened && shown ? opened.value : ''; $('r-note').textContent = opened && shown ? (opened.note || '') : '';
    $('r-show').firstChild.textContent = shown ? 'Ocultar' : 'Mostrar'; $('r-show').lastChild.textContent = shown ? 'Hide' : 'Show';
  }
  function clearOpened() {
    opened = null; shown = false;
    ['o-sk', 'o-text', 'r-val'].forEach(function (i) { $(i).value = ''; }); ['r-name', 'r-note', 'r-at'].forEach(function (i) { $(i).textContent = ''; });
    $('o-res').hidden = true; paintOpened();
  }
  $('open').onclick = guard('m-open', function () {
    var p = open($('o-sk').value, $('o-text').value);
    opened = { value: p.value, note: p.note || '' }; shown = false;
    $('r-name').textContent = p.name || '—'; $('r-at').textContent = p.at ? new Date(p.at).toLocaleString() : '';
    $('o-res').hidden = false; msg('m-open', ''); paintOpened();
  });
  $('r-show').onclick = function () { if (!opened) return; shown = !shown; paintOpened(); };
  $('r-copy').onclick = function () { if (opened) copy(opened.value, this); };
  $('o-file').onchange = function () { var f = this.files[0]; if (!f) return; if (f.size > MAX_ARMORED) { this.value = ''; msg('m-open', TOO_BIG, false); return; } f.text().then(function (t) { $('o-text').value = t; msg('m-open', ''); }); };
  $('o-text').oninput = function () { if (this.value.length > MAX_ARMORED) msg('m-open', TOO_BIG, false); };
  $('clear').onclick = clearOpened;
})();
