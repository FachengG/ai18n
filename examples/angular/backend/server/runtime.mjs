// Shared Node.js runtime for the generated JavaScript messages.
// Locale files are UTF-8 JSON with optional // and /* */ comments (JSONC lite)
// so reviewers can document translation decisions; comments are stripped
// before parsing. Accept-Language values are normalized with primary-locale
// fallback.
import { readFileSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

import { messageKeys } from "./messages.mjs";

const here = dirname(fileURLToPath(import.meta.url));
const catalogDir = join(here, "..", "i18n");

export function stripJsonComments(text) {
  let out = "";
  let i = 0;
  let inString = false;
  let escaped = false;
  while (i < text.length) {
    const ch = text[i];
    if (inString) {
      out += ch;
      if (escaped) escaped = false;
      else if (ch === "\\") escaped = true;
      else if (ch === '"') inString = false;
      i += 1;
      continue;
    }
    if (ch === '"') {
      inString = true;
      out += ch;
      i += 1;
      continue;
    }
    if (ch === "/" && text[i + 1] === "/") {
      i += 2;
      while (i < text.length && text[i] !== "\n" && text[i] !== "\r") i += 1;
      continue;
    }
    if (ch === "/" && text[i + 1] === "*") {
      i += 2;
      while (i + 1 < text.length && !(text[i] === "*" && text[i + 1] === "/")) {
        if (text[i] === "\n" || text[i] === "\r") out += text[i];
        i += 1;
      }
      i += 2;
      continue;
    }
    out += ch;
    i += 1;
  }
  return out;
}

function readJsonc(path) {
  return JSON.parse(stripJsonComments(readFileSync(path, "utf8")));
}

export const MANIFEST = readJsonc(join(catalogDir, "manifest.json"));
export const SOURCE_LOCALE = MANIFEST.source_locale;
export const KEY_TAGS = { ...messageKeys };
export const MESSAGE_TAGS = new Set(Object.values(KEY_TAGS));
const localesDir = join(catalogDir, "generated", "locales");
export const CATALOGS = Object.fromEntries(
  readdirSync(localesDir)
    .filter((name) => name.endsWith(".json"))
    .map((name) => [name.slice(0, -5), readJsonc(join(localesDir, name))]),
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

export function formatMessage(text, params = {}) {
  let result = text;
  for (const [key, value] of Object.entries(params ?? {})) {
    result = result.replaceAll(`{${key}}`, String(value));
  }
  return result;
}

export function translate(locale, tag, params) {
  const active = normalizeLocale(locale);
  const text = CATALOGS[active]?.[tag] || CATALOGS[SOURCE_LOCALE]?.[tag] || tag;
  return formatMessage(text, params);
}

export function translateMessage(locale, tag, params) {
  return translate(locale, tag, params);
}

export function translateKey(locale, key, params) {
  return translate(locale, KEY_TAGS[key] ?? key, params);
}
