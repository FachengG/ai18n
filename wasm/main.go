//go:build js && wasm
// +build js,wasm

// WebAssembly (GOOS=js GOARCH=wasm) bridge for ai18n.
//
// Go's wasm_exec.js loads this module; main registers synchronous helper
// functions on globalThis.__ai18n and blocks forever. The ESM wrapper in
// npm/index.mjs provides the typed JavaScript/TypeScript API. Slot values
// cross the bridge as decimal strings so 64-bit slots above 2^53 stay exact.
package main

import (
	"strconv"
	"strings"
	"syscall/js"

	ai18n "github.com/FachengG/ai18n"
	"github.com/FachengG/handyid"
)

// Version is injected at build time via
// -ldflags "-X main.Version=v1.0.0".
var Version = "dev"

func ok(value interface{}) map[string]interface{} {
	return map[string]interface{}{"ok": true, "value": value}
}

func failure(code, message string) map[string]interface{} {
	return map[string]interface{}{"ok": false, "error": code, "message": message}
}

func stringArg(args []js.Value, index int) (string, bool) {
	if len(args) <= index || args[index].Type() != js.TypeString {
		return "", false
	}
	return args[index].String(), true
}

func main() {
	api := map[string]interface{}{
		"version":        js.FuncOf(version),
		"constants":      js.FuncOf(constants),
		"randomSeed":     js.FuncOf(randomSeed),
		"localeCode":     js.FuncOf(localeCode),
		"messageVarName": js.FuncOf(messageVarName),
		"tagForSlot":     js.FuncOf(tagForSlot),
		"slotForTag":     js.FuncOf(slotForTag),
	}
	js.Global().Set("__ai18n", js.ValueOf(api))
	select {}
}

func version(js.Value, []js.Value) interface{} { return Version }

func constants(js.Value, []js.Value) interface{} {
	return ok(map[string]interface{}{
		"default_seed": ai18n.DefaultSeed,
		"tag_prefix":   "m_",
		"min_length":   handyid.MinLength,
		"max_length":   handyid.MaxLength,
		"total_slots":  strconv.FormatInt(handyid.TotalSlots, 10),
		"alphabet":     handyid.BaseAlphabet,
	})
}

func randomSeed(js.Value, []js.Value) interface{} {
	seed, err := ai18n.RandomSeed()
	if err != nil {
		return failure("internal", err.Error())
	}
	return ok(seed)
}

func localeCode(_ js.Value, args []js.Value) interface{} {
	locale, valid := stringArg(args, 0)
	if !valid {
		return failure("invalid_argument", "locale must be a string")
	}
	return ok(ai18n.LocaleIdentifierCode(locale))
}

func messageVarName(_ js.Value, args []js.Value) interface{} {
	locale, okLocale := stringArg(args, 0)
	source, okSource := stringArg(args, 1)
	tag, okTag := stringArg(args, 2)
	if !okLocale || !okSource || !okTag {
		return failure("invalid_argument", "locale, source and tag must be strings")
	}
	if !strings.HasPrefix(tag, "m_") {
		return failure("invalid_tag", "tag must start with m_")
	}
	return ok(ai18n.MessageVarName(locale, source, tag))
}

func tagForSlot(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	slotText, okSlot := stringArg(args, 1)
	if !okSeed || !okSlot {
		return failure("invalid_argument", "seed and slot must be strings")
	}
	codec, err := ai18n.NewTagCodec(seed)
	if err != nil {
		return failure("invalid_seed", err.Error())
	}
	slot, err := strconv.ParseInt(slotText, 10, 64)
	if err != nil {
		return failure("invalid_slot", "slot must be a base-10 integer string")
	}
	if slot < 1 {
		return failure("invalid_slot", "slot must be >= 1")
	}
	if slot > codec.TotalSlots() {
		return failure("exhausted", "slot exceeds the supported 1..TotalSlots range")
	}
	tag := codec.TagForSlot(slot)
	if tag == "" {
		return failure("invalid_slot", "slot could not be encoded")
	}
	return ok(tag)
}

func slotForTag(_ js.Value, args []js.Value) interface{} {
	seed, okSeed := stringArg(args, 0)
	tag, okTag := stringArg(args, 1)
	if !okSeed || !okTag {
		return failure("invalid_argument", "seed and tag must be strings")
	}
	codec, err := ai18n.NewTagCodec(seed)
	if err != nil {
		return failure("invalid_seed", err.Error())
	}
	slot, valid := codec.SlotForTag(tag)
	if !valid {
		return failure("invalid_tag", "tag is not valid for this seed")
	}
	return ok(strconv.FormatInt(slot, 10))
}
