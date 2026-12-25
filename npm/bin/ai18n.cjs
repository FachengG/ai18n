#!/usr/bin/env node
'use strict';

// ai18n npm launcher: downloads the matching precompiled ai18n binary from
// GitHub Releases (verifying checksums.txt), caches it locally, then execs it.
// Set AI18N_BINARY to use an existing binary without downloading, or
// AI18N_CACHE_DIR to change the cache location.

const { spawnSync } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const https = require('node:https');
const os = require('node:os');
const path = require('node:path');

const pkg = require('../package.json');
const releaseBase = `https://github.com/FachengG/ai18n/releases/download/v${pkg.version}`;

function unsupported(reason) {
  throw new Error(
    `${reason}. Set AI18N_BINARY=/path/to/ai18n to use a local binary, or install with ` +
      `"go install github.com/FachengG/ai18n/cmd/ai18n@latest".`,
  );
}

function assetInfo() {
  const platform = process.platform;
  const arch = process.arch;
  let goos = platform;
  if (platform === 'win32') goos = 'windows';
  if (!['linux', 'darwin', 'windows', 'freebsd'].includes(goos)) {
    unsupported(`unsupported platform "${platform}"`);
  }
  let goarch = arch;
  if (arch === 'x64') goarch = 'amd64';
  else if (arch === 'ia32') goarch = '386';
  else if (arch === 'arm') goarch = 'armv7';
  else if (arch !== 'arm64') goarch = arch;

  const supported = {
    linux: ['amd64', 'arm64', 'armv7', '386'],
    darwin: ['amd64', 'arm64'],
    windows: ['amd64', 'arm64'],
    freebsd: ['amd64'],
  };
  if (!supported[goos].includes(goarch)) {
    unsupported(`unsupported platform/CPU "${platform}/${arch}"`);
  }

  const base = goos === 'linux' && goarch === 'armv7'
    ? 'ai18n-linux-armv7'
    : `ai18n-${goos}-${goarch}`;
  const filename = goos === 'windows' ? `${base}.exe` : base;
  return { filename, cacheKey: base };
}

function cacheDir() {
  if (process.env.AI18N_CACHE_DIR) return process.env.AI18N_CACHE_DIR;
  if (process.platform === 'win32') {
    const base = process.env.LOCALAPPDATA || path.join(os.homedir(), 'AppData', 'Local');
    return path.join(base, 'ai18n');
  }
  if (process.env.XDG_CACHE_HOME) return path.join(process.env.XDG_CACHE_HOME, 'ai18n');
  return path.join(os.homedir(), '.cache', 'ai18n');
}

function fetchBuffer(url, redirects = 0) {
  return new Promise((resolve, reject) => {
    if (redirects > 5) {
      reject(new Error(`too many redirects while downloading ${url}`));
      return;
    }
    const req = https.get(
      url,
      { headers: { 'User-Agent': `ai18n-npm/${pkg.version}`, Accept: 'application/octet-stream' } },
      (res) => {
        if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
          res.resume();
          const next = new URL(res.headers.location, url).toString();
          fetchBuffer(next, redirects + 1).then(resolve, reject);
          return;
        }
        if (res.statusCode !== 200) {
          res.resume();
          reject(new Error(`HTTP ${res.statusCode} downloading ${url}`));
          return;
        }
        const chunks = [];
        res.on('data', (chunk) => chunks.push(chunk));
        res.on('end', () => resolve(Buffer.concat(chunks)));
        res.on('error', reject);
      },
    );
    req.on('error', reject);
    req.setTimeout(120000, () => {
      req.destroy(new Error(`timeout downloading ${url}`));
    });
  });
}

async function ensureBinary() {
  if (process.env.AI18N_BINARY) return process.env.AI18N_BINARY;
  const info = assetInfo();
  const dir = path.join(cacheDir(), `v${pkg.version}`, info.cacheKey);
  const binPath = path.join(dir, info.filename);
  if (fs.existsSync(binPath)) return binPath;

  process.stderr.write(`ai18n: downloading ${info.filename} (v${pkg.version})...\n`);
  const checksums = (await fetchBuffer(`${releaseBase}/checksums.txt`)).toString('utf8');
  const expectedLine = checksums.split(/\r?\n/).find((line) => {
    const fields = line.trim().split(/\s+/);
    return fields.length >= 2 && fields[fields.length - 1] === info.filename;
  });
  if (!expectedLine) {
    throw new Error(`checksum entry for ${info.filename} not found in ${releaseBase}/checksums.txt`);
  }
  const expected = expectedLine.trim().split(/\s+/)[0].toLowerCase();
  const raw = await fetchBuffer(`${releaseBase}/${info.filename}`);
  const actual = crypto.createHash('sha256').update(raw).digest('hex');
  if (actual !== expected) {
    throw new Error(`checksum mismatch for ${info.filename}: expected ${expected}, got ${actual}`);
  }

  fs.mkdirSync(dir, { recursive: true });
  const tmp = `${binPath}.tmp-${process.pid}`;
  fs.writeFileSync(tmp, raw, { mode: 0o755 });
  fs.chmodSync(tmp, 0o755);
  fs.renameSync(tmp, binPath);
  return binPath;
}

async function main() {
  let binary;
  try {
    binary = await ensureBinary();
  } catch (err) {
    console.error(`ai18n: ${err.message}`);
    process.exit(1);
  }
  const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit' });
  if (result.error) {
    console.error(`ai18n: failed to execute ${binary}: ${result.error.message}`);
    process.exit(1);
  }
  if (result.signal) {
    process.kill(process.pid, result.signal);
    return;
  }
  process.exit(result.status === null ? 1 : result.status);
}

main();
