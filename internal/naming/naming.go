// Package naming holds the lightweight tag, locale-code and generated
// identifier helpers shared by the catalog and the WASM bridge. It has no
// dependency on the catalog manager, code generation or the scanner.
package naming

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode"

	"github.com/FachengG/ai18n/internal/localeid"
	"github.com/FachengG/handyid"
	"github.com/mozillazg/go-unidecode"
)

const (
	// TagPrefix is the legacy tag prefix (empty for current handyid Basic tags).
	TagPrefix = ""
	// TagLength bounds the shortest generated tag width (4 for handyid Basic).
	TagLength = handyid.BasicMinLength
	// DefaultSeed is the built-in stable seed used when no custom seed is
	// requested. It is stored in the manifest; changing it later would reset
	// every tag.
	DefaultSeed = "ai18n"
)

// RandomSeed generates a random plain seed string for handyid Basic mode.
func RandomSeed() (string, error) {
	seed, err := handyid.GeneratePlainSeed()
	if err != nil {
		return "", fmt.Errorf("generate random seed: %w", err)
	}
	return seed, nil
}

// TagCodec maps sequential 1-based catalog slots to stable tags for one seed.
type TagCodec struct {
	seed      string
	generator *handyid.Generator
}

// NewTagCodec builds the deterministic tag codec for seed using handyid Basic
// mode (plain seeds only).
func NewTagCodec(seed string) (*TagCodec, error) {
	generator, err := handyid.NewPlainChecked(seed)
	if err != nil {
		if errors.Is(err, handyid.ErrPlainSeedRequired) {
			return nil, fmt.Errorf("unsupported catalog seed: handyid Structured Seeds are not supported; provide a plain seed string (ai18n uses handyid Basic mode only)")
		}
		return nil, fmt.Errorf("invalid catalog seed: %w", err)
	}
	if strings.IndexFunc(seed, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("invalid catalog seed: seed must not contain control characters")
	}
	return &TagCodec{seed: seed, generator: generator}, nil
}

func (c *TagCodec) Seed() string            { return c.seed }
func (c *TagCodec) Alphabet() string        { return c.generator.Alphabet() }
func (c *TagCodec) MinLength() int          { return c.generator.Format().MinLength }
func (c *TagCodec) MaxLength() int          { return c.generator.Format().MaxLength }
func (c *TagCodec) TotalSlots() int64       { return handyid.BasicTotalSlots }
func (c *TagCodec) TotalSlotsBig() *big.Int { return c.generator.TotalSlotsBig() }

// TagForSlot returns the stable tag for a 1-based sequential catalog slot.
func (c *TagCodec) TagForSlot(slot int64) string {
	code, err := c.generator.EncodeSlot(slot)
	if err != nil {
		return ""
	}
	return TagPrefix + code
}

// SlotForTag reverses TagForSlot and reports false for malformed tags.
func (c *TagCodec) SlotForTag(tag string) (int64, bool) {
	code, ok := strings.CutPrefix(tag, TagPrefix)
	if !ok {
		return 0, false
	}
	slot, err := c.generator.DecodeSlot(code)
	if err != nil {
		return 0, false
	}
	return slot, true
}

// LocaleIdentifierCode returns the uppercase identifier label for a locale,
// derived from its language subtag (en-US -> EN, zh-CN -> CN, ja-JP -> JP).
func LocaleIdentifierCode(locale string) string {
	return localeid.Code(locale)
}

// WordsForIdent splits source into letter/digit words.
func WordsForIdent(source string) []string {
	var words []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			words = append(words, b.String())
			b.Reset()
		}
	}
	for _, r := range source {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return words
}

// RomanizeSlug transliterates source words into lowercase ASCII words.
func RomanizeSlug(source string) string {
	var words []string
	for _, raw := range WordsForIdent(source) {
		latin := unidecode.Unidecode(raw)
		var b strings.Builder
		flush := func() {
			if b.Len() > 0 {
				words = append(words, strings.ToLower(b.String()))
				b.Reset()
			}
		}
		for _, r := range latin {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			} else {
				flush()
			}
		}
		flush()
	}
	if len(words) > 8 {
		words = words[:8]
	}
	slug := strings.Join(words, "_")
	if slug == "" {
		return "message"
	}
	runes := []rune(slug)
	if len(runes) > 64 {
		slug = strings.TrimRight(string(runes[:64]), "_")
		if slug == "" {
			return "message"
		}
	}
	return slug
}

// MessageSlug derives the readable lowercase identifier slug from source.
func MessageSlug(source string, allowOriginal bool) string {
	if !allowOriginal {
		return RomanizeSlug(source)
	}
	words := WordsForIdent(source)
	if len(words) > 8 {
		words = words[:8]
	}
	slug := strings.ToLower(strings.Join(words, "_"))
	if slug == "" {
		return "message"
	}
	runes := []rune(slug)
	if len(runes) > 64 {
		slug = strings.TrimRight(string(runes[:64]), "_")
		if slug == "" {
			return "message"
		}
	}
	return slug
}

// BuildMessageVarName assembles <PRIMARY>_<UNID>_<slug>.
func BuildMessageVarName(localeCode, tag, slug string) string {
	if localeCode == "" || localeCode[0] < 'A' || localeCode[0] > 'Z' {
		localeCode = "X" + localeCode
	}
	return localeCode + "_" + strings.TrimPrefix(tag, TagPrefix) + "_" + slug
}

// MessageVarName returns the generated exported Go variable name for a
// message: <PRIMARY>_<UNID>_<meaningful_words>.
func MessageVarName(sourceLocale, source, tag string) string {
	return BuildMessageVarName(localeid.Code(sourceLocale), tag, MessageSlug(source, true))
}
