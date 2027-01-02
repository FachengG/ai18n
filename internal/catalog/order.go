package catalog

import (
	"bytes"
	"crypto/sha256"
	"sort"
)

// shuffledKeyLess defines the deterministic pseudo-random display order used
// by generated outputs. Keys are ordered by SHA-256(key) (with the key itself
// as a tie-breaker), so long catalogs avoid lexicographic clustering while
// every locale/language output sharing the same catalog keys uses the same
// order and regenerations remain byte-for-byte deterministic. Relative order
// of existing keys is stable when new keys are added.
func shuffledKeyLess(a, b string) bool {
	ha := sha256.Sum256([]byte(a))
	hb := sha256.Sum256([]byte(b))
	if cmp := bytes.Compare(ha[:], hb[:]); cmp != 0 {
		return cmp < 0
	}
	return a < b
}

// shuffledTagLess orders stable message tags in the deterministic shuffled
// display order.
func shuffledTagLess(a, b string) bool { return shuffledKeyLess(a, b) }

// sortMessagesShuffled sorts messages by their stable tag in the deterministic
// shuffled display order.
func sortMessagesShuffled(messages []ManifestMessage) {
	sort.SliceStable(messages, func(i, j int) bool {
		return shuffledTagLess(messages[i].Tag, messages[j].Tag)
	})
}

// shuffledKeyOrder sorts keys in place using the deterministic shuffled order.
func shuffledKeyOrder(keys []string) {
	sort.Slice(keys, func(i, j int) bool { return shuffledKeyLess(keys[i], keys[j]) })
}

// marshalOrderedStringMap renders a JSON object in the provided key order with
// the same 2-space indentation and no-HTML-escaping conventions as
// marshalIndentNoHTMLEscape (without a trailing newline).
func marshalOrderedStringMap(keys []string, values map[string]string) ([]byte, error) {
	if len(keys) == 0 {
		return []byte("{}"), nil
	}
	var b bytes.Buffer
	b.WriteString("{\n")
	for i, key := range keys {
		keyJSON, err := marshalJSONNoHTMLEscape(key)
		if err != nil {
			return nil, err
		}
		valueJSON, err := marshalJSONNoHTMLEscape(values[key])
		if err != nil {
			return nil, err
		}
		b.WriteString("  ")
		b.Write(keyJSON)
		b.WriteString(": ")
		b.Write(valueJSON)
		if i < len(keys)-1 {
			b.WriteByte(',')
		}
		b.WriteByte('\n')
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// orderedLocaleMap is a locale tag -> translation map that marshals its
// entries in an explicit shuffled order instead of Go's lexicographic map
// order. It is used by namespace_manifest so every locale object lists the
// same tags in the same deterministic order.
type orderedLocaleMap struct {
	order  []string
	values map[string]string
}

// MarshalJSON renders the locale map in its explicit shuffled key order.
func (o orderedLocaleMap) MarshalJSON() ([]byte, error) {
	return marshalOrderedStringMap(o.order, o.values)
}
