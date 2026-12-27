// Tests for the JavaScript/TypeScript WebAssembly API. Run `make wasm` first
// (or `make npm-test`, which builds the wasm and runs these tests).
import assert from "node:assert/strict";
import test from "node:test";

import { Ai18nError, loadAi18n } from "../index.mjs";

const ai18n = await loadAi18n();

test("constants match the built-in catalog format", () => {
  assert.equal(ai18n.constants.version.length > 0, true);
  assert.equal(ai18n.constants.defaultSeed, "ai18n");
  assert.equal(ai18n.constants.tagPrefix, "");
  assert.equal(ai18n.constants.minLength, 4);
  assert.equal(ai18n.constants.maxLength, 12);
  assert.equal(ai18n.constants.totalSlots, 4311578947360000n);
  assert.equal(ai18n.constants.alphabet, "3457DFHJPRTaefhjnrty");
});

test("default seed slot fixtures and 4->5 width growth", () => {
  assert.equal(ai18n.tagForSlot("ai18n", 1), "DrFj");
  assert.equal(ai18n.tagForSlot("ai18n", 1n), "DrFj");
  assert.equal(ai18n.tagForSlot("ai18n", "1"), "DrFj");
  assert.equal(ai18n.tagForSlot("ai18n", 2), "JF34");
  assert.equal(ai18n.tagForSlot("ai18n", 3), "JehP");
  assert.equal(ai18n.tagForSlot("ai18n", 4), "eH3P");
  assert.equal(ai18n.tagForSlot("ai18n", 160000), "Pnry");
  assert.equal(ai18n.tagForSlot("ai18n", 160001), "DrjFj");
  assert.equal(ai18n.tagForSlot("ai18n", ai18n.constants.totalSlots), "eDHPPn335jry");
  for (const slot of [1, 2, 160000, 160001, 12345, ai18n.constants.totalSlots]) {
    const tag = ai18n.tagForSlot("ai18n", slot);
    assert.equal(ai18n.slotForTag("ai18n", tag), BigInt(slot));
  }
});

test("signature-enabled handyid structured seeds are rejected", () => {
  const signedSeed =
    "b01183b02daa5bbc8d517f85f95e6f4b.HIDSEED1.eyJmb3JtYXRfdmVyc2lvbiI6MSwicHJvZmlsZSI6ImN1c3RvbSIsImFsZ29yaXRobSI6ImhhbmR5aWQtdjEiLCJhbHBoYWJldCI6IjM0NTdERkhKUFJUYWVmaGpucnR5IiwibWluX2xlbmd0aCI6NCwibWF4X2xlbmd0aCI6MTIsImZlYXR1cmVzIjp7ImNoZWNrc3VtIjp7ImVuYWJsZWQiOmZhbHNlLCJ2ZXJzaW9uIjowfSwicmVhZGFiaWxpdHkiOnsiZW5hYmxlZCI6ZmFsc2UsIm1heF9jb25zZWN1dGl2ZV9zYW1lIjoyLCJtYXhfdG90YWxfb2NjdXJyZW5jZXNfcGVyX2NoYXJhY3RlciI6MCwiZm9yYmlkZGVuX3BhdHRlcm5zIjpbXSwiY2hlY2tfY2hlY2tzdW1fYm91bmRhcnkiOmZhbHNlfSwiY2FuZGlkYXRlX2NvcnJlY3Rpb24iOnsiZW5hYmxlZCI6ZmFsc2V9LCJzaWduYXR1cmUiOnsiZW5hYmxlZCI6dHJ1ZSwibGVuZ3RoIjo0LCJwbGFjZW1lbnQiOiJhZnRlcl9jaGVja3N1bSJ9fX0.599cc4fc575b1ecfa04500a1e1f611299434530a2be13a889e7fb7ea1af17e5f";
  assert.throws(
    () => ai18n.tagForSlot(signedSeed, 1),
    (err) => err instanceof Ai18nError && err.code === "invalid_seed" && /producer signature/.test(err.message),
  );
  assert.throws(
    () => ai18n.slotForTag(signedSeed, "DrFj"),
    (err) => err instanceof Ai18nError && err.code === "invalid_seed" && /producer signature/.test(err.message),
  );
});

test("custom seeds and random seeds work", () => {
  const seed = ai18n.randomSeed();
  assert.match(seed, /^[0-9a-f]{32}\.HIDSEED1\.[A-Za-z0-9_-]+\.[0-9a-f]{64}$/);
  assert.notEqual(ai18n.randomSeed(), seed);
  const tag = ai18n.tagForSlot(seed, 1);
  assert.match(tag, /^[0-9A-Za-z]{4}$/);
  assert.equal(ai18n.slotForTag(seed, tag), 1n);
  assert.equal(ai18n.tagForSlot(seed, 2), ai18n.tagForSlot(seed, 2n));
  const profileOf = (structured) => {
    const payload = structured.split(".")[2].replace(/-/g, "+").replace(/_/g, "/");
    return JSON.parse(Buffer.from(payload, "base64").toString("utf8")).profile;
  };
  assert.equal(profileOf(seed), "custom");
  for (const profile of ["basic", "custom"]) {
    const generated = ai18n.randomSeed(profile);
    assert.match(generated, /^[0-9a-f]{32}\.HIDSEED1\.[A-Za-z0-9_-]+\.[0-9a-f]{64}$/);
    assert.equal(profileOf(generated), "custom");
    const first = ai18n.tagForSlot(generated, 1);
    assert.equal(ai18n.slotForTag(generated, first), 1n);
  }
  const enhanced = ai18n.randomSeed("enhanced");
  assert.match(enhanced, /^[0-9a-f]{32}\.HIDSEED1\.[A-Za-z0-9_-]+\.[0-9a-f]{64}$/);
  assert.equal(profileOf(enhanced), "enhanced");
  const enhancedFirst = ai18n.tagForSlot(enhanced, 1);
  assert.equal(ai18n.slotForTag(enhanced, enhancedFirst), 1n);
  for (const bad of ["", "   ", "loud"]) {
    assert.throws(
      () => ai18n.randomSeed(bad),
      (err) => err instanceof Ai18nError && err.code === "invalid_argument",
      `expected invalid_argument for profile ${JSON.stringify(bad)}`,
    );
  }
  assert.throws(() => ai18n.randomSeed(42), TypeError);
});

test("semantic variable names keep original Unicode and locale codes", () => {
  assert.equal(
    ai18n.messageVarName("en-US", "A good day", "eH3P"),
    "EN_eH3P_a_good_day",
  );
  assert.equal(
    ai18n.messageVarName("zh-CN", "美好的一天", "eH3P"),
    "CN_eH3P_美好的一天",
  );
  assert.equal(
    ai18n.messageVarName("ja-JP", "こんにちは", "5yjP"),
    "JP_5yjP_こんにちは",
  );
  assert.equal(ai18n.localeCode("en-US"), "EN");
  assert.equal(ai18n.localeCode("zh-CN"), "CN");
  assert.equal(ai18n.localeCode("ja-JP"), "JP");
  assert.equal(ai18n.localeCode("sw-KE"), "KE");
  assert.equal(ai18n.localeCode("is-IS"), "IS");
  assert.equal(ai18n.localeCode("xx-YY"), "XX");
});

test("validation errors use Ai18nError with stable codes", () => {
  assert.throws(
    () => ai18n.tagForSlot("   ", 1),
    (err) => err instanceof Ai18nError && err.code === "invalid_seed",
  );
  for (const bad of [0, -1, "0", "abc", 1.5, Number.MAX_SAFE_INTEGER + 1]) {
    assert.throws(
      () => ai18n.tagForSlot("ai18n", bad),
      (err) => err instanceof Ai18nError || err instanceof RangeError,
      `expected error for slot ${String(bad)}`,
    );
  }
  assert.throws(
    () => ai18n.tagForSlot("ai18n", ai18n.constants.totalSlots + 1n),
    (err) => err instanceof Ai18nError && err.code === "exhausted",
  );
  for (const bad of ["", "0000", "m_6eS", "DrF", "F".repeat(13)]) {
    assert.throws(
      () => ai18n.slotForTag("ai18n", bad),
      (err) => err instanceof Ai18nError && err.code === "invalid_tag",
      `expected invalid_tag for ${JSON.stringify(bad)}`,
    );
  }
  assert.throws(
    () => ai18n.messageVarName("en-US", "Hello", "DrF"),
    (err) => err instanceof Ai18nError && err.code === "invalid_tag",
  );
  assert.equal(ai18n.messageVarName("en-US", "Hello", "DrFj"), "EN_DrFj_hello");
  assert.equal(ai18n.messageVarName("en-US", "Hello", "m_DrFj"), "EN_DrFj_hello");
  assert.throws(() => ai18n.tagForSlot(42, 1), TypeError);
  assert.throws(() => ai18n.slotForTag("ai18n", 1), TypeError);
});

test("slot precision uses bigint/string and rejects unsafe numbers", () => {
  const big = ai18n.constants.totalSlots;
  assert.ok(big > 0n);
  assert.equal(ai18n.slotForTag("ai18n", ai18n.tagForSlot("ai18n", big)), big);
  assert.equal(ai18n.slotForTag("ai18n", ai18n.tagForSlot("ai18n", big.toString())), big);
  assert.equal(ai18n.tagForSlot("ai18n", 160001n), "DrjFj");
  assert.throws(() => ai18n.tagForSlot("ai18n", Number.MAX_SAFE_INTEGER + 1), RangeError);
});
