// Página de pareamento do modo de rede local: envia o código e vai para o app.
(function () {
  const $ = (id) => document.getElementById(id);
  const msg = $('msg');
  $('go').addEventListener('click', async () => {
    msg.textContent = '…';
    try {
      const r = await fetch('/api/lan/pair', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Ferrolho': '1' },
        body: JSON.stringify({ code: $('code').value.trim(), name: $('name').value.trim() }),
      });
      const j = await r.json().catch(() => ({}));
      if (!r.ok) { msg.textContent = j.error || 'Erro / Error ' + r.status; return; }
      location.replace('/');
    } catch (e) {
      msg.textContent = String(e);
    }
  });
})();
