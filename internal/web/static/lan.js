// Página de pareamento do modo de rede local: guia o certificado (por sistema) e envia o código.
(function () {
  const $ = (id) => document.getElementById(id);
  const ua = navigator.userAgent || '';
  const ios = /iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && navigator.maxTouchPoints > 1);
  const android = /Android/.test(ua);
  const pt = !/^en/i.test(navigator.language || 'pt');
  const T = {
    pt: {
      sub: 'Acesse o seu cofre pelo celular, com segurança, pela sua rede.',
      s1t: 'Confiar neste computador', done: 'Feito ✓',
      s1p: 'Uma vez só: instale o certificado do seu computador para o celular confiar nesta conexão.',
      iosBtn: 'Instalar certificado',
      ios1: 'Toque em <b>Permitir</b> quando o Safari perguntar.',
      ios2: 'Abra <b>Ajustes</b> → toque em <b>Perfil Baixado</b> (no topo) → <b>Instalar</b>.',
      ios3: 'Depois: <b>Ajustes → Geral → Sobre → Ajustes de Confiança de Certificado</b> e ligue <b>Ferrolho (rede local)</b>.',
      andBtn: 'Baixar certificado',
      and1: 'Abra <b>Configurações → Segurança</b> (ou Segurança e privacidade).',
      and2: 'Procure <b>Instalar certificado</b> (em Mais segurança / Criptografia e credenciais) → <b>Certificado de CA</b>.',
      and3: 'Escolha o arquivo <b>ferrolho.crt</b> baixado e confirme.',
      otherBtn: 'Baixar certificado', other1: 'Instale o arquivo ferrolho.crt como autoridade certificadora confiável no seu sistema.',
      doneBtn: 'Já fiz isso',
      verSum: 'Verificar a impressão digital (opcional)',
      verP: 'Compare com a mostrada na tela “Usar no celular” do Ferrolho no computador. Se for diferente, não instale.',
      s2t: 'Parear este aparelho',
      s2p: 'No computador, em “Usar no celular”, gere o QR de pareamento e escaneie com a câmera, ou digite o código.',
      codeL: 'Código de 8 números', nameL: 'Nome deste aparelho', go: 'Parear', pairing: 'Pareando…',
      err: 'Não deu certo', foot: 'O cofre fica no computador. Este celular não guarda nada e entra com a senha mestra.',
      def: ios ? 'iPhone' : android ? 'Android' : 'Celular',
      insecure: 'O navegador ainda <b>não confia</b> neste certificado (você só passou pelo aviso). Conclua o passo 1: sem isso o ícone na tela de início não aparece e a conexão não fica protegida.',
    },
    en: {
      sub: 'Open your vault from your phone, securely, over your own network.',
      s1t: 'Trust this computer', done: 'Done ✓',
      s1p: 'Once only: install your computer’s certificate so the phone trusts this connection.',
      iosBtn: 'Install certificate',
      ios1: 'Tap <b>Allow</b> when Safari asks.',
      ios2: 'Open <b>Settings</b> → tap <b>Profile Downloaded</b> (at the top) → <b>Install</b>.',
      ios3: 'Then: <b>Settings → General → About → Certificate Trust Settings</b> and turn on <b>Ferrolho (local network)</b>.',
      andBtn: 'Download certificate',
      and1: 'Open <b>Settings → Security</b> (or Security & privacy).',
      and2: 'Find <b>Install certificate</b> (under More security / Encryption & credentials) → <b>CA certificate</b>.',
      and3: 'Pick the downloaded <b>ferrolho.crt</b> file and confirm.',
      otherBtn: 'Download certificate', other1: 'Install ferrolho.crt as a trusted certificate authority on your system.',
      doneBtn: 'I did this',
      verSum: 'Check the fingerprint (optional)',
      verP: 'Compare with the one shown in Ferrolho’s “Use on your phone” screen on your computer. If it differs, do not install.',
      s2t: 'Pair this device',
      s2p: 'On the computer, in “Use on your phone”, generate the pairing QR and scan it with the camera, or type the code.',
      codeL: '8-digit code', nameL: 'Name of this device', go: 'Pair', pairing: 'Pairing…',
      err: 'It did not work', foot: 'The vault stays on the computer. This phone stores nothing and signs in with the master password.',
      def: ios ? 'iPhone' : android ? 'Android' : 'Phone',
      insecure: 'The browser does <b>not trust</b> this certificate yet (you only clicked past the warning). Finish step 1: without it the home-screen icon will not show and the connection is not protected.',
    },
  }[pt ? 'pt' : 'en'];
  document.documentElement.lang = pt ? 'pt-BR' : 'en';
  document.querySelectorAll('[data-i]').forEach((el) => { const v = T[el.dataset.i]; if (v) el.innerHTML = v; }); // texts above are ours, never user input
  $('os-ios').hidden = !ios; $('os-android').hidden = !android; $('os-other').hidden = ios || android;
  $('name').value = T.def;
  if (location.protocol === 'https:' && window.isSecureContext === false) $('insecure').hidden = false;

  const KEY = 'ferrolho-cert-done';
  const setDone = (d) => {
    $('s1body').hidden = d; $('tag1').hidden = !d; $('n1').classList.toggle('ok', d); $('n1').textContent = d ? '✓' : '1';
    try { d ? localStorage.setItem(KEY, '1') : localStorage.removeItem(KEY); } catch (_) { /* private mode */ }
  };
  $('done1').addEventListener('click', () => { setDone(true); $('s2').scrollIntoView({ behavior: 'smooth' }); $('code').focus(); });
  $('s1').querySelector('.head').addEventListener('click', () => { if (!$('s1body').hidden) return; setDone(false); });
  let cameFromQR = false;
  try { setDone(localStorage.getItem(KEY) === '1'); } catch (_) { /* ignore */ }

  // O QR do app traz o código no fragmento (#12345678): ele não vai para o servidor.
  const m = /^#(\d{8})$/.exec(location.hash);
  if (m) { cameFromQR = true; $('code').value = m[1]; history.replaceState(null, '', location.pathname); }
  if (cameFromQR) { $('name').focus(); }

  fetch('/lan/info').then((r) => r.json()).then((j) => { $('fp').textContent = j.fingerprint || ''; }).catch(() => { $('fp').textContent = '—'; });

  const msg = $('msg'), go = $('go');
  const say = (text, cls) => { msg.textContent = text; msg.className = 'msg' + (cls ? ' ' + cls : ''); };
  go.addEventListener('click', async () => {
    say(T.pairing); go.disabled = true;
    try {
      const r = await fetch('/api/lan/pair', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Ferrolho': '1' },
        body: JSON.stringify({ code: $('code').value.replace(/\s/g, ''), name: $('name').value.trim() }),
      });
      const j = await r.json().catch(() => ({}));
      if (!r.ok) { say(j.error || T.err + ' (' + r.status + ')', 'err'); go.disabled = false; return; }
      location.replace('/');
    } catch (e) {
      say(T.err + ': ' + e, 'err'); go.disabled = false;
    }
  });
})();
