#!/usr/bin/env node
// Launcher do Ferrolho para npm. Sem postinstall: na primeira execução baixa o binário da release
// do GitHub, confere o SHA-256 contra o checksums.json que vai dentro deste pacote e guarda em cache.
// Launcher for npm. No postinstall: on first run it downloads the release binary from GitHub,
// verifies its SHA-256 against the checksums.json shipped in this package, and caches it.
'use strict';
const https = require('https');
const fs = require('fs');
const os = require('os');
const path = require('path');
const crypto = require('crypto');
const cp = require('child_process');

const pkg = require('../package.json');
const sums = require('../checksums.json');
const V = pkg.version;
// Endereço do repositório vem do package.json (fonte única; sem URL escrita aqui no código).
const REPO = pkg.repository.url.replace(/^git\+/, '').replace(/\.git$/, '');
const BASE = process.env.FERROLHO_NPM_BASE || `${REPO}/releases/download/v${V}`;

function target() {
  const p = process.platform, a = process.arch;
  if (p === 'darwin') return { name: 'Ferrolho-macos.zip', kind: 'unzip', inner: 'ferrolho', exe: 'ferrolho' };
  if (p === 'linux' && (a === 'x64' || a === 'arm64'))
    return { name: `ferrolho-linux-${a === 'x64' ? 'amd64' : 'arm64'}.tar.gz`, kind: 'tar', inner: `ferrolho-v${V}/ferrolho`, exe: 'ferrolho' };
  if (p === 'win32' && (a === 'x64' || a === 'arm64'))
    return { name: `ferrolho-windows-${a === 'x64' ? 'amd64' : 'arm64'}.zip`, kind: 'tar', inner: 'cli/ferrolho.exe', exe: 'ferrolho.exe' };
  return null;
}

function cacheRoot() {
  if (process.env.FERROLHO_NPM_CACHE) return process.env.FERROLHO_NPM_CACHE;
  if (process.platform === 'win32') return path.join(process.env.LOCALAPPDATA || os.homedir(), 'ferrolho-npm');
  return path.join(process.env.XDG_CACHE_HOME || path.join(os.homedir(), '.cache'), 'ferrolho-npm');
}

function download(url, dest, hops = 0) {
  return new Promise((resolve, reject) => {
    https.get(url, { headers: { 'User-Agent': 'ferrolho-npm' } }, (res) => {
      if ([301, 302, 303, 307, 308].includes(res.statusCode) && res.headers.location) {
        res.resume();
        if (hops > 5) return reject(new Error('redirecionamentos demais / too many redirects'));
        return resolve(download(new URL(res.headers.location, url).toString(), dest, hops + 1));
      }
      if (res.statusCode !== 200) { res.resume(); return reject(new Error(`HTTP ${res.statusCode} em ${url}`)); }
      const out = fs.createWriteStream(dest);
      res.pipe(out);
      out.on('finish', () => out.close(resolve));
      out.on('error', reject);
    }).on('error', reject);
  });
}

function sha256(file) {
  return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

async function ensureBinary() {
  const t = target();
  if (!t) throw new Error(`Sistema não suportado / unsupported platform: ${process.platform}/${process.arch}`);
  const dir = path.join(cacheRoot(), V);
  const bin = path.join(dir, t.exe);
  if (fs.existsSync(bin)) return bin;
  const want = sums.assets[t.name];
  if (!want) throw new Error(`checksums.json sem ${t.name}`);
  fs.mkdirSync(dir, { recursive: true });
  const tmp = fs.mkdtempSync(path.join(dir, 'dl-'));
  try {
    process.stderr.write(`ferrolho v${V}: baixando / downloading ${t.name}…\n`);
    const file = path.join(tmp, t.name);
    await download(`${BASE}/${t.name}`, file);
    const got = sha256(file);
    if (got !== want) throw new Error(`SHA-256 diferente do esperado / mismatch:\n  esperado/expected ${want}\n  recebido/got      ${got}`);
    const out = path.join(tmp, 'x');
    fs.mkdirSync(out);
    const r = t.kind === 'unzip'
      ? cp.spawnSync('unzip', ['-q', '-o', file, '-d', out], { stdio: 'inherit' })
      : cp.spawnSync('tar', ['-xf', file, '-C', out], { stdio: 'inherit' });
    if (r.status !== 0) throw new Error(`falha ao extrair / extraction failed (${t.kind})`);
    const src = path.join(out, t.inner);
    if (!fs.existsSync(src)) throw new Error(`arquivo não encontrado no pacote / not found in package: ${t.inner}`);
    fs.copyFileSync(src, bin + '.part');
    fs.chmodSync(bin + '.part', 0o755);
    fs.renameSync(bin + '.part', bin);
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
  return bin;
}

ensureBinary().then((bin) => {
  const r = cp.spawnSync(bin, process.argv.slice(2), { stdio: 'inherit' });
  if (r.error) throw r.error;
  if (r.signal) process.kill(process.pid, r.signal);
  process.exit(r.status === null ? 1 : r.status);
}).catch((e) => {
  process.stderr.write(`ferrolho: ${e.message}\n`);
  process.exit(1);
});
