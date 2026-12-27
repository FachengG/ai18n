"""Shared Python runtime for the ai18n catalog.

Locale files are UTF-8 JSON with optional // and /* */ comments (JSONC lite)
so reviewers can document translation decisions without changing JSON
semantics. The runtime strips comments, normalizes Accept-Language values, and
resolves generated tags or semantic keys with primary-locale fallback.
"""
import json
from pathlib import Path

from .messages import MESSAGE_KEYS

ROOT = Path(__file__).resolve().parents[2]
CATALOG_DIR = ROOT / "i18n"
LOCALES_DIR = CATALOG_DIR / "generated" / "locales"


def _strip_comments(text):
    out = []
    i = 0
    in_string = False
    escaped = False
    while i < len(text):
        ch = text[i]
        if in_string:
            out.append(ch)
            if escaped:
                escaped = False
            elif ch == "\\":
                escaped = True
            elif ch == '"':
                in_string = False
            i += 1
            continue
        if ch == '"':
            in_string = True
            out.append(ch)
            i += 1
            continue
        if ch == "/" and i + 1 < len(text) and text[i + 1] == "/":
            i += 2
            while i < len(text) and text[i] not in "\r\n":
                i += 1
            continue
        if ch == "/" and i + 1 < len(text) and text[i + 1] == "*":
            i += 2
            while i + 1 < len(text) and not (text[i] == "*" and text[i + 1] == "/"):
                if text[i] in "\r\n":
                    out.append(text[i])
                i += 1
            i += 2
            continue
        out.append(ch)
        i += 1
    return "".join(out)


def _load_json(path):
    return json.loads(_strip_comments(path.read_text(encoding="utf-8")))


def _load_manifest():
    return _load_json(CATALOG_DIR / "manifest.json")


MANIFEST = _load_manifest()
SOURCE_LOCALE = MANIFEST["source_locale"]
KEY_TAGS = dict(MESSAGE_KEYS)
MESSAGE_TAGS = frozenset(KEY_TAGS.values())
CATALOGS = {
    path.stem: _load_json(path)
    for path in sorted(LOCALES_DIR.glob("*.json"))
}


def normalize(locale):
    """Map an Accept-Language/account locale to a catalog locale, falling back to the primary locale."""
    if not locale:
        return SOURCE_LOCALE
    raw = str(locale).split(",", 1)[0].split(";", 1)[0].strip().replace("_", "-")
    if raw in CATALOGS:
        return raw
    for name in CATALOGS:
        if name.lower() == raw.lower():
            return name
    base = raw.split("-", 1)[0].lower()
    for name in CATALOGS:
        if name.lower().split("-", 1)[0] == base:
            return name
    return SOURCE_LOCALE


def format_message(text, params=None):
    """Replace {name} placeholders; unknown placeholders are left intact."""
    for key, value in (params or {}).items():
        text = text.replace("{" + key + "}", str(value))
    return text


def translate(locale, tag, params=None):
    """Resolve a generated tag against locale, falling back to the primary locale, then the tag."""
    active = normalize(locale)
    text = (
        CATALOGS.get(active, {}).get(tag)
        or CATALOGS[SOURCE_LOCALE].get(tag)
        or tag
    )
    return format_message(text, params)


def translate_key(locale, key, params=None):
    """Resolve a semantic message key (from manifest) to a localized string."""
    tag = KEY_TAGS.get(key, key)
    return translate(locale, tag, params)
