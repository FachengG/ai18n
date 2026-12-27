package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"unicode/utf8"

	ai18n "github.com/FachengG/ai18n"
	"github.com/FachengG/handyid"
)

func TestV107DisplaySeedRuneSafe(t *testing.T) {
	ascii40 := strings.Repeat("a", 40)
	ascii41 := strings.Repeat("a", 41)
	if got := ai18n.DisplaySeed(ascii40); got != ascii40 {
		t.Fatalf("DisplaySeed(40 ASCII) = %q", got)
	}
	if got := ai18n.DisplaySeed(ascii41); got != strings.Repeat("a", 12)+"..." {
		t.Fatalf("DisplaySeed(41 ASCII) = %q", got)
	}
	// 19 runes but 55 bytes: below the 40-character threshold, so the whole
	// seed is displayed and must remain valid UTF-8 (never byte-sliced).
	shortUnicode := "a长寿福禄寿喜财安康宁吉庆有余福满堂春"
	if !utf8.ValidString(shortUnicode) || len([]rune(shortUnicode)) != 19 || len(shortUnicode) <= 40 {
		t.Fatal("bad shortUnicode fixture")
	}
	if got := ai18n.DisplaySeed(shortUnicode); got != shortUnicode || !utf8.ValidString(got) {
		t.Fatalf("DisplaySeed(short unicode) = %q (valid=%v)", got, utf8.ValidString(got))
	}
	longUnicode := strings.Repeat("长寿福禄寿喜财安康宁吉庆有余福满堂春", 3)
	wantDisplay := string([]rune(longUnicode)[:12]) + "..."
	if got := ai18n.DisplaySeed(longUnicode); got != wantDisplay || !utf8.ValidString(got) {
		t.Fatalf("DisplaySeed(long unicode) = %q, want %q (valid=%v)", got, wantDisplay, utf8.ValidString(got))
	}
	// Truncation counts Unicode code points, not grapheme clusters: emoji and
	// ZWJ sequences may split between code points, but output stays valid UTF-8.
	emoji := strings.Repeat("😀", 41)
	if got := ai18n.DisplaySeed(emoji); got != string([]rune(emoji)[:12])+"..." || !utf8.ValidString(got) {
		t.Fatalf("DisplaySeed(emoji) = %q (valid=%v)", got, utf8.ValidString(got))
	}
	zwj := strings.Repeat("👨‍👩‍👧‍👦", 7)
	gotZWJ := ai18n.DisplaySeed(zwj)
	if !utf8.ValidString(gotZWJ) || utf8.RuneCountInString(gotZWJ) != 12+3 || gotZWJ != string([]rune(zwj)[:12])+"..." {
		t.Fatalf("DisplaySeed(ZWJ) = %q (valid=%v runes=%d)", gotZWJ, utf8.ValidString(gotZWJ), utf8.RuneCountInString(gotZWJ))
	}

	root := t.TempDir()
	work := t.TempDir()
	res := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--seed", longUnicode)
	if !utf8.ValidString(res.Stdout) || !utf8.ValidString(res.Stderr) {
		t.Fatalf("init output is not valid UTF-8: stdout=%q stderr=%q", res.Stdout, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "seed="+wantDisplay) || strings.Contains(res.Stdout, longUnicode) {
		t.Fatalf("init stdout should show rune-safe display seed: %s", res.Stdout)
	}
	if got := cliManifestSeed(t, filepath.Join(root, "backend", "i18n", "manifest.json")); got != longUnicode {
		t.Fatalf("manifest seed = %q, want full unicode seed", got)
	}
	for _, cmd := range []string{"doctor", "status"} {
		out := cliRunOK(t, work, "", "--root", root, cmd, "--json")
		if !utf8.ValidString(out.Stdout) {
			t.Fatalf("%s --json output is not valid UTF-8: %q", cmd, out.Stdout)
		}
		var payload struct {
			Seed        string `json:"seed"`
			SeedDisplay string `json:"seed_display"`
		}
		if err := json.Unmarshal([]byte(out.Stdout), &payload); err != nil {
			t.Fatalf("%s --json parse: %v", cmd, err)
		}
		if payload.Seed != longUnicode || payload.SeedDisplay != wantDisplay {
			t.Fatalf("%s --json seed fields = %q / %q, want full / %q", cmd, payload.Seed, payload.SeedDisplay, wantDisplay)
		}
	}
}

func TestV107CompactMetadataIncludesContextDescription(t *testing.T) {
	work := t.TempDir()
	for _, mode := range []string{"duplicates", "compact"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			cliInitProject(t, root, "--locale-format", "i18n", "--locale-layout", "bundle", "--metadata-comments", mode)
			batch := filepath.Join(work, "batch-"+mode+".json")
			cliWriteFile(t, batch, `[
  {"source":"Status","key":"a.status","context":"tab badge","description":"Shown in the status tab","namespace":"common","scope":"frontend","translations":{"zh-CN":"状态"}},
  {"source":"Status","key":"b.status","context":"rule status","description":"Shown in the rule list","namespace":"common","scope":"frontend","translations":{"zh-CN":"规则状态"}},
  {"source":"Unique","key":"c.unique","description":"Only once","namespace":"common","scope":"frontend","translations":{"zh-CN":"唯一"}}
]`)
			cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
			bundle := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "all.i18n"))
			lines := strings.Split(bundle, "\n")
			want := map[string][]string{
				"a.status": {`key="a.status"`, `context="tab badge"`, `namespace="common"`, `scope="frontend"`, `description="Shown in the status tab"`},
				"b.status": {`key="b.status"`, `context="rule status"`, `description="Shown in the rule list"`},
				"c.unique": {`key="c.unique"`, `description="Only once"`},
			}
			for key, fragments := range want {
				found := ""
				for _, line := range lines {
					if strings.HasPrefix(strings.TrimSpace(line), "# ai18n ") && strings.Contains(line, `key="`+key+`"`) {
						found = line
						break
					}
				}
				if found == "" {
					t.Fatalf("%s mode missing single-line metadata for %s:\n%s", mode, key, bundle)
				}
				for _, fragment := range fragments {
					if !strings.Contains(found, fragment) {
						t.Fatalf("%s mode metadata for %s missing %q: %s", mode, key, fragment, found)
					}
				}
				if strings.Contains(found, `\u003c`) || strings.Contains(found, `\u0026`) {
					t.Fatalf("%s mode metadata HTML-escaped: %s", mode, found)
				}
			}
			if got := countLinesWithPrefix(bundle, "# ai18n "); got != 3 {
				t.Fatalf("%s mode compact metadata lines = %d, want 3:\n%s", mode, got, bundle)
			}
			if strings.Contains(bundle, "# ai18n key: ") {
				t.Fatalf("%s mode unexpectedly emitted multi-line metadata:\n%s", mode, bundle)
			}
		})
	}
}

func TestV107RandomSeedProfiles(t *testing.T) {
	defaultSeed, err := ai18n.RandomSeed()
	if err != nil || !structuredSeedPattern.MatchString(defaultSeed) {
		t.Fatalf("default RandomSeed err=%v seed=%q", err, defaultSeed)
	}
	for _, profile := range []string{"basic", "custom", " BASIC ", "Custom"} {
		seed, err := ai18n.RandomSeedWithProfile(profile)
		if err != nil || !structuredSeedPattern.MatchString(seed) {
			t.Fatalf("RandomSeedWithProfile(%q) err=%v seed=%q", profile, err, seed)
		}
		codec, err := ai18n.NewTagCodec(seed)
		if err != nil || codec.MinLength() != 4 || codec.MaxLength() != 12 {
			t.Fatalf("profile %q codec err=%v bounds=%d..%d", profile, err, codec.MinLength(), codec.MaxLength())
		}
	}
	enhancedSeed, err := ai18n.RandomSeedWithProfile("enhanced")
	if err != nil || !structuredSeedPattern.MatchString(enhancedSeed) {
		t.Fatalf("RandomSeedWithProfile(enhanced) err=%v seed=%q", err, enhancedSeed)
	}
	enhanced, err := ai18n.NewTagCodec(enhancedSeed)
	if err != nil || enhanced.Seed() != enhancedSeed || enhanced.MinLength() != 4 || enhanced.MaxLength() != 16 {
		t.Fatalf("enhanced codec err=%v bounds=%d..%d", err, enhanced.MinLength(), enhanced.MaxLength())
	}
	if enhanced.TotalSlotsBig().IsInt64() {
		t.Fatalf("enhanced capacity should exceed int64, got %s", enhanced.TotalSlotsBig())
	}
	for slot := int64(1); slot <= 64; slot++ {
		tag := enhanced.TagForSlot(slot)
		if len(tag) < 4 || len(tag) > 16 {
			t.Fatalf("enhanced slot %d tag %q outside 4..16", slot, tag)
		}
		for i := 1; i < len(tag); i++ {
			if tag[i] == tag[i-1] {
				t.Fatalf("enhanced slot %d tag %q has adjacent identical characters", slot, tag)
			}
		}
		if back, ok := enhanced.SlotForTag(tag); !ok || back != slot {
			t.Fatalf("enhanced slot %d tag %q roundtrip = %d,%v", slot, tag, back, ok)
		}
	}
	for _, bad := range []string{"", "loud", "basic,enhanced"} {
		if _, err := ai18n.RandomSeedWithProfile(bad); err == nil || !strings.Contains(err.Error(), "unknown seed profile") {
			t.Fatalf("RandomSeedWithProfile(%q) error = %v", bad, err)
		}
	}

	work := t.TempDir()
	root := t.TempDir()
	res := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "enhanced")
	seed := cliManifestSeed(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	if !structuredSeedPattern.MatchString(seed) || !strings.Contains(res.Stdout, "seed="+seed[:12]+"...") {
		t.Fatalf("enhanced init seed=%q stdout=%s", seed, res.Stdout)
	}
	if !strings.Contains(res.Stdout, "(full seed stored in config and manifest)") {
		t.Fatalf("enhanced init missing full-seed hint: %s", res.Stdout)
	}
	config := cliLoadConfig(t, filepath.Join(root, ai18n.ConfigFile))
	if config.Seed != seed {
		t.Fatalf("enhanced config seed = %q, want %q", config.Seed, seed)
	}
	cliCodec, err := ai18n.NewTagCodec(seed)
	if err != nil || cliCodec.MaxLength() != 16 {
		t.Fatalf("enhanced CLI seed codec err=%v max=%d", err, cliCodec.MaxLength())
	}

	basicRoot := t.TempDir()
	basicRes := cliRunOK(t, work, "", "--root", basicRoot, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "basic")
	basicSeed := cliManifestSeed(t, filepath.Join(basicRoot, "backend", "i18n", "manifest.json"))
	if !structuredSeedPattern.MatchString(basicSeed) || !strings.Contains(basicRes.Stdout, "seed="+basicSeed[:12]+"...") {
		t.Fatalf("basic profile init seed=%q stdout=%s", basicSeed, basicRes.Stdout)
	}
	basicCodec, err := ai18n.NewTagCodec(basicSeed)
	if err != nil || basicCodec.MaxLength() != 12 {
		t.Fatalf("basic profile codec err=%v max=%d", err, basicCodec.MaxLength())
	}

	customRoot := t.TempDir()
	customRes := cliRunOK(t, work, "", "--root", customRoot, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "custom")
	customSeed := cliManifestSeed(t, filepath.Join(customRoot, "backend", "i18n", "manifest.json"))
	if !structuredSeedPattern.MatchString(customSeed) || !strings.Contains(customRes.Stdout, "seed="+customSeed[:12]+"...") {
		t.Fatalf("custom profile init seed=%q stdout=%s", customSeed, customRes.Stdout)
	}
	customCodec, err := ai18n.NewTagCodec(customSeed)
	if err != nil || customCodec.MaxLength() != 12 {
		t.Fatalf("custom profile codec err=%v max=%d", err, customCodec.MaxLength())
	}

	noRandomRoot := t.TempDir()
	noRandom := cliRun(t, work, "", "--root", noRandomRoot, "init", "--source-locale", "en-US", "--seed-profile", "enhanced")
	if noRandom.Code != 2 || !strings.Contains(noRandom.Stderr, "--seed-profile requires --random-seed") {
		t.Fatalf("seed-profile without random-seed code=%d stderr=%q", noRandom.Code, noRandom.Stderr)
	}
	if _, statErr := os.Stat(filepath.Join(noRandomRoot, "backend", "i18n", "manifest.json")); !os.IsNotExist(statErr) {
		t.Fatalf("failed init without --random-seed created manifest: %v", statErr)
	}
	badProfileRoot := t.TempDir()
	badProfile := cliRun(t, work, "", "--root", badProfileRoot, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "loud")
	if badProfile.Code != 2 || !strings.Contains(badProfile.Stderr, "--seed-profile must be basic, custom, or enhanced") {
		t.Fatalf("bad seed-profile code=%d stderr=%q", badProfile.Code, badProfile.Stderr)
	}
	if _, statErr := os.Stat(filepath.Join(badProfileRoot, "backend", "i18n", "manifest.json")); !os.IsNotExist(statErr) {
		t.Fatalf("failed init with bad profile created manifest: %v", statErr)
	}
	emptyProfileRoot := t.TempDir()
	emptyProfile := cliRun(t, work, "", "--root", emptyProfileRoot, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "")
	if emptyProfile.Code != 2 || !strings.Contains(emptyProfile.Stderr, "--seed-profile must be basic, custom, or enhanced") {
		t.Fatalf("empty seed-profile code=%d stderr=%q", emptyProfile.Code, emptyProfile.Stderr)
	}
	conflictRoot := t.TempDir()
	conflict := cliRun(t, work, "", "--root", conflictRoot, "init", "--source-locale", "en-US", "--seed", "custom-seed", "--seed-profile", "enhanced")
	if conflict.Code != 2 || !strings.Contains(conflict.Stderr, "--seed and --seed-profile cannot be used together") {
		t.Fatalf("seed+seed-profile conflict code=%d stderr=%q", conflict.Code, conflict.Stderr)
	}
	if _, statErr := os.Stat(filepath.Join(conflictRoot, "backend", "i18n", "manifest.json")); !os.IsNotExist(statErr) {
		t.Fatalf("failed init conflict created manifest: %v", statErr)
	}
}

func TestV107CanonicalHashControlChars(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	controls := make([]byte, 0, 32)
	for c := 0; c < 0x20; c++ {
		controls = append(controls, byte(c))
	}
	if _, err := m.AddBatch([]ai18n.MessageInput{
		{
			Source:       "Quote \" backslash \\ tab \t line\n emoji 😀",
			Key:          "alpha",
			Namespace:    "common",
			Translations: map[string]string{"zh-CN": "值 \" \\ " + string(controls) + " 😀 & < >"},
		},
		{
			Source:       "Second 😀",
			Key:          "beta",
			Namespace:    "common",
			Translations: map[string]string{"zh-CN": "\" \\ emoji 😀 & < >"},
		},
	}, ai18n.AddOptions{NoGenerate: true}); err != nil {
		t.Fatal(err)
	}
	path, err := m.Generate(ai18n.CodegenOptions{Language: "namespace_manifest", Output: "namespaces.json"})
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		HashFormat string `json:"locale_hash_format"`
		Namespaces []struct {
			Name         string                       `json:"name"`
			Locales      map[string]map[string]string `json:"locales"`
			LocaleHashes map[string]string            `json:"locale_hashes"`
		} `json:"namespaces"`
	}
	if err := json.Unmarshal([]byte(libReadFile(t, path)), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.HashFormat != "ai18n-cjson-v1" || len(payload.Namespaces) != 1 {
		t.Fatalf("namespace manifest payload = %+v", payload)
	}
	appendCanonical := func(b *strings.Builder, s string) {
		b.WriteByte('"')
		for i := 0; i < len(s); i++ {
			c := s[i]
			switch {
			case c == '"':
				b.WriteString(`\"`)
			case c == '\\':
				b.WriteString(`\\`)
			case c < 0x20:
				const hex = "0123456789abcdef"
				b.WriteString(`\u00`)
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0xf])
			default:
				b.WriteByte(c)
			}
		}
		b.WriteByte('"')
	}
	canonical := func(values map[string]string) string {
		keys := make([]string, 0, len(values))
		for k := range values {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			appendCanonical(&b, k)
			b.WriteByte(':')
			appendCanonical(&b, values[k])
		}
		b.WriteByte('}')
		return b.String()
	}
	ns := payload.Namespaces[0]
	for locale, values := range ns.Locales {
		canon := canonical(values)
		if strings.Contains(canon, `\u003c`) || strings.Contains(canon, `\u0026`) {
			t.Fatalf("%s canonical JSON HTML-escaped: %s", locale, canon)
		}
		sum := sha256.Sum256([]byte(canon))
		want := hex.EncodeToString(sum[:])
		if got := ns.LocaleHashes[locale]; got != want {
			t.Fatalf("locale_hash %s = %q, want %q for canonical %q", locale, got, want, canon)
		}
	}
	zh := ns.Locales["zh-CN"]
	canonZH := canonical(zh)
	for c := 0; c < 0x20; c++ {
		want := fmt.Sprintf(`\u%04x`, c)
		if !strings.Contains(canonZH, want) {
			t.Fatalf("canonical encoding missing %s for control %#x: %q", want, c, canonZH)
		}
	}
	if !strings.Contains(canonZH, `\"`) || !strings.Contains(canonZH, `\\`) || !strings.Contains(canonZH, "😀") || !strings.Contains(canonZH, "& < >") {
		t.Fatalf("unexpected canonical encoding for control/unicode fixture: %q", canonZH)
	}
	if len(zh) != 2 {
		t.Fatalf("expected two canonical entries; got %d (%q)", len(zh), canonZH)
	}
}

func TestV107DoctorJSONAlwaysIncludesSeedFields(t *testing.T) {
	root := t.TempDir()
	res := cliRun(t, t.TempDir(), "", "--root", root, "doctor", "--json")
	if res.Code != 1 {
		t.Fatalf("doctor --json on missing manifest code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(res.Stdout), &raw); err != nil {
		t.Fatalf("parse doctor JSON: %v\n%s", err, res.Stdout)
	}
	stringKeys := []string{"seed", "seed_display", "seed_kind", "seed_profile"}
	for _, key := range stringKeys {
		value, ok := raw[key]
		if !ok {
			t.Fatalf("doctor --json missing %q key on missing manifest:\n%s", key, res.Stdout)
		}
		if strings.TrimSpace(string(value)) != `""` {
			t.Fatalf("doctor --json %s = %s, want empty string", key, value)
		}
	}
	for _, key := range []string{"seed_min_length", "seed_max_length"} {
		value, ok := raw[key]
		if !ok {
			t.Fatalf("doctor --json missing %q key on missing manifest:\n%s", key, res.Stdout)
		}
		if strings.TrimSpace(string(value)) != "0" {
			t.Fatalf("doctor --json %s = %s, want 0", key, value)
		}
	}
	for _, key := range []string{"seed_checksum", "seed_readability", "seed_cryptographic"} {
		value, ok := raw[key]
		if !ok {
			t.Fatalf("doctor --json missing %q key on missing manifest:\n%s", key, res.Stdout)
		}
		if strings.TrimSpace(string(value)) != "false" {
			t.Fatalf("doctor --json %s = %s, want false", key, value)
		}
	}
}

func TestV107ScanJSXGenericsNoFalsePositive(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	libWriteFile(t, filepath.Join(root, "frontend", "src", "App.tsx"), `async function apiCall<T>(
  path: string,
  body?: unknown,
): Promise<{ data?: T }> {
  return fetch(path, { body: JSON.stringify(body) }).then((r) => r.json());
}
export function App() {
  const [view, setView] = useState<"landing" | "login">("landing");
  const [status, setStatus] = useState<Status | null>(null);
  const count = 2;
  const items = [1];
  return (
    <main>
      <button>Submit</button>
      <p>Hello <strong>world</strong></p>
      <p>After <b>bold</b> again</p>
      <div><span>Span text</span></div>
      <Component open={count < 3}>Labeled</Component>
      <Select value={useState<Option | null>(null)}>Choose</Select>
      {items.map((x) =><li>Item</li>)}
      <Comp attr={x.replace(/"/g, '')}>Quote Text</Comp>
      <Comp attr={/['"]/.test(x)}>Regex Text</Comp>
    </main>
  );
}
`)
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, w := range report.Warnings {
		if w.Kind == "jsx_text" {
			texts = append(texts, w.Text)
		}
	}
	sort.Strings(texts)
	wantTexts := []string{"After", "Choose", "Hello", "Item", "Labeled", "Quote Text", "Regex Text", "Span text", "Submit", "again", "bold", "world"}
	sort.Strings(wantTexts)
	if strings.Join(texts, ",") != strings.Join(wantTexts, ",") {
		t.Fatalf("jsx_text warnings = %v, want %v (warnings=%+v)", texts, wantTexts, report.Warnings)
	}
}

func TestV107GoSemanticKeyUsageLocations(t *testing.T) {
	work := t.TempDir()
	for _, mode := range []string{"none", "sqlite"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			if mode == "none" {
				cliInitProject(t, root, "--locations-db", "none")
			} else {
				cliInitProject(t, root)
			}
			batch := filepath.Join(work, "batch-"+mode+".json")
			cliWriteFile(t, batch, `[
  {"source":"Service ready","key":"health.ok","translations":{"zh-CN":"服务运行中"}},
  {"source":"Welcome back","key":"login.ok","translations":{"zh-CN":"欢迎回来"}},
  {"source":"Never used","key":"never.used","translations":{"zh-CN":"未使用"}}
]`)
			cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
			cliWriteFile(t, filepath.Join(root, "backend", "service.go"), `package backend

import "example.com/i18n"

func Health(locale string) string { return i18n.TranslateKey(locale, "health.ok") }

func Welcome(locale string) string { return i18n.Translate(locale, "login.ok") }

var unrelated = "not.a.message.key"
`)
			cliRunOK(t, work, "", "--root", root, "update")
			checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
			var report struct {
				Messages   int      `json:"messages"`
				Usages     int      `json:"usages"`
				Used       int      `json:"used"`
				Unused     int      `json:"unused"`
				Violations []string `json:"violations"`
			}
			if err := json.Unmarshal([]byte(checkRes.Stdout), &report); err != nil {
				t.Fatalf("parse check JSON: %v\n%s", err, checkRes.Stdout)
			}
			if len(report.Violations) != 0 || report.Messages != 3 || report.Usages != 2 || report.Used != 2 || report.Unused != 1 {
				t.Fatalf("semantic key check report = %+v", report)
			}
			manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
			doc := cliReadManifest(t, manifestPath)
			locations := map[string][]string{}
			for _, msg := range doc.Messages {
				locations[msg.Key] = msg.Locations
			}
			if got := locations["health.ok"]; len(got) != 1 || got[0] != "backend/service.go" {
				t.Fatalf("health.ok locations = %v", got)
			}
			if got := locations["login.ok"]; len(got) != 1 || got[0] != "backend/service.go" {
				t.Fatalf("login.ok locations = %v", got)
			}
			if got := locations["never.used"]; len(got) != 0 {
				t.Fatalf("never.used locations = %v, want empty", got)
			}
			if mode == "sqlite" {
				locRes := cliRunOK(t, work, "", "--root", root, "locations", "--json")
				var rows []struct {
					Tag      string `json:"tag"`
					Variable string `json:"variable"`
					File     string `json:"file"`
				}
				if err := json.Unmarshal([]byte(locRes.Stdout), &rows); err != nil {
					t.Fatalf("parse locations JSON: %v\n%s", err, locRes.Stdout)
				}
				if len(rows) != 2 {
					t.Fatalf("semantic key location rows = %+v, want 2", rows)
				}
				vars := []string{rows[0].Variable, rows[1].Variable}
				sort.Strings(vars)
				if strings.Join(vars, ",") != "key:health.ok,key:login.ok" {
					t.Fatalf("semantic key location variables = %v", vars)
				}
			}
		})
	}
}

func TestV107GoSemanticKeyLiteralContext(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root, "--locations-db", "none")
	batch := filepath.Join(work, "batch.json")
	cliWriteFile(t, batch, `[
  {"source":"All good","key":"ok","translations":{"zh-CN":"良好"}},
  {"source":"Something failed","key":"error","translations":{"zh-CN":"出错了"}},
  {"source":"Scope ready","key":"yes","translations":{"zh-CN":"范围就绪"}}
]`)
	cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
	cliWriteFile(t, filepath.Join(root, "backend", "service.go"), `package backend

import "example.com/i18n"

type Row struct {
	Value string `+"`json:\"error\"`"+`
}

var statusMap = map[string]string{"state": "error"}

var errorText = "error"
var monkey = "error"
var keyboard = "error"

func Health(locale string) string { return i18n.TranslateKey(locale, "ok") }

func Scoped(locale string) string { return i18n.TranslateForScope(locale, "frontend", "yes") }
`)
	cliWriteFile(t, filepath.Join(root, "backend", "blank.go"), `package backend

import _ "example.com/i18n"

var blankValue = "ok"
`)
	cliRunOK(t, work, "", "--root", root, "update")
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var report struct {
		Messages   int      `json:"messages"`
		Usages     int      `json:"usages"`
		Used       int      `json:"used"`
		Unused     int      `json:"unused"`
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, checkRes.Stdout)
	}
	if len(report.Violations) != 0 || report.Messages != 3 || report.Usages != 2 || report.Used != 2 || report.Unused != 1 {
		t.Fatalf("simple-key context report = %+v", report)
	}
	doc := cliReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	for _, msg := range doc.Messages {
		switch msg.Key {
		case "ok":
			if len(msg.Locations) != 1 || msg.Locations[0] != "backend/service.go" {
				t.Fatalf("ok locations = %v", msg.Locations)
			}
		case "yes":
			if len(msg.Locations) != 1 || msg.Locations[0] != "backend/service.go" {
				t.Fatalf("yes locations = %v", msg.Locations)
			}
		case "error":
			if len(msg.Locations) != 0 {
				t.Fatalf("error locations = %v, want empty (map/string/tag/identifier contexts must not count)", msg.Locations)
			}
		}
	}
}

func TestV107SemanticKeyCacheInvalidation(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root)
	batch := filepath.Join(work, "batch.json")
	cliWriteFile(t, batch, `[
  {"source":"Service ready","key":"health.ok","translations":{"zh-CN":"服务运行中"}},
  {"source":"Unused","key":"never.used","translations":{"zh-CN":"未使用"}}
]`)
	cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
	cliWriteFile(t, filepath.Join(root, "backend", "service.go"), `package backend

import "example.com/i18n"

func Health(locale string) string { return i18n.TranslateKey(locale, "health.ok") }

var futureLiteral = "future.key"
`)
	cliRunOK(t, work, "", "--root", root, "update")
	first := cliReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	for _, msg := range first.Messages {
		if msg.Key == "health.ok" && (len(msg.Locations) != 1 || msg.Locations[0] != "backend/service.go") {
			t.Fatalf("initial health.ok locations = %v", msg.Locations)
		}
	}
	// Add a message whose key already appears as a literal in the unchanged Go
	// file. The semantic-key fingerprint must invalidate the SQLite fast path
	// and reparse so the new location is recorded.
	cliRunOK(t, work, "", "--root", root, "add", "Future ready", "--key", "future.key", "--translation", "zh-CN=未来就绪", "--no-prompt", "--no-generate")
	cliRunOK(t, work, "", "--root", root, "update")
	second := cliReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	foundFuture := false
	for _, msg := range second.Messages {
		if msg.Key == "future.key" {
			foundFuture = true
			if len(msg.Locations) != 1 || msg.Locations[0] != "backend/service.go" {
				t.Fatalf("future.key locations after unchanged-file key addition = %v", msg.Locations)
			}
		}
	}
	if !foundFuture {
		t.Fatal("future.key message missing")
	}
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var report struct {
		Messages   int      `json:"messages"`
		Usages     int      `json:"usages"`
		Used       int      `json:"used"`
		Unused     int      `json:"unused"`
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &report); err != nil {
		t.Fatalf("parse check JSON: %v\n%s", err, checkRes.Stdout)
	}
	if len(report.Violations) != 0 || report.Messages != 3 || report.Usages != 2 || report.Used != 2 || report.Unused != 1 {
		t.Fatalf("cache invalidation report = %+v", report)
	}
	locRes := cliRunOK(t, work, "", "--root", root, "locations", "--json")
	var rows []struct {
		Variable string `json:"variable"`
	}
	if err := json.Unmarshal([]byte(locRes.Stdout), &rows); err != nil {
		t.Fatalf("parse locations JSON: %v\n%s", err, locRes.Stdout)
	}
	var vars []string
	for _, row := range rows {
		vars = append(vars, row.Variable)
	}
	sort.Strings(vars)
	if strings.Join(vars, ",") != "key:future.key,key:health.ok" {
		t.Fatalf("location variables after cache invalidation = %v", vars)
	}
}

func TestV107GoUnknownTranslateKeyLiteral(t *testing.T) {
	root := t.TempDir()
	work := t.TempDir()
	cliInitProject(t, root, "--locations-db", "none")
	batch := filepath.Join(work, "batch.json")
	cliWriteFile(t, batch, `[{"source":"All good","key":"health.ok","translations":{"zh-CN":"良好"}}]`)
	cliRunOK(t, work, "", "--root", root, "add", "--batch-file", batch, "--no-prompt", "--no-generate")
	cliWriteFile(t, filepath.Join(root, "backend", "service.go"), `package backend

import "example.com/i18n"

func Health(locale string) string { return i18n.TranslateKey(locale, "missing.key") }
`)
	checkRes := cliRun(t, work, "", "--root", root, "check", "--json")
	if checkRes.Code != 1 || !strings.Contains(checkRes.Stdout, "unknown message key missing.key") {
		t.Fatalf("unknown TranslateKey literal check code=%d stdout=%q stderr=%q", checkRes.Code, checkRes.Stdout, checkRes.Stderr)
	}
	upd := cliRun(t, work, "", "--root", root, "update")
	if upd.Code == 0 || !strings.Contains(upd.Stderr, "missing.key") {
		t.Fatalf("unknown TranslateKey literal update code=%d stdout=%q stderr=%q", upd.Code, upd.Stdout, upd.Stderr)
	}
}

func TestV107SeedProfileDiagnostics(t *testing.T) {
	if got := ai18n.InspectSeed(""); got.Kind != "" || got.Profile != "" || got.MinLength != 0 || got.MaxLength != 0 || got.Checksum || got.Readability || got.Cryptographic {
		t.Fatalf("InspectSeed(empty) = %+v", got)
	}
	legacy := ai18n.InspectSeed("ai18n")
	if legacy.Kind != "legacy" || legacy.Profile != "basic" || legacy.MinLength != 4 || legacy.MaxLength != 12 || legacy.Checksum || legacy.Readability || legacy.Cryptographic {
		t.Fatalf("InspectSeed(legacy) = %+v", legacy)
	}
	if got := ai18n.InspectSeed("bad.HIDSEED1.bad.bad"); got.Kind != "invalid" || got.Profile != "invalid" {
		t.Fatalf("InspectSeed(invalid structured) = %+v", got)
	}
	if got := ai18n.InspectSeed("   \t "); got.Kind != "invalid" || got.Profile != "invalid" {
		t.Fatalf("InspectSeed(whitespace) = %+v", got)
	}
	cryptoSeed, err := handyid.GenerateStructuredSeedString(handyid.CryptographicOptions())
	if err != nil {
		t.Fatalf("generate cryptographic structured seed: %v", err)
	}
	crypto := ai18n.InspectSeed(cryptoSeed)
	if crypto.Kind != "structured" || !crypto.Cryptographic || crypto.MinLength <= 0 || crypto.MaxLength < crypto.MinLength {
		t.Fatalf("InspectSeed(cryptographic) = %+v", crypto)
	}
	randomDefault, err := ai18n.RandomSeed()
	if err != nil {
		t.Fatal(err)
	}
	custom := ai18n.InspectSeed(randomDefault)
	if custom.Kind != "structured" || custom.Profile != "custom" || custom.MinLength != 4 || custom.MaxLength != 12 || custom.Checksum || !custom.Readability || custom.Cryptographic {
		t.Fatalf("InspectSeed(random default) = %+v", custom)
	}
	enhancedSeed, err := ai18n.RandomSeedWithProfile("enhanced")
	if err != nil {
		t.Fatal(err)
	}
	enhanced := ai18n.InspectSeed(enhancedSeed)
	if enhanced.Kind != "structured" || enhanced.Profile != "enhanced" || enhanced.MinLength != 4 || enhanced.MaxLength != 16 || !enhanced.Checksum || !enhanced.Readability || enhanced.Cryptographic {
		t.Fatalf("InspectSeed(enhanced random) = %+v", enhanced)
	}

	type seedDiag struct {
		Seed              string `json:"seed"`
		SeedDisplay       string `json:"seed_display"`
		SeedKind          string `json:"seed_kind"`
		SeedProfile       string `json:"seed_profile"`
		SeedMinLength     int    `json:"seed_min_length"`
		SeedMaxLength     int    `json:"seed_max_length"`
		SeedChecksum      bool   `json:"seed_checksum"`
		SeedReadability   bool   `json:"seed_readability"`
		SeedCryptographic bool   `json:"seed_cryptographic"`
	}
	checkJSON := func(t *testing.T, work, root, expectedSeed, expectedKind, expectedProfile string, minLen, maxLen int, checksum, readability bool) {
		t.Helper()
		for _, cmd := range []string{"doctor", "status"} {
			out := cliRunOK(t, work, "", "--root", root, cmd, "--json")
			var rawKeys map[string]json.RawMessage
			if err := json.Unmarshal([]byte(out.Stdout), &rawKeys); err != nil {
				t.Fatalf("%s --json parse map: %v\n%s", cmd, err, out.Stdout)
			}
			for _, key := range []string{"seed", "seed_display", "seed_kind", "seed_profile", "seed_min_length", "seed_max_length", "seed_checksum", "seed_readability", "seed_cryptographic"} {
				if _, ok := rawKeys[key]; !ok {
					t.Fatalf("%s --json missing %q key:\n%s", cmd, key, out.Stdout)
				}
			}
			var payload seedDiag
			if err := json.Unmarshal([]byte(out.Stdout), &payload); err != nil {
				t.Fatalf("%s --json parse: %v\n%s", cmd, err, out.Stdout)
			}
			if payload.Seed != expectedSeed || payload.SeedKind != expectedKind || payload.SeedProfile != expectedProfile ||
				payload.SeedMinLength != minLen || payload.SeedMaxLength != maxLen || payload.SeedChecksum != checksum ||
				payload.SeedReadability != readability || payload.SeedCryptographic {
				t.Fatalf("%s --json seed diagnostics = %+v", cmd, payload)
			}
		}
	}

	work := t.TempDir()
	defaultRoot := t.TempDir()
	defaultRes := cliInitProject(t, defaultRoot)
	if !strings.Contains(defaultRes.Stdout, "profile=basic") {
		t.Fatalf("default init stdout missing profile=basic: %s", defaultRes.Stdout)
	}
	checkJSON(t, work, defaultRoot, "ai18n", "legacy", "basic", 4, 12, false, false)

	customRoot := t.TempDir()
	customRes := cliRunOK(t, work, "", "--root", customRoot, "init", "--source-locale", "en-US", "--random-seed")
	if !strings.Contains(customRes.Stdout, "profile=custom") {
		t.Fatalf("custom init stdout missing profile=custom: %s", customRes.Stdout)
	}
	customSeed := cliManifestSeed(t, filepath.Join(customRoot, "backend", "i18n", "manifest.json"))
	checkJSON(t, work, customRoot, customSeed, "structured", "custom", 4, 12, false, true)

	enhancedRoot := t.TempDir()
	enhancedRes := cliRunOK(t, work, "", "--root", enhancedRoot, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "enhanced")
	if !strings.Contains(enhancedRes.Stdout, "profile=enhanced") {
		t.Fatalf("enhanced init stdout missing profile=enhanced: %s", enhancedRes.Stdout)
	}
	enhancedManifestSeed := cliManifestSeed(t, filepath.Join(enhancedRoot, "backend", "i18n", "manifest.json"))
	checkJSON(t, work, enhancedRoot, enhancedManifestSeed, "structured", "enhanced", 4, 16, true, true)

	explicitEnhancedRoot := t.TempDir()
	explicitRes := cliRunOK(t, work, "", "--root", explicitEnhancedRoot, "init", "--source-locale", "en-US", "--seed", enhancedStructuredSeed)
	if !strings.Contains(explicitRes.Stdout, "profile=enhanced") {
		t.Fatalf("explicit enhanced init stdout missing profile=enhanced: %s", explicitRes.Stdout)
	}
	checkJSON(t, work, explicitEnhancedRoot, enhancedStructuredSeed, "structured", "enhanced", 4, 16, true, true)
	humanDoctor := cliRunOK(t, work, "", "--root", enhancedRoot, "doctor")
	if !strings.Contains(humanDoctor.Stdout, "profile=enhanced") {
		t.Fatalf("human doctor missing profile=enhanced: %s", humanDoctor.Stdout)
	}
	humanStatus := cliRunOK(t, work, "", "--root", enhancedRoot, "status")
	if !strings.Contains(humanStatus.Stdout, "profile=enhanced") {
		t.Fatalf("human status missing profile=enhanced: %s", humanStatus.Stdout)
	}
}

func TestV107SeedDiagnosticsCryptographicAndInvalidCLI(t *testing.T) {
	type seedDiag struct {
		Seed              string `json:"seed"`
		SeedKind          string `json:"seed_kind"`
		SeedProfile       string `json:"seed_profile"`
		SeedMinLength     int    `json:"seed_min_length"`
		SeedMaxLength     int    `json:"seed_max_length"`
		SeedChecksum      bool   `json:"seed_checksum"`
		SeedReadability   bool   `json:"seed_readability"`
		SeedCryptographic bool   `json:"seed_cryptographic"`
	}
	cryptoSeed, err := handyid.GenerateStructuredSeedString(handyid.CryptographicOptions())
	if err != nil {
		t.Fatalf("generate cryptographic seed: %v", err)
	}
	wantCrypto := ai18n.InspectSeed(cryptoSeed)
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--seed", cryptoSeed)
	for _, cmd := range []string{"doctor", "status"} {
		out := cliRunOK(t, work, "", "--root", root, cmd, "--json")
		var got seedDiag
		if err := json.Unmarshal([]byte(out.Stdout), &got); err != nil {
			t.Fatalf("%s cryptographic JSON parse: %v\n%s", cmd, err, out.Stdout)
		}
		if got.Seed != cryptoSeed || got.SeedKind != wantCrypto.Kind || got.SeedProfile != wantCrypto.Profile ||
			got.SeedMinLength != wantCrypto.MinLength || got.SeedMaxLength != wantCrypto.MaxLength ||
			got.SeedChecksum != wantCrypto.Checksum || got.SeedReadability != wantCrypto.Readability || !got.SeedCryptographic {
			t.Fatalf("%s cryptographic diagnostics = %+v, want %+v", cmd, got, wantCrypto)
		}
	}

	invalidRoot := t.TempDir()
	cliInitProject(t, invalidRoot)
	manifestPath := filepath.Join(invalidRoot, "backend", "i18n", "manifest.json")
	raw := libReadFile(t, manifestPath)
	raw = strings.Replace(raw, `"seed": "ai18n"`, `"seed": "bad.HIDSEED1.bad.bad"`, 1)
	if err := os.WriteFile(manifestPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"doctor", "status"} {
		res := cliRun(t, work, "", "--root", invalidRoot, cmd, "--json")
		if cmd == "doctor" && res.Code != 1 {
			t.Fatalf("doctor invalid seed code=%d stdout=%q stderr=%q", res.Code, res.Stdout, res.Stderr)
		}
		var got seedDiag
		if err := json.Unmarshal([]byte(res.Stdout), &got); err != nil {
			t.Fatalf("%s invalid JSON parse: %v\n%s", cmd, err, res.Stdout)
		}
		if got.Seed != "bad.HIDSEED1.bad.bad" || got.SeedKind != "invalid" || got.SeedProfile != "invalid" {
			t.Fatalf("%s invalid seed diagnostics = %+v", cmd, got)
		}
	}

	// Whitespace-only manifest seeds are kept verbatim by doctor and status
	// and reported consistently as invalid.
	raw = strings.Replace(raw, `"seed": "bad.HIDSEED1.bad.bad"`, `"seed": "   "`, 1)
	if err := os.WriteFile(manifestPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"doctor", "status"} {
		res := cliRun(t, work, "", "--root", invalidRoot, cmd, "--json")
		var got seedDiag
		if err := json.Unmarshal([]byte(res.Stdout), &got); err != nil {
			t.Fatalf("%s whitespace seed JSON parse: %v\n%s", cmd, err, res.Stdout)
		}
		if got.Seed != "   " || got.SeedKind != "invalid" || got.SeedProfile != "invalid" {
			t.Fatalf("%s whitespace seed diagnostics = %+v", cmd, got)
		}
		human := cliRun(t, work, "", "--root", invalidRoot, cmd)
		if !strings.Contains(human.Stdout, "profile=invalid") {
			t.Fatalf("%s whitespace seed human output missing profile=invalid: %s", cmd, human.Stdout)
		}
	}
}
