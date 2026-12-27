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
// -ldflags "-X main.Version=$(git describe --tags --always)".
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

func constants(_ js.Value, args []js.Value) interface{} {
	seed := ai18n.DefaultSeed
	if len(args) > 0 && args[0].Type() != js.TypeUndefined && args[0].Type() != js.TypeNull {
		value, valid := stringArg(args, 0)
		if !valid {
			return failure("invalid_argument", "seed must be a string")
		}
		seed = value
	}
	if _, err := ai18n.NewTagCodec(seed); err != nil {
		return failure("invalid_seed", err.Error())
	}
	generator, err := handyid.NewChecked(seed)
	if err != nil {
		return failure("invalid_seed", err.Error())
	}
	format := generator.Format()
	totalSlots := format.TotalSlotsText
	if totalSlots == "" {
		totalSlots = strconv.FormatInt(format.TotalSlots, 10)
	}
	alphabet := format.Alphabet
	if alphabet == "" {
		alphabet = handyid.BaseAlphabet
	}
	return ok(map[string]interface{}{
		"default_seed": ai18n.DefaultSeed,
		"tag_prefix":   "",
		"min_length":   format.MinLength,
		"max_length":   format.MaxLength,
		"total_slots":  totalSlots,
		"alphabet":     alphabet,
	})
}

func randomSeed(_ js.Value, args []js.Value) interface{} {
	profile := ""
	profileProvided := false
	if len(args) > 0 && args[0].Type() != js.TypeUndefined && args[0].Type() != js.TypeNull {
		value, valid := stringArg(args, 0)
		if !valid {
			return failure("invalid_argument", "profile must be a string")
		}
		profile = value
		profileProvided = true
	}
	var seed string
	var err error
	if !profileProvided {
		seed, err = ai18n.RandomSeed()
	} else {
		switch strings.ToLower(strings.TrimSpace(profile)) {
		case "basic", "custom", "enhanced":
			seed, err = ai18n.RandomSeedWithProfile(profile)
		default:
			return failure("invalid_argument", "profile must be basic, custom, or enhanced")
		}
	}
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
	// Tags are bare UNIDs; accept legacy m_ inputs for compatibility, then
	// validate the tag format/alphabet and length before building the name.
	tag = strings.TrimPrefix(tag, "m_")
	seed := ai18n.DefaultSeed
	seedProvided := false
	if len(args) > 3 && args[3].Type() != js.TypeUndefined && args[3].Type() != js.TypeNull {
		value, valid := stringArg(args, 3)
		if !valid {
			return failure("invalid_argument", "seed must be a string")
		}
		seed = value
		seedProvided = true
	}
	codec, err := ai18n.NewTagCodec(seed)
	if err != nil {
		return failure("invalid_seed", err.Error())
	}
	if _, valid := codec.SlotForTag(tag); !valid {
		return failure("invalid_tag", "tag is not a valid stable UNID")
	}
	_ = seedProvided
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
