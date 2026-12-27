// ai18n.mjs — JavaScript/TypeScript API over the Go-compiled WebAssembly core
// plus the ai18n catalog helpers. Works in Node.js 18+ (ESM); browsers can
// serve wasm/ai18n.wasm and wasm/wasm_exec.js and pass wasmURL/wasmExecURL.
//
// Usage (Node.js):
//   import { loadAi18n, Ai18nError } from "@good4everyone/ai18n";
//   const ai18n = await loadAi18n();
//   ai18n.tagForSlot("ai18n", 1);                    // "DrFj"
//   ai18n.slotForTag("ai18n", "DrFj");             // 1n
//   ai18n.messageVarName("en-US", "A good day", "eH3P"); // "EN_eH3P_a_good_day"
//   ai18n.localeCode("zh-CN");                       // "CN"

const DEFAULT_WASM_URL = new URL("./wasm/ai18n.wasm", import.meta.url);
const DEFAULT_WASM_EXEC_URL = new URL("./wasm/wasm_exec.js", import.meta.url);

let loading = null;

/** Error thrown by ai18n WASM calls. `code` is a machine-readable kind. */
export class Ai18nError extends Error {
  /**
   * @param {string} code
   * @param {string} message
   */
  constructor(code, message) {
    super(message);
    this.name = "Ai18nError";
    this.code = code;
  }
}

function isNode() {
  return typeof process !== "undefined" && process.versions != null && process.versions.node != null;
}

function asURL(value, fallback) {
  if (value == null) return fallback;
  if (value instanceof URL) return value;
  return new URL(String(value), import.meta.url);
}

async function readWasmBytes(url) {
  if (isNode()) {
    const { readFile } = await import("node:fs/promises");
    const { fileURLToPath } = await import("node:url");
    return readFile(fileURLToPath(url));
  }
  const response = await fetch(url);
  if (!response.ok) {
    throw new Ai18nError("runtime_error", `failed to fetch ${url}: HTTP ${response.status}`);
  }
  return new Uint8Array(await response.arrayBuffer());
}

async function ensureGoRuntime(wasmExecURL) {
  if (typeof globalThis.Go !== "undefined") return;
  if (isNode()) {
    const fs = await import("node:fs");
    const path = await import("node:path");
    const crypto = await import("node:crypto");
    const vm = await import("node:vm");
    const { fileURLToPath } = await import("node:url");
    const { performance } = await import("node:perf_hooks");
    globalThis.fs ??= fs;
    globalThis.path ??= path;
    globalThis.crypto ??= crypto.webcrypto ?? crypto;
    globalThis.performance ??= performance;
    const filename = fileURLToPath(wasmExecURL);
    const source = fs.readFileSync(filename, "utf8");
    vm.runInThisContext(source, { filename });
  } else {
    await new Promise((resolve, reject) => {
      const script = document.createElement("script");
      script.src = wasmExecURL.href;
      script.onload = resolve;
      script.onerror = () => reject(new Ai18nError("runtime_error", `failed to load ${wasmExecURL.href}`));
      document.head.appendChild(script);
    });
  }
  if (typeof globalThis.Go === "undefined") {
    throw new Ai18nError("runtime_error", "wasm_exec.js did not define globalThis.Go");
  }
}

function unwrap(reply) {
  if (!reply || reply.ok !== true) {
    throw new Ai18nError(reply?.error ?? "internal", reply?.message ?? "ai18n wasm call failed");
  }
  return reply.value;
}

function assertString(value, name) {
  if (typeof value !== "string") {
    throw new TypeError(`${name} must be a string`);
  }
  return value;
}

/** Convert a slot (bigint, safe integer, or decimal string) to decimal text. */
function toSlotText(slot) {
  if (typeof slot === "bigint") return slot.toString();
  if (typeof slot === "number") {
    if (!Number.isSafeInteger(slot)) {
      throw new RangeError("slot number must be a safe integer; use bigint or decimal string for large slots");
    }
    return String(slot);
  }
  if (typeof slot === "string") {
    const trimmed = slot.trim();
    if (!/^-?\d+$/.test(trimmed)) {
      throw new RangeError("slot string must be a base-10 integer");
    }
    return trimmed;
  }
  throw new TypeError("slot must be a bigint, safe integer, or decimal string");
}

/**
 * Load and initialize the ai18n WebAssembly module. The returned API is
 * synchronous and cached for the module instance.
 *
 * @param {{ wasmURL?: string | URL, wasmExecURL?: string | URL }} [options]
 * @returns {Promise<Ai18nWasm>}
 */
export async function loadAi18n(options = {}) {
  if (loading) return loading;
  loading = (async () => {
    const wasmURL = asURL(options.wasmURL, DEFAULT_WASM_URL);
    const wasmExecURL = asURL(options.wasmExecURL, DEFAULT_WASM_EXEC_URL);
    await ensureGoRuntime(wasmExecURL);

    const go = new globalThis.Go();
    const bytes = await readWasmBytes(wasmURL);
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    // main() registers the API and blocks forever, so do not await go.run().
    void go.run(instance);
    for (let i = 0; i < 1000 && typeof globalThis.__ai18n === "undefined"; i++) {
      await new Promise((resolve) => setTimeout(resolve, 0));
    }
    const raw = globalThis.__ai18n;
    if (!raw) {
      throw new Ai18nError("runtime_error", "ai18n wasm bridge did not register its API");
    }
    const funcs = {
      version: raw.version,
      constants: raw.constants,
      randomSeed: raw.randomSeed,
      localeCode: raw.localeCode,
      messageVarName: raw.messageVarName,
      tagForSlot: raw.tagForSlot,
      slotForTag: raw.slotForTag,
    };
    const c = unwrap(funcs.constants());
    const constants = Object.freeze({
      version: String(funcs.version()),
      defaultSeed: c.default_seed,
      tagPrefix: c.tag_prefix,
      minLength: c.min_length,
      maxLength: c.max_length,
      totalSlots: BigInt(c.total_slots),
      alphabet: c.alphabet,
    });
    delete globalThis.__ai18n;

    return Object.freeze({
      constants,

      /** Stable tag for a 1-based slot under seed (slot accepts bigint/number/string). */
      tagForSlot(seed, slot) {
        assertString(seed, "seed");
        return unwrap(funcs.tagForSlot(seed, toSlotText(slot)));
      },

      /** 1-based slot (BigInt) for a tag under seed; throws Ai18nError invalid_tag when malformed. */
      slotForTag(seed, tag) {
        assertString(seed, "seed");
        assertString(tag, "tag");
        return BigInt(unwrap(funcs.slotForTag(seed, tag)));
      },

      /** Readable variable name, e.g. EN_eH3P_a_good_day or CN_eH3P_美好的一天. */
      messageVarName(locale, source, tag) {
        assertString(locale, "locale");
        assertString(source, "source");
        assertString(tag, "tag");
        return unwrap(funcs.messageVarName(locale, source, tag));
      },

      /** Identifier language code for a locale (en-US -> EN, zh-CN -> CN, ...). */
      localeCode(locale) {
        assertString(locale, "locale");
        return unwrap(funcs.localeCode(locale));
      },

      /** High-entropy handyid Structured Seed (128-bit Master Seed + HKDF + integrity hash).
       * Optional profile: "basic"/"custom" (default) or opt-in "enhanced". */
      randomSeed(profile) {
        if (profile !== undefined) {
          assertString(profile, "profile");
          return unwrap(funcs.randomSeed(profile));
        }
        return unwrap(funcs.randomSeed());
      },
    });
  })();
  return loading;
}

export default loadAi18n;
