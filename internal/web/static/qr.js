'use strict';
// Minimal QR Code generator (byte mode, error correction M, versions 1-10),
// written for Ferrolho so Wi-Fi QR codes are made locally: nothing is sent anywhere.
const QR = (() => {
  const EC = [null, [10, [[1, 16]]], [16, [[1, 28]]], [26, [[1, 44]]], [18, [[2, 32]]], [24, [[2, 43]]], [16, [[4, 27]]], [18, [[4, 31]]], [22, [[2, 38], [2, 39]]], [22, [[3, 36], [2, 37]]], [26, [[4, 43], [1, 44]]]];
  const ALIGN = [null, [], [6, 18], [6, 22], [6, 26], [6, 30], [6, 34], [6, 22, 38], [6, 24, 42], [6, 26, 46], [6, 28, 50]];
  const EXP = [], LOG = [];
  for (let i = 0, x = 1; i < 255; i++) { EXP[i] = x; LOG[x] = i; x <<= 1; if (x & 256) x ^= 0x11d; }
  const mul = (a, b) => (a && b ? EXP[(LOG[a] + LOG[b]) % 255] : 0);
  function rs(data, n) {
    let g = [1];
    for (let i = 0; i < n; i++) { const ng = new Array(g.length + 1).fill(0); g.forEach((c, j) => { ng[j] ^= c; ng[j + 1] ^= mul(c, EXP[i]); }); g = ng; }
    const res = new Array(n).fill(0);
    for (const b of data) { const f = b ^ res.shift(); res.push(0); g.slice(1).forEach((c, i) => { res[i] ^= mul(c, f); }); }
    return res;
  }
  const dataCap = (v) => EC[v][1].reduce((a, [n, s]) => a + n * s, 0);
  function bch(v, poly, bits) { let r = v << bits; const top = poly.toString(2).length; for (let i = r.toString(2).length; i >= top; i--) if ((r >> (i - 1)) & 1) r ^= poly << (i - top); return (v << bits) | r; }

  function make(text) {
    const bytes = [...new TextEncoder().encode(text)];
    let ver = 1;
    while (ver <= 10 && dataCap(ver) < bytes.length + 2 + (ver > 9 ? 1 : 0)) ver++;
    if (ver > 10) throw new Error('texto longo demais para o QR');
    const bits = [];
    const put = (v, n) => { for (let i = n - 1; i >= 0; i--) bits.push((v >> i) & 1); };
    put(4, 4); put(bytes.length, ver > 9 ? 16 : 8); bytes.forEach((b) => put(b, 8));
    const cap = dataCap(ver) * 8;
    put(0, Math.min(4, cap - bits.length));
    while (bits.length % 8) bits.push(0);
    for (let p = 0xec; bits.length < cap; p ^= 0xec ^ 0x11) put(p, 8);
    const cw = []; for (let i = 0; i < bits.length; i += 8) cw.push(parseInt(bits.slice(i, i + 8).join(''), 2));
    const [ecn, groups] = EC[ver];
    const blocks = []; let pos = 0;
    for (const [n, size] of groups) for (let i = 0; i < n; i++) { const d = cw.slice(pos, pos + size); pos += size; blocks.push([d, rs(d, ecn)]); }
    const out = [];
    const maxd = Math.max(...blocks.map((b) => b[0].length));
    for (let i = 0; i < maxd; i++) blocks.forEach((b) => { if (i < b[0].length) out.push(b[0][i]); });
    for (let i = 0; i < ecn; i++) blocks.forEach((b) => out.push(b[1][i]));

    const size = ver * 4 + 17;
    const best = { pen: Infinity, m: null };
    for (let mask = 0; mask < 8; mask++) {
      const m = Array.from({ length: size }, () => new Array(size).fill(null)); // null = free, else 0/1
      const fn = Array.from({ length: size }, () => new Array(size).fill(false));
      const set = (r, c, v) => { if (r >= 0 && c >= 0 && r < size && c < size) { m[r][c] = v ? 1 : 0; fn[r][c] = true; } };
      const finder = (r, c) => { for (let i = -1; i <= 7; i++) for (let j = -1; j <= 7; j++) set(r + i, c + j, i >= 0 && i <= 6 && j >= 0 && j <= 6 && (i === 0 || i === 6 || j === 0 || j === 6 || (i >= 2 && i <= 4 && j >= 2 && j <= 4))); };
      finder(0, 0); finder(0, size - 7); finder(size - 7, 0);
      for (let i = 8; i < size - 8; i++) { set(6, i, i % 2 === 0); set(i, 6, i % 2 === 0); }
      const al = ALIGN[ver];
      for (const r of al) for (const c of al) { if ((r === 6 && c === 6) || (r === 6 && c === al[al.length - 1]) || (c === 6 && r === al[al.length - 1])) continue; for (let i = -2; i <= 2; i++) for (let j = -2; j <= 2; j++) set(r + i, c + j, Math.max(Math.abs(i), Math.abs(j)) !== 1); }
      set(size - 8, 8, 1);
      const fmt = bch((0 << 3) | mask, 0x537, 10) ^ 0x5412; // ECC level M = 00
      for (let i = 0; i < 15; i++) {
        const b = (fmt >> i) & 1;
        if (i < 6) set(i, 8, b); else if (i < 8) set(i + 1, 8, b); else set(size - 15 + i, 8, b);
        if (i < 8) set(8, size - 1 - i, b); else if (i < 9) set(8, 15 - i - 1 + 1, b); else set(8, 15 - i - 1, b);
      }
      if (ver >= 7) { const vi = bch(ver, 0x1f25, 12); for (let i = 0; i < 18; i++) { const b = (vi >> i) & 1; set(Math.floor(i / 3), size - 11 + (i % 3), b); set(size - 11 + (i % 3), Math.floor(i / 3), b); } }
      let k = 0, up = true;
      for (let c = size - 1; c > 0; c -= 2) {
        if (c === 6) c--;
        for (let n = 0; n < size; n++) {
          const r = up ? size - 1 - n : n;
          for (let d = 0; d < 2; d++) {
            const cc = c - d; if (fn[r][cc]) continue;
            let bit = k < out.length * 8 ? (out[k >> 3] >> (7 - (k & 7))) & 1 : 0; k++;
            const inv = [(r + cc) % 2 === 0, r % 2 === 0, cc % 3 === 0, (r + cc) % 3 === 0, (Math.floor(r / 2) + Math.floor(cc / 3)) % 2 === 0, ((r * cc) % 2) + ((r * cc) % 3) === 0, (((r * cc) % 2) + ((r * cc) % 3)) % 2 === 0, (((r + cc) % 2) + ((r * cc) % 3)) % 2 === 0][mask];
            m[r][cc] = inv ? bit ^ 1 : bit;
          }
        }
        up = !up;
      }
      let pen = 0; // runs of 5+ and dark/light balance
      const runs = (get) => { for (let a = 0; a < size; a++) { let run = 1; for (let b = 1; b < size; b++) { if (get(a, b) === get(a, b - 1)) { run++; if (run === 5) pen += 3; else if (run > 5) pen++; } else run = 1; } } };
      runs((a, b) => m[a][b]); runs((a, b) => m[b][a]);
      const dark = m.flat().filter((x) => x === 1).length; pen += Math.floor(Math.abs(dark * 20 - size * size * 10) / (size * size)) * 10;
      if (pen < best.pen) { best.pen = pen; best.m = m; }
    }
    return best.m;
  }

  // SVG string (with the 4-module quiet zone the standard asks for).
  function svg(text, px) {
    const m = make(text), n = m.length, q = 4;
    let d = '';
    m.forEach((row, r) => row.forEach((v, c) => { if (v) d += `M${c + q} ${r + q}h1v1h-1z`; }));
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${n + q * 2} ${n + q * 2}" width="${px}" height="${px}" shape-rendering="crispEdges"><rect width="100%" height="100%" fill="#fff"/><path d="${d}" fill="#000"/></svg>`;
  }
  return { make, svg };
})();
if (typeof module !== 'undefined') module.exports = QR;
