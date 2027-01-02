package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestStrictKeyConventionCLI(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)

	invalid := map[string]string{
		"yes":                 "hierarchical dotted",
		"bad":                 "hierarchical dotted",
		"views.camelCase.key": "invalid segment",
		"views.Bad.key":       "invalid segment",
		"views.trailing1":     "glued word+digits",
		"3_days.bad":          "invalid segment",
		"common..x":           "invalid segment",
		"domain.Label":        "invalid segment",
		"default.custom":      "reserved",
	}
	for key, wantErr := range invalid {
		res := cliRun(t, work, "", "--root", root, "add", "Source "+key, "--key", key, "--dry-run", "--json")
		if res.Code == 0 || res.Stdout != "" || !strings.Contains(res.Stderr, wantErr) || !strings.Contains(res.Stderr, "--allow-legacy-key") {
			t.Fatalf("invalid key %q: code=%d stdout=%q stderr=%q, want error containing %q and escape hint", key, res.Code, res.Stdout, res.Stderr, wantErr)
		}
	}
	// Valid explicit dotted snake_case key succeeds.
	good := cliRunOK(t, work, "", "--root", root, "add", "Good key", "--key", "settings.good_key", "--dry-run", "--json")
	var goodInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(good.Stdout), &goodInfo); err != nil || goodInfo.Key != "settings.good_key" || !strings.Contains(goodInfo.VarName, "_settings_good_key") {
		t.Fatalf("good key info = %+v err=%v stdout=%s", goodInfo, err, good.Stdout)
	}
	// Omitting --key auto-derives a conforming dotted default.<slug> key while
	// preserving the source-slug variable name.
	auto := cliRunOK(t, work, "", "--root", root, "add", "Auto derived label", "--dry-run", "--json")
	var autoInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(auto.Stdout), &autoInfo); err != nil || autoInfo.Key != "default.auto_derived_label" || autoInfo.VarName != "EN_DrFj_auto_derived_label" {
		t.Fatalf("auto info = %+v err=%v stdout=%s", autoInfo, err, auto.Stdout)
	}
	// Escape hatch allows explicit legacy keys for migration/compatibility.
	legacy := cliRunOK(t, work, "", "--root", root, "add", "Legacy source", "--key", "legacy_key", "--allow-legacy-key", "--json")
	var legacyInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(legacy.Stdout), &legacyInfo); err != nil || legacyInfo.Key != "legacy_key" {
		t.Fatalf("legacy info = %+v err=%v stdout=%s", legacyInfo, err, legacy.Stdout)
	}
	// Re-adding an existing legacy source without --key stays idempotent.
	again := cliRunOK(t, work, "", "--root", root, "add", "Legacy source", "--json")
	var againInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(again.Stdout), &againInfo); err != nil || !againInfo.Existed || againInfo.Tag != legacyInfo.Tag || againInfo.Key != "legacy_key" {
		t.Fatalf("idempotent legacy add info = %+v err=%v stdout=%s", againInfo, err, again.Stdout)
	}

	// strict_keys: false opts a project into the legacy explicit-key policy.
	root2 := t.TempDir()
	work2 := t.TempDir()
	cliInitProject(t, root2)
	cfgPath := filepath.Join(root2, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	strictFalse := false
	cfg.StrictKeys = &strictFalse
	cliSaveConfig(t, cfgPath, cfg)
	legacyCfg := cliRunOK(t, work2, "", "--root", root2, "add", "Legacy config key", "--key", "views.camelCase.key", "--dry-run", "--json")
	var legacyCfgInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(legacyCfg.Stdout), &legacyCfgInfo); err != nil || legacyCfgInfo.Key != "views.camelCase.key" {
		t.Fatalf("strict_keys=false info = %+v err=%v stdout=%s", legacyCfgInfo, err, legacyCfg.Stdout)
	}
}

func TestStrictKeyBatchRenameInlineAndDiagnostics(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)

	add := cliRunOK(t, work, "", "--root", root, "add", "Hello", "--key", "legacy_hello", "--allow-legacy-key", "--translation", "zh-CN=你好", "--json")
	var info ai18n.MessageInfo
	if err := json.Unmarshal([]byte(add.Stdout), &info); err != nil || info.Tag == "" {
		t.Fatalf("add legacy: %v %s", err, add.Stdout)
	}
	// Exact documented inline batch JSON rename works and preserves tag/translation.
	rename := cliRunOK(t, work, "", "--root", root, "add", "--batch-file",
		`[{"tag":"`+info.Tag+`","key":"common.hello"}]`, "--no-generate", "--json")
	var report ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(rename.Stdout), &report); err != nil {
		t.Fatalf("parse rename report: %v\n%s", err, rename.Stdout)
	}
	if report.Total != 1 || report.Existing != 1 || report.Added != 0 || len(report.Items) != 1 ||
		report.Items[0].Tag != info.Tag || report.Items[0].Key != "common.hello" ||
		len(report.Mappings) != 1 || report.Mappings[0].Key != "common.hello" || report.Mappings[0].Tag != info.Tag {
		t.Fatalf("rename report = %+v", report)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	if msg := cliManifestMessageFor(t, manifestPath, "Hello"); msg.Key != "common.hello" || msg.Tag != info.Tag {
		t.Fatalf("manifest after inline rename = %+v", msg)
	}
	if got := cliReadJSONMap(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"))[info.Tag]; got != "你好" {
		t.Fatalf("translation after rename = %q", got)
	}
	// Invalid rename target is rejected without mutating the manifest.
	before := libReadFile(t, manifestPath)
	badRename := cliRun(t, work, "", "--root", root, "add", "--batch-file",
		`[{"tag":"`+info.Tag+`","key":"views.camelCase.key"}]`, "--no-generate", "--json")
	if badRename.Code == 0 || !strings.Contains(badRename.Stderr, "invalid segment") || !strings.Contains(badRename.Stderr, "--allow-legacy-key") {
		t.Fatalf("bad rename code=%d stderr=%q", badRename.Code, badRename.Stderr)
	}
	if after := libReadFile(t, manifestPath); after != before {
		t.Fatalf("bad rename mutated manifest")
	}
	// stdin batch input works with "-".
	stdinAdd := cliRunOK(t, work, `[{"source":"From stdin","key":"common.from_stdin"}]`+"\n", "--root", root, "add", "--batch-file", "-", "--dry-run", "--json")
	var stdinReport ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(stdinAdd.Stdout), &stdinReport); err != nil || len(stdinReport.Items) != 1 || stdinReport.Items[0].Key != "common.from_stdin" {
		t.Fatalf("stdin batch report = %+v err=%v stdout=%s", stdinReport, err, stdinAdd.Stdout)
	}

	// Legacy nonconforming keys remain readable and visible in check/doctor.
	cliRunOK(t, work, "", "--root", root, "add", "Bare legacy", "--key", "yes", "--allow-legacy-key", "--translation", "zh-CN=裸", "--json")
	cliRunOK(t, work, "", "--root", root, "add", "Camel legacy", "--key", "views.camelCase.key", "--allow-legacy-key", "--translation", "zh-CN=驼峰", "--json")
	cliRunOK(t, work, "", "--root", root, "add", "Good key", "--key", "views.good_key", "--translation", "zh-CN=良好", "--json")
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check struct {
		OK                    bool     `json:"ok"`
		NonconformingKeyCount int      `json:"nonconforming_key_count"`
		NonconformingKeys     []string `json:"nonconforming_keys"`
		Violations            []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse check: %v\n%s", err, checkRes.Stdout)
	}
	if !check.OK || check.NonconformingKeyCount != 2 || strings.Join(check.NonconformingKeys, ",") != "views.camelCase.key,yes" {
		t.Fatalf("check report = %+v", check)
	}
	doctorRes := cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	var doctor struct {
		OK                    bool     `json:"ok"`
		NonconformingKeyCount int      `json:"nonconforming_key_count"`
		NonconformingKeys     []string `json:"nonconforming_keys"`
		Warnings              []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &doctor); err != nil {
		t.Fatalf("parse doctor: %v\n%s", err, doctorRes.Stdout)
	}
	joinedWarn := strings.Join(doctor.Warnings, "\n")
	if !doctor.OK || doctor.NonconformingKeyCount != 2 || len(doctor.NonconformingKeys) != 2 ||
		!strings.Contains(joinedWarn, "do not follow the hierarchical dotted lowercase snake_case convention") {
		t.Fatalf("doctor report = %+v", doctor)
	}
}

func TestAgentReadRelativePathAndNoConfig(t *testing.T) {
	empty := t.TempDir()
	work := t.TempDir()
	for _, topic := range []string{
		"./docs/coding-i18n.md",
		`.\docs\coding-i18n.md`,
		"./coding-i18n",
		"docs/./coding-i18n.md",
		"./docs/./coding-i18n.md",
		"./docs/agents/../coding-i18n.md",
	} {
		res := cliRunOK(t, work, "", "agent-read", topic)
		if !strings.Contains(res.Stdout, "# i18n coding guide") {
			t.Fatalf("agent-read %q stdout = %q", topic, res.Stdout)
		}
	}
	agentsDoc := cliRunOK(t, work, "", "agent-read", "docs/agents/./README.md")
	if !strings.Contains(agentsDoc.Stdout, "# Using ai18n with AI coding agents") {
		t.Fatalf("docs/agents/./README.md stdout = %q", agentsDoc.Stdout)
	}
	vueJSON := cliRunOK(t, work, "", "agent-read", "./docs/vue-standard.md", "--json")
	var doc struct {
		Topic   string `json:"topic"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(vueJSON.Stdout), &doc); err != nil || doc.Topic != "vue-standard" || !strings.Contains(doc.Content, "Every catalog key MUST be a dotted path") {
		t.Fatalf("agent-read vue-standard json = %+v err=%v", doc, err)
	}
	// No project config in the directory; agent-read still succeeds.
	if _, err := os.Stat(filepath.Join(empty, ai18n.ConfigFile)); err == nil {
		t.Fatalf("unexpected config in empty dir")
	}
	noConfig := cliRunOK(t, empty, "", "agent-read", "vue-standard", "--json")
	if !strings.Contains(noConfig.Stdout, `"topic":"vue-standard"`) {
		t.Fatalf("no-config agent-read stdout = %s", noConfig.Stdout)
	}
}

func TestStrictKeyManagerLibraryMode(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	m.StrictKeys = true
	if _, err := m.AddMessage(ai18n.MessageInput{Source: "Bad", Key: "views.camelCase.key"}); err == nil || !strings.Contains(err.Error(), "invalid segment") {
		t.Fatalf("strict manager invalid key error = %v", err)
	}
	// Omitted key auto-derives a conforming dotted default.<slug>.
	info, err := m.AddMessage(ai18n.MessageInput{Source: "Auto label", Translations: map[string]string{"zh-CN": "自动标签"}})
	if err != nil || info.Key != "default.auto_label" || info.VarName != "EN_DrFj_auto_label" {
		t.Fatalf("strict manager auto key = %+v err=%v", info, err)
	}
	good, err := m.AddMessage(ai18n.MessageInput{Source: "Good", Key: "views.good_key", Translations: map[string]string{"zh-CN": "良好"}})
	if err != nil || good.Key != "views.good_key" {
		t.Fatalf("strict manager good key = %+v err=%v", good, err)
	}
	legacy, err := m.AddMessageWithOptions(ai18n.MessageInput{Source: "Legacy", Key: "yes", Translations: map[string]string{"zh-CN": "旧"}}, ai18n.AddOptions{AllowLegacyKey: true})
	if err != nil || legacy.Key != "yes" {
		t.Fatalf("allow legacy info = %+v err=%v", legacy, err)
	}
	check, err := m.Check()
	if err != nil || !check.OK || check.NonconformingKeyCount != 1 || strings.Join(check.NonconformingKeys, ",") != "yes" {
		t.Fatalf("strict manager check = %+v err=%v", check, err)
	}
}

func TestStrictKeyAutoDerivedConformingEdgeSourcesAndPrettyBatch(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)

	// Common numeric sources and collision suffixes must all produce conforming
	// dotted default.<slug> keys (no nonconforming diagnostics).
	for _, tc := range []struct {
		source  string
		context string
	}{
		{"Step 1", ""},
		{"2 days", ""},
		{"Version2", ""},
		{"Collision source", "one"},
		{"Collision source", "two"},
	} {
		args := []string{"add", tc.source}
		if tc.context != "" {
			args = append(args, "--context", tc.context)
		}
		cliRunOK(t, work, "", append([]string{"--root", root}, append(args, "--json")...)...)
	}
	// Explicit reserved default.* key is rejected unless --allow-legacy-key.
	badReserved := cliRun(t, work, "", "--root", root, "add", "Reserved explicit", "--key", "default.explicit", "--dry-run", "--json")
	if badReserved.Code == 0 || !strings.Contains(badReserved.Stderr, "reserved") || !strings.Contains(badReserved.Stderr, "--allow-legacy-key") {
		t.Fatalf("reserved default.* key: code=%d stderr=%q", badReserved.Code, badReserved.Stderr)
	}
	cliRunOK(t, work, "", "--root", root, "add", "Reserved explicit", "--key", "default.explicit", "--allow-legacy-key", "--dry-run", "--json")

	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check struct {
		NonconformingKeyCount int      `json:"nonconforming_key_count"`
		NonconformingKeys     []string `json:"nonconforming_keys"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse check: %v\n%s", err, checkRes.Stdout)
	}
	if check.NonconformingKeyCount != 0 || len(check.NonconformingKeys) != 0 {
		t.Fatalf("auto-derived keys nonconforming: %+v", check)
	}
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	wantKeys := map[string]bool{
		"default.step_1":        true,
		"default.item_2_days":   true,
		"default.item_version2": true,
	}
	keys := map[string]bool{}
	for _, msg := range doc.Messages {
		keys[msg.Key] = true
	}
	for k := range wantKeys {
		if !keys[k] {
			t.Fatalf("auto-derived key %q missing; keys=%v", k, keys)
		}
	}

	// Pretty-printed inline JSON object and pretty JSON file object are accepted.
	prettyInline := "{\n  \"source\": \"Pretty inline\",\n  \"key\": \"common.pretty_inline\"\n}"
	res := cliRunOK(t, work, "", "--root", root, "add", "--batch-file", prettyInline, "--dry-run", "--json")
	var report ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil || len(report.Items) != 1 || report.Items[0].Key != "common.pretty_inline" {
		t.Fatalf("pretty inline batch = %+v err=%v stdout=%s", report, err, res.Stdout)
	}
	prettyFile := filepath.Join(work, "pretty.json")
	cliWriteFile(t, prettyFile, prettyInline)
	res = cliRunOK(t, work, "", "--root", root, "add", "--batch-file", prettyFile, "--dry-run", "--json")
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil || len(report.Items) != 1 || report.Items[0].Key != "common.pretty_inline" {
		t.Fatalf("pretty file batch = %+v err=%v stdout=%s", report, err, res.Stdout)
	}
}

func TestStrictKeyReservedNamespaceWriteTimePolicy(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	// Explicit default.* keys are rejected for new/renamed keys in strict mode.
	cliRunOK(t, work, "", "--root", root, "add", "Reserved legacy", "--key", "default.custom", "--allow-legacy-key", "--translation", "zh-CN=保留", "--scope", "frontend", "--json")
	cliRunOK(t, work, "", "--root", root, "add", "Reserved hash", "--key", "default.hello_deadbeef", "--allow-legacy-key", "--translation", "zh-CN=哈希", "--scope", "frontend", "--json")
	autoAdd := cliRunOK(t, work, "", "--root", root, "add", "Auto custom", "--translation", "zh-CN=自动", "--scope", "frontend", "--json")
	var autoInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(autoAdd.Stdout), &autoInfo); err != nil || autoInfo.Tag == "" {
		t.Fatalf("parse auto add: %v\n%s", err, autoAdd.Stdout)
	}
	// Tag-targeted batch rename targets may not enter the reserved default.*
	// namespace and must not mutate the manifest on rejection.
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	beforeRename := libReadFile(t, manifestPath)
	badRename := cliRun(t, work, "", "--root", root, "add", "--batch-file",
		`[{"tag":"`+autoInfo.Tag+`","key":"default.bad_rename"}]`, "--no-generate", "--json")
	if badRename.Code == 0 || !strings.Contains(badRename.Stderr, "reserved") || !strings.Contains(badRename.Stderr, "--allow-legacy-key") {
		t.Fatalf("reserved batch rename: code=%d stderr=%q", badRename.Code, badRename.Stderr)
	}
	if afterRename := libReadFile(t, manifestPath); afterRename != beforeRename {
		t.Fatalf("rejected reserved batch rename mutated manifest")
	}
	// Read-only diagnostics check grammar only; legacy grammar-valid default.*
	// keys and auto-derived default.* keys are not reclassified.
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check struct {
		NonconformingKeyCount int      `json:"nonconforming_key_count"`
		NonconformingKeys     []string `json:"nonconforming_keys"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse check: %v\n%s", err, checkRes.Stdout)
	}
	if check.NonconformingKeyCount != 0 || len(check.NonconformingKeys) != 0 {
		t.Fatalf("default.* legacy/auto keys should be grammar-conforming: %+v", check)
	}
	doctorRes := cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	var doctor struct {
		OK                bool     `json:"ok"`
		Warnings          []string `json:"warnings"`
		NonconformingKeys []string `json:"nonconforming_keys"`
	}
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &doctor); err != nil {
		t.Fatalf("parse doctor: %v", err)
	}
	if !doctor.OK || len(doctor.NonconformingKeys) != 0 || strings.Contains(strings.Join(doctor.Warnings, "\n"), "hierarchical dotted") {
		t.Fatalf("doctor report = %+v", doctor)
	}
	// Genuine grammar-invalid legacy keys are still reported.
	cliRunOK(t, work, "", "--root", root, "add", "Bare legacy", "--key", "yes", "--allow-legacy-key", "--translation", "zh-CN=是", "--scope", "frontend", "--json")
	checkRes = cliRunOK(t, work, "", "--root", root, "check", "--json")
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse check 2: %v", err)
	}
	if check.NonconformingKeyCount != 1 || strings.Join(check.NonconformingKeys, ",") != "yes" {
		t.Fatalf("grammar-invalid legacy key diagnostics = %+v", check)
	}
}

func TestStrictKeyAutoDerivedStableAcrossEditSourceAndKeyMaxLength(t *testing.T) {
	// edit-source preserves the auto-derived key without false diagnostics.
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	add := cliRunOK(t, work, "", "--root", root, "add", "Hello world", "--translation", "zh-CN=你好世界", "--json")
	var info ai18n.MessageInfo
	if err := json.Unmarshal([]byte(add.Stdout), &info); err != nil || info.Key != "default.hello_world" {
		t.Fatalf("add info = %+v err=%v", info, err)
	}
	cliRunOK(t, work, "", "--root", root, "edit-source", "--key", "default.hello_world", "--source", "Greeting world", "--json")
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check struct {
		NonconformingKeyCount int      `json:"nonconforming_key_count"`
		NonconformingKeys     []string `json:"nonconforming_keys"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse check edit-source: %v", err)
	}
	if check.NonconformingKeyCount != 0 || len(check.NonconformingKeys) != 0 {
		t.Fatalf("edit-source auto key flagged nonconforming: %+v", check)
	}

	// Changing key_max_length after catalog creation does not reclassify an
	// existing auto-derived truncated key.
	work2 := t.TempDir()
	root2 := t.TempDir()
	cliInitProject(t, root2)
	cfgPath := filepath.Join(root2, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	limit := 12
	cfg.KeyMaxLength = limit
	cliSaveConfig(t, cfgPath, cfg)
	add = cliRunOK(t, work2, "", "--root", root2, "add", "This is a very long source message", "--translation", "zh-CN=很长的消息", "--json")
	if err := json.Unmarshal([]byte(add.Stdout), &info); err != nil || info.Key != "default.this_is_a_ve" {
		t.Fatalf("limited add info = %+v err=%v", info, err)
	}
	checkRes = cliRunOK(t, work2, "", "--root", root2, "check", "--json")
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil || check.NonconformingKeyCount != 0 {
		t.Fatalf("key_max_length=12 check = %+v err=%v", check, err)
	}
	cfg = cliLoadConfig(t, cfgPath)
	cfg.KeyMaxLength = 0
	cliSaveConfig(t, cfgPath, cfg)
	checkRes = cliRunOK(t, work2, "", "--root", root2, "check", "--json")
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil || check.NonconformingKeyCount != 0 || len(check.NonconformingKeys) != 0 {
		t.Fatalf("after clearing key_max_length diagnostic = %+v err=%v", check, err)
	}
}

func TestStrictKeyAutoDerivedCollisionEditSourceStability(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	add := func(context, translation string) ai18n.MessageInfo {
		t.Helper()
		res := cliRunOK(t, work, "", "--root", root, "add", "Collision source",
			"--context", context, "--scope", "frontend", "--translation", "zh-CN="+translation, "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse add %s: %v\n%s", context, err, res.Stdout)
		}
		return info
	}
	first := add("one", "一")
	second := add("two", "二")
	if first.Key != "default.collision_source" || first.VarName != "EN_"+first.Tag+"_collision_source" {
		t.Fatalf("first collision add = %+v", first)
	}
	if second.Key != "default.collision_source_9e4a6d6d" || second.VarName != "EN_"+second.Tag+"_collision_source" {
		t.Fatalf("second collision add = %+v", second)
	}
	wantVar := second.VarName
	editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
		"--key", second.Key, "--source", "Changed second", "--json")
	var edit struct {
		Tag             string `json:"tag"`
		Key             string `json:"key"`
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
		Changed         bool   `json:"changed"`
	}
	if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
		t.Fatalf("parse edit-source: %v\n%s", err, editRes.Stdout)
	}
	if edit.Tag != second.Tag || edit.Key != second.Key || edit.OldVariable != wantVar ||
		edit.NewVariable != wantVar || edit.VariableChanged || !edit.Changed {
		t.Fatalf("collision edit-source report = %+v, want stable %q", edit, wantVar)
	}
	cliRunOK(t, work, "", "--root", root, "update", "--quiet")
	gen := libReadFile(t, filepath.Join(root, "backend", "i18n", "messages_gen.go"))
	if !strings.Contains(gen, wantVar+" =") {
		t.Fatalf("generated Go output missing stable variable %q:\n%s", wantVar, gen)
	}
	if strings.Contains(gen, wantVar+"_9e4a6d6d") {
		t.Fatalf("generated Go output leaked collision suffix into variable:\n%s", gen)
	}
	// key_max_length collision variants also omit the hex suffix from
	// generated identifiers and stay stable across edit-source.
	work2 := t.TempDir()
	root2 := t.TempDir()
	cliInitProject(t, root2)
	cfgPath := filepath.Join(root2, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.KeyMaxLength = 12
	cliSaveConfig(t, cfgPath, cfg)
	addLong := func(context, translation string) ai18n.MessageInfo {
		t.Helper()
		res := cliRunOK(t, work2, "", "--root", root2, "add", "This is a very long source message",
			"--context", context, "--scope", "frontend", "--translation", "zh-CN="+translation, "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse limited add %s: %v\n%s", context, err, res.Stdout)
		}
		return info
	}
	longFirst := addLong("one", "一")
	longSecond := addLong("two", "二")
	if longFirst.Key != "default.this_is_a_ve" || longFirst.VarName != "EN_"+longFirst.Tag+"_this_is_a_ve" {
		t.Fatalf("limited first add = %+v", longFirst)
	}
	collisionKeyRe := regexp.MustCompile(`^default\.thi_[0-9a-f]{8}$`)
	if !collisionKeyRe.MatchString(longSecond.Key) || longSecond.VarName != "EN_"+longSecond.Tag+"_thi" {
		t.Fatalf("limited collision add = %+v", longSecond)
	}
	longEditRes := cliRunOK(t, work2, "", "--root", root2, "edit-source",
		"--key", longSecond.Key, "--source", "Changed long source message", "--json")
	if err := json.Unmarshal([]byte(longEditRes.Stdout), &edit); err != nil {
		t.Fatalf("parse limited edit-source: %v\n%s", err, longEditRes.Stdout)
	}
	if edit.OldVariable != longSecond.VarName || edit.NewVariable != longSecond.VarName || edit.VariableChanged || !edit.Changed {
		t.Fatalf("limited collision edit-source report = %+v, want stable %q", edit, longSecond.VarName)
	}
	cliRunOK(t, work2, "", "--root", root2, "update", "--quiet")
	gen2 := libReadFile(t, filepath.Join(root2, "backend", "i18n", "messages_gen.go"))
	if !strings.Contains(gen2, longSecond.VarName+" =") {
		t.Fatalf("limited generated Go output missing %q:\n%s", longSecond.VarName, gen2)
	}
	if regexp.MustCompile(`EN_[A-Za-z0-9]+_thi_[0-9a-f]{8}`).MatchString(gen2) {
		t.Fatalf("limited generated Go output leaked collision suffix:\n%s", gen2)
	}
	// The minimum key_max_length (8) uses a shortened 6-hex collision suffix
	// after a one-rune base; identifiers still omit the suffix and stay stable.
	work3 := t.TempDir()
	root3 := t.TempDir()
	cliInitProject(t, root3)
	cfgPath3 := filepath.Join(root3, ai18n.ConfigFile)
	cfg3 := cliLoadConfig(t, cfgPath3)
	cfg3.KeyMaxLength = 8
	cliSaveConfig(t, cfgPath3, cfg3)
	addShort := func(context, translation string) ai18n.MessageInfo {
		t.Helper()
		res := cliRunOK(t, work3, "", "--root", root3, "add", "Alpha beta gamma",
			"--context", context, "--scope", "frontend", "--translation", "zh-CN="+translation, "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse short add %s: %v\n%s", context, err, res.Stdout)
		}
		return info
	}
	shortFirst := addShort("one", "一")
	shortSecond := addShort("two", "二")
	if shortFirst.Key != "default.alpha_be" || shortFirst.VarName != "EN_"+shortFirst.Tag+"_alpha_be" {
		t.Fatalf("short first add = %+v", shortFirst)
	}
	shortCollisionRe := regexp.MustCompile(`^default\.a_[0-9a-f]{6}$`)
	if !shortCollisionRe.MatchString(shortSecond.Key) || shortSecond.VarName != "EN_"+shortSecond.Tag+"_a" {
		t.Fatalf("short collision add = %+v", shortSecond)
	}
	shortEdit := cliRunOK(t, work3, "", "--root", root3, "edit-source",
		"--key", shortSecond.Key, "--source", "Changed alpha beta", "--json")
	if err := json.Unmarshal([]byte(shortEdit.Stdout), &edit); err != nil {
		t.Fatalf("parse short edit-source: %v\n%s", err, shortEdit.Stdout)
	}
	if edit.OldVariable != shortSecond.VarName || edit.NewVariable != shortSecond.VarName || edit.VariableChanged {
		t.Fatalf("short collision edit-source report = %+v, want stable %q", edit, shortSecond.VarName)
	}
}

func TestStrictKeyAutoDerivedHashLookalikeStability(t *testing.T) {
	// Natural source slugs ending in digits or hex-like words are not
	// collision hashes; identifiers stay stable across edit-source.
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	checkStable := func(source, key, source2 string) {
		t.Helper()
		addRes := cliRunOK(t, work, "", "--root", root, "add", source,
			"--scope", "frontend", "--translation", "zh-CN=值", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil || info.Key != key {
			t.Fatalf("add %q = %+v err=%v stdout=%s", source, info, err, addRes.Stdout)
		}
		wantVar := "EN_" + info.Tag + "_" + strings.TrimPrefix(key, "default.")
		if info.VarName != wantVar {
			t.Fatalf("add %q VarName = %q, want %q", source, info.VarName, wantVar)
		}
		editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
			"--key", key, "--source", source2, "--json")
		var edit struct {
			OldVariable     string `json:"old_variable"`
			NewVariable     string `json:"new_variable"`
			VariableChanged bool   `json:"variable_changed"`
		}
		if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
			t.Fatalf("parse edit-source for %q: %v\n%s", key, err, editRes.Stdout)
		}
		if edit.OldVariable != wantVar || edit.NewVariable != wantVar || edit.VariableChanged {
			t.Fatalf("edit-source %q variables = %+v, want stable %q", key, edit, wantVar)
		}
	}
	checkStable("Release 20240101", "default.release_20240101", "Release 20250102")
	checkStable("Release deadbeef", "default.release_deadbeef", "Changed copy")
	// Short 6/7-hex lookalikes are not stripped unless key_max_length is 8/9.
	checkStable("A abc1234", "default.a_abc1234", "Changed copy")
	checkStable("A 1a2b3c", "default.a_1a2b3c", "Changed copy")
	// A persisted identifier_slug keeps natural mixed-hex-looking source slugs
	// stable across edit-source (legacy manifests without identifier_slug still
	// use the structural fallback).
	mixedRes := cliRunOK(t, work, "", "--root", root, "add", "Release 2024abcd",
		"--scope", "frontend", "--translation", "zh-CN=值", "--json")
	var mixedInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(mixedRes.Stdout), &mixedInfo); err != nil || mixedInfo.Key != "default.release_2024abcd" {
		t.Fatalf("mixed add = %+v err=%v stdout=%s", mixedInfo, err, mixedRes.Stdout)
	}
	if want := "EN_" + mixedInfo.Tag + "_release_2024abcd"; mixedInfo.VarName != want {
		t.Fatalf("mixed add VarName = %q, want %q", mixedInfo.VarName, want)
	}
	mixedEditRes := cliRunOK(t, work, "", "--root", root, "edit-source",
		"--key", mixedInfo.Key, "--source", "Changed suffix", "--json")
	var mixedEdit struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(mixedEditRes.Stdout), &mixedEdit); err != nil {
		t.Fatalf("parse mixed edit-source: %v\n%s", err, mixedEditRes.Stdout)
	}
	if mixedEdit.OldVariable != mixedInfo.VarName || mixedEdit.NewVariable != mixedInfo.VarName || mixedEdit.VariableChanged {
		t.Fatalf("mixed edit-source = %+v, want stable %q", mixedEdit, mixedInfo.VarName)
	}
	// key_max_length-truncated non-collision keys keep the key remainder even
	// when it ends in digit-only or hash-like text.
	work2 := t.TempDir()
	root2 := t.TempDir()
	cliInitProject(t, root2)
	cfgPath := filepath.Join(root2, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.KeyMaxLength = 12
	cliSaveConfig(t, cfgPath, cfg)
	var truncatedMixed ai18n.MessageInfo
	for _, tc := range []struct{ source, wantKey string }{
		{"The 20240101 report", "default.the_20240101"},
		{"The 2024abcd report", "default.the_2024abcd"},
	} {
		addRes := cliRunOK(t, work2, "", "--root", root2, "add", tc.source,
			"--scope", "frontend", "--translation", "zh-CN=值", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil || info.Key != tc.wantKey {
			t.Fatalf("limited add %q = %+v err=%v stdout=%s", tc.source, info, err, addRes.Stdout)
		}
		wantVar := "EN_" + info.Tag + "_" + strings.TrimPrefix(tc.wantKey, "default.")
		if info.VarName != wantVar {
			t.Fatalf("limited add %q VarName = %q, want %q", tc.source, info.VarName, wantVar)
		}
		if tc.source == "The 2024abcd report" {
			truncatedMixed = info
		}
	}
	// Persisted identifier_slug keeps truncated mixed-hash endings stable too.
	truncatedEditRes := cliRunOK(t, work2, "", "--root", root2, "edit-source",
		"--key", truncatedMixed.Key, "--source", "Changed report", "--json")
	var truncatedEdit struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(truncatedEditRes.Stdout), &truncatedEdit); err != nil {
		t.Fatalf("parse truncated mixed edit-source: %v\n%s", err, truncatedEditRes.Stdout)
	}
	if truncatedEdit.OldVariable != truncatedMixed.VarName || truncatedEdit.NewVariable != truncatedMixed.VarName || truncatedEdit.VariableChanged {
		t.Fatalf("truncated mixed edit-source = %+v, want stable %q", truncatedEdit, truncatedMixed.VarName)
	}
	// Explicit legacy default.* keys keep their identifier when the suffix is
	// an all-letter hex-like word rather than a mixed collision hash.
	work3 := t.TempDir()
	root3 := t.TempDir()
	cliInitProject(t, root3)
	legacyRes := cliRunOK(t, work3, "", "--root", root3, "add", "Reserved hash",
		"--key", "default.hello_deadbeef", "--allow-legacy-key",
		"--scope", "frontend", "--translation", "zh-CN=哈希", "--json")
	var legacy ai18n.MessageInfo
	if err := json.Unmarshal([]byte(legacyRes.Stdout), &legacy); err != nil {
		t.Fatalf("parse legacy add: %v\n%s", err, legacyRes.Stdout)
	}
	if want := "EN_" + legacy.Tag + "_hello_deadbeef"; legacy.VarName != want {
		t.Fatalf("legacy default key VarName = %q, want %q", legacy.VarName, want)
	}
	addLegacy := func(source, key string) ai18n.MessageInfo {
		t.Helper()
		res := cliRunOK(t, work3, "", "--root", root3, "add", source,
			"--key", key, "--allow-legacy-key", "--scope", "frontend", "--translation", "zh-CN=值", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse legacy add %s: %v\n%s", key, err, res.Stdout)
		}
		return info
	}
	mixedLegacy := addLegacy("Reserved mixed", "default.demo_ab12cd34")
	if want := "EN_" + mixedLegacy.Tag + "_demo"; mixedLegacy.VarName != want {
		t.Fatalf("mixed legacy default key VarName = %q, want %q", mixedLegacy.VarName, want)
	}
	digitLegacy := addLegacy("Reserved digits", "default.demo_12345678")
	if want := "EN_" + digitLegacy.Tag + "_demo_12345678"; digitLegacy.VarName != want {
		t.Fatalf("digit legacy default key VarName = %q, want %q", digitLegacy.VarName, want)
	}
	letterLegacy := addLegacy("Reserved letters", "default.demo_deadbeef")
	if want := "EN_" + letterLegacy.Tag + "_demo_deadbeef"; letterLegacy.VarName != want {
		t.Fatalf("letter legacy default key VarName = %q, want %q", letterLegacy.VarName, want)
	}
	// Limit 10 cannot produce a 7-hex shortened collision suffix; a
	// source-matching key ending in one keeps its identifier after edit-source.
	work10 := t.TempDir()
	root10 := t.TempDir()
	cliInitProject(t, root10)
	cfgPath10 := filepath.Join(root10, ai18n.ConfigFile)
	cfg10 := cliLoadConfig(t, cfgPath10)
	cfg10.KeyMaxLength = 10
	cliSaveConfig(t, cfgPath10, cfg10)
	add10 := cliRunOK(t, work10, "", "--root", root10, "add", "a?aabc123__",
		"--scope", "frontend", "--translation", "zh-CN=值", "--json")
	var info10 ai18n.MessageInfo
	if err := json.Unmarshal([]byte(add10.Stdout), &info10); err != nil || info10.Key != "default.a_aabc123" {
		t.Fatalf("limit10 add = %+v err=%v stdout=%s", info10, err, add10.Stdout)
	}
	if want := "EN_" + info10.Tag + "_a_aabc123"; info10.VarName != want {
		t.Fatalf("limit10 add VarName = %q, want %q", info10.VarName, want)
	}
	edit10 := cliRunOK(t, work10, "", "--root", root10, "edit-source",
		"--key", info10.Key, "--source", "Changed copy", "--json")
	var edit10Info struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(edit10.Stdout), &edit10Info); err != nil {
		t.Fatalf("parse limit10 edit-source: %v\n%s", err, edit10.Stdout)
	}
	if edit10Info.OldVariable != info10.VarName || edit10Info.NewVariable != info10.VarName || edit10Info.VariableChanged {
		t.Fatalf("limit10 edit-source = %+v, want stable %q", edit10Info, info10.VarName)
	}
}

func TestStrictKeyAutoDerivedItemPrefixVarStableAcrossEditSource(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	for _, src := range []string{"x1", "A1", "v1!", "data12", "2024", "1st place", "123abc"} {
		res := cliRunOK(t, work, "", "--root", root, "add", src,
			"--scope", "frontend", "--translation", "zh-CN=测", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse add %q: %v\n%s", src, err, res.Stdout)
		}
		if !strings.HasPrefix(info.Key, "default.item_") {
			t.Fatalf("add %q key = %q, want default.item_ prefix", src, info.Key)
		}
		wantVar := info.VarName
		editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
			"--key", info.Key, "--source", "Changed copy", "--json")
		var edit struct {
			OldVariable     string `json:"old_variable"`
			NewVariable     string `json:"new_variable"`
			VariableChanged bool   `json:"variable_changed"`
		}
		if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
			t.Fatalf("parse edit-source %q: %v\n%s", src, err, editRes.Stdout)
		}
		if edit.OldVariable != wantVar || edit.NewVariable != wantVar || edit.VariableChanged {
			t.Fatalf("item_-prefixed edit-source %q = %+v, want stable %q", src, edit, wantVar)
		}
	}
	// Collision-suffixed item_ keys strip both the collision suffix and the
	// sanitized item_ prefix from identifiers.
	work2 := t.TempDir()
	root2 := t.TempDir()
	cliInitProject(t, root2)
	add := func(context, tr string) ai18n.MessageInfo {
		t.Helper()
		res := cliRunOK(t, work2, "", "--root", root2, "add", "x1",
			"--context", context, "--scope", "frontend", "--translation", "zh-CN="+tr, "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse collision add: %v\n%s", err, res.Stdout)
		}
		return info
	}
	first := add("one", "一")
	second := add("two", "二")
	if first.Key != "default.item_x1" || !strings.HasPrefix(second.Key, "default.item_x1_") {
		t.Fatalf("item_ collision keys = %q / %q", first.Key, second.Key)
	}
	if want := "EN_" + second.Tag + "_x1"; second.VarName != want {
		t.Fatalf("item_ collision VarName = %q, want %q", second.VarName, want)
	}
	editRes := cliRunOK(t, work2, "", "--root", root2, "edit-source",
		"--key", second.Key, "--source", "Changed copy", "--json")
	var edit struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
		t.Fatalf("parse collision edit-source: %v\n%s", err, editRes.Stdout)
	}
	if edit.OldVariable != second.VarName || edit.NewVariable != second.VarName || edit.VariableChanged {
		t.Fatalf("collision item_-prefixed edit-source = %+v, want stable %q", edit, second.VarName)
	}
	// Truncated sanitized item_ keys also keep the raw source slug stable.
	work3 := t.TempDir()
	root3 := t.TempDir()
	cliInitProject(t, root3)
	cfgPath3 := filepath.Join(root3, ai18n.ConfigFile)
	cfg3 := cliLoadConfig(t, cfgPath3)
	cfg3.KeyMaxLength = 8
	cliSaveConfig(t, cfgPath3, cfg3)
	truncRes := cliRunOK(t, work3, "", "--root", root3, "add", "1st place",
		"--scope", "frontend", "--translation", "zh-CN=测", "--json")
	var trunc ai18n.MessageInfo
	if err := json.Unmarshal([]byte(truncRes.Stdout), &trunc); err != nil || trunc.Key != "default.item_1st" {
		t.Fatalf("truncated item add = %+v err=%v stdout=%s", trunc, err, truncRes.Stdout)
	}
	if want := "EN_" + trunc.Tag + "_1st"; trunc.VarName != want {
		t.Fatalf("truncated item add VarName = %q, want %q", trunc.VarName, want)
	}
	truncEditRes := cliRunOK(t, work3, "", "--root", root3, "edit-source",
		"--key", trunc.Key, "--source", "Changed copy", "--json")
	if err := json.Unmarshal([]byte(truncEditRes.Stdout), &edit); err != nil {
		t.Fatalf("parse truncated item edit-source: %v\n%s", err, truncEditRes.Stdout)
	}
	if edit.OldVariable != trunc.VarName || edit.NewVariable != trunc.VarName || edit.VariableChanged {
		t.Fatalf("truncated item edit-source = %+v, want stable %q", edit, trunc.VarName)
	}
	truncDigitRes := cliRunOK(t, work3, "", "--root", root3, "add", "123abc",
		"--scope", "frontend", "--translation", "zh-CN=测", "--json")
	var truncDigit ai18n.MessageInfo
	if err := json.Unmarshal([]byte(truncDigitRes.Stdout), &truncDigit); err != nil || truncDigit.Key != "default.item_123" {
		t.Fatalf("truncated digit item add = %+v err=%v stdout=%s", truncDigit, err, truncDigitRes.Stdout)
	}
	if want := "EN_" + truncDigit.Tag + "_123"; truncDigit.VarName != want {
		t.Fatalf("truncated digit item VarName = %q, want %q", truncDigit.VarName, want)
	}
	truncDigitEditRes := cliRunOK(t, work3, "", "--root", root3, "edit-source",
		"--key", truncDigit.Key, "--source", "Changed copy", "--json")
	if err := json.Unmarshal([]byte(truncDigitEditRes.Stdout), &edit); err != nil {
		t.Fatalf("parse truncated digit edit-source: %v\n%s", err, truncDigitEditRes.Stdout)
	}
	if edit.OldVariable != truncDigit.VarName || edit.NewVariable != truncDigit.VarName || edit.VariableChanged {
		t.Fatalf("truncated digit edit-source = %+v, want stable %q", edit, truncDigit.VarName)
	}
	// Default-64 truncation after adding the item_ prefix keeps identifiers
	// stable too (the key remainder, not the longer raw source slug, is used).
	work4 := t.TempDir()
	root4 := t.TempDir()
	cliInitProject(t, root4)
	longSource := "2024 " + strings.Repeat("a", 70)
	longRes := cliRunOK(t, work4, "", "--root", root4, "add", longSource,
		"--scope", "frontend", "--translation", "zh-CN=测", "--json")
	var longInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(longRes.Stdout), &longInfo); err != nil || !strings.HasPrefix(longInfo.Key, "default.item_2024_") {
		t.Fatalf("long digit add = %+v err=%v stdout=%s", longInfo, err, longRes.Stdout)
	}
	wantLongVar := "EN_" + longInfo.Tag + "_" + strings.TrimPrefix(strings.TrimPrefix(longInfo.Key, "default."), "item_")
	if longInfo.VarName != wantLongVar {
		t.Fatalf("long digit VarName = %q, want %q", longInfo.VarName, wantLongVar)
	}
	longEditRes := cliRunOK(t, work4, "", "--root", root4, "edit-source",
		"--key", longInfo.Key, "--source", "Changed copy", "--json")
	if err := json.Unmarshal([]byte(longEditRes.Stdout), &edit); err != nil {
		t.Fatalf("parse long digit edit-source: %v\n%s", err, longEditRes.Stdout)
	}
	if edit.OldVariable != longInfo.VarName || edit.NewVariable != longInfo.VarName || edit.VariableChanged {
		t.Fatalf("long digit edit-source = %+v, want stable %q", edit, longInfo.VarName)
	}
}

func TestStrictKeyAutoDerivedUnicodeSourceVarStableAcrossEditSource(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "zh-CN")
	for _, tc := range []struct{ source, key, slug string }{
		{"你好世界", "default.ni_hao_shi_jie", "你好世界"},
		{"保存更改", "default.bao_cun_geng_gai", "保存更改"},
		{"版本1", "default.ban_ben_1", "版本1"},
		{"测试 2024", "default.ce_shi_2024", "测试_2024"},
		{"保存", "default.bao_cun", "保存"},
	} {
		res := cliRunOK(t, work, "", "--root", root, "add", tc.source,
			"--scope", "frontend", "--translation", "en-US=Value", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse add %q: %v\n%s", tc.source, err, res.Stdout)
		}
		if info.Key != tc.key {
			t.Fatalf("add %q key = %q, want %q", tc.source, info.Key, tc.key)
		}
		wantVar := "CN_" + info.Tag + "_" + tc.slug
		if info.VarName != wantVar {
			t.Fatalf("add %q VarName = %q, want %q", tc.source, info.VarName, wantVar)
		}
		editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
			"--key", info.Key, "--source", "已更改文案", "--json")
		var edit struct {
			OldVariable     string `json:"old_variable"`
			NewVariable     string `json:"new_variable"`
			VariableChanged bool   `json:"variable_changed"`
		}
		if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
			t.Fatalf("parse edit-source %q: %v\n%s", tc.source, err, editRes.Stdout)
		}
		if edit.OldVariable != wantVar || edit.NewVariable != wantVar || edit.VariableChanged {
			t.Fatalf("unicode edit-source %q = %+v, want stable %q", tc.source, edit, wantVar)
		}
	}
	// Persisted identifier_slug records the original Unicode source slug.
	doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
	found := false
	for _, msg := range doc.Messages {
		if msg.Key == "default.ban_ben_1" {
			found = true
			if msg.IdentifierSlug != "版本1" {
				t.Fatalf("identifier_slug = %q, want 版本1", msg.IdentifierSlug)
			}
		}
	}
	if !found {
		t.Fatalf("manifest missing default.ban_ben_1")
	}

	// Collision-suffixed Unicode auto key.
	work2 := t.TempDir()
	root2 := t.TempDir()
	cliRunOK(t, work2, "", "--root", root2, "init", "--source-locale", "zh-CN")
	cliRunOK(t, work2, "", "--root", root2, "add", "你好世界",
		"--context", "one", "--scope", "frontend", "--translation", "en-US=One", "--json")
	secondRes := cliRunOK(t, work2, "", "--root", root2, "add", "你好世界",
		"--context", "two", "--scope", "frontend", "--translation", "en-US=Two", "--json")
	var second ai18n.MessageInfo
	if err := json.Unmarshal([]byte(secondRes.Stdout), &second); err != nil {
		t.Fatalf("parse collision add: %v\n%s", err, secondRes.Stdout)
	}
	if !strings.HasPrefix(second.Key, "default.ni_hao_shi_jie_") || second.VarName != "CN_"+second.Tag+"_你好世界" {
		t.Fatalf("unicode collision add = %+v", second)
	}
	editRes := cliRunOK(t, work2, "", "--root", root2, "edit-source",
		"--key", second.Key, "--source", "已更改文案", "--json")
	var edit struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
		t.Fatalf("parse collision edit-source: %v\n%s", err, editRes.Stdout)
	}
	if edit.OldVariable != second.VarName || edit.NewVariable != second.VarName || edit.VariableChanged {
		t.Fatalf("unicode collision edit-source = %+v, want stable %q", edit, second.VarName)
	}
}

func TestStrictKeyAutoDerivedTruncatedGluedItemIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		limit     int
		source    string
		key       string
		varSuffix string
	}{
		{8, "data12", "default.item_dat", "dat"},
		{9, "data12", "default.item_data", "data"},
		{8, "lower1", "default.item_low", "low"},
		{9, "lower1", "default.item_lowe", "lowe"},
		{10, "lower1", "default.item_lower", "lower"},
		{12, "abcdefghijklmnopqrst12", "default.item_abcdefg", "abcdefg"},
	} {
		work := t.TempDir()
		root := t.TempDir()
		cliInitProject(t, root)
		cfgPath := filepath.Join(root, ai18n.ConfigFile)
		cfg := cliLoadConfig(t, cfgPath)
		cfg.KeyMaxLength = tc.limit
		cliSaveConfig(t, cfgPath, cfg)
		addRes := cliRunOK(t, work, "", "--root", root, "add", tc.source,
			"--scope", "frontend", "--translation", "zh-CN=值", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil || info.Key != tc.key {
			t.Fatalf("limit %d add %q = %+v err=%v stdout=%s", tc.limit, tc.source, info, err, addRes.Stdout)
		}
		wantVar := "EN_" + info.Tag + "_" + tc.varSuffix
		if info.VarName != wantVar {
			t.Fatalf("limit %d add %q VarName = %q, want %q", tc.limit, tc.source, info.VarName, wantVar)
		}
		doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json"))
		if doc.SchemaVersion != 3 || len(doc.Messages) != 1 || doc.Messages[0].IdentifierSlug != tc.varSuffix {
			t.Fatalf("limit %d manifest state = %+v, want schema 3 identifier_slug %q", tc.limit, doc, tc.varSuffix)
		}
		editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
			"--key", info.Key, "--source", "Changed copy", "--json")
		var edit struct {
			OldVariable     string `json:"old_variable"`
			NewVariable     string `json:"new_variable"`
			VariableChanged bool   `json:"variable_changed"`
		}
		if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
			t.Fatalf("limit %d parse edit-source: %v\n%s", tc.limit, err, editRes.Stdout)
		}
		if edit.OldVariable != wantVar || edit.NewVariable != wantVar || edit.VariableChanged {
			t.Fatalf("limit %d edit-source = %+v, want stable %q", tc.limit, edit, wantVar)
		}
	}
}

func TestStrictKeyAutoDerivedNaturalItemLookalikeTruncated(t *testing.T) {
	for _, tc := range []struct {
		limit    int
		key      string
		varSufix string
	}{
		{12, "default.item_foo_bar", "item_foo_bar"},
		{8, "default.item_foo", "item_foo"},
	} {
		work := t.TempDir()
		root := t.TempDir()
		cliInitProject(t, root)
		cfgPath := filepath.Join(root, ai18n.ConfigFile)
		cfg := cliLoadConfig(t, cfgPath)
		cfg.KeyMaxLength = tc.limit
		cliSaveConfig(t, cfgPath, cfg)
		addRes := cliRunOK(t, work, "", "--root", root, "add", "Item foo bar baz",
			"--scope", "frontend", "--translation", "zh-CN=值", "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil || info.Key != tc.key {
			t.Fatalf("limit %d natural item add = %+v err=%v stdout=%s", tc.limit, info, err, addRes.Stdout)
		}
		if want := "EN_" + info.Tag + "_" + tc.varSufix; info.VarName != want {
			t.Fatalf("limit %d natural item VarName = %q, want %q", tc.limit, info.VarName, want)
		}
		editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
			"--key", info.Key, "--source", "Changed copy", "--json")
		var edit struct {
			OldVariable     string `json:"old_variable"`
			NewVariable     string `json:"new_variable"`
			VariableChanged bool   `json:"variable_changed"`
		}
		if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
			t.Fatalf("limit %d parse natural item edit-source: %v\n%s", tc.limit, err, editRes.Stdout)
		}
		if edit.OldVariable != info.VarName || edit.NewVariable != info.VarName || edit.VariableChanged {
			t.Fatalf("limit %d natural item edit-source = %+v, want stable %q", tc.limit, edit, info.VarName)
		}
	}
}

func TestStrictKeyAutoDerivedCollisionStableAcrossShortLimitChange(t *testing.T) {
	for _, tc := range []struct{ from, to int }{{8, 9}, {9, 8}} {
		work := t.TempDir()
		root := t.TempDir()
		cliInitProject(t, root)
		cfgPath := filepath.Join(root, ai18n.ConfigFile)
		cfg := cliLoadConfig(t, cfgPath)
		cfg.KeyMaxLength = tc.from
		cliSaveConfig(t, cfgPath, cfg)
		cliRunOK(t, work, "", "--root", root, "add", "Alpha beta gamma",
			"--context", "one", "--scope", "frontend", "--translation", "zh-CN=一", "--json")
		secondRes := cliRunOK(t, work, "", "--root", root, "add", "Alpha beta gamma",
			"--context", "two", "--scope", "frontend", "--translation", "zh-CN=二", "--json")
		var second ai18n.MessageInfo
		if err := json.Unmarshal([]byte(secondRes.Stdout), &second); err != nil {
			t.Fatalf("limit %d parse collision add: %v\n%s", tc.from, err, secondRes.Stdout)
		}
		if want := "EN_" + second.Tag + "_a"; second.VarName != want {
			t.Fatalf("limit %d collision VarName = %q, want %q", tc.from, second.VarName, want)
		}
		cfg = cliLoadConfig(t, cfgPath)
		cfg.KeyMaxLength = tc.to
		cliSaveConfig(t, cfgPath, cfg)
		editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
			"--key", second.Key, "--source", "Changed alpha beta", "--json")
		var edit struct {
			OldVariable     string `json:"old_variable"`
			NewVariable     string `json:"new_variable"`
			VariableChanged bool   `json:"variable_changed"`
		}
		if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
			t.Fatalf("limit %d->%d parse edit-source: %v\n%s", tc.from, tc.to, err, editRes.Stdout)
		}
		if edit.OldVariable != second.VarName || edit.NewVariable != second.VarName || edit.VariableChanged {
			t.Fatalf("limit %d->%d edit-source = %+v, want stable %q", tc.from, tc.to, edit, second.VarName)
		}
	}
}

func TestStrictKeyIdentifierSlugSchema3AndValidation(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "zh-CN")
	addRes := cliRunOK(t, work, "", "--root", root, "add", "保存更改",
		"--scope", "frontend", "--translation", "en-US=Save changes", "--json")
	var info ai18n.MessageInfo
	if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil {
		t.Fatalf("parse add: %v\n%s", err, addRes.Stdout)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	raw := libReadFile(t, manifestPath)
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if payload["schema_version"] != float64(3) {
		t.Fatalf("manifest schema_version = %v, want 3 when identifier_slug is present", payload["schema_version"])
	}
	doc := libReadManifest(t, manifestPath)
	if len(doc.Messages) != 1 || doc.Messages[0].IdentifierSlug != "保存更改" {
		t.Fatalf("manifest identifier_slug state = %+v", doc.Messages)
	}
	// Lowercase Unicode identifier_slug passes full CLI validation.
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check struct {
		OK         bool     `json:"ok"`
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil || !check.OK || len(check.Violations) != 0 {
		t.Fatalf("unicode identifier_slug check = %+v err=%v stdout=%s", check, err, checkRes.Stdout)
	}
	// Older-schema manifests carrying identifier_slug remain readable and
	// upgrade to schema 3 on the next write (both schema 1 and 2).
	for _, oldVersion := range []int{1, 2} {
		doc = libReadManifest(t, manifestPath)
		doc.SchemaVersion = oldVersion
		libWriteManifest(t, manifestPath, doc)
		cliRunOK(t, work, "", "--root", root, "update", "--quiet")
		if upgraded := libReadManifest(t, manifestPath); upgraded.SchemaVersion != 3 || upgraded.Messages[0].IdentifierSlug != "保存更改" {
			t.Fatalf("schema %d upgrade manifest = %+v", oldVersion, upgraded)
		}
	}
	// Schema 4 is rejected with the actionable header error.
	doc = libReadManifest(t, manifestPath)
	doc.SchemaVersion = 4
	libWriteManifest(t, manifestPath, doc)
	badSchema := cliRun(t, work, "", "--root", root, "update", "--json")
	if badSchema.Code == 0 || !strings.Contains(badSchema.Stdout+badSchema.Stderr, "expected schema_version=1, 2 with removed_slots tombstones, or 3 with identifier_slug") {
		t.Fatalf("schema 4 update: code=%d stdout=%q stderr=%q", badSchema.Code, badSchema.Stdout, badSchema.Stderr)
	}
	badCheck := cliRun(t, work, "", "--root", root, "check", "--json")
	if badCheck.Code == 0 || !strings.Contains(badCheck.Stdout+badCheck.Stderr, "expected schema_version=1, 2 with removed_slots tombstones, or 3 with identifier_slug") {
		t.Fatalf("schema 4 check: code=%d stdout=%q stderr=%q", badCheck.Code, badCheck.Stdout, badCheck.Stderr)
	}
	doc = libReadManifest(t, manifestPath)
	doc.SchemaVersion = 3
	libWriteManifest(t, manifestPath, doc)
	// Hand-edited >8-word identifier_slug fails validation.
	doc.Messages[0].IdentifierSlug = "a_b_c_d_e_f_g_h_i_j"
	libWriteManifest(t, manifestPath, doc)
	bad := cliRun(t, work, "", "--root", root, "check", "--json")
	if bad.Code == 0 || !strings.Contains(bad.Stdout+bad.Stderr, "at most 8 underscore-separated words") {
		t.Fatalf("overlong identifier_slug check: code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
	// identifier_slug on a non-default semantic key fails validation.
	doc = libReadManifest(t, manifestPath)
	doc.Messages[0].Key = "settings.hello_world"
	doc.Messages[0].IdentifierSlug = "custom_slug"
	libWriteManifest(t, manifestPath, doc)
	bad = cliRun(t, work, "", "--root", root, "check", "--json")
	if bad.Code == 0 || !strings.Contains(bad.Stdout+bad.Stderr, "only allowed with reserved") {
		t.Fatalf("non-default identifier_slug check: code=%d stdout=%q stderr=%q", bad.Code, bad.Stdout, bad.Stderr)
	}
}

func TestStrictKeyIdentifierSlugDoctorSchema3Warning(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "zh-CN")
	cliRunOK(t, work, "", "--root", root, "add", "保存更改",
		"--scope", "frontend", "--translation", "en-US=Save changes", "--json")
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = "1.1.0"
	cliSaveConfig(t, cfgPath, cfg)
	doctorRes := cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	var report struct {
		OK       bool     `json:"ok"`
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse doctor: %v\n%s", err, doctorRes.Stdout)
	}
	joined := strings.Join(report.Warnings, "\n")
	if !report.OK || !strings.Contains(joined, "identifier_slug") || !strings.Contains(joined, "schema_version=3") || !strings.Contains(joined, "older binaries") {
		t.Fatalf("expected schema 3 compatibility warning, ok=%v warnings=%v", report.OK, report.Warnings)
	}
	// Published 1.2.0 predates schema_version 3, so pinning 1.2.0 still warns.
	cfg = cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = "1.2.0"
	cliSaveConfig(t, cfgPath, cfg)
	doctorRes = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse doctor 1.2.0: %v\n%s", err, doctorRes.Stdout)
	}
	if !strings.Contains(strings.Join(report.Warnings, "\n"), "identifier_slug") {
		t.Fatalf("expected schema 3 warning for published 1.2.0 pin, got %v", report.Warnings)
	}
	// A post-1.2.0 pinned version or an unpinned config emits no schema-3
	// compatibility warning.
	cfg = cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = "1.3.0"
	cliSaveConfig(t, cfgPath, cfg)
	doctorRes = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse doctor 1.3.0: %v\n%s", err, doctorRes.Stdout)
	}
	if strings.Contains(strings.Join(report.Warnings, "\n"), "identifier_slug") {
		t.Fatalf("unexpected schema 3 warning for 1.3.0: %v", report.Warnings)
	}
	cfg = cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = ""
	cliSaveConfig(t, cfgPath, cfg)
	doctorRes = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse unpinned doctor: %v\n%s", err, doctorRes.Stdout)
	}
	if strings.Contains(strings.Join(report.Warnings, "\n"), "identifier_slug") {
		t.Fatalf("unexpected schema 3 warning when unpinned: %v", report.Warnings)
	}
	// Tombstones combined with schema 3 emit both compatibility warnings and
	// annotate the tombstone warning with the schema-3 requirement.
	delRes := cliRunOK(t, work, "", "--root", root, "add", "Delete item",
		"--scope", "frontend", "--translation", "en-US=Delete", "--json")
	var delInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(delRes.Stdout), &delInfo); err != nil {
		t.Fatalf("parse delete add: %v\n%s", err, delRes.Stdout)
	}
	cliRunOK(t, work, "", "--root", root, "remove", delInfo.Tag, "--keep-slots", "--json")
	if doc := libReadManifest(t, filepath.Join(root, "backend", "i18n", "manifest.json")); doc.SchemaVersion != 3 || len(doc.RemovedSlots) != 1 {
		t.Fatalf("combined tombstone+schema3 manifest = %+v", doc)
	}
	cfg = cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = "1.1.0"
	cliSaveConfig(t, cfgPath, cfg)
	doctorRes = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse combined doctor: %v\n%s", err, doctorRes.Stdout)
	}
	combined := strings.Join(report.Warnings, "\n")
	if !strings.Contains(combined, "removed_slots tombstones") || !strings.Contains(combined, "schema_version 3 also requires") ||
		!strings.Contains(combined, "identifier_slug") || !strings.Contains(combined, "schema_version=3") {
		t.Fatalf("combined tombstone/schema3 warnings = %v", report.Warnings)
	}
	if compat := strings.Count(combined, "manifest uses "); compat != 2 {
		t.Fatalf("combined compatibility warnings = %d, want exactly 2: %v", compat, report.Warnings)
	}
	// Legacy schema 1/2 manifests carrying identifier_slug warn via the field
	// branch with their actual schema version (even at the <=1.2.0 boundary).
	cfg = cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = "1.2.0"
	cliSaveConfig(t, cfgPath, cfg)
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	doc := libReadManifest(t, manifestPath)
	for _, version := range []int{1, 2} {
		doc.SchemaVersion = version
		libWriteManifest(t, manifestPath, doc)
		doctorRes = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
		if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
			t.Fatalf("parse scheme %d doctor: %v\n%s", version, err, doctorRes.Stdout)
		}
		want := fmt.Sprintf("schema_version=%d", version)
		if !strings.Contains(strings.Join(report.Warnings, "\n"), want) || !strings.Contains(strings.Join(report.Warnings, "\n"), "identifier_slug") {
			t.Fatalf("legacy schema %d + identifier_slug warnings = %v", version, report.Warnings)
		}
	}
	// Schema 3 without identifier_slug still warns via the schema-version branch.
	doc.SchemaVersion = 3
	doc.Messages[0].IdentifierSlug = ""
	libWriteManifest(t, manifestPath, doc)
	doctorRes = cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse schema3-no-slug doctor: %v\n%s", err, doctorRes.Stdout)
	}
	if !strings.Contains(strings.Join(report.Warnings, "\n"), "schema_version=3") || !strings.Contains(strings.Join(report.Warnings, "\n"), "identifier_slug") {
		t.Fatalf("schema 3 no-slug warnings = %v", report.Warnings)
	}
	// Invalid schema versions do not emit misleading compatibility warnings.
	doc.SchemaVersion = 4
	doc.Messages[0].IdentifierSlug = "保存更改"
	libWriteManifest(t, manifestPath, doc)
	doctorRes = cliRun(t, work, "", "--root", root, "doctor", "--json")
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
		t.Fatalf("parse schema4 doctor: %v\n%s", err, doctorRes.Stdout)
	}
	schema4Warnings := strings.Join(report.Warnings, "\n")
	if strings.Contains(schema4Warnings, "identifier_slug") || strings.Contains(schema4Warnings, "removed_slots tombstones") {
		t.Fatalf("unexpected compatibility warning for schema 4: %v", report.Warnings)
	}
}

func TestDoctorSchema3PinnedVersionMatrix(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "zh-CN")
	cliRunOK(t, work, "", "--root", root, "add", "保存更改",
		"--scope", "frontend", "--translation", "en-US=Save changes", "--json")
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	for _, tc := range []struct {
		pin      string
		wantWarn bool
	}{
		{"1.1.0", true},
		{"1.2.0", true},
		{"v1.2.0", true},
		// Base-semver comparison strips -/+ suffixes conservatively: a 1.2.0
		// dev-build pin may point at the published pre-schema-3 release.
		{"1.2.0-33-gdeadbeef", true},
		{"1.2.0+dirty", true},
		{"1.2.1", false},
		{"1.2.10", false},
		{"1.3.0", false},
		{"1.10.0", false},
		{"2.0.0", false},
		{"", false},
	} {
		cfg := cliLoadConfig(t, cfgPath)
		cfg.GeneratedVersion = tc.pin
		cliSaveConfig(t, cfgPath, cfg)
		doctorRes := cliRunOK(t, work, "", "--root", root, "doctor", "--json")
		var report struct {
			OK       bool     `json:"ok"`
			Warnings []string `json:"warnings"`
		}
		if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
			t.Fatalf("pin %q parse doctor: %v\n%s", tc.pin, err, doctorRes.Stdout)
		}
		got := strings.Contains(strings.Join(report.Warnings, "\n"), "manifest uses identifier_slug")
		if got != tc.wantWarn || !report.OK {
			t.Errorf("pin %q: schema-3 warning = %v, ok=%v, want warn=%v warnings=%v", tc.pin, got, report.OK, tc.wantWarn, report.Warnings)
		}
	}
}

func TestDoctorCompatibilityWarningsRequireFullValidHeader(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "zh-CN")
	cliRunOK(t, work, "", "--root", root, "add", "保存更改",
		"--scope", "frontend", "--translation", "en-US=Save changes", "--json")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	orig := libReadFile(t, manifestPath)
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.GeneratedVersion = "1.1.0"
	cliSaveConfig(t, cfgPath, cfg)
	for _, tc := range []struct {
		name  string
		patch func(map[string]any)
	}{
		{"bad tag_prefix", func(m map[string]any) { m["tag_prefix"] = "BAD" }},
		{"bad tag_length", func(m map[string]any) { m["tag_length"] = 99 }},
		{"empty source_locale", func(m map[string]any) { m["source_locale"] = "" }},
		{"invalid source_locale", func(m map[string]any) { m["source_locale"] = "not a locale" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m map[string]any
			if err := json.Unmarshal([]byte(orig), &m); err != nil {
				t.Fatal(err)
			}
			tc.patch(m)
			raw, err := json.MarshalIndent(m, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			cliWriteFile(t, manifestPath, string(raw)+"\n")
			doctorRes := cliRun(t, work, "", "--root", root, "doctor", "--json")
			var report struct {
				OK         bool     `json:"ok"`
				Violations []string `json:"violations"`
				Warnings   []string `json:"warnings"`
			}
			if err := json.Unmarshal([]byte(doctorRes.Stdout), &report); err != nil {
				t.Fatalf("parse doctor: %v\n%s", err, doctorRes.Stdout)
			}
			joinedWarnings := strings.Join(report.Warnings, "\n")
			violations := strings.Join(report.Violations, "\n")
			if report.OK || (!strings.Contains(violations, "unsupported manifest header") && !strings.Contains(violations, "invalid source_locale")) {
				t.Fatalf("expected header violation, ok=%v violations=%v", report.OK, report.Violations)
			}
			if strings.Contains(joinedWarnings, "identifier_slug") || strings.Contains(joinedWarnings, "removed_slots tombstones") {
				t.Fatalf("misleading compatibility warnings for invalid header: %v", report.Warnings)
			}
		})
	}
}

func TestStrictKeyIdentifierSlugSetSourceLocaleAndRename(t *testing.T) {
	// set-source-locale captures/preserves identifier_slug while changing the
	// variable prefix.
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	addRes := cliRunOK(t, work, "", "--root", root, "add", "Release 2024abcd",
		"--scope", "frontend", "--translation", "zh-CN=混合", "--json")
	var info ai18n.MessageInfo
	if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil || info.Key != "default.release_2024abcd" {
		t.Fatalf("parse add: %+v err=%v stdout=%s", info, err, addRes.Stdout)
	}
	cliRunOK(t, work, "", "--root", root, "set-source-locale", "zh-CN", "--json")
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	doc := libReadManifest(t, manifestPath)
	if len(doc.Messages) != 1 || doc.Messages[0].Source != "混合" || doc.Messages[0].IdentifierSlug != "release_2024abcd" || doc.SchemaVersion != 3 {
		t.Fatalf("manifest after set-source-locale = %+v", doc)
	}
	wantVar := "CN_" + info.Tag + "_release_2024abcd"
	editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
		"--key", "default.release_2024abcd", "--source", "已更改文案", "--json")
	var edit struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
		t.Fatalf("parse edit-source: %v\n%s", err, editRes.Stdout)
	}
	if edit.OldVariable != wantVar || edit.NewVariable != wantVar || edit.VariableChanged {
		t.Fatalf("set-source-locale identifier_slug stability = %+v, want %q", edit, wantVar)
	}

	// Batch key rename from default.* to an explicit semantic key clears
	// identifier_slug and derives the new identifier from the new key.
	work2 := t.TempDir()
	root2 := t.TempDir()
	cliInitProject(t, root2)
	renameAdd := cliRunOK(t, work2, "", "--root", root2, "add", "Save changes",
		"--scope", "frontend", "--translation", "zh-CN=保存", "--json")
	var renameInfo ai18n.MessageInfo
	if err := json.Unmarshal([]byte(renameAdd.Stdout), &renameInfo); err != nil || renameInfo.Key != "default.save_changes" {
		t.Fatalf("rename add = %+v err=%v", renameInfo, err)
	}
	rename := cliRunOK(t, work2, "", "--root", root2, "add", "--batch-file",
		`[{"tag":"`+renameInfo.Tag+`","key":"common.renamed"}]`, "--no-generate", "--json")
	var report ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(rename.Stdout), &report); err != nil || len(report.Items) != 1 {
		t.Fatalf("rename report = %+v err=%v", report, err)
	}
	if report.Items[0].Key != "common.renamed" || report.Items[0].VarName != "EN_"+renameInfo.Tag+"_common_renamed" {
		t.Fatalf("renamed item = %+v", report.Items[0])
	}
	doc2 := libReadManifest(t, filepath.Join(root2, "backend", "i18n", "manifest.json"))
	if doc2.SchemaVersion != 1 || len(doc2.Messages) != 1 || doc2.Messages[0].Key != "common.renamed" || doc2.Messages[0].IdentifierSlug != "" {
		t.Fatalf("manifest after rename = %+v", doc2)
	}
	cliRunOK(t, work2, "", "--root", root2, "update", "--quiet")
	gen := libReadFile(t, filepath.Join(root2, "backend", "i18n", "messages_gen.go"))
	if !strings.Contains(gen, "EN_"+renameInfo.Tag+"_common_renamed") || !strings.Contains(gen, `"common.renamed"`) {
		t.Fatalf("generated Go after rename missing new identifier/key:\n%s", gen)
	}
}

func TestStrictKeyAutoDerivedCollisionStableAcrossKeyMaxLengthChange(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	cfgPath := filepath.Join(root, ai18n.ConfigFile)
	cfg := cliLoadConfig(t, cfgPath)
	cfg.KeyMaxLength = 12
	cliSaveConfig(t, cfgPath, cfg)
	add := func(context, tr string) ai18n.MessageInfo {
		t.Helper()
		res := cliRunOK(t, work, "", "--root", root, "add", "This is a very long source message",
			"--context", context, "--scope", "frontend", "--translation", "zh-CN="+tr, "--json")
		var info ai18n.MessageInfo
		if err := json.Unmarshal([]byte(res.Stdout), &info); err != nil {
			t.Fatalf("parse limited collision add: %v\n%s", err, res.Stdout)
		}
		return info
	}
	add("one", "一")
	second := add("two", "二")
	if !strings.HasPrefix(second.Key, "default.thi_") || !strings.HasSuffix(second.VarName, "_thi") {
		t.Fatalf("limited collision = %+v", second)
	}
	cfg = cliLoadConfig(t, cfgPath)
	cfg.KeyMaxLength = 0
	cliSaveConfig(t, cfgPath, cfg)
	editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
		"--key", second.Key, "--source", "Changed source now", "--json")
	var edit struct {
		OldVariable     string `json:"old_variable"`
		NewVariable     string `json:"new_variable"`
		VariableChanged bool   `json:"variable_changed"`
	}
	if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
		t.Fatalf("parse transition edit-source: %v\n%s", err, editRes.Stdout)
	}
	if edit.OldVariable != second.VarName || edit.NewVariable != second.VarName || edit.VariableChanged {
		t.Fatalf("transition edit-source = %+v, want stable %q", edit, second.VarName)
	}
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check struct {
		OK                    bool     `json:"ok"`
		Violations            []string `json:"violations"`
		NonconformingKeyCount int      `json:"nonconforming_key_count"`
		NonconformingKeys     []string `json:"nonconforming_keys"`
	}
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse transition check: %v\n%s", err, checkRes.Stdout)
	}
	if !check.OK || len(check.Violations) != 0 || check.NonconformingKeyCount != 0 || len(check.NonconformingKeys) != 0 {
		t.Fatalf("transition check = %+v", check)
	}
}

func TestStrictKeyAutoDerivedCollisionHashesMixedIntegration(t *testing.T) {
	for _, tc := range []struct {
		name      string
		limit     int
		context   string
		keyPrefix string
		varBase   string
	}{
		// These contexts produce all-digit / all-letter first SHA-256 slices;
		// generated collision hashes must still mix digits and a-f letters and
		// stay stable across edit-source.
		{"digit first hash", 0, "c23", "default.collision_source_", "collision_source"},
		{"letter first hash", 0, "c572", "default.collision_source_", "collision_source"},
		{"short limit digit first hash", 8, "c19", "default.c_", "c"},
		{"limit 9 collision", 9, "two", "default.c_", "c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			work := t.TempDir()
			root := t.TempDir()
			cliInitProject(t, root)
			if tc.limit > 0 {
				cfgPath := filepath.Join(root, ai18n.ConfigFile)
				cfg := cliLoadConfig(t, cfgPath)
				cfg.KeyMaxLength = tc.limit
				cliSaveConfig(t, cfgPath, cfg)
			}
			cliRunOK(t, work, "", "--root", root, "add", "Collision source",
				"--context", "first", "--scope", "frontend", "--translation", "zh-CN=一", "--json")
			addRes := cliRunOK(t, work, "", "--root", root, "add", "Collision source",
				"--context", tc.context, "--scope", "frontend", "--translation", "zh-CN=二", "--json")
			var info ai18n.MessageInfo
			if err := json.Unmarshal([]byte(addRes.Stdout), &info); err != nil {
				t.Fatalf("parse collision add: %v\n%s", err, addRes.Stdout)
			}
			if !strings.HasPrefix(info.Key, tc.keyPrefix) {
				t.Fatalf("collision key = %q, want prefix %q", info.Key, tc.keyPrefix)
			}
			suffix := strings.TrimPrefix(info.Key, tc.keyPrefix)
			if !regexp.MustCompile(`[0-9]`).MatchString(suffix) || !regexp.MustCompile(`[a-f]`).MatchString(suffix) {
				t.Fatalf("collision key %q suffix %q is not mixed hex", info.Key, suffix)
			}
			wantVar := "EN_" + info.Tag + "_" + tc.varBase
			if info.VarName != wantVar {
				t.Fatalf("collision add VarName = %q, want %q", info.VarName, wantVar)
			}
			editRes := cliRunOK(t, work, "", "--root", root, "edit-source",
				"--key", info.Key, "--source", "Changed collision source", "--json")
			var edit struct {
				OldVariable     string `json:"old_variable"`
				NewVariable     string `json:"new_variable"`
				VariableChanged bool   `json:"variable_changed"`
			}
			if err := json.Unmarshal([]byte(editRes.Stdout), &edit); err != nil {
				t.Fatalf("parse collision edit-source: %v\n%s", err, editRes.Stdout)
			}
			if edit.OldVariable != wantVar || edit.NewVariable != wantVar || edit.VariableChanged {
				t.Fatalf("collision edit-source = %+v, want stable %q", edit, wantVar)
			}
		})
	}
}

func TestStrictKeyStableDiagnosticFieldsAndBracketBatchPath(t *testing.T) {
	work := t.TempDir()
	root := t.TempDir()
	cliInitProject(t, root)
	checkRes := cliRunOK(t, work, "", "--root", root, "check", "--json")
	var check map[string]any
	if err := json.Unmarshal([]byte(checkRes.Stdout), &check); err != nil {
		t.Fatalf("parse clean check: %v", err)
	}
	if count, ok := check["nonconforming_key_count"].(float64); !ok || count != 0 {
		t.Fatalf("clean check nonconforming_key_count = %v (present=%v)", check["nonconforming_key_count"], ok)
	}
	if keys, ok := check["nonconforming_keys"].([]any); !ok || len(keys) != 0 {
		t.Fatalf("clean check nonconforming_keys = %v (present=%v)", check["nonconforming_keys"], ok)
	}
	doctorRes := cliRunOK(t, work, "", "--root", root, "doctor", "--json")
	var doctor map[string]any
	if err := json.Unmarshal([]byte(doctorRes.Stdout), &doctor); err != nil {
		t.Fatalf("parse clean doctor: %v", err)
	}
	if count, ok := doctor["nonconforming_key_count"].(float64); !ok || count != 0 {
		t.Fatalf("clean doctor nonconforming_key_count = %v (present=%v)", doctor["nonconforming_key_count"], ok)
	}
	if keys, ok := doctor["nonconforming_keys"].([]any); !ok || len(keys) != 0 {
		t.Fatalf("clean doctor nonconforming_keys = %v (present=%v)", doctor["nonconforming_keys"], ok)
	}
	// Error paths still serialize nonconforming_keys as [] not null.
	missingRoot := t.TempDir()
	cliInitProject(t, missingRoot)
	if err := os.Remove(filepath.Join(missingRoot, "backend", "i18n", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	errDoctor := cliRun(t, work, "", "--root", missingRoot, "doctor", "--json")
	if errDoctor.Code == 0 {
		t.Fatalf("doctor on missing manifest unexpectedly succeeded")
	}
	var errDoc map[string]any
	if err := json.Unmarshal([]byte(errDoctor.Stdout), &errDoc); err != nil {
		t.Fatalf("parse error doctor: %v\n%s", err, errDoctor.Stdout)
	}
	if keys, ok := errDoc["nonconforming_keys"].([]any); !ok || len(keys) != 0 {
		t.Fatalf("error doctor nonconforming_keys = %v (present=%v), want []", errDoc["nonconforming_keys"], ok)
	}
	// Existing file path starting with "[" wins over inline JSON detection.
	cliWriteFile(t, filepath.Join(work, "[batch].json"), `[{"source":"Bracket file","key":"common.bracket_file"}]`)
	res := cliRunOK(t, work, "", "--root", root, "add", "--batch-file", "[batch].json", "--dry-run", "--json")
	var report ai18n.AddBatchReport
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil || len(report.Items) != 1 || report.Items[0].Key != "common.bracket_file" {
		t.Fatalf("bracket filename batch = %+v err=%v stdout=%s", report, err, res.Stdout)
	}
}

func TestStrictKeyLibraryDefaultPolicy(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	if m.StrictKeys {
		t.Fatalf("ai18n.New default StrictKeys = true, want legacy-compatible false (CLI is strict by default)")
	}
	// Default library mode keeps legacy explicit keys working for compatibility.
	info, err := m.AddMessage(ai18n.MessageInput{Source: "Legacy", Key: "legacy", Translations: map[string]string{"zh-CN": "旧"}})
	if err != nil || info.Key != "legacy" {
		t.Fatalf("default library legacy key = %+v err=%v", info, err)
	}
	// Config strict_keys: true opts a library Manager into strict validation.
	strictTrue := true
	m2 := ai18n.New(libNewRoot(t))
	m2.GoOutput = "none"
	if err := m2.ApplyConfig(ai18n.Config{SchemaVersion: 1, StrictKeys: &strictTrue}); err != nil {
		t.Fatalf("ApplyConfig strict_keys: %v", err)
	}
	if !m2.StrictKeys {
		t.Fatalf("ApplyConfig strict_keys:true did not enable StrictKeys")
	}
	if _, err := m2.AddMessage(ai18n.MessageInput{Source: "Bad", Key: "views.camelCase.key"}); err == nil || !strings.Contains(err.Error(), "invalid segment") {
		t.Fatalf("strict config invalid key error = %v", err)
	}
}
