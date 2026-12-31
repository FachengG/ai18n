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
func assignMissingKeys(doc *Manifest, keyMaxLength int) bool {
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
		key := deriveMissingKey(*msg, identity, used, keyMaxLength)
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
	return derivedKeyBaseWithLimit(source, defaultKeyMaxLength)
}

const defaultKeyMaxLength = 64

// derivedKeyBaseWithLimit derives the auto-key slug for source and truncates
// it to keyMaxLength runes when a positive limit is configured (default 64).
func derivedKeyBaseWithLimit(source string, keyMaxLength int) string {
	slug := messageSlug(source, false)
	if slug == "" {
		return "message"
	}
	if keyMaxLength <= 0 {
		keyMaxLength = defaultKeyMaxLength
	}
	runes := []rune(slug)
	if len(runes) > keyMaxLength {
		slug = strings.TrimRight(string(runes[:keyMaxLength]), "_")
		if slug == "" {
			slug = "message"
		}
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

func deriveMissingKey(msg ManifestMessage, identity string, used map[string]string, keyMaxLength int) string {
	limit := keyMaxLength
	if limit <= 0 {
		limit = defaultKeyMaxLength
	}
	slug := derivedKeyBaseWithLimit(msg.Source, limit)
	if existing, exists := used[slug]; !exists || existing == identity {
		// Same identity duplicate: return the same key so validation reports a
		// duplicate-key error instead of silently inventing two keys.
		return slug
	}
	// Collision keys are also bounded by key_max_length: keep a short hash
	// suffix and truncate the readable base so base + "_" + suffix fits.
	suffixLen := 8
	if limit-1-suffixLen < 1 {
		suffixLen = limit - 2
		if suffixLen < 1 {
			suffixLen = 1
		}
	}
	baseLen := limit - 1 - suffixLen
	if baseLen < 0 {
		baseLen = 0
	}
	base := slug
	if baseLen > 0 {
		runes := []rune(base)
		if len(runes) > baseLen {
			base = strings.TrimRight(string(runes[:baseLen]), "_")
		}
	} else {
		base = ""
	}
	for n := 0; ; n++ {
		input := identity
		if n > 0 {
			input = fmt.Sprintf("%s#%d", identity, n)
		}
		sum := sha256.Sum256([]byte(input))
		hexsum := hex.EncodeToString(sum[:])
		if suffixLen > len(hexsum) {
			suffixLen = len(hexsum)
		}
		candidate := hexsum[:suffixLen]
		if base != "" {
			candidate = base + "_" + candidate
		}
		if existing, exists := used[candidate]; !exists || existing == identity {
			return candidate
		}
	}
}
