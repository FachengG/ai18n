"""In-memory vending-machine domain logic for the React + Python example.

No database: users, sessions, product stock, balances and activity logs live
only in this process and reset on restart. Every user-visible message is
resolved through the generated ai18n catalog via app.i18n.runtime.
"""
import secrets
import time

from .i18n.messages import (
    EN_3R3j_product_candy,
    EN_3FjP_product_coffee,
    EN_3re4_health_ok,
    EN_55Jj_product_cola,
    EN_75ej_log_coininserted,
    EN_7ra4_product_water,
    EN_aD3P_log_restocked,
    EN_ayRP_error_insufficientbalance,
    EN_D5DP_error_outofstock,
    EN_Dej4_login_usernamerequired,
    EN_DH3P_log_productnotfound,
    EN_Frfj_action_coinsinserted,
    EN_f7tj_action_loggedout,
    EN_fj5j_error_unsupportedcoin,
    EN_HRJj_log_signedout,
    EN_hyRP_login_invalid,
    EN_JFa4_log_insufficientbalance,
    EN_Je7P_log_unsupportedcoin,
    EN_jD7P_product_chips,
    EN_jjnj_login_success,
    EN_jr74_log_dispensed,
    EN_nFy4_action_dispensed,
    EN_neaP_action_refunded,
    EN_Pe3j_error_nocredit,
    EN_PH7P_action_restocked,
    EN_r3yj_log_signedin,
    EN_RFfP_log_refunded,
    EN_3rPj_log_outofstock,
    EN_y5TP_login_passwordrequired,
    EN_yF4j_error_notsignedin,
    EN_yeF4_error_productnotfound,
)
from .i18n.runtime import MESSAGE_TAGS, normalize, translate

DEMO_USERNAME = "demo"
DEMO_PASSWORD = "vending123"
COIN_VALUES = (25, 50, 100, 500)
MAX_LOGS = 50

PRODUCT_DEFS = (
    {"id": "a1", "code": "A1", "name_key": EN_55Jj_product_cola, "price_cents": 150, "stock": 3},
    {"id": "a2", "code": "A2", "name_key": EN_7ra4_product_water, "price_cents": 100, "stock": 5},
    {"id": "a3", "code": "A3", "name_key": EN_3FjP_product_coffee, "price_cents": 200, "stock": 2},
    {"id": "a4", "code": "A4", "name_key": EN_jD7P_product_chips, "price_cents": 125, "stock": 1},
    {"id": "b1", "code": "B1", "name_key": EN_3R3j_product_candy, "price_cents": 75, "stock": 0},
)


class AppError(Exception):
    """Localized API error carrying an HTTP status and generated catalog tag/params."""

    def __init__(self, status, key, params=None):
        super().__init__(key)
        self.status = status
        self.key = key
        self.params = params or {}


def format_money(cents):
    return f"${int(cents) / 100:.2f}"


class VendingStore:
    def __init__(self):
        self.users = {DEMO_USERNAME: DEMO_PASSWORD}
        self.sessions = {}
        self.products = [dict(item) for item in PRODUCT_DEFS]

    def _product(self, product_id):
        for product in self.products:
            if product["id"] == product_id:
                return product
        return None

    def _product_name(self, locale, product):
        return translate(locale, product["name_key"])

    def _log(self, session, level, key, params=None):
        session["logs"].append(
            {
                "level": level,
                "key": key,
                "params": params or {},
                "time": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            }
        )
        if len(session["logs"]) > MAX_LOGS:
            session["logs"] = session["logs"][-MAX_LOGS:]

    def _render_params(self, locale, params):
        rendered = {}
        for name, value in params.items():
            if isinstance(value, str) and value in MESSAGE_TAGS:
                rendered[name] = translate(locale, value)
            else:
                rendered[name] = value
        return rendered

    def _render_log(self, locale, entry):
        return {
            "level": entry["level"],
            "message": translate(locale, entry["key"], self._render_params(locale, entry["params"])),
            "time": entry["time"],
        }

    def _state(self, session, locale):
        products = [
            {
                "id": product["id"],
                "code": product["code"],
                "name": self._product_name(locale, product),
                "price_cents": product["price_cents"],
                "stock": product["stock"],
            }
            for product in self.products
        ]
        logs = [self._render_log(locale, entry) for entry in reversed(session["logs"])]
        return {
            "locale": normalize(locale),
            "balance_cents": session["balance_cents"],
            "coin_count": session["coin_count"],
            "products": products,
            "logs": logs,
        }

    def i18n_payload(self):
        return {"source_locale": self._source_locale(), "locales": self._catalogs()}

    @staticmethod
    def _source_locale():
        from .i18n import runtime

        return runtime.SOURCE_LOCALE

    @staticmethod
    def _catalogs():
        from .i18n import runtime

        return runtime.CATALOGS

    def health(self, locale):
        return {"status": "ok", "message": translate(locale, EN_3re4_health_ok)}

    def login(self, payload, locale):
        username = payload.get("username")
        password = payload.get("password")
        if not isinstance(username, str) or not username.strip():
            raise AppError(400, EN_Dej4_login_usernamerequired)
        if not isinstance(password, str) or not password.strip():
            raise AppError(400, EN_y5TP_login_passwordrequired)
        username = username.strip()
        if self.users.get(username) != password:
            raise AppError(401, EN_hyRP_login_invalid)
        token = secrets.token_hex(16)
        session = {
            "username": username,
            "balance_cents": 0,
            "coin_count": 0,
            "logs": [],
        }
        self.sessions[token] = session
        self._log(session, "info", EN_r3yj_log_signedin, {"name": username})
        return {
            "token": token,
            "user": {"username": username},
            "message": translate(locale, EN_jjnj_login_success, {"name": username}),
        }

    def _session(self, token):
        session = self.sessions.get(token or "")
        if session is None:
            raise AppError(401, EN_yF4j_error_notsignedin)
        return session

    def logout(self, token, locale):
        session = self._session(token)
        self._log(session, "info", EN_HRJj_log_signedout)
        del self.sessions[token]
        return {"message": translate(locale, EN_f7tj_action_loggedout)}

    def machine(self, token, locale):
        return self._state(self._session(token), locale)

    def _action(self, session, locale, message_key, params=None):
        state = self._state(session, locale)
        state["message"] = translate(locale, message_key, params)
        return state

    def insert_coin(self, token, payload, locale):
        session = self._session(token)
        amount = payload.get("amount_cents")
        if isinstance(amount, bool) or not isinstance(amount, int) or amount not in COIN_VALUES:
            display = format_money(amount) if isinstance(amount, int) and not isinstance(amount, bool) else str(amount)
            self._log(session, "warn", EN_Je7P_log_unsupportedcoin, {"amount": display})
            raise AppError(400, EN_fj5j_error_unsupportedcoin)
        session["balance_cents"] += amount
        session["coin_count"] += 1
        display = format_money(amount)
        self._log(session, "info", EN_75ej_log_coininserted, {"amount": display})
        return self._action(session, locale, EN_Frfj_action_coinsinserted, {"amount": display})

    def purchase(self, token, payload, locale):
        session = self._session(token)
        product_id = payload.get("product_id")
        product = self._product(product_id) if isinstance(product_id, str) else None
        if product is None:
            key = product_id if isinstance(product_id, str) else str(product_id)
            self._log(session, "warn", EN_DH3P_log_productnotfound, {"product": key})
            raise AppError(404, EN_yeF4_error_productnotfound)
        name = self._product_name(locale, product)
        if product["stock"] <= 0:
            self._log(session, "warn", EN_3rPj_log_outofstock, {"product": product["name_key"]})
            raise AppError(409, EN_D5DP_error_outofstock, {"product": name})
        price = product["price_cents"]
        if session["balance_cents"] < price:
            self._log(session, "warn", EN_JFa4_log_insufficientbalance, {"product": product["name_key"]})
            raise AppError(400, EN_ayRP_error_insufficientbalance)
        session["balance_cents"] -= price
        product["stock"] -= 1
        amount = format_money(price)
        self._log(session, "info", EN_jr74_log_dispensed, {"product": product["name_key"], "amount": amount})
        if product["stock"] == 0:
            self._log(session, "warn", EN_3rPj_log_outofstock, {"product": product["name_key"]})
        return self._action(session, locale, EN_nFy4_action_dispensed, {"product": name})

    def refund(self, token, locale):
        session = self._session(token)
        if session["balance_cents"] <= 0:
            raise AppError(400, EN_Pe3j_error_nocredit)
        amount = format_money(session["balance_cents"])
        session["balance_cents"] = 0
        session["coin_count"] = 0
        self._log(session, "info", EN_RFfP_log_refunded, {"amount": amount})
        return self._action(session, locale, EN_neaP_action_refunded, {"amount": amount})

    def restock(self, token, locale):
        session = self._session(token)
        for product in self.products:
            product["stock"] += 3
        self._log(session, "info", EN_aD3P_log_restocked)
        return self._action(session, locale, EN_PH7P_action_restocked)
