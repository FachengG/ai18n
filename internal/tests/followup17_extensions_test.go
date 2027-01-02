package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestFollowup17ScanMixedUnitExtensions(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	libWriteFile(t, filepath.Join(root, "web", "units.vue"), `<template>
  <p>{{ n }} min</p>
  <p>{{ n }} mmol</p>
  <p>{{ n }} rep</p>
  <p>{{ n }} bpm</p>
  <p>tokens {{ n }}</p>
  <p>{{ fmt(n) + ' mmol' }}</p>
  <p>{{ fmt(n) + 'iu' }}</p>
</template>
<script setup>
const n = 1
</script>
`)
	findTexts := func() map[string]int {
		report, err := m.Scan()
		if err != nil {
			t.Fatalf("Scan: %v", err)
		}
		out := map[string]int{}
		for _, w := range report.Warnings {
			out[w.Text]++
		}
		return out
	}
	def := findTexts()
	if def["min"] != 0 || def["bpm"] != 0 || def["tokens"] == 0 {
		t.Fatalf("default unit filtering = %v, want min/bpm filtered and tokens reported", def)
	}
	if def["mmol"] != 0 || def["iu"] != 0 || def[" mmol"] != 0 {
		t.Fatalf("built-in mmol/iu units must filter by default; got %v", def)
	}
	if def["rep"] == 0 {
		t.Fatalf("default scan should report non-unit rep fragment; got %v", def)
	}
	cfg, err := ai18n.LoadConfig(writeConfigFile(t, `{
  "schema_version": 1,
  "scan_mixed_units_add": ["rep"],
  "scan_mixed_units_remove": ["min", "mmol"]
}`))
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if err := m.ApplyConfig(cfg); err != nil {
		t.Fatalf("ApplyConfig: %v", err)
	}
	got := findTexts()
	if got["rep"] != 0 {
		t.Fatalf("configured unit rep should be filtered; got %v", got)
	}
	if got["min"] == 0 || got["mmol"] == 0 {
		t.Fatalf("removed units min/mmol should be reported again as copy; got %v", got)
	}
	if got["iu"] != 0 || got["bpm"] != 0 || got["tokens"] == 0 {
		t.Fatalf("default unit/copy behavior changed unexpectedly after override; got %v", got)
	}
}

func TestFollowup17ScanCopyAttributeExtensions(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	libWriteFile(t, filepath.Join(root, "web", "attrs.vue"), `<template>
  <input :value="'Search'" />
  <p :summary="'Summary copy'"></p>
  <div :text="'Choose date'"></div>
  <div data-summary="Data summary"></div>
  <p :data-summary="'Data bound summary'"></p>
  <div title="Static title" data-title="Data title"></div>
  <button :aria-label="'Diagnostics'"></button>
</template>
`)
	scanTexts := func() map[string]int {
		report, err := m.Scan()
		if err != nil {
			t.Fatalf("Scan: %v", err)
		}
		out := map[string]int{}
		for _, w := range report.Warnings {
			out[w.Text]++
		}
		return out
	}
	def := scanTexts()
	if def["Search"] != 0 || def["Summary copy"] != 0 || def["Data summary"] != 0 || def["Data bound summary"] != 0 {
		t.Fatalf("default copy attrs should not report value/summary: %v", def)
	}
	if def["Static title"] == 0 || def["Data title"] == 0 {
		t.Fatalf("default title/data-title static copy should report: %v", def)
	}
	cfg, err := ai18n.LoadConfig(writeConfigFile(t, `{
  "schema_version": 1,
  "scan_copy_attributes_add": [":value", "summary"],
  "scan_copy_attributes_remove": ["text", "title"]
}`))
	if err != nil {
		t.Fatalf("LoadConfig copy attrs: %v", err)
	}
	if err := m.ApplyConfig(cfg); err != nil {
		t.Fatalf("ApplyConfig copy attrs: %v", err)
	}
	got := scanTexts()
	if got["Search"] == 0 || got["Summary copy"] == 0 || got["Data summary"] == 0 ||
		got["Data bound summary"] == 0 || got["Diagnostics"] == 0 {
		t.Fatalf("configured copy attrs missing: %v", got)
	}
	if got["Choose date"] != 0 {
		t.Fatalf("removed copy attr text should stop reporting Choose date: %v", got)
	}
	if got["Static title"] != 0 || got["Data title"] != 0 {
		t.Fatalf("removed title attr should stop static title/data-title reporting: %v", got)
	}
}

func TestFollowup17FrontendKeyCallerExtension(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	libWriteFile(t, filepath.Join(root, "web", "labels.ts"),
		"const a = translateKey(\"unknown.one\")\n"+
			"const b = i18n.translate(\"unknown.two\")\n"+
			"const c = foo.translateKey(\"unknown.three\")\n"+
			"\ntranslateKey(\"unknown.four\")\n"+
			"const d = $t(\"unknown.five\")\n"+
			"const e = obj?.t(\"unknown.six\")\n"+
			"const f = $te(\"unknown.seven\")\n"+
			"const g = (fn()).t(\"unknown.eight\")\n"+
			"const h = ctx\n  .t(\"unknown.nine\")\n")
	m.FrontendSourceDirs = []string{"web"}
	cfg, err := ai18n.LoadConfig(writeConfigFile(t, `{
  "schema_version": 1,
  "frontend_key_callers_add": ["translateKey", "i18n.translate"]
}`))
	if err != nil {
		t.Fatalf("LoadConfig key callers: %v", err)
	}
	if err := m.ApplyConfig(cfg); err != nil {
		t.Fatalf("ApplyConfig key callers: %v", err)
	}
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	for _, key := range []string{
		"unknown.one", "unknown.two", "unknown.three", "unknown.four",
		"unknown.five", "unknown.six", "unknown.seven", "unknown.eight", "unknown.nine",
	} {
		if !strings.Contains(joined, "unknown frontend message key \""+key+"\"") {
			t.Fatalf("custom key caller %q not reported; violations=%v", key, report.Violations)
		}
	}
	if !strings.Contains(joined, "web/labels.ts:5 unknown frontend message key \"unknown.four\"") {
		t.Fatalf("custom caller at line start reported wrong line: %v", report.Violations)
	}
	m.FrontendKeyCallersAdd = nil
	report, err = m.Check()
	if err != nil {
		t.Fatalf("Check default: %v", err)
	}
	if strings.Contains(strings.Join(report.Violations, "\n"), "unknown.one") {
		t.Fatalf("default scanner should ignore custom caller; violations=%v", report.Violations)
	}
}
