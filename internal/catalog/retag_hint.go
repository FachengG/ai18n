package catalog

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// generatedIdentifierShape matches generated variable names of the form
// <PRIMARY>_<UNID>_<slug> for retag migration hints (for example
// EN_3Jrh_save_changes). The tag segment is intentionally broad enough to
// match stale tags from earlier catalog seeds as well as current ones.
var generatedIdentifierShape = regexp.MustCompile(`^([A-Z][A-Z0-9]*)_([A-Za-z0-9]{1,24})_(.+)$`)

const retagHintReason = "the catalog seed changed; generated variable names use the new tag"

// generatedIdentifierParts splits a generated identifier into its locale-code
// prefix and readable slug. It reports false for names that do not have the
// <PRIMARY>_<UNID>_<slug> shape.
func generatedIdentifierParts(name string) (prefix, slug string, ok bool) {
	match := generatedIdentifierShape.FindStringSubmatch(name)
	if match == nil {
		return "", "", false
	}
	return match[1], match[3], true
}

// retagCandidates returns sorted, unique current generated identifiers that
// share the stale identifier's locale-code prefix and slug but use a current
// tag. Messages with different slugs or prefixes are never suggested.
func retagCandidates(doc Manifest, stale, prefix, slug string, keyMaxLength int, nameFor func(Manifest, ManifestMessage, int) string) []string {
	seen := map[string]bool{}
	var candidates []string
	for _, msg := range doc.Messages {
		name := nameFor(doc, msg, keyMaxLength)
		if name == stale || seen[name] {
			continue
		}
		candPrefix, candSlug, ok := generatedIdentifierParts(name)
		if !ok || candPrefix != prefix || candSlug != slug {
			continue
		}
		seen[name] = true
		candidates = append(candidates, name)
	}
	sort.Strings(candidates)
	return candidates
}

// formatRetagHint appends a concise migration hint naming up to three current
// generated identifiers. It returns "" when there are no candidates.
func formatRetagHint(candidates []string) string {
	if len(candidates) == 0 {
		return ""
	}
	shown := candidates
	suffix := ""
	if len(shown) > 3 {
		shown = shown[:3]
		suffix = ", ..."
	}
	if len(candidates) == 1 {
		return fmt.Sprintf(" (did you mean %s? %s)", candidates[0], retagHintReason)
	}
	return fmt.Sprintf(" (did you mean one of %s%s? %s)", strings.Join(shown, ", "), suffix, retagHintReason)
}

// unknownGoMessageVariableLine formats an unknown Go generated-variable
// reference. The base line is unchanged when no current variable shares the
// stale variable's <PRIMARY> and <slug> (for example after a seed change
// rotated all tags); otherwise it appends a short hint naming the regenerated
// variable(s) so seed-change migrations can update references quickly.
func unknownGoMessageVariableLine(doc Manifest, file string, line int, name string, keyMaxLength int) string {
	base := fmt.Sprintf("%s:%d unknown message variable %s", file, line, name)
	prefix, slug, ok := generatedIdentifierParts(name)
	if !ok {
		return base
	}
	candidates := retagCandidates(doc, name, prefix, slug, keyMaxLength, messageVarNameForMessage)
	return base + formatRetagHint(candidates)
}

// unknownFrontendMessageVariableMessage formats an unknown frontend
// generated-variable reference with the same retag hint style as Go, using
// frontend identifier naming.
func unknownFrontendMessageVariableMessage(doc Manifest, ident string, keyMaxLength int) string {
	base := "unknown frontend message variable " + ident
	prefix, slug, ok := generatedIdentifierParts(ident)
	if !ok {
		return base
	}
	candidates := retagCandidates(doc, ident, prefix, slug, keyMaxLength, frontendIdentifier)
	return base + formatRetagHint(candidates)
}
