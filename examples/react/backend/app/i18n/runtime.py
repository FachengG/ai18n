"""Shared Python runtime for the ai18n catalog (Flask/FastAPI/Django examples)."""
import json
from pathlib import Path

SOURCE_LOCALE = "en-US"
LOCALES_DIR = Path(__file__).resolve().parents[2] / "i18n" / "locales"


def _load():
    catalogs = {}
    for path in LOCALES_DIR.glob("*.json"):
        catalogs[path.stem] = json.loads(path.read_text(encoding="utf-8"))
    return catalogs


CATALOGS = _load()


def normalize(locale):
    """Map an Accept-Language/account locale to a catalog locale, falling back to the primary locale."""
    if not locale:
        return SOURCE_LOCALE
    raw = locale.split(",", 1)[0].split(";", 1)[0].strip().replace("_", "-")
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


def translate(locale, tag):
    """Resolve a generated tag against locale, falling back to the primary locale, then the tag."""
    active = normalize(locale)
    return CATALOGS.get(active, {}).get(tag) or CATALOGS[SOURCE_LOCALE].get(tag, tag)
