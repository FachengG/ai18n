import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';

const repo = process.argv[2];
if (!repo) {
  console.error('usage: prep_legacy_catalog.mjs <project-dir>');
  process.exit(2);
}

function readStructuredSeedConstant(projectDir) {
  const file = path.join(projectDir, 'internal/handyidcfg/handyidcfg.go');
  if (!fs.existsSync(file)) return '';
  const source = fs.readFileSync(file, 'utf8');
  // Match the raw backtick string assigned to I18NStructuredSeed in single or
  // grouped const declarations without hardcoding any project or seed value.
  const match = /\bI18NStructuredSeed\s*(?:string\s*)?=\s*`([^`]+)`/.exec(source);
  return match ? match[1].trim() : '';
}

function yamlScalar(value) {
  if (/^[A-Za-z0-9][A-Za-z0-9._-]*$/.test(value) &&
      !/^(?:true|false|null|yes|no|on|off|~)$/i.test(value) &&
      !/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/.test(value)) {
    return value;
  }
  return JSON.stringify(value);
}

const manifestSource = path.join(repo, 'internal/i18n/manifest.json');
const manifestDoc = JSON.parse(fs.readFileSync(manifestSource, 'utf8'));
const manifestSeed = String(manifestDoc.seed || '').trim();
let seed = manifestSeed;
let seedSource = seed ? 'manifest' : '';
if (!seed) {
  seed = readStructuredSeedConstant(repo);
  if (seed) seedSource = 'internal/handyidcfg/handyidcfg.go';
}
if (!seed) {
  seed = String(process.env.AI18N_LEGACY_SEED || '').trim();
  if (seed) seedSource = 'AI18N_LEGACY_SEED';
}
if (!seed) {
  console.error(
    'legacy manifest has no seed: add "seed" to ' + manifestSource +
    ', define I18NStructuredSeed as a backtick string in internal/handyidcfg/handyidcfg.go' +
    ', or set AI18N_LEGACY_SEED to the original seed'
  );
  process.exit(2);
}

const outDir = path.join(repo, 'ai18n-test');
fs.rmSync(outDir, {recursive: true, force: true});
fs.mkdirSync(path.join(outDir, 'backend/i18n/locales'), {recursive: true});
fs.mkdirSync(path.join(outDir, 'legacy-original/locales'), {recursive: true});

function loadCatalog(file) {
  let code = fs.readFileSync(file, 'utf8').replace(/^export default\s+/m, 'globalThis.__catalog = ');
  const sandbox = {};
  vm.runInNewContext(code, sandbox);
  return sandbox.__catalog;
}
function flatten(obj, prefix, out) {
  for (const [k, v] of Object.entries(obj)) {
    const key = prefix ? `${prefix}.${k}` : k;
    if (typeof v === 'string') out[key] = v;
    else if (v && typeof v === 'object' && !Array.isArray(v)) flatten(v, key, out);
    else throw new Error(`unexpected value at ${key}: ${typeof v}`);
  }
  return out;
}
const en = flatten(loadCatalog(path.join(repo, 'frontend/src/i18n/en-US.ts')), '', {});
const zh = flatten(loadCatalog(path.join(repo, 'frontend/src/i18n/zh-CN.ts')), '', {});
const enKeys = Object.keys(en).sort();
const zhKeys = Object.keys(zh).sort();
if (enKeys.length !== zhKeys.length || enKeys.some((k, i) => k !== zhKeys[i])) {
  throw new Error(`frontend catalogs differ: en=${enKeys.length} zh=${zhKeys.length}`);
}
const legacy = {};
for (const key of enKeys) legacy[key] = { source: en[key], translations: { 'zh-CN': zh[key] } };
fs.writeFileSync(path.join(outDir, 'legacy-frontend.json'), JSON.stringify(legacy));
// Copy the legacy backend manifest/locales into the test tree (repo files are untouched).
fs.copyFileSync(manifestSource, path.join(outDir, 'backend/i18n/manifest.json'));
for (const loc of ['en-US', 'zh-CN']) {
  fs.copyFileSync(path.join(repo, 'internal/i18n/locales', `${loc}.json`), path.join(outDir, 'legacy-original/locales', `${loc}.json`));
  fs.copyFileSync(path.join(repo, 'internal/i18n/locales', `${loc}.json`), path.join(outDir, 'backend/i18n/locales', `${loc}.json`));
}
fs.copyFileSync(path.join(repo, 'internal/i18n/messages_gen.go'), path.join(outDir, 'legacy-original/messages_gen.go'));
const configSeedLine = manifestSeed ? `seed: ${yamlScalar(manifestSeed)}\n` : '';
const cfg = `schema_version: 1
source_locale: en-US
${configSeedLine}manifest: ai18n-test/backend/i18n/manifest.json
locales: ai18n-test/backend/i18n/locales
go_output: ai18n-test/backend/i18n/messages_gen.go
go_output_scope: backend
locations_db: none
locale_format: json
placeholder_order: any
ignore:
  - ai18n-test/**
scan_dirs:
  - frontend/src
scan_ignore:
  - ai18n-test/**
frontend_source_dirs:
  - frontend/src
go_source_dirs:
  - ai18n-test/empty-go
generate:
  - language: vue
    output: frontend/ai18n-test/i18n/messages.ts
    message_scope: frontend
  - language: key_map
    output: frontend/ai18n-test/i18n/keyMap.ts
  - language: locale_json
    output: ai18n-test/frontend/locales/en-US.json
    locale: en-US
    message_scope: frontend
  - language: locale_json
    output: ai18n-test/frontend/locales/zh-CN.json
    locale: zh-CN
    message_scope: frontend
  - language: locale_json_keyed
    output: ai18n-test/frontend/locales/en-US.keyed.json
    locale: en-US
    message_scope: frontend
  - language: locale_json_keyed
    output: ai18n-test/frontend/locales/zh-CN.keyed.json
    locale: zh-CN
    message_scope: frontend
  - language: go_runtime
    output: ai18n-test/backend/i18n/runtime_gen.go
    package: i18n
    message_scope: backend
  - language: namespace_manifest
    output: ai18n-test/backend/namespaces.json
`;
fs.writeFileSync(path.join(repo, '.ai18n-test.yaml'), cfg);
fs.writeFileSync(path.join(outDir, 'seed.txt'), seed);
console.log(`frontend keys=${enKeys.length}; backend copied; seed source=${seedSource}`);
