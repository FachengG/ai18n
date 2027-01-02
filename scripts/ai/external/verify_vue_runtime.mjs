import fs from 'node:fs';
import path from 'node:path';
import { createHash } from 'node:crypto';
import { createSSRApp, defineComponent, h } from 'vue';

const repo = process.argv[2];
const mode = process.argv[3];
const frontend = path.join(repo, 'frontend');
const dist = path.join(frontend, 'ai18n-test/dist');
const { renderToString } = await import('@vue/server-renderer');
const keyMap = await import(path.join(dist, 'keyMap.js'));
if (Object.keys(keyMap.messageKeys).length < 2) throw new Error('keyMap is empty');

function canonicalString(value) {
  let out = '"';
  for (const ch of value) {
    const cp = ch.codePointAt(0);
    if (ch === '"') out += '\\"';
    else if (ch === '\\') out += '\\\\';
    else if (cp < 0x20) out += '\\u' + cp.toString(16).padStart(4, '0');
    else out += ch;
  }
  return out + '"';
}
function canonicalSlice(obj) {
  return '{' + Object.keys(obj).sort((a, b) => Buffer.compare(Buffer.from(a, 'utf8'), Buffer.from(b, 'utf8'))).map((k) => canonicalString(k) + ':' + canonicalString(obj[k])).join(',') + '}';
}
function sha256(text) {
  return createHash('sha256').update(Buffer.from(text, 'utf8')).digest('hex');
}
function verifyNamespaceHashes(manifestPath) {
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  if (manifest.locale_hash_format !== 'ai18n-cjson-v1') throw new Error(`missing locale_hash_format in ${manifestPath}`);
  let checked = 0;
  for (const ns of manifest.namespaces) {
    for (const [locale, values] of Object.entries(ns.locales)) {
      const expected = sha256(canonicalSlice(values));
      const got = ns.locale_hashes[locale];
      if (got !== expected) throw new Error(`locale_hash mismatch ${ns.name}/${locale}: ${got} != ${expected}`);
      checked++;
    }
  }
  return manifest;
}

async function testProvider(mod, catalogs, key, params, expect) {
  const { createReactiveI18n, provideReactiveI18n, I18nT, createVueI18nCompat } = mod;
  const i18n = createReactiveI18n('zh-CN', catalogs, 'en-US', { resolveKey: keyMap.resolveMessageKey });
  const got = i18n.t(key, params);
  if (got !== expect) throw new Error(`translation mismatch for ${key}: ${JSON.stringify(got)} != ${JSON.stringify(expect)}`);
  const compat = createVueI18nCompat(i18n);
  if (compat.global.locale.value !== 'zh-CN') throw new Error('compat locale ref mismatch');
  if (!Object.keys(compat.global.getLocaleMessage('zh-CN')).length) throw new Error('empty flat locale message');
  let rendered = '';
  if (params && Object.keys(params).length) {
    const app = createSSRApp({
      setup() {
        provideReactiveI18n(i18n);
        return () => h('div', [h(I18nT, { keypath: key, params })]);
      },
    });
    rendered = await renderToString(app);
    for (const value of Object.values(params)) {
      if (!rendered.includes(String(value))) throw new Error(`I18nT rendered without parameter ${value}: ${rendered}`);
    }
  }
  return rendered;
}

if (mode === 'modules') {
  const serverDir = path.join(repo, 'ai18n-test/server/locales');
  const allKeyed = {};
  for (const f of fs.readdirSync(serverDir)) Object.assign(allKeyed, JSON.parse(fs.readFileSync(path.join(serverDir, f), 'utf8')));
  const manifest = verifyNamespaceHashes(path.join(repo, 'ai18n-test/server/namespaces.json'));
  const first = manifest.namespaces.find((n) => Object.keys(n.locales['en-US'] || {}).length);
  if (!first || !first.locale_hashes['en-US'] || first.locale_hashes['en-US'].length !== 64) throw new Error('namespace manifest hashes missing');
  const firstKey = Object.keys(allKeyed)[0];
  const modFiles = fs.readdirSync(dist).filter((f) => f.endsWith('.js') && f !== 'keyMap.js' && f !== 'runtime.js' && f !== 'admin_shared.js').sort();
  if (modFiles.length < 2) throw new Error('need at least two generated Vue namespace modules');
  const modA = await import(path.join(dist, modFiles[0]));
  const modB = await import(path.join(dist, modFiles[1]));
  if (modA.ReactiveI18nInjectionKey !== modB.ReactiveI18nInjectionKey) throw new Error('reactive injection Symbols are not shared across generated modules');
  if (modA.I18nInjectionKey !== modB.I18nInjectionKey) throw new Error('plain injection Symbols are not shared across generated modules');
  const i18n = modA.createReactiveI18n('en-US', { 'en-US': allKeyed }, 'en-US', { resolveKey: keyMap.resolveMessageKey });
  if (i18n.t(firstKey) !== allKeyed[firstKey]) throw new Error('modules runtime translation failed');
  const tagEntry = Object.entries(first.locales['en-US'])[0];
  const tagI18n = modA.createReactiveI18n('en-US', { 'en-US': first.locales['en-US'] }, 'en-US');
  if (tagI18n.t(tagEntry[0]) !== tagEntry[1]) throw new Error('tag-keyed catalog lookup failed');
  // Cross-module provider/consumer: provider from module A, useReactiveI18n + I18nT from module B.
  const placeholderKey = Object.keys(allKeyed).find((k) => /\{([A-Za-z0-9_]+)\}/.test(allKeyed[k] || ''));
  let rendered = '';
  if (placeholderKey) {
    const paramMatch = /\{([A-Za-z0-9_]+)\}/.exec(allKeyed[placeholderKey]);
    const params = { [paramMatch[1]]: 'cross-module-ok' };
    const Child = defineComponent({
      setup() {
        const { t } = modB.useReactiveI18n();
        return () => h('div', [h(modB.I18nT, { keypath: placeholderKey, params }), h('span', t(placeholderKey, params))]);
      },
    });
    const app = createSSRApp({
      setup() {
        modA.provideReactiveI18n(i18n);
        return () => h(Child);
      },
    });
    rendered = await renderToString(app);
    if (!rendered.includes('cross-module-ok')) throw new Error(`cross-module I18nT/useReactiveI18n failed: ${rendered}`);
  }
  // runtime_import module re-exports the shared runtime and compiles/runs.
  const sharedPath = path.join(dist, 'admin_shared.js');
  if (fs.existsSync(sharedPath)) {
    const sharedSource = fs.readFileSync(path.join(frontend, 'ai18n-test/i18n/admin_shared.ts'), 'utf8');
    if (!/export \* from "\.\/runtime(\.js)?";/.test(sharedSource) || sharedSource.includes('defineComponent(')) {
      throw new Error('runtime_import output did not re-export shared runtime');
    }
    const sharedMod = await import(sharedPath);
    const si = sharedMod.createReactiveI18n('en-US', { 'en-US': tagI18n.catalogs['en-US'] }, 'en-US');
    if (typeof si.t !== 'function') throw new Error('runtime_import module runtime helpers unavailable');
  }
  console.log(`vue runtime smoke (modules): keys=${Object.keys(allKeyed).length} namespaces=${manifest.namespaces.length} cross-module=${rendered ? 'ok' : 'no-placeholder'}`);
} else {
  verifyNamespaceHashes(path.join(repo, 'ai18n-test/backend/namespaces.json'));
  const locDir = path.join(repo, 'ai18n-test/frontend/locales');
  const zhTag = JSON.parse(fs.readFileSync(path.join(locDir, 'zh-CN.json'), 'utf8'));
  const zhKeyed = JSON.parse(fs.readFileSync(path.join(locDir, 'zh-CN.keyed.json'), 'utf8'));
  const enTag = JSON.parse(fs.readFileSync(path.join(locDir, 'en-US.json'), 'utf8'));
  const enKeyed = JSON.parse(fs.readFileSync(path.join(locDir, 'en-US.keyed.json'), 'utf8'));
  const mod = await import(path.join(dist, 'messages.js'));
  const msgKeys = Object.keys(mod.messageKeys);
  const sampleKey = msgKeys.find((k) => /\{[A-Za-z0-9_]+\}/.test(zhKeyed[k] || '')) || msgKeys[0];
  const paramMatch = /\{([A-Za-z0-9_]+)\}/.exec(zhKeyed[sampleKey] || '');
  const params = paramMatch ? { [paramMatch[1]]: '42' } : undefined;
  const expected = (zhKeyed[sampleKey] || '').replace(/\{([A-Za-z0-9_]+)\}/g, (_m, n) => (params && n in params ? params[n] : `{${n}}`));
  const rendered = await testProvider(mod, { 'zh-CN': zhKeyed, 'en-US': enKeyed }, sampleKey, params, expected);
  const tagKey = mod.messageKeys[sampleKey];
  const tagI18n = mod.createReactiveI18n('zh-CN', { 'zh-CN': zhTag, 'en-US': enTag }, 'en-US');
  if (tagI18n.t(tagKey, params) !== expected) throw new Error('legacy tag-keyed lookup failed');
  console.log(`vue runtime smoke (legacy): keys=${msgKeys.length} sample=${sampleKey} rendered=${rendered.slice(0, 40)}`);
}
