export type Ai18nErrorCode =
  | "invalid_seed"
  | "invalid_slot"
  | "exhausted"
  | "invalid_tag"
  | "invalid_argument"
  | "runtime_error"
  | "internal"
  | string;

export class Ai18nError extends Error {
  readonly code: Ai18nErrorCode;
  constructor(code: Ai18nErrorCode, message: string);
}

export interface Ai18nConstants {
  readonly version: string;
  readonly defaultSeed: string;
  readonly tagPrefix: string;
  readonly minLength: number;
  readonly maxLength: number;
  readonly totalSlots: bigint;
  readonly alphabet: string;
}

export type SlotInput = bigint | number | string;

export interface LoadOptions {
  wasmURL?: string | URL;
  wasmExecURL?: string | URL;
}

export interface Ai18nWasm {
  readonly constants: Ai18nConstants;
  /** Stable tag for a 1-based slot under seed (slot accepts bigint, safe number, or decimal string). */
  tagForSlot(seed: string, slot: SlotInput): string;
  /** 1-based slot (BigInt) for a tag under seed; throws Ai18nError invalid_tag when malformed. */
  slotForTag(seed: string, tag: string): bigint;
  /** Readable variable name, e.g. EN_DrFj_repay_shareholder_loan or CN_eH3P_美好的一天. */
  messageVarName(locale: string, source: string, tag: string): string;
  /** Identifier language code for a locale (en-US -> EN, zh-CN -> CN, ...). */
  localeCode(locale: string): string;
  /** High-entropy handyid Structured Seed (128-bit Master Seed + HKDF + integrity hash).
   * Optional profile: "basic"/"custom" (default Basic+readability 4..12) or opt-in
   * "enhanced" (checksum+readability 4..16). */
  randomSeed(profile?: "basic" | "custom" | "enhanced"): string;
}

export function loadAi18n(options?: LoadOptions): Promise<Ai18nWasm>;

export default loadAi18n;
