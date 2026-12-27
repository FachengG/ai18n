// Express API for the Angular + Node.js Mini Vending example.
// All user-facing messages and errors come from the generated ai18n catalog
// (plus the Node runtime loader); session state is memory-only.
import express from "express";

import { EN_55t4_error_badrequest, EN_hrFP_error_servererror } from "./messages.mjs";
import { CATALOGS, SOURCE_LOCALE, normalizeLocale, translateMessage } from "./runtime.mjs";
import { AppError, VendingStore } from "./vending.mjs";

function requestLocale(req) {
  return normalizeLocale(req.query?.locale || req.headers["accept-language"] || "");
}

function bearer(req) {
  const header = req.headers.authorization || "";
  return header.startsWith("Bearer ") ? header.slice(7).trim() : "";
}

export function createApp(store = new VendingStore()) {
  const app = express();
  app.disable("x-powered-by");
  app.use(express.json({ limit: "64kb" }));

  const respond = (res, locale, status, payload) => {
    res.status(status);
    res.set("Content-Language", normalizeLocale(locale));
    res.json(payload);
  };

  const wrap = (handler) => (req, res) => {
    const locale = requestLocale(req);
    try {
      const result = handler(req, locale);
      respond(res, locale, 200, result);
    } catch (err) {
      if (err instanceof AppError) {
        respond(res, locale, err.status, {
          error: translateMessage(locale, err.key, err.params),
        });
        return;
      }
      respond(res, locale, 500, { error: translateMessage(locale, EN_hrFP_error_servererror) });
    }
  };

  app.get("/api/health", wrap((_req, locale) => store.health(locale)));
  app.get("/api/i18n", wrap(() => ({ source_locale: SOURCE_LOCALE, locales: CATALOGS })));
  app.post("/api/login", wrap((req, locale) => store.login(req.body, locale)));
  app.post("/api/logout", wrap((req, locale) => store.logout(bearer(req), locale)));
  app.get("/api/machine", wrap((req, locale) => store.machine(bearer(req), locale)));
  app.post("/api/coins", wrap((req, locale) => store.insertCoin(bearer(req), req.body, locale)));
  app.post("/api/purchase", wrap((req, locale) => store.purchase(bearer(req), req.body, locale)));
  app.post("/api/refund", wrap((req, locale) => store.refund(bearer(req), locale)));
  app.post("/api/restock", wrap((req, locale) => store.restock(bearer(req), locale)));

  app.use((req, res) => {
    const locale = requestLocale(req);
    respond(res, locale, 404, { error: translateMessage(locale, EN_55t4_error_badrequest) });
  });

  // Express JSON body parser errors (malformed JSON) return localized 400.
  app.use((err, req, res, _next) => {
    const locale = requestLocale(req);
    const status = err?.status === 413 ? 413 : 400;
    respond(res, locale, status, { error: translateMessage(locale, EN_55t4_error_badrequest) });
  });

  return app;
}
