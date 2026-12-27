"""Tests for the Python runtime, in-memory store, and Flask API."""
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from app.i18n.messages import (  # noqa: E402
    EN_5yjP_landing_tip,
    EN_D5DP_error_outofstock,
    EN_Dej4_login_usernamerequired,
    EN_DrFj_landing_title,
    EN_H57P_landing_percentnote,
    EN_jjnj_login_success,
    EN_ayRP_error_insufficientbalance,
    EN_f4jP_machine_balance,
    EN_fj5j_error_unsupportedcoin,
    EN_hyRP_login_invalid,
    EN_Pe3j_error_nocredit,
    EN_y5TP_login_passwordrequired,
    EN_yF4j_error_notsignedin,
    EN_yeF4_error_productnotfound,
    MESSAGE_KEYS,
)
from app.i18n.runtime import CATALOGS, SOURCE_LOCALE, normalize, translate, translate_key  # noqa: E402
from app.vending import AppError, VendingStore  # noqa: E402

try:
    from app.server import create_app
except ModuleNotFoundError:  # Flask installed only during isolated app tests
    create_app = None


class RuntimeTest(unittest.TestCase):
    def test_four_locales_and_fallback(self):
        self.assertEqual(SOURCE_LOCALE, "en-US")
        self.assertEqual(set(CATALOGS), {"en-US", "zh-CN", "es-ES", "ja-JP"})
        self.assertEqual(translate("zh-CN", EN_DrFj_landing_title), "迷你自动贩卖机")
        self.assertEqual(translate("es-ES", EN_DrFj_landing_title), "Mini expendedora")
        self.assertEqual(translate("ja-JP", EN_DrFj_landing_title), "ミニ自販機")
        self.assertEqual(translate("es-ES", EN_jjnj_login_success, {"name": "Ada"}), "¡Bienvenido, Ada!")
        self.assertEqual(translate("fr-FR", EN_DrFj_landing_title), "Mini Vending")
        self.assertEqual(normalize("zh-CN,zh;q=0.9"), "zh-CN")
        self.assertEqual(normalize("ja_JP"), "ja-JP")
        self.assertEqual(translate("en-US", EN_f4jP_machine_balance, {"balance": "$1.00", "coin_count": 1}),
                         "Balance: $1.00 | Coins inserted: 1")
        self.assertEqual(translate("en-US", EN_H57P_landing_percentnote), "100% in-memory, 0% database.")
        self.assertIn("“", translate("zh-CN", EN_5yjP_landing_tip))
        semantic_key = next(key for key, tag in MESSAGE_KEYS.items() if tag == EN_DrFj_landing_title)
        self.assertEqual(translate_key("zh-CN", semantic_key), "迷你自动贩卖机")

    def test_all_locales_share_tags(self):
        base = set(CATALOGS["en-US"])
        for locale, values in CATALOGS.items():
            self.assertEqual(set(values), base, locale)


class StoreTest(unittest.TestCase):
    def setUp(self):
        self.store = VendingStore()

    def assert_app_error(self, status, key, fn):
        with self.assertRaises(AppError) as ctx:
            fn()
        self.assertEqual(ctx.exception.status, status)
        self.assertEqual(ctx.exception.key, key)

    def test_login_validation_errors(self):
        self.assert_app_error(400, EN_Dej4_login_usernamerequired, lambda: self.store.login({"username": " ", "password": "x"}, "en-US"))
        self.assert_app_error(400, EN_y5TP_login_passwordrequired, lambda: self.store.login({"username": "demo", "password": " "}, "en-US"))
        self.assert_app_error(401, EN_hyRP_login_invalid, lambda: self.store.login({"username": "demo", "password": "wrong"}, "en-US"))

    def test_full_flow_and_log_localization(self):
        result = self.store.login({"username": "demo", "password": "vending123"}, "zh-CN")
        token = result["token"]
        self.assertEqual(result["message"], "欢迎，demo！")
        state = self.store.machine(token, "zh-CN")
        self.assertEqual(state["products"][0]["name"], "可乐")
        self.assertEqual(state["logs"][0]["message"], "已登录为 demo。")
        self.assertEqual(state["logs"][0]["level"], "info")
        state_en = self.store.machine(token, "en-US")
        self.assertEqual(state_en["products"][0]["name"], "Cola")
        self.assertEqual(state_en["logs"][0]["message"], "Signed in as demo.")

        self.assert_app_error(400, EN_fj5j_error_unsupportedcoin, lambda: self.store.insert_coin(token, {"amount_cents": 10}, "en-US"))
        self.assertEqual(self.store.machine(token, "en-US")["logs"][0]["message"], "Rejected coin amount: $0.10.")
        state = self.store.insert_coin(token, {"amount_cents": 100}, "en-US")
        self.assertEqual(state["balance_cents"], 100)
        self.assertEqual(state["coin_count"], 1)
        self.assertEqual(state["message"], "Inserted $1.00.")

        self.assert_app_error(409, EN_D5DP_error_outofstock, lambda: self.store.purchase(token, {"product_id": "b1"}, "zh-CN"))
        self.assert_app_error(404, EN_yeF4_error_productnotfound, lambda: self.store.purchase(token, {"product_id": "zz"}, "en-US"))
        self.assert_app_error(400, EN_ayRP_error_insufficientbalance, lambda: self.store.purchase(token, {"product_id": "a1"}, "en-US"))
        self.assertEqual(self.store.machine(token, "en-US")["logs"][0]["message"],
                         "Purchase failed for Cola: insufficient balance.")

        state = self.store.insert_coin(token, {"amount_cents": 100}, "en-US")
        self.assertEqual(state["balance_cents"], 200)
        state = self.store.purchase(token, {"product_id": "a1"}, "en-US")
        self.assertEqual(state["balance_cents"], 50)
        self.assertEqual(state["message"], "Dispensed Cola.")
        self.assertEqual(state["logs"][0]["message"], "Dispensed Cola for $1.50.")
        state = self.store.restock(token, "en-US")
        self.assertEqual(state["message"], "Machine restocked.")
        self.assertEqual(state["products"][0]["stock"], 5)
        state = self.store.refund(token, "en-US")
        self.assertEqual(state["message"], "Returned $0.50.")
        self.assertEqual(state["balance_cents"], 0)
        self.assert_app_error(400, EN_Pe3j_error_nocredit, lambda: self.store.refund(token, "en-US"))
        self.assertEqual(self.store.logout(token, "en-US")["message"], "Signed out.")
        self.assert_app_error(401, EN_yF4j_error_notsignedin, lambda: self.store.machine(token, "en-US"))

    def test_insufficient_balance_log_and_stock_out_warning(self):
        token = self.store.login({"username": "demo", "password": "vending123"}, "en-US")["token"]
        self.store.insert_coin(token, {"amount_cents": 500}, "en-US")
        state = self.store.purchase(token, {"product_id": "a4"}, "es-ES")
        self.assertEqual(state["message"], "Se dispensó Patatas fritas.")
        self.assertEqual(state["logs"][0]["level"], "warn")
        self.assertEqual(state["logs"][0]["message"], "Agotado: Patatas fritas.")

    def test_unauthenticated_requests(self):
        self.assert_app_error(401, EN_yF4j_error_notsignedin, lambda: self.store.machine("bad", "en-US"))


@unittest.skipUnless(create_app is not None, "Flask not installed (run in isolated venv)")
class FlaskApiTest(unittest.TestCase):
    def setUp(self):
        self.client = create_app().test_client()

    def post(self, path, payload, locale="en-US", token=None):
        headers = {"Accept-Language": locale}
        if token:
            headers["Authorization"] = f"Bearer {token}"
        return self.client.post(path, json=payload, headers=headers)

    def test_http_flow_and_localized_errors(self):
        response = self.client.get("/api/health", headers={"Accept-Language": "zh-CN"})
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.headers["Content-Language"], "zh-CN")
        self.assertEqual(response.get_json()["message"], "服务运行中。")

        response = self.post("/api/login", {"username": "", "password": ""}, "ja-JP")
        self.assertEqual(response.status_code, 400)
        self.assertEqual(response.get_json(), {"error": "ユーザー名は必須です。"})

        response = self.post("/api/login", {"username": "demo", "password": "vending123"}, "es-ES")
        self.assertEqual(response.status_code, 200)
        payload = response.get_json()
        self.assertEqual(payload["message"], "¡Bienvenido, demo!")
        token = payload["token"]

        response = self.client.get("/api/machine", headers={"Accept-Language": "zh-CN", "Authorization": f"Bearer {token}"})
        self.assertEqual(response.status_code, 200)
        state = response.get_json()
        self.assertEqual(state["locale"], "zh-CN")
        self.assertEqual(len(state["products"]), 5)

        response = self.post("/api/coins", {"amount_cents": 25}, "en-US", token)
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.get_json()["message"], "Inserted $0.25.")

        response = self.post("/api/purchase", {"product_id": "b1"}, "ja-JP", token)
        self.assertEqual(response.status_code, 409)
        self.assertEqual(response.get_json(), {"error": "キャンディ は売り切れです。"})

        response = self.client.post("/api/coins", data="{bad", content_type="application/json", headers={"Accept-Language": "zh-CN"})
        self.assertEqual(response.status_code, 400)
        self.assertEqual(response.get_json(), {"error": "无效请求。"})

        response = self.client.get("/api/machine")
        self.assertEqual(response.status_code, 401)
        self.assertEqual(response.get_json(), {"error": "You must sign in first."})

        response = self.client.get("/api/i18n")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(set(response.get_json()["locales"]), {"en-US", "zh-CN", "es-ES", "ja-JP"})


if __name__ == "__main__":
    unittest.main()
