// Tests for the Node runtime, in-memory store, and Express API.
import assert from "node:assert/strict";
import { test } from "node:test";

import {
  EN_5yjP_landing_tip,
  EN_D5DP_error_outofstock,
  EN_Dej4_login_usernamerequired,
  EN_DrFj_landing_title,
  EN_H57P_landing_percentnote,
  EN_ayRP_error_insufficientbalance,
  EN_f4jP_machine_balance,
  EN_fj5j_error_unsupportedcoin,
  EN_hyRP_login_invalid,
  EN_jjnj_login_success,
  EN_Pe3j_error_nocredit,
  EN_y5TP_login_passwordrequired,
  EN_yF4j_error_notsignedin,
  EN_yeF4_error_productnotfound,
  messageKeys,
} from "./messages.mjs";
import { AppError, VendingStore } from "./vending.mjs";
import { formatMessage, normalizeLocale, SOURCE_LOCALE, translateMessage, translateKey } from "./runtime.mjs";

let createApp;
try {
  ({ createApp } = await import("./app.mjs"));
} catch {
  createApp = undefined;
}

function expectAppError(fn, status, key) {
  assert.throws(fn, (error) => error instanceof AppError && error.status === status && error.key === key);
}

test("runtime translates four locales and falls back", () => {
  assert.equal(SOURCE_LOCALE, "en-US");
  assert.equal(translateMessage("zh-CN", EN_DrFj_landing_title), "迷你自动贩卖机");
  assert.equal(translateMessage("es-ES", EN_DrFj_landing_title), "Mini expendedora");
  assert.equal(translateMessage("ja-JP", EN_DrFj_landing_title), "ミニ自販機");
  assert.equal(translateMessage("fr-FR", EN_DrFj_landing_title), "Mini Vending");
  assert.equal(translateMessage("es-ES", EN_jjnj_login_success, { name: "Ada" }), "¡Bienvenido, Ada!");
  assert.equal(translateMessage("en-US", EN_f4jP_machine_balance, { balance: "$1.00", coin_count: 1 }),
    "Balance: $1.00 | Coins inserted: 1");
  assert.equal(translateMessage("en-US", EN_H57P_landing_percentnote), "100% in-memory, 0% database.");
  assert.match(translateMessage("zh-CN", EN_5yjP_landing_tip), /“/);
  assert.equal(formatMessage("Hi {name}", { name: "Ada" }), "Hi Ada");
  assert.equal(normalizeLocale("zh-CN,zh;q=0.9"), "zh-CN");
  assert.equal(normalizeLocale("ja_JP"), "ja-JP");
  const semanticKey = Object.keys(messageKeys).find((key) => messageKeys[key] === EN_DrFj_landing_title);
  assert.equal(translateKey("zh-CN", semanticKey), "迷你自动贩卖机");
});

test("store handles validation, flow, errors and localized logs", () => {
  const store = new VendingStore();
  expectAppError(() => store.login({ username: " ", password: "x" }, "en-US"), 400, EN_Dej4_login_usernamerequired);
  expectAppError(() => store.login({ username: "demo", password: " " }, "en-US"), 400, EN_y5TP_login_passwordrequired);
  expectAppError(() => store.login({ username: "demo", password: "bad" }, "en-US"), 401, EN_hyRP_login_invalid);

  const login = store.login({ username: "demo", password: "vending123" }, "zh-CN");
  assert.equal(login.message, "欢迎，demo！");
  const token = login.token;
  let state = store.machine(token, "zh-CN");
  assert.equal(state.products[0].name, "可乐");
  assert.equal(state.logs[0].message, "已登录为 demo。");
  state = store.machine(token, "en-US");
  assert.equal(state.products[0].name, "Cola");
  assert.equal(state.logs[0].message, "Signed in as demo.");

  expectAppError(() => store.insertCoin(token, { amount_cents: 10 }, "en-US"), 400, EN_fj5j_error_unsupportedcoin);
  assert.equal(store.machine(token, "en-US").logs[0].message, "Rejected coin amount: $0.10.");
  state = store.insertCoin(token, { amount_cents: 100 }, "en-US");
  assert.equal(state.balance_cents, 100);
  assert.equal(state.coin_count, 1);
  assert.equal(state.message, "Inserted $1.00.");

  expectAppError(() => store.purchase(token, { product_id: "b1" }, "zh-CN"), 409, EN_D5DP_error_outofstock);
  expectAppError(() => store.purchase(token, { product_id: "zz" }, "en-US"), 404, EN_yeF4_error_productnotfound);
  expectAppError(() => store.purchase(token, { product_id: "a1" }, "en-US"), 400, EN_ayRP_error_insufficientbalance);
  assert.equal(store.machine(token, "en-US").logs[0].message, "Purchase failed for Cola: insufficient balance.");

  state = store.insertCoin(token, { amount_cents: 100 }, "en-US");
  assert.equal(state.balance_cents, 200);
  state = store.purchase(token, { product_id: "a1" }, "en-US");
  assert.equal(state.balance_cents, 50);
  assert.equal(state.message, "Dispensed Cola.");
  assert.equal(state.logs[0].message, "Dispensed Cola for $1.50.");
  state = store.restock(token, "en-US");
  assert.equal(state.message, "Machine restocked.");
  assert.equal(state.products[0].stock, 5);
  state = store.refund(token, "en-US");
  assert.equal(state.message, "Returned $0.50.");
  assert.equal(state.balance_cents, 0);
  expectAppError(() => store.refund(token, "en-US"), 400, EN_Pe3j_error_nocredit);
  assert.equal(store.logout(token, "en-US").message, "Signed out.");
  expectAppError(() => store.machine(token, "en-US"), 401, EN_yF4j_error_notsignedin);
});

test("stock-out and insufficient logs localize product names", () => {
  const store = new VendingStore();
  const token = store.login({ username: "demo", password: "vending123" }, "en-US").token;
  store.insertCoin(token, { amount_cents: 500 }, "en-US");
  const state = store.purchase(token, { product_id: "a4" }, "es-ES");
  assert.equal(state.message, "Se dispensó Patatas fritas.");
  assert.equal(state.logs[0].level, "warn");
  assert.equal(state.logs[0].message, "Agotado: Patatas fritas.");
  expectAppError(() => store.machine("bad", "en-US"), 401, EN_yF4j_error_notsignedin);
});

test("Express API serves localized JSON and errors", { skip: createApp ? false : "express not installed" }, async () => {
  const server = createApp().listen(0, "127.0.0.1");
  await new Promise((resolve) => server.once("listening", resolve));
  const base = `http://127.0.0.1:${server.address().port}`;
  try {
    let response = await fetch(`${base}/api/health`, { headers: { "Accept-Language": "zh-CN" } });
    assert.equal(response.status, 200);
    assert.equal(response.headers.get("content-language"), "zh-CN");
    assert.equal((await response.json()).message, "服务运行中。");

    response = await fetch(`${base}/api/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "Accept-Language": "ja-JP" },
      body: JSON.stringify({ username: "", password: "" }),
    });
    assert.equal(response.status, 400);
    assert.deepEqual(await response.json(), { error: "ユーザー名は必須です。" });

    response = await fetch(`${base}/api/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "Accept-Language": "es-ES" },
      body: JSON.stringify({ username: "demo", password: "vending123" }),
    });
    const login = await response.json();
    assert.equal(login.message, "¡Bienvenido, demo!");
    const token = login.token;

    response = await fetch(`${base}/api/coins`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "Accept-Language": "en-US", Authorization: `Bearer ${token}` },
      body: JSON.stringify({ amount_cents: 25 }),
    });
    assert.equal(response.status, 200);
    assert.equal((await response.json()).message, "Inserted $0.25.");

    response = await fetch(`${base}/api/purchase`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "Accept-Language": "ja-JP", Authorization: `Bearer ${token}` },
      body: JSON.stringify({ product_id: "b1" }),
    });
    assert.equal(response.status, 409);
    assert.deepEqual(await response.json(), { error: "キャンディ は売り切れです。" });

    response = await fetch(`${base}/api/machine`, { headers: { "Accept-Language": "zh-CN", Authorization: `Bearer ${token}` } });
    const state = await response.json();
    assert.equal(state.locale, "zh-CN");
    assert.equal(state.products.length, 5);

    response = await fetch(`${base}/api/coins`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "Accept-Language": "zh-CN" },
      body: "{bad",
    });
    assert.equal(response.status, 400);
    assert.deepEqual(await response.json(), { error: "无效请求。" });

    response = await fetch(`${base}/api/machine`);
    assert.equal(response.status, 401);
    assert.deepEqual(await response.json(), { error: "You must sign in first." });

    response = await fetch(`${base}/api/i18n`);
    assert.equal(response.status, 200);
    assert.deepEqual(Object.keys((await response.json()).locales).sort(), ["en-US", "es-ES", "ja-JP", "zh-CN"]);
  } finally {
    await new Promise((resolve) => server.close(resolve));
  }
});
