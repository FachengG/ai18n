// In-memory vending-machine domain logic for the Angular + Node.js example.
// No database: users, sessions, product stock, balances and activity logs live
// only in this process and reset on restart.
import { randomBytes } from "node:crypto";

import {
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
} from "./messages.mjs";
import { MESSAGE_TAGS, normalizeLocale, translateMessage } from "./runtime.mjs";

export const DEMO_USERNAME = "demo";
export const DEMO_PASSWORD = "vending123";
export const COIN_VALUES = [25, 50, 100, 500];
const MAX_LOGS = 50;

export const PRODUCT_DEFS = [
  { id: "a1", code: "A1", nameKey: EN_55Jj_product_cola, priceCents: 150, stock: 3 },
  { id: "a2", code: "A2", nameKey: EN_7ra4_product_water, priceCents: 100, stock: 5 },
  { id: "a3", code: "A3", nameKey: EN_3FjP_product_coffee, priceCents: 200, stock: 2 },
  { id: "a4", code: "A4", nameKey: EN_jD7P_product_chips, priceCents: 125, stock: 1 },
  { id: "b1", code: "B1", nameKey: EN_3R3j_product_candy, priceCents: 75, stock: 0 },
];

export class AppError extends Error {
  constructor(status, key, params = {}) {
    super(key);
    this.status = status;
    this.key = key;
    this.params = params;
  }
}

export function formatMoney(cents) {
  return `$${(Number(cents) / 100).toFixed(2)}`;
}

export class VendingStore {
  constructor() {
    this.users = new Map([[DEMO_USERNAME, DEMO_PASSWORD]]);
    this.sessions = new Map();
    this.products = PRODUCT_DEFS.map((item) => ({ ...item }));
  }

  _product(productId) {
    return this.products.find((product) => product.id === productId);
  }

  _productName(locale, product) {
    return translateMessage(locale, product.nameKey);
  }

  _log(session, level, key, params = {}) {
    session.logs.push({ level, key, params, time: new Date().toISOString() });
    if (session.logs.length > MAX_LOGS) session.logs = session.logs.slice(-MAX_LOGS);
  }

  _renderParams(locale, params) {
    const out = {};
    for (const [name, value] of Object.entries(params)) {
      out[name] = typeof value === "string" && MESSAGE_TAGS.has(value) ? translateMessage(locale, value) : value;
    }
    return out;
  }

  _renderLog(locale, entry) {
    return {
      level: entry.level,
      message: translateMessage(locale, entry.key, this._renderParams(locale, entry.params)),
      time: entry.time,
    };
  }

  _state(session, locale) {
    return {
      locale: normalizeLocale(locale),
      balance_cents: session.balanceCents,
      coin_count: session.coinCount,
      products: this.products.map((product) => ({
        id: product.id,
        code: product.code,
        name: this._productName(locale, product),
        price_cents: product.priceCents,
        stock: product.stock,
      })),
      logs: session.logs.slice().reverse().map((entry) => this._renderLog(locale, entry)),
    };
  }

  health(locale) {
    return { status: "ok", message: translateMessage(locale, EN_3re4_health_ok) };
  }

  login(payload, locale) {
    const username = payload?.username;
    const password = payload?.password;
    if (typeof username !== "string" || !username.trim()) {
      throw new AppError(400, EN_Dej4_login_usernamerequired);
    }
    if (typeof password !== "string" || !password.trim()) {
      throw new AppError(400, EN_y5TP_login_passwordrequired);
    }
    const name = username.trim();
    if (this.users.get(name) !== password) {
      throw new AppError(401, EN_hyRP_login_invalid);
    }
    const token = randomBytes(16).toString("hex");
    const session = { username: name, balanceCents: 0, coinCount: 0, logs: [] };
    this.sessions.set(token, session);
    this._log(session, "info", EN_r3yj_log_signedin, { name });
    return {
      token,
      user: { username: name },
      message: translateMessage(locale, EN_jjnj_login_success, { name }),
    };
  }

  _session(token) {
    const session = this.sessions.get(token ?? "");
    if (!session) throw new AppError(401, EN_yF4j_error_notsignedin);
    return session;
  }

  logout(token, locale) {
    const session = this._session(token);
    this._log(session, "info", EN_HRJj_log_signedout);
    this.sessions.delete(token);
    return { message: translateMessage(locale, EN_f7tj_action_loggedout) };
  }

  machine(token, locale) {
    return this._state(this._session(token), locale);
  }

  _action(session, locale, messageKey, params = {}) {
    return { ...this._state(session, locale), message: translateMessage(locale, messageKey, params) };
  }

  insertCoin(token, payload, locale) {
    const session = this._session(token);
    const amount = payload?.amount_cents;
    if (typeof amount !== "number" || !Number.isInteger(amount) || !COIN_VALUES.includes(amount)) {
      const display = typeof amount === "number" && Number.isInteger(amount) ? formatMoney(amount) : String(amount);
      this._log(session, "warn", EN_Je7P_log_unsupportedcoin, { amount: display });
      throw new AppError(400, EN_fj5j_error_unsupportedcoin);
    }
    session.balanceCents += amount;
    session.coinCount += 1;
    const display = formatMoney(amount);
    this._log(session, "info", EN_75ej_log_coininserted, { amount: display });
    return this._action(session, locale, EN_Frfj_action_coinsinserted, { amount: display });
  }

  purchase(token, payload, locale) {
    const session = this._session(token);
    const productId = payload?.product_id;
    const product = typeof productId === "string" ? this._product(productId) : undefined;
    if (!product) {
      this._log(session, "warn", EN_DH3P_log_productnotfound, { product: String(productId) });
      throw new AppError(404, EN_yeF4_error_productnotfound);
    }
    const name = this._productName(locale, product);
    if (product.stock <= 0) {
      this._log(session, "warn", EN_3rPj_log_outofstock, { product: product.nameKey });
      throw new AppError(409, EN_D5DP_error_outofstock, { product: name });
    }
    if (session.balanceCents < product.priceCents) {
      this._log(session, "warn", EN_JFa4_log_insufficientbalance, { product: product.nameKey });
      throw new AppError(400, EN_ayRP_error_insufficientbalance);
    }
    session.balanceCents -= product.priceCents;
    product.stock -= 1;
    const amount = formatMoney(product.priceCents);
    this._log(session, "info", EN_jr74_log_dispensed, { product: product.nameKey, amount });
    if (product.stock === 0) {
      this._log(session, "warn", EN_3rPj_log_outofstock, { product: product.nameKey });
    }
    return this._action(session, locale, EN_nFy4_action_dispensed, { product: name });
  }

  refund(token, locale) {
    const session = this._session(token);
    if (session.balanceCents <= 0) throw new AppError(400, EN_Pe3j_error_nocredit);
    const amount = formatMoney(session.balanceCents);
    session.balanceCents = 0;
    session.coinCount = 0;
    this._log(session, "info", EN_RFfP_log_refunded, { amount });
    return this._action(session, locale, EN_neaP_action_refunded, { amount });
  }

  restock(token, locale) {
    const session = this._session(token);
    for (const product of this.products) product.stock += 3;
    this._log(session, "info", EN_aD3P_log_restocked);
    return this._action(session, locale, EN_PH7P_action_restocked);
  }
}
