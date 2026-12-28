package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// assignMissingKeys deterministically assigns semantic keys to manifest
// messages that do not have one yet. Existing keys and message order are
// preserved. The derived key is the source-text slug (so generated variable
// names stay stable when the slug matches the existing source-based name); if
// that key is already used by a different message identity, a short stable
// hash of the source and context is appended. Identical unkeyed
// source+context duplicates derive the same key so validateManifest still
// rejects them as duplicate keys.
func assignMissingKeys(doc *Manifest) bool {
	used := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		if msg.Key != "" {
			used[msg.Key] = messageIdentity(msg)
		}
	}
	changed := false
	for i := range doc.Messages {
		msg := &doc.Messages[i]
		if msg.Key != "" {
			continue
		}
		identity := messageIdentity(*msg)
		key := deriveMissingKey(*msg, identity, used)
		msg.Key = key
		if _, exists := used[key]; !exists {
			used[key] = identity
		}
		changed = true
	}
	return changed
}

func messageIdentity(msg ManifestMessage) string {
	return msg.Source + "\x00" + msg.Context
}

func derivedKeyBase(source string) string {
	slug := messageSlug(source, false)
	if slug == "" {
		return "message"
	}
	return slug
}

// isDerivedKeyForSource reports whether key is an automatically derived key for
// source: the source slug by itself or that slug with a collision-disambiguating
// 8-hex suffix. Such keys keep source-based variable slugs so generated
// variable names remain stable across backfill.
func isDerivedKeyForSource(key, source string) bool {
	base := derivedKeyBase(source)
	if key == base {
		return true
	}
	if !strings.HasPrefix(key, base+"_") || len(key) != len(base)+1+8 {
		return false
	}
	_, err := hex.DecodeString(key[len(base)+1:])
	return err == nil
}

func deriveMissingKey(msg ManifestMessage, identity string, used map[string]string) string {
	slug := derivedKeyBase(msg.Source)
	if existing, exists := used[slug]; !exists || existing == identity {
		// Same identity duplicate: return the same key so validation reports a
		// duplicate-key error instead of silently inventing two keys.
		return slug
	}
	sum := sha256.Sum256([]byte(identity))
	suffix := hex.EncodeToString(sum[:4])
	candidate := slug + "_" + suffix
	if existing, exists := used[candidate]; !exists || existing == identity {
		return candidate
	}
	base := candidate
	for n := 2; ; n++ {
		candidate = fmt.Sprintf("%s_%d", base, n)
		if _, exists := used[candidate]; !exists {
			return candidate
		}
	}
}
