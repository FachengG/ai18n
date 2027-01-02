package catalog

import (
	"strings"
	"testing"
)

func TestDeriveMissingKeyCollisionSuffixAlwaysMixed(t *testing.T) {
	for _, tc := range []struct {
		name    string
		source  string
		context string
		limit   int
		usedKey string
	}{
		{
			// First SHA-256 slice for this identity is digit-only; deriveMissingKey
			// must rehash until the suffix mixes digits and a-f letters.
			name:    "all digit first hash",
			source:  "Collision source",
			context: "c23",
			usedKey: "default.collision_source",
		},
		{
			// First SHA-256 slice for this identity is all a-f letters.
			name:    "all letter first hash",
			source:  "Collision source",
			context: "c572",
			usedKey: "default.collision_source",
		},
		{
			// key_max_length 8 uses a 6-char suffix after a one-rune base.
			name:    "short limit digit first hash",
			source:  "Collision source",
			context: "c19",
			limit:   8,
			usedKey: "default.collisio",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg := ManifestMessage{Source: tc.source, Context: tc.context}
			identity := messageIdentity(msg)
			used := map[string]string{tc.usedKey: "other-identity"}
			key := deriveMissingKey(msg, identity, used, tc.limit)
			if !strings.HasPrefix(key, autoKeyNamespace) {
				t.Fatalf("deriveMissingKey = %q, want default.* namespace", key)
			}
			remainder := strings.TrimPrefix(key, autoKeyNamespace)
			if tc.limit > 0 {
				if runes := []rune(remainder); len(runes) > tc.limit {
					t.Fatalf("deriveMissingKey = %q exceeds limit %d", key, tc.limit)
				}
			}
			base, ok := stripAutoKeyCollisionSuffix(remainder, tc.limit)
			if !ok {
				t.Fatalf("deriveMissingKey = %q suffix not recognizable as mixed collision hash", key)
			}
			suffix := remainder[len(base)+1:]
			if !mixedLowerHex(suffix) {
				t.Fatalf("deriveMissingKey = %q suffix %q is not mixed lower hex", key, suffix)
			}
		})
	}
}

func TestStripAutoKeyCollisionSuffixConfiguredLimits(t *testing.T) {
	for _, tc := range []struct {
		remainder string
		limit     int
		wantBase  string
		wantOK    bool
	}{
		{"a_1a2b3c", 0, "a_1a2b3c", false},    // 6-hex short form at default limit 64
		{"a_abc123", 8, "a", true},            // key_max_length 8 short suffix
		{"a_aabc123", 10, "a_aabc123", false}, // 7-hex short form at limit 10
		{"a_aabc123", 0, "a_aabc123", false},  // 7-hex short form at default limit
		{"a_aabc123", 9, "a", true},           // key_max_length 9 short suffix
		{"collision_source_9e4a6d6d", 0, "collision_source", true},
	} {
		base, ok := stripAutoKeyCollisionSuffix(tc.remainder, tc.limit)
		if ok != tc.wantOK || base != tc.wantBase {
			t.Errorf("stripAutoKeyCollisionSuffix(%q, %d) = (%q, %v), want (%q, %v)", tc.remainder, tc.limit, base, ok, tc.wantBase, tc.wantOK)
		}
	}
}

func TestIsDerivedKeyRemainderForAnyLimit(t *testing.T) {
	source := "The 2024abcd report"
	base := conformingAutoKeySlug(messageSlug(source, false))
	for _, limit := range []int{8, 12, 64} {
		remainder := derivedKeyBaseFromSlug(base, limit)
		if !isDerivedKeyRemainderForAnyLimit(source, remainder) {
			t.Fatalf("limit %d remainder %q not recognized from source %q", limit, remainder, source)
		}
	}
	if isDerivedKeyRemainderForAnyLimit(source, "the_2024abcd_other") {
		t.Fatalf("unrelated remainder wrongly recognized as derived")
	}
}

func TestValidateMessageIdentifierSlug(t *testing.T) {
	for _, valid := range []string{"hello_world", "x1", "保存更改", "2024_test", "a_b_c_d_e_f_g_h", strings.Repeat("a", 64)} {
		if err := validateMessageMetadata(ManifestMessage{Key: "default.source", IdentifierSlug: valid}); err != nil {
			t.Errorf("valid identifier_slug %q rejected: %v", valid, err)
		}
	}
	for _, invalid := range []string{
		"hello-world", "hello world", "a.b", strings.Repeat("a", 65), "a\x00b",
		"Uppercase", "_leading", "trailing_", "double__underscore", "a_b_c_d_e_f_g_h_i_j",
	} {
		if err := validateMessageMetadata(ManifestMessage{Key: "default.source", IdentifierSlug: invalid}); err == nil {
			t.Errorf("invalid identifier_slug %q accepted", invalid)
		}
	}
	if err := validateMessageMetadata(ManifestMessage{Key: "settings.hello_world", IdentifierSlug: "custom_slug"}); err == nil || !strings.Contains(err.Error(), "default.") {
		t.Errorf("identifier_slug on non-default key error = %v", err)
	}
}

func TestMessageSlugForLegacyFieldlessManifest(t *testing.T) {
	for _, tc := range []struct {
		name     string
		msg      ManifestMessage
		limit    int
		wantSlug string
	}{
		{"unicode source match", ManifestMessage{Source: "保存更改", Key: "default.bao_cun_geng_gai"}, 0, "保存更改"},
		{"truncated sanitized item", ManifestMessage{Source: "data12", Key: "default.item_dat"}, 8, "dat"},
		{"natural item source match", ManifestMessage{Source: "Item x1", Key: "default.item_x1"}, 0, "item_x1"},
		{"natural item after edit", ManifestMessage{Source: "Changed copy", Key: "default.item_x1"}, 0, "x1"},
		{"mixed lookalike source match", ManifestMessage{Source: "Release 2024abcd", Key: "default.release_2024abcd"}, 0, "release_2024abcd"},
		{"mixed lookalike after edit", ManifestMessage{Source: "Changed copy", Key: "default.release_2024abcd"}, 0, "release"},
		{"short lookalike after edit at default", ManifestMessage{Source: "Changed copy", Key: "default.a_abc1234"}, 0, "a_abc1234"},
		{"short suffix stripped at limit 8", ManifestMessage{Source: "Changed copy", Key: "default.a_a1c101"}, 8, "a"},
		{"short suffix stripped at limit 9", ManifestMessage{Source: "Changed copy", Key: "default.a_a1c1012"}, 9, "a"},
		{"short suffix kept at default", ManifestMessage{Source: "Changed copy", Key: "default.a_a1c1012"}, 0, "a_a1c1012"},
	} {
		if got := messageSlugForMessage(tc.msg, true, tc.limit); got != tc.wantSlug {
			t.Errorf("%s: messageSlugForMessage(%+v, true, %d) = %q, want %q", tc.name, tc.msg, tc.limit, got, tc.wantSlug)
		}
	}
}
