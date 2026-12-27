"""Flask API for the Mini Vending example.

Run with: python3 run.py (after installing requirements.txt).
All responses carry Content-Language; errors are localized JSON objects.
"""
from flask import Flask, jsonify, request
from werkzeug.exceptions import HTTPException

from .i18n.messages import EN_55t4_error_badrequest, EN_hrFP_error_servererror
from .i18n.runtime import normalize, translate
from .vending import AppError, VendingStore


def _request_locale():
    return normalize(request.args.get("locale") or request.headers.get("Accept-Language") or "")


def _bearer():
    header = request.headers.get("Authorization", "")
    if header.startswith("Bearer "):
        return header[7:].strip()
    return ""


def _payload():
    data = request.get_json(silent=True)
    if not isinstance(data, dict):
        raise AppError(400, EN_55t4_error_badrequest)
    return data


def create_app(store=None):
    app = Flask(__name__)
    store = store or VendingStore()
    app.config["VENDING_STORE"] = store

    def respond(payload, locale, status=200):
        response = jsonify(payload)
        response.status_code = status
        response.headers["Content-Language"] = normalize(locale)
        return response

    @app.errorhandler(AppError)
    def handle_app_error(exc):
        locale = _request_locale()
        return respond(
            {"error": translate(locale, exc.key, exc.params)}, locale, exc.status
        )

    @app.errorhandler(HTTPException)
    def handle_http_error(_exc):
        locale = _request_locale()
        status = 404 if _exc.code == 404 else 400
        return respond({"error": translate(locale, EN_55t4_error_badrequest)}, locale, status)

    @app.errorhandler(Exception)
    def handle_unexpected(_exc):
        locale = _request_locale()
        return respond({"error": translate(locale, EN_hrFP_error_servererror)}, locale, 500)

    @app.get("/api/health")
    def health():
        locale = _request_locale()
        return respond(store.health(locale), locale)

    @app.get("/api/i18n")
    def i18n_catalogs():
        locale = _request_locale()
        return respond(store.i18n_payload(), locale)

    @app.post("/api/login")
    def login():
        locale = _request_locale()
        return respond(store.login(_payload(), locale), locale)

    @app.post("/api/logout")
    def logout():
        locale = _request_locale()
        return respond(store.logout(_bearer(), locale), locale)

    @app.get("/api/machine")
    def machine():
        locale = _request_locale()
        return respond(store.machine(_bearer(), locale), locale)

    @app.post("/api/coins")
    def coins():
        locale = _request_locale()
        return respond(store.insert_coin(_bearer(), _payload(), locale), locale)

    @app.post("/api/purchase")
    def purchase():
        locale = _request_locale()
        return respond(store.purchase(_bearer(), _payload(), locale), locale)

    @app.post("/api/refund")
    def refund():
        locale = _request_locale()
        return respond(store.refund(_bearer(), locale), locale)

    @app.post("/api/restock")
    def restock():
        locale = _request_locale()
        return respond(store.restock(_bearer(), locale), locale)

    return app
