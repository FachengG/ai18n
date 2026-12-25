// Minimal Node.js JavaScript backend using generated constants from
// messages.mjs. Express/Fastify/NestJS apps mount the same translate() helper
// and generated constants at their route handlers (see docs/frameworks.md).
import { createServer } from "node:http";

import { m_EN_repay_shareholder_loan__DrFj, m_EN_welcome_name__JF34 } from "./messages.mjs";
import { normalizeLocale, translate } from "./runtime.mjs";

export function handleRequest(req, res) {
  const url = new URL(req.url ?? "/", "http://localhost");
  if (url.pathname !== "/api/summary") {
    res.writeHead(404, { "content-type": "application/json; charset=utf-8" });
    res.end(JSON.stringify({ error: "not found" }));
    return;
  }
  const locale = req.headers["accept-language"];
  const name = url.searchParams.get("name") ?? "Ada";
  res.writeHead(200, {
    "content-type": "application/json; charset=utf-8",
    "content-language": normalizeLocale(locale),
  });
  res.end(
    JSON.stringify({
      locale: normalizeLocale(locale),
      loanNotice: translate(locale, m_EN_repay_shareholder_loan__DrFj),
      welcome: translate(locale, m_EN_welcome_name__JF34).replaceAll("{name}", name),
    }),
  );
}

export function createApp() {
  return createServer(handleRequest);
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const port = Number(process.env.PORT || 3000);
  createApp().listen(port, () => {
    console.log(`ai18n Angular JS backend listening on http://localhost:${port}`);
  });
}
