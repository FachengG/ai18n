// Tests for the JavaScript/TypeScript WebAssembly API. Run `make wasm` first
// (or `make npm-test`, which builds the wasm and runs these tests).
import assert from "node:assert/strict";
import test from "node:test";

import { Ai18nError, loadAi18n } from "../index.mjs";

const ai18n = await loadAi18n();

test("constants match the built-in catalog format", () => {
  assert.equal(ai18n.constants.version.length > 0, true);
  assert.equal(ai18n.constants.defaultSeed, "ai18n");
  assert.equal(ai18n.constants.tagPrefix, "m_");
  assert.equal(ai18n.constants.minLength, 4);
  assert.equal(ai18n.constants.maxLength, 12);
  assert.equal(ai18n.constants.totalSlots, 4311578947360000n);
  assert.equal(ai18n.constants.alphabet, "3457DFHJPRTaefhjnrty");
});

test("default seed slot fixtures and 4->5 width growth", () => {
  assert.equal(ai18n.tagForSlot("ai18n", 1), "m_DrFj");
  assert.equal(ai18n.tagForSlot("ai18n", 1n), "m_DrFj");
  assert.equal(ai18n.tagForSlot("ai18n", "1"), "m_DrFj");
  assert.equal(ai18n.tagForSlot("ai18n", 2), "m_JF34");
  assert.equal(ai18n.tagForSlot("ai18n", 3), "m_JehP");
  assert.equal(ai18n.tagForSlot("ai18n", 4), "m_eH3P");
  assert.equal(ai18n.tagForSlot("ai18n", 160000), "m_Pnry");
  assert.equal(ai18n.tagForSlot("ai18n", 160001), "m_DrjFj");
  assert.equal(ai18n.tagForSlot("ai18n", ai18n.constants.totalSlots), "m_eDHPPn335jry");
  for (const slot of [1, 2, 160000, 160001, 12345, ai18n.constants.totalSlots]) {
    const tag = ai18n.tagForSlot("ai18n", slot);
    assert.equal(ai18n.slotForTag("ai18n", tag), BigInt(slot));
  }
});

test("custom seeds and random seeds work", () => {
  const seed = ai18n.randomSeed();
  assert.match(seed, /^ai18n-[0-9a-f]{16}$/);
  assert.notEqual(ai18n.randomSeed(), seed);
  const tag = ai18n.tagForSlot(seed, 1);
  assert.match(tag, /^m_[0-9A-Za-z]{4}$/);
  assert.equal(ai18n.slotForTag(seed, tag), 1n);
});

test("semantic variable names keep original Unicode and locale codes", () => {
  assert.equal(
    ai18n.messageVarName("en-US", "A good day", "m_eH3P"),
    "M_EN_a_good_day__eH3P",
  );
  assert.equal(
    ai18n.messageVarName("zh-CN", "美好的一天", "m_eH3P"),
    "M_CN_美好的一天__eH3P",
  );
  assert.equal(
    ai18n.messageVarName("ja-JP", "こんにちは", "m_5yjP"),
    "M_JP_こんにちは__5yjP",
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
  for (const bad of ["", "m_0000", "m_6eS", "DrFj", "m_" + "F".repeat(13)]) {
    assert.throws(
      () => ai18n.slotForTag("ai18n", bad),
      (err) => err instanceof Ai18nError && err.code === "invalid_tag",
      `expected invalid_tag for ${JSON.stringify(bad)}`,
    );
  }
  assert.throws(
    () => ai18n.messageVarName("en-US", "Hello", "DrFj"),
    (err) => err instanceof Ai18nError && err.code === "invalid_tag",
  );
  assert.throws(() => ai18n.tagForSlot(42, 1), TypeError);
  assert.throws(() => ai18n.slotForTag("ai18n", 1), TypeError);
});

test("slot precision uses bigint/string and rejects unsafe numbers", () => {
  const big = ai18n.constants.totalSlots;
  assert.ok(big > 0n);
  assert.equal(ai18n.slotForTag("ai18n", ai18n.tagForSlot("ai18n", big)), big);
  assert.equal(ai18n.slotForTag("ai18n", ai18n.tagForSlot("ai18n", big.toString())), big);
  assert.equal(ai18n.tagForSlot("ai18n", 160001n), "m_DrjFj");
  assert.throws(() => ai18n.tagForSlot("ai18n", Number.MAX_SAFE_INTEGER + 1), RangeError);
});
