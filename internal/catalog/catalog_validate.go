package catalog

import (
	"fmt"
	"github.com/FachengG/ai18n/internal/codegen"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/FachengG/ai18n/internal/naming"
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

var strictSemanticKeySegment = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var strictGluedTrailingDigits = regexp.MustCompile(`^[a-z]+[0-9]+$`)

// validateStrictSemanticKey enforces the normative hierarchical key grammar:
// at least two dot-separated lowercase ASCII snake_case segments, with no
// glued word+digits final segment (label1/trailing1 style; underscore numbers
// such as step_2 are allowed). Legacy keys remain
// readable/selectable; this validator is applied to new keys and key renames
// when strict key mode is active unless AllowLegacyKey is passed.
func validateStrictSemanticKey(key string) error {
	if key == "" {
		return fmt.Errorf("semantic key must not be empty")
	}
	segments := strings.Split(key, ".")
	if len(segments) < 2 {
		return fmt.Errorf("key %q must be a hierarchical dotted lowercase snake_case path with at least two segments (for example default_language.yes or common.save_changes); pass --allow-legacy-key to use a legacy key", key)
	}
	for _, seg := range segments {
		if !strictSemanticKeySegment.MatchString(seg) {
			return fmt.Errorf("key %q has invalid segment %q (each dot-separated segment must match [a-z][a-z0-9_]* lowercase snake_case, for example default_language.yes or common.save_changes); pass --allow-legacy-key to use a legacy key", key, seg)
		}
	}
	last := segments[len(segments)-1]
	if strictGluedTrailingDigits.MatchString(last) {
		return fmt.Errorf("key %q ends with a glued word+digits final segment %q (use a descriptive name such as default_language.yes instead of label1/trailing1; underscore numbers like step_2 are allowed); pass --allow-legacy-key to use a legacy key", key, last)
	}
	return nil
}

// validateStrictNewSemanticKey applies strict validation for new explicit
// keys/renames and reserves the default. namespace for auto-derived keys.
func validateStrictNewSemanticKey(key string) error {
	if err := validateStrictSemanticKey(key); err != nil {
		return err
	}
	if strings.HasPrefix(key, autoKeyNamespace) {
		return fmt.Errorf("key %q uses the reserved %q namespace for auto-derived keys; choose a descriptive domain segment (for example default_language.yes or common.save_changes); pass --allow-legacy-key to use a legacy key", key, autoKeyNamespace)
	}
	return nil
}

// nonconformingManifestKeys returns sorted message keys that do not satisfy
// the strict semantic-key grammar. Empty keys are ignored (unkeyed legacy
// manifests remain readable); existing keys are never rejected by validation.
func nonconformingManifestKeys(doc Manifest) []string {
	seen := map[string]bool{}
	var out []string
	for _, msg := range doc.Messages {
		if msg.Key == "" || seen[msg.Key] {
			continue
		}
		// Read-only diagnostics validate grammar only. The reserved default.*
		// namespace is a write-time rule: auto-derived keys must stay
		// recognized after edit-source/key_max_length changes, and explicit
		// legacy default.* keys allowed via AllowLegacyKey are indistinguishable
		// without stored provenance.
		if validateStrictSemanticKey(msg.Key) != nil {
			seen[msg.Key] = true
			out = append(out, msg.Key)
		}
	}
	sort.Strings(out)
	return out
}

// validateMessageMetadata validates the optional semantic identity and
// organization fields of a message. Empty values are always accepted.
func validateMessageMetadata(msg ManifestMessage) error {
	if msg.Key != "" {
		if len(msg.Key) > 128 || !messageMetadataToken.MatchString(msg.Key) {
			return fmt.Errorf("invalid message key %q (expected 1-128 chars: letters, digits, _ . : / -)", msg.Key)
		}
	}
	if msg.IdentifierSlug != "" {
		if !strings.HasPrefix(msg.Key, autoKeyNamespace) {
			return fmt.Errorf("invalid message identifier_slug %q: only allowed with reserved %q keys (got key %q)", msg.IdentifierSlug, autoKeyNamespace, msg.Key)
		}
		if strings.ToLower(msg.IdentifierSlug) != msg.IdentifierSlug {
			return fmt.Errorf("invalid message identifier_slug %q (expected lowercase letters/digits/underscore)", msg.IdentifierSlug)
		}
		slugRunes := []rune(msg.IdentifierSlug)
		if len(slugRunes) > 64 {
			return fmt.Errorf("invalid message identifier_slug %q (expected at most 64 letters/digits/underscore runes)", msg.IdentifierSlug)
		}
		for _, r := range slugRunes {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return fmt.Errorf("invalid message identifier_slug %q (expected letters/digits/underscore only)", msg.IdentifierSlug)
			}
		}
		if strings.HasPrefix(msg.IdentifierSlug, "_") || strings.HasSuffix(msg.IdentifierSlug, "_") || strings.Contains(msg.IdentifierSlug, "__") {
			return fmt.Errorf("invalid message identifier_slug %q (expected underscore-separated words without empty segments)", msg.IdentifierSlug)
		}
		if words := strings.Count(msg.IdentifierSlug, "_") + 1; words > 8 {
			return fmt.Errorf("invalid message identifier_slug %q (expected at most 8 underscore-separated words, got %d)", msg.IdentifierSlug, words)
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
	if (doc.SchemaVersion != 1 && doc.SchemaVersion != 2 && doc.SchemaVersion != 3) || doc.TagPrefix != tagPrefix || doc.TagLength != tagLength || strings.TrimSpace(doc.SourceLocale) == "" {
		return fmt.Errorf("unsupported manifest header: got schema_version=%d tag_prefix=%q tag_length=%d source_locale=%q (expected schema_version=1, 2 with removed_slots tombstones, or 3 with identifier_slug; tag_prefix=%q tag_length=%d and source_locale; legacy tag_prefix catalogs can be migrated with: ain convert --to i18n --layout bundle --replace)", doc.SchemaVersion, doc.TagPrefix, doc.TagLength, doc.SourceLocale, tagPrefix, tagLength)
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
	return naming.LocaleIdentifierCode(locale)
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

// originalIdentifierLanguagesAllows reports whether the target language keeps
// original Unicode identifier words; target membership comes from the
// internal/codegen registry.
func originalIdentifierLanguagesAllows(language string) bool {
	return codegen.AllowsOriginalIdentifiers(language)
}

// messageSlug derives the readable lowercase identifier words from the source
// text (up to 8 words, at most 64 runes). When allowOriginal is true and the
// source uses Unicode letters (such as CJK) the original words are kept;
// otherwise they are romanized/pinyinized to ASCII.
func messageSlug(source string, allowOriginal bool) string {
	return naming.MessageSlug(source, allowOriginal)
}

// MessageVarName returns the generated exported Go variable name for a
// message: <PRIMARY>_<UNID>_<meaningful_words>, for example
// EN_DrFj_hello_world or CN_eH3P_美好的一天 (romanized when the
// target cannot accept the original characters). The UNID is the stable tag
// suffix and appears right after the primary locale code so two references on
// the same message are easy to compare; readable words follow and are derived
// from the semantic key (or source text), bounded to at most 8 words/64 runes.
func MessageVarName(sourceLocale, source, tag string) string {
	return naming.MessageVarName(sourceLocale, source, tag)
}

// buildMessageVarName assembles <PRIMARY>_<UNID>_<slug>; the UNID keeps names
// unique even when two messages share the same readable slug.
func buildMessageVarName(localeCode, tag, slug string) string {
	return naming.BuildMessageVarName(localeCode, tag, slug)
}

// messageSlugForMessage derives the identifier slug from the semantic key
// when present (for example sync.readiness.title -> sync_readiness_title) and
// otherwise from the canonical source text. Keys are short, stable semantic
// identifiers, so keyed messages keep compact, reviewable variable names even
// when their source copy is long or duplicated across contexts. Reserved
// default.* keys strip a trailing collision hash suffix (mixed digits and
// lowercase a-f, 8 or short-limit 6/7 chars) so generated identifiers stay
// stable across edit-source/key_max_length changes without misclassifying
// source-derived remainders or date/hex-word endings.
func messageSlugForMessage(msg ManifestMessage, allowOriginal bool, keyMaxLength int) string {
	if slugKey := strings.TrimSpace(msg.Key); slugKey != "" {
		if msg.IdentifierSlug != "" && allowOriginal && strings.HasPrefix(slugKey, autoKeyNamespace) {
			return msg.IdentifierSlug
		}
		lookupKey := strings.TrimPrefix(slugKey, autoKeyNamespace)
		if !isDerivedKeyForSource(slugKey, msg.Source) {
			if strings.HasPrefix(slugKey, autoKeyNamespace) {
				sourceDerived := isDerivedKeyRemainderForAnyLimit(msg.Source, lookupKey)
				if !sourceDerived {
					if base, ok := stripAutoKeyCollisionSuffix(lookupKey, keyMaxLength); ok {
						lookupKey = base
					}
				}
				// Natural source slugs genuinely starting with item_ preserve
				// that word while the key is source-derived for any limit;
				// conforming sanitized sources and explicit/lookalike legacy
				// remainders strip the leading item_ prefix.
				if autoKeySourceSanitized(msg.Source) || !sourceDerived {
					lookupKey = stripAutoKeyItemPrefix(lookupKey)
				}
			}
			return messageSlug(lookupKey, allowOriginal)
		}
		// Source-derived keys whose slug needed the conforming "item_" prefix
		// (digit-leading/glued-numeric sources) use the key remainder so the
		// pre-edit and post-edit identifiers match even when key_max_length
		// truncates the sanitized slug. Natural source slugs genuinely starting
		// with "item_" keep the raw source slug.
		if strings.HasPrefix(slugKey, autoKeyNamespace) && autoKeySourceSanitized(msg.Source) {
			if base, ok := stripAutoKeyCollisionSuffix(lookupKey, keyMaxLength); ok {
				lookupKey = base
			}
			lookupKey = stripAutoKeyItemPrefix(lookupKey)
			return messageSlug(lookupKey, allowOriginal)
		}
	}
	// Empty keys and auto-derived source-slug keys keep the source-based slug so
	// existing generated variable names (including Unicode originals for
	// languages that support them) remain stable after key backfill.
	return messageSlug(msg.Source, allowOriginal)
}

// autoKeySourceSanitized reports whether conformingAutoKeySlug adds the
// "item_" prefix to the romanized source slug (digit-leading or glued
// word+digits).
func autoKeySourceSanitized(source string) bool {
	raw := messageSlug(source, false)
	if raw == "" {
		return false
	}
	return raw[0] < 'a' || raw[0] > 'z' || autoKeyGluedTrailingDigits.MatchString(raw)
}

// stripAutoKeyItemPrefix removes a leading conformingAutoKeySlug "item_"
// sanitization prefix from a reserved default.* key remainder. Newly written
// messages persist identifier_slug, so this structural fallback only affects
// legacy manifests without the field; treating every leading item_ remainder
// as sanitized keeps truncated glued-numeric keys (for example item_dat at
// key_max_length 8) aligned with source-derived identifiers.
func stripAutoKeyItemPrefix(remainder string) string {
	if inner, ok := strings.CutPrefix(remainder, "item_"); ok && inner != "" {
		return inner
	}
	return remainder
}

// ensureAutoIdentifierSlug persists the current source-derived identifier slug
// on reserved default.* messages so future edit-source/key_max_length changes
// keep generated variable names stable even when the original source slug
// (for example original Unicode) cannot be reconstructed from the key.
func ensureAutoIdentifierSlug(msg *ManifestMessage, keyMaxLength int) bool {
	if msg.IdentifierSlug != "" || msg.Key == "" || !strings.HasPrefix(msg.Key, autoKeyNamespace) {
		return false
	}
	probe := *msg
	slug := messageSlugForMessage(probe, true, keyMaxLength)
	if slug == "" {
		return false
	}
	msg.IdentifierSlug = slug
	return true
}

// messageVarNameForMessage builds the exported Go variable name for a
// manifest message using its key (if present) or its source text.
func messageVarNameForMessage(doc Manifest, msg ManifestMessage, keyMaxLength int) string {
	return buildMessageVarName(doc.LocaleIdentifierCode(doc.SourceLocale), msg.Tag, messageSlugForMessage(msg, originalIdentifierLanguagesAllows("go"), keyMaxLength))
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
