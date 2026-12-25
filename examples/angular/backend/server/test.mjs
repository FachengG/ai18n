// Tests for the Node.js backend runtime and generated message constants.
import assert from "node:assert/strict";
import { after, before, test } from "node:test";

import { createApp } from "./app.mjs";
import { m_EN_repay_shareholder_loan__DrFj, m_EN_welcome_name__JF34 } from "./messages.mjs";
import { normalizeLocale, translate } from "./runtime.mjs";

test("translate localizes tags and falls back to the primary locale", () => {
  assert.equal(translate("en-US", m_EN_repay_shareholder_loan__DrFj), "Repay Shareholder Loan");
  assert.equal(translate("zh-CN", m_EN_repay_shareholder_loan__DrFj), "偿还股东借款");
  assert.equal(translate("ja-JP", m_EN_welcome_name__JF34), "ようこそ、{name}");
  assert.equal(translate("fr-FR", m_EN_repay_shareholder_loan__DrFj), "Remboursement du prêt aux actionnaires");
  assert.equal(translate("fr-CA", m_EN_repay_shareholder_loan__DrFj), "Remboursement du prêt aux actionnaires");
  assert.equal(translate("zh-CN,zh;q=0.9", m_EN_repay_shareholder_loan__DrFj), "偿还股东借款");
  assert.equal(translate("es-ES", m_EN_repay_shareholder_loan__DrFj), "Repay Shareholder Loan");
  assert.equal(normalizeLocale(undefined), "en-US");
});

let server;
let baseURL;

before(async () => {
  server = createApp();
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  baseURL = `http://127.0.0.1:${server.address().port}`;
});

after(() => new Promise((resolve) => server.close(resolve)));

test("HTTP handler returns localized JSON", async () => {
  const response = await fetch(`${baseURL}/api/summary?name=Ada`, {
    headers: { "accept-language": "zh-CN,zh;q=0.9" },
  });
  assert.equal(response.status, 200);
  assert.equal(response.headers.get("content-language"), "zh-CN");
  assert.deepEqual(await response.json(), {
    locale: "zh-CN",
    loanNotice: "偿还股东借款",
    welcome: "欢迎，Ada",
  });
});
