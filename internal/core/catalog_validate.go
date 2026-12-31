package core

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/FachengG/ai18n/internal/localeid"
	"github.com/mozillazg/go-unidecode"
)

func validateSource(sourceLocale, source string) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("source message must not be empty")
	}
	if strings.HasPrefix(strings.ToLower(sourceLocale), "en") && containsCJK(source) {
		return fmt.Errorf("source message for %s must not contain CJK characters (%s)", sourceLocale, describeCJK(source))
	}
	return nil
}

var messageMetadataToken = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]*$`)

// validateMessageMetadata validates the optional semantic identity and
// organization fields of a message. Empty values are always accepted.
func validateMessageMetadata(msg ManifestMessage) error {
	if msg.Key != "" {
		if len(msg.Key) > 128 || !messageMetadataToken.MatchString(msg.Key) {
			return fmt.Errorf("invalid message key %q (expected 1-128 chars: letters, digits, _ . : / -)", msg.Key)
		}
	}
	if msg.StringsKey != "" {
		if len(msg.StringsKey) > 128 || !messageMetadataToken.MatchString(msg.StringsKey) {
			return fmt.Errorf("invalid message strings_key %q (expected 1-128 chars: letters, digits, _ . : / -)", msg.StringsKey)
		}
	}
	if msg.Usage != "" && msg.Usage != "resource" {
		return fmt.Errorf("invalid message usage %q (expected resource or empty)", msg.Usage)
	}
	if msg.Namespace != "" && (len(msg.Namespace) > 64 || !messageMetadataToken.MatchString(msg.Namespace)) {
		return fmt.Errorf("invalid message namespace %q (expected 1-64 chars: letters, digits, _ . : / -)", msg.Namespace)
	}
	if msg.Context != "" && strings.TrimSpace(msg.Context) == "" {
		return fmt.Errorf("message context must not be blank")
	}
	if msg.Scope != "" && msg.Scope != "frontend" && msg.Scope != "backend" && msg.Scope != "shared" {
		return fmt.Errorf("invalid message scope %q (expected frontend, backend, or shared)", msg.Scope)
	}
	return nil
}

func validateTranslation(sourceLocale, locale, source, translation, placeholderOrder string) string {
	if strings.TrimSpace(translation) == "" {
		return "empty translation"
	}
	if strings.HasPrefix(strings.ToLower(locale), "en") && containsCJK(translation) {
		return "CJK in en* translation (" + describeCJK(translation) + ")"
	}
	if locale == sourceLocale && translation != source {
		return fmt.Sprintf("%s translation must equal canonical source", sourceLocale)
	}
	srcVerbs := formatVerbTokens(source)
	outVerbs := formatVerbTokens(translation)
	if len(srcVerbs) != len(outVerbs) {
		return "fmt verb count mismatch"
	}
	for i := range srcVerbs {
		if srcVerbs[i] != outVerbs[i] {
			return "fmt verb order mismatch"
		}
	}
	srcPlaceholders := placeholderToken.FindAllString(source, -1)
	outPlaceholders := placeholderToken.FindAllString(translation, -1)
	if len(srcPlaceholders) != len(outPlaceholders) {
		return "placeholder count mismatch"
	}
	if strings.EqualFold(strings.TrimSpace(placeholderOrder), "any") {
		counts := map[string]int{}
		for _, p := range srcPlaceholders {
			counts[p]++
		}
		for _, p := range outPlaceholders {
			counts[p]--
		}
		for _, n := range counts {
			if n != 0 {
				return "placeholder order mismatch (same placeholder names required)"
			}
		}
		return ""
	}
	for i := range srcPlaceholders {
		if srcPlaceholders[i] != outPlaceholders[i] {
			return "placeholder order mismatch (set placeholder_order: any to allow reordering)"
		}
	}
	return ""
}

// formatVerbTokens extracts Go fmt verbs used for translation validation.
// Escaped "%%" is treated as a literal percent and ignored; prose such as
// "100% organic" (percent preceded by alphanumeric and followed by a space +
// letter) is treated as literal text rather than a format verb.
func formatVerbTokens(text string) []string {
	var out []string
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			continue
		}
		if i+1 < len(text) && text[i+1] == '%' {
			i++
			continue
		}
		prevAlnum := i > 0 && ((text[i-1] >= '0' && text[i-1] <= '9') || (text[i-1] >= 'a' && text[i-1] <= 'z') || (text[i-1] >= 'A' && text[i-1] <= 'Z'))
		if prevAlnum && i+2 < len(text) && text[i+1] == ' ' && ((text[i+2] >= 'a' && text[i+2] <= 'z') || (text[i+2] >= 'A' && text[i+2] <= 'Z')) {
			continue
		}
		j := i + 1
		for j < len(text) && strings.ContainsRune("-+# 0", rune(text[j])) {
			j++
		}
		for j < len(text) && text[j] >= '0' && text[j] <= '9' {
			j++
		}
		if j < len(text) && text[j] == '.' {
			j++
			for j < len(text) && text[j] >= '0' && text[j] <= '9' {
				j++
			}
		}
		if j < len(text) && ((text[j] >= 'a' && text[j] <= 'z') || (text[j] >= 'A' && text[j] <= 'Z') || text[j] == '%') {
			j++
			out = append(out, text[i:j])
			i = j - 1
		}
	}
	return out
}

func (m *Manager) placeholderOrder() string {
	if strings.TrimSpace(m.PlaceholderOrder) == "" {
		return "strict"
	}
	return strings.TrimSpace(m.PlaceholderOrder)
}

func validateManifest(doc Manifest) error {
	if (doc.SchemaVersion != 1 && doc.SchemaVersion != 2) || doc.TagPrefix != tagPrefix || doc.TagLength != tagLength || strings.TrimSpace(doc.SourceLocale) == "" {
		return fmt.Errorf("unsupported manifest header: got schema_version=%d tag_prefix=%q tag_length=%d source_locale=%q (expected schema_version=1, or schema_version=2 with removed_slots tombstones; tag_prefix=%q tag_length=%d and source_locale; legacy tag_prefix catalogs can be migrated with: ain convert --to i18n --layout bundle --replace)", doc.SchemaVersion, doc.TagPrefix, doc.TagLength, doc.SourceLocale, tagPrefix, tagLength)
	}
	if !validLocaleTag(doc.SourceLocale) {
		return fmt.Errorf("invalid source_locale %q", doc.SourceLocale)
	}
	if strings.TrimSpace(doc.Seed) == "" {
		return fmt.Errorf("manifest seed is required")
	}
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return fmt.Errorf("invalid manifest seed %q: %w", doc.Seed, err)
	}
	for key, code := range doc.LocaleCodes {
		if !validLocaleTag(strings.TrimSpace(key)) {
			return fmt.Errorf("invalid locale_codes key %q", key)
		}
		trimmed := strings.TrimSpace(code)
		if trimmed == "" || len(trimmed) > 16 || !validLocaleIdentifierToken(trimmed) {
			return fmt.Errorf("invalid locale_codes value %q for %q (expected 1-16 ASCII letters/digits starting with a letter)", code, key)
		}
	}
	seenTag := map[string]string{}
	seenKey := map[string]string{}
	seenStringsKey := map[string]string{}
	seenIdentity := map[string]string{}
	seenEffectiveStringsKey := map[string]string{}
	seenSlot := map[int64]bool{}
	removedSlots := map[int64]bool{}
	prevRemoved := int64(0)
	for _, slot := range doc.RemovedSlots {
		if slot < 1 || removedSlots[slot] {
			return fmt.Errorf("invalid or duplicate removed slot %d in manifest removed_slots", slot)
		}
		if slot <= prevRemoved {
			return fmt.Errorf("manifest removed_slots must be sorted ascending (got %d after %d)", slot, prevRemoved)
		}
		prevRemoved = slot
		removedSlots[slot] = true
	}
	total := int64(len(doc.Messages)) + int64(len(doc.RemovedSlots))
	for slot := range removedSlots {
		if slot > total {
			return fmt.Errorf("removed slot %d exceeds manifest message/slot total %d", slot, total)
		}
	}
	for _, msg := range doc.Messages {
		if msg.Tag == "" || msg.Source == "" {
			return fmt.Errorf("manifest contains empty tag/source")
		}
		slot, ok := codec.SlotForTag(msg.Tag)
		if !ok {
			return fmt.Errorf("invalid message tag %q for seed %s", msg.Tag, doc.Seed)
		}
		if slot < 1 || slot > total || removedSlots[slot] || seenSlot[slot] {
			return fmt.Errorf("message tag %q does not match the sequential slot for seed %s (changing the seed resets all tags)", msg.Tag, doc.Seed)
		}
		seenSlot[slot] = true
		if err := validateSource(doc.SourceLocale, msg.Source); err != nil {
			return fmt.Errorf("%w: %q", err, msg.Source)
		}
		if prev, dup := seenTag[msg.Tag]; dup {
			return fmt.Errorf("duplicate manifest message tag=%s (already used by %s)", msg.Tag, prev)
		}
		if err := validateMessageMetadata(msg); err != nil {
			return err
		}
		if msg.Key != "" {
			if prev, dup := seenKey[msg.Key]; dup {
				return fmt.Errorf("duplicate manifest message key %q (tags %s and %s)", msg.Key, prev, msg.Tag)
			}
			seenKey[msg.Key] = msg.Tag
		}
		if msg.StringsKey != "" {
			if prev, dup := seenStringsKey[msg.StringsKey]; dup {
				return fmt.Errorf("duplicate manifest message strings_key %q (tags %s and %s)", msg.StringsKey, prev, msg.Tag)
			}
			seenStringsKey[msg.StringsKey] = msg.Tag
		}
		effectiveStringsKey := msg.StringsKey
		if effectiveStringsKey == "" {
			effectiveStringsKey = msg.Key
		}
		if effectiveStringsKey == "" {
			effectiveStringsKey = msg.Tag
		}
		if prev, dup := seenEffectiveStringsKey[effectiveStringsKey]; dup {
			return fmt.Errorf("duplicate .strings key %q (tags %s and %s); message keys, strings_key and tags must not collide as .strings keys", effectiveStringsKey, prev, msg.Tag)
		}
		seenEffectiveStringsKey[effectiveStringsKey] = msg.Tag
		if msg.Key == "" {
			identity := msg.Source + "\x00" + msg.Context
			if prev, dup := seenIdentity[identity]; dup {
				if msg.Context == "" {
					return fmt.Errorf("duplicate manifest message tag=%s source=%q (tags %s and %s); set a distinct key or context to disambiguate identical sources", msg.Tag, msg.Source, prev, msg.Tag)
				}
				return fmt.Errorf("duplicate manifest message tag=%s source=%q context=%q (tags %s and %s)", msg.Tag, msg.Source, msg.Context, prev, msg.Tag)
			}
			seenIdentity[identity] = msg.Tag
		}
		seenTag[msg.Tag] = msg.Tag
	}
	return nil
}

// LocaleIdentifierCode returns the uppercase identifier label for a primary
// locale, derived from its language subtag (for example en-US -> EN,
// zh-CN -> CN, ja-JP -> JP). Unknown language subtags are uppercased as-is and
// an empty locale becomes XX. It is the token used as the <PRIMARY> segment of
// generated variable names.
func LocaleIdentifierCode(locale string) string {
	return localeid.Code(locale)
}

func validLocaleIdentifierToken(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if i == 0 {
			if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
				return false
			}
			continue
		}
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func wordsForIdent(source string) []string {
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

// originalIdentifierLanguages lists codegen targets whose compilers accept
// Unicode letters directly in identifiers. For these the original source words
// are kept (for example CN_eH3P_美好的一天); other targets fall back to
// romanized/pinyinized ASCII words.
var originalIdentifierLanguages = map[string]bool{
	"go": true, "python": true, "javascript": true, "js": true,
	"typescript": true, "ts": true, "react": true, "vue": true, "angular": true,
	"rust": true, "php": true, "java": true, "csharp": true, "cs": true,
	"c#": true, "ruby": true, "rb": true, "kotlin": true, "kt": true,
	"swift": true,
}

// romanizeSlug transliterates source words into lowercase ASCII identifier
// words (Chinese becomes pinyin, Japanese/Korean/Russian/etc. are romanized).
func romanizeSlug(source string) string {
	var words []string
	for _, raw := range wordsForIdent(source) {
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

// messageSlug derives the readable lowercase identifier words from the source
// text (up to 8 words, at most 64 runes). When allowOriginal is true and the
// source uses Unicode letters (such as CJK) the original words are kept;
// otherwise they are romanized/pinyinized to ASCII.
func messageSlug(source string, allowOriginal bool) string {
	if !allowOriginal {
		return romanizeSlug(source)
	}
	words := wordsForIdent(source)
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

// MessageVarName returns the generated exported Go variable name for a
// message: <PRIMARY>_<UNID>_<meaningful_words>, for example
// EN_DrFj_hello_world or CN_eH3P_美好的一天 (romanized when the
// target cannot accept the original characters). The UNID is the stable tag
// suffix and appears right after the primary locale code so two references on
// the same message are easy to compare; readable words follow and are derived
// from the semantic key (or source text), bounded to at most 8 words/64 runes.
func MessageVarName(sourceLocale, source, tag string) string {
	return messageVarNameWithCode(localeid.Code(sourceLocale), source, tag)
}

// buildMessageVarName assembles <PRIMARY>_<UNID>_<slug>; the UNID keeps names
// unique even when two messages share the same readable slug.
func buildMessageVarName(localeCode, tag, slug string) string {
	if localeCode == "" || localeCode[0] < 'A' || localeCode[0] > 'Z' {
		localeCode = "X" + localeCode
	}
	return localeCode + "_" + strings.TrimPrefix(tag, tagPrefix) + "_" + slug
}

// messageVarNameWithCode builds an exported Go variable name from an already
// resolved identifier language token (built-in or manifest locale_codes).
func messageVarNameWithCode(localeCode, source, tag string) string {
	return buildMessageVarName(localeCode, tag, messageSlug(source, originalIdentifierLanguages["go"]))
}

// messageSlugForMessage derives the identifier slug from the semantic key
// when present (for example sync.readiness.title -> sync_readiness_title) and
// otherwise from the canonical source text. Keys are short, stable semantic
// identifiers, so keyed messages keep compact, reviewable variable names even
// when their source copy is long or duplicated across contexts.
func messageSlugForMessage(msg ManifestMessage, allowOriginal bool) string {
	if slugKey := strings.TrimSpace(msg.Key); slugKey != "" && !isDerivedKeyForSource(slugKey, msg.Source) {
		return messageSlug(slugKey, allowOriginal)
	}
	// Empty keys and auto-derived source-slug keys keep the source-based slug so
	// existing generated variable names (including Unicode originals for
	// languages that support them) remain stable after key backfill.
	return messageSlug(msg.Source, allowOriginal)
}

// messageVarNameForMessage builds the exported Go variable name for a
// manifest message using its key (if present) or its source text.
func messageVarNameForMessage(doc Manifest, msg ManifestMessage) string {
	return buildMessageVarName(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Tag, messageSlugForMessage(msg, originalIdentifierLanguages["go"]))
}

func messageComment(source string) string {
	return strings.ReplaceAll(strings.ReplaceAll(source, "\r", " "), "\n", " ")
}

func messageMetaComment(msg ManifestMessage) string {
	parts := []string{}
	if msg.Key != "" {
		parts = append(parts, "key="+msg.Key)
	}
	if msg.StringsKey != "" {
		parts = append(parts, "strings_key="+msg.StringsKey)
	}
	if msg.Usage != "" {
		parts = append(parts, "usage="+msg.Usage)
	}
	if msg.Context != "" {
		parts = append(parts, "context="+messageComment(msg.Context))
	}
	if msg.Namespace != "" {
		parts = append(parts, "namespace="+msg.Namespace)
	}
	if msg.Scope != "" {
		parts = append(parts, "scope="+msg.Scope)
	}
	if msg.Description != "" {
		parts = append(parts, "description="+messageComment(msg.Description))
	}
	if len(parts) == 0 {
		return ""
	}
	return " [" + strings.Join(parts, "; ") + "]"
}
