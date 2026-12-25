// Shared Node.js runtime for the generated JavaScript messages.
// Loads the manifest and locale JSON once, normalizes Accept-Language values,
// and falls back to the primary locale for unsupported locales or missing tags.
import { readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const catalogDir = join(here, "..", "i18n");
const manifest = JSON.parse(readFileSync(join(catalogDir, "manifest.json"), "utf8"));

export const SOURCE_LOCALE = manifest.source_locale;
export const CATALOGS = Object.fromEntries(
  readdirSync(join(catalogDir, "locales"))
    .filter((name) => name.endsWith(".json"))
    .map((name) => [name.slice(0, -5), JSON.parse(readFileSync(join(catalogDir, "locales", name), "utf8"))]),
);

export function normalizeLocale(requested) {
  if (!requested) return SOURCE_LOCALE;
  const raw = String(requested).split(",")[0].split(";")[0].trim().replace(/_/g, "-");
  if (raw in CATALOGS) return raw;
  const lower = raw.toLowerCase();
  for (const name of Object.keys(CATALOGS)) {
    if (name.toLowerCase() === lower) return name;
  }
  const base = lower.split("-")[0];
  if (base) {
    for (const name of Object.keys(CATALOGS)) {
      if (name.toLowerCase().split("-")[0] === base) return name;
    }
  }
  return SOURCE_LOCALE;
}

export function translate(locale, tag) {
  const active = normalizeLocale(locale);
  return CATALOGS[active]?.[tag] || CATALOGS[SOURCE_LOCALE]?.[tag] || tag;
}
