package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV111CLISelfIdentifiesAsAi18n(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()

	wantVersion := "ai18n " + cliTestVersion + "\n"
	for _, args := range [][]string{{"version"}, {"--version"}} {
		res := cliRunOK(t, work, "", args...)
		if res.Stdout != wantVersion || res.Stderr != "" {
			t.Fatalf("%v stdout=%q stderr=%q, want %q", args, res.Stdout, res.Stderr, wantVersion)
		}
	}
	versionJSON := cliRunOK(t, work, "", "version", "--json")
	if !strings.Contains(versionJSON.Stdout, `"name":"ai18n"`) {
		t.Fatalf("version --json = %q, want name ai18n", versionJSON.Stdout)
	}

	help := cliRunOK(t, work, "", "help")
	for _, want := range []string{"ai18n manages a tagged message catalog", "ai18n <command> [flags] [args]"} {
		if !strings.Contains(help.Stdout, want) {
			t.Fatalf("root help missing %q:\n%s", want, help.Stdout)
		}
	}
	for _, bad := range []string{"ain manages", "  ain <command>", "Usage: ain "} {
		if strings.Contains(help.Stdout, bad) {
			t.Fatalf("root help still contains old branding %q:\n%s", bad, help.Stdout)
		}
	}
	initHelp := cliRunOK(t, work, "", "help", "init")
	if !strings.Contains(initHelp.Stdout, "Usage: ai18n init") {
		t.Fatalf("help init missing ai18n usage:\n%s", initHelp.Stdout)
	}
	helpJSON := decodeJSONObject(t, cliRunOK(t, work, "", "help", "--json").Stdout)
	if helpJSON["name"] != "ai18n" || helpJSON["usage"] != "ai18n <command> [flags] [args]" {
		t.Fatalf("help --json name/usage = %v / %v", helpJSON["name"], helpJSON["usage"])
	}

	initRes := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US")
	if !strings.HasPrefix(initRes.Stdout, "ai18n: initialized ") {
		t.Fatalf("init output does not self-identify as ai18n: %s", initRes.Stdout)
	}
	addRes := cliRunOK(t, work, "", "--root", root, "add", "Hello", "--no-prompt")
	if !strings.HasPrefix(addRes.Stdout, `ai18n: added message DrFj "Hello"`) {
		t.Fatalf("add output does not self-identify as ai18n: %s", addRes.Stdout)
	}
	statusRes := cliRunOK(t, work, "", "--root", root, "status")
	if !strings.HasPrefix(statusRes.Stdout, "ai18n: status ") {
		t.Fatalf("status output does not self-identify as ai18n: %s", statusRes.Stdout)
	}

	bad := cliRun(t, work, "", "no-such-command")
	if bad.Code != 2 || !strings.Contains(bad.Stderr, `ai18n: unknown command "no-such-command"`) {
		t.Fatalf("unknown command code=%d stderr=%q", bad.Code, bad.Stderr)
	}
	bad = cliRun(t, work, "", "version", "extra")
	if bad.Code != 2 || !strings.Contains(bad.Stderr, "ai18n: ") || !strings.Contains(bad.Stderr, "Usage: ai18n version") {
		t.Fatalf("usage error code=%d stderr=%q", bad.Code, bad.Stderr)
	}
}

func TestV111PlainSeedBasicOnlyEndToEnd(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	initRes := cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--seed", "user-provided-seed")
	if !strings.Contains(initRes.Stdout, "seed=user-provided-seed") || !strings.Contains(initRes.Stdout, "profile=basic") {
		t.Fatalf("custom plain seed init stdout = %s", initRes.Stdout)
	}
	addRes := cliRunOK(t, work, "", "--root", root, "add", "Hello", "--no-prompt")
	codec, err := ai18n.NewTagCodec("user-provided-seed")
	if err != nil {
		t.Fatal(err)
	}
	if want := `"Hello"`; !strings.Contains(addRes.Stdout, "message "+codec.TagForSlot(1)+" "+want) {
		t.Fatalf("add under user seed = %s, want tag %s", addRes.Stdout, codec.TagForSlot(1))
	}
	checkRes := cliRunOK(t, work, "", "--root", root, "check")
	if !strings.HasPrefix(checkRes.Stdout, "ai18n: ok ") {
		t.Fatalf("check output = %s", checkRes.Stdout)
	}
	for _, cmd := range []string{"doctor", "status"} {
		out := cliRunOK(t, work, "", "--root", root, cmd, "--json")
		var payload struct {
			Seed              string `json:"seed"`
			SeedKind          string `json:"seed_kind"`
			SeedProfile       string `json:"seed_profile"`
			SeedMinLength     int    `json:"seed_min_length"`
			SeedMaxLength     int    `json:"seed_max_length"`
			SeedChecksum      bool   `json:"seed_checksum"`
			SeedReadability   bool   `json:"seed_readability"`
			SeedCryptographic bool   `json:"seed_cryptographic"`
		}
		if err := json.Unmarshal([]byte(out.Stdout), &payload); err != nil {
			t.Fatalf("%s --json parse: %v", cmd, err)
		}
		if payload.Seed != "user-provided-seed" || payload.SeedKind != "legacy" || payload.SeedProfile != "basic" ||
			payload.SeedMinLength != 4 || payload.SeedMaxLength != 12 ||
			payload.SeedChecksum || payload.SeedReadability || payload.SeedCryptographic {
			t.Fatalf("%s diagnostics = %+v", cmd, payload)
		}
	}

	randomRoot := t.TempDir()
	randomRes := cliRunOK(t, work, "", "--root", randomRoot, "init", "--source-locale", "en-US", "--random-seed")
	randomSeed := cliManifestSeed(t, filepath.Join(randomRoot, "backend", "i18n", "manifest.json"))
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(randomSeed) {
		t.Fatalf("random seed %q is not 32 lowercase hex chars", randomSeed)
	}
	if !strings.Contains(randomRes.Stdout, "seed="+randomSeed) || !strings.Contains(randomRes.Stdout, "profile=basic") {
		t.Fatalf("random seed init stdout = %s", randomRes.Stdout)
	}

	structuredRoot := t.TempDir()
	structured := cliRun(t, work, "", "--root", structuredRoot, "init", "--source-locale", "en-US", "--seed", enhancedStructuredSeed)
	if structured.Code != 1 || structured.Stdout != "" || !strings.Contains(structured.Stderr, "Structured Seeds are not supported") {
		t.Fatalf("structured seed init code=%d stdout=%q stderr=%q", structured.Code, structured.Stdout, structured.Stderr)
	}
	if entries, err := os.ReadDir(structuredRoot); err != nil || len(entries) != 0 {
		t.Fatalf("structured seed init created files: %v err=%v", entries, err)
	}

	profileRoot := t.TempDir()
	profile := cliRun(t, work, "", "--root", profileRoot, "init", "--source-locale", "en-US", "--random-seed", "--seed-profile", "enhanced")
	if profile.Code != 2 || !strings.Contains(profile.Stderr, "seed-profile") {
		t.Fatalf("seed-profile flag code=%d stderr=%q", profile.Code, profile.Stderr)
	}
	help := cliRunOK(t, work, "", "help", "init")
	if strings.Contains(help.Stdout, "--seed-profile") {
		t.Fatalf("help init still documents --seed-profile:\n%s", help.Stdout)
	}
}
