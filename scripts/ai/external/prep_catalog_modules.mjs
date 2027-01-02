import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';

const repo = process.argv[2];
const outDir = path.join(repo, 'ai18n-test');
fs.rmSync(outDir, {recursive: true, force: true});
fs.mkdirSync(outDir, {recursive: true});
const catDir = path.join(repo, 'frontend/src/i18nCatalog');
const files = fs.readdirSync(catDir).filter((f) => f.endsWith('.ts')).sort();
const items = [];
for (const file of files) {
  const ns = file.replace(/\.ts$/, '');
  let code = fs.readFileSync(path.join(catDir, file), 'utf8');
  code = code.replace(/^export\s+/gm, '');
  const sandbox = {Object};
  vm.runInNewContext(code + '\n;globalThis.__english = typeof english !== "undefined" ? english : null;', sandbox);
  const english = sandbox.__english;
  if (!english || typeof english !== 'object') throw new Error('no english export in ' + file);
  for (const [key, source] of Object.entries(english)) {
    if (typeof source !== 'string') throw new Error(`non-string ${file} ${key}`);
    items.push({source, key, namespace: ns, scope: 'frontend'});
  }
}
// Include the two existing backend messages in scope=backend to exercise scope filtering.
const backendManifest = JSON.parse(fs.readFileSync(path.join(repo, 'internal/i18n/manifest.json'), 'utf8'));
const tagPrefix = String(backendManifest.tag_prefix || '');
for (const msg of backendManifest.messages) {
  const rawTag = String(msg.tag || '');
  const bareTag = tagPrefix && rawTag.startsWith(tagPrefix) ? rawTag.slice(tagPrefix.length) : rawTag;
  items.push({source: msg.source, key: 'backend.' + bareTag.replace(/[^A-Za-z0-9]/g, '_'), namespace: 'backend', scope: 'backend'});
}
fs.writeFileSync(path.join(outDir, 'batch.ndjson'), items.map((x) => JSON.stringify(x)).join('\n') + '\n');
const namespaces = files.map((f) => f.replace(/\.ts$/, ''));
const lines = [
  'schema_version: 1',
  'source_locale: en-US',
  'manifest: ai18n-test/catalog/manifest.json',
  'locales: ai18n-test/catalog/locales',
  'go_output: ai18n-test/backend/i18n/messages_gen.go',
  'go_output_scope: backend',
  'locations_db: none',
  'locale_format: i18n',
  'locale_layout: bundle',
  'ignore:',
  '  - ai18n-test/**',
  'scan_dirs:',
  '  - frontend/src',
  'scan_ignore:',
  '  - ai18n-test/**',
  'frontend_source_dirs:',
  '  - frontend/src',
  'go_source_dirs:',
  '  - ai18n-test/empty-go',
  'generate:',
  '  - language: namespace_manifest',
  '    output: ai18n-test/server/namespaces.json',
  '  - language: key_map',
  '    output: frontend/ai18n-test/i18n/keyMap.ts',
  '  - language: go_runtime',
  '    output: ai18n-test/backend/i18n/runtime_gen.go',
  '    package: i18n',
  '    message_scope: backend',
  '  - language: vue_runtime',
  '    output: frontend/ai18n-test/i18n/runtime.ts',
  '  - language: vue',
  '    output: frontend/ai18n-test/i18n/admin_shared.ts',
  '    message_namespace: admin',
  '    message_scope: frontend',
  '    runtime_import: ./runtime.js',
];
for (const ns of namespaces) {
  lines.push('  - language: vue');
  lines.push(`    output: frontend/ai18n-test/i18n/${ns}.ts`);
  lines.push(`    message_namespace: ${ns}`);
  lines.push('    message_scope: frontend');
  lines.push('  - language: locale_json_keyed');
  lines.push(`    output: ai18n-test/server/locales/${ns}.en-US.json`);
  lines.push('    locale: en-US');
  lines.push(`    message_namespace: ${ns}`);
  lines.push('    message_scope: frontend');
}
fs.writeFileSync(path.join(repo, '.ai18n-test.yaml'), lines.join('\n') + '\n');
console.log(`prepared ${items.length} items across ${namespaces.length} namespaces`);
