package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func followup18Manager(t *testing.T, keys []string, files map[string]string) (*ai18n.Manager, string) {
	t.Helper()
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	for _, key := range keys {
		if _, err := m.AddMessage(ai18n.MessageInput{
			Source: key + "-en", Key: key, Scope: "frontend",
			Translations: map[string]string{"zh-CN": key + "-zh"},
		}); err != nil {
			t.Fatalf("AddMessage %s: %v", key, err)
		}
	}
	m.FrontendSourceDirs = []string{"web"}
	for name, content := range files {
		libWriteFile(t, filepath.Join(root, "web", name), content)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	return m, root
}

func followup18AssertUnused(t *testing.T, m *ai18n.Manager, protected, removable []string) {
	t.Helper()
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	unused := map[string]bool{}
	for _, key := range report.UnusedKeys {
		unused[key] = true
	}
	for _, key := range protected {
		if unused[key] {
			t.Errorf("key %q reported unused; unused=%v", key, report.UnusedKeys)
		}
	}
	for _, key := range removable {
		if !unused[key] {
			t.Errorf("expected key %q unused; unused=%v", key, report.UnusedKeys)
		}
	}
	if len(report.UnusedKeys) != len(removable) {
		t.Errorf("unused key count = %d (%v), want %d (%v)", len(report.UnusedKeys), report.UnusedKeys, len(removable), removable)
	}
	prune, err := m.PruneUnusedMessages(true, true)
	if err != nil {
		t.Fatalf("PruneUnusedMessages dry-run: %v", err)
	}
	removed := map[string]bool{}
	for _, key := range prune.RemovedKeys {
		removed[key] = true
	}
	for _, key := range protected {
		if removed[key] {
			t.Errorf("prune would remove protected key %q; removed=%v", key, prune.RemovedKeys)
		}
	}
	for _, key := range removable {
		if !removed[key] {
			t.Errorf("prune should remove %q; removed=%v", key, prune.RemovedKeys)
		}
	}
}

func TestFollowup18VueCodePreExecutableMustacheUsage(t *testing.T) {
	protected := []string{"p.inside", "code.inside", "pre.inside", "ternary.inside", "attr.inside"}
	removable := []string{}
	m, _ := followup18Manager(t, protected, map[string]string{
		"Code.vue": `<script setup lang="ts">
const flag = true;
const row = { value: 'x' };
</script>
<template>
  <p>{{ t('p.inside') }}</p>
  <code>{{ t('code.inside') }}</code>
  <pre>{{ t('pre.inside') }}</pre>
  <code>{{ flag ? t('ternary.inside') : row.value }}</code>
  <code :title="t('attr.inside')">sample</code>
</template>
`,
	})
	followup18AssertUnused(t, m, protected, removable)
}

func TestFollowup18DynamicTemplateEscapedStaticSegments(t *testing.T) {
	protected := []string{
		"e1.week", "e1.month", "e2.week", "e2.month",
		"e3.week", "e3.month", "e4.week", "e4.month",
		"e5.week", "e5.month", "e6.week", "e6.month",
		"views.report.week", "views.report.month",
		"v1.week", "v1.month",
	}
	removable := []string{
		"e1.extra", "e2.extra", "e3.extra", "e4.extra", "e5.extra", "e6.extra",
		"views.report.extra", "v1.extra", "wrong.week",
	}
	keys := append(append([]string{}, protected...), removable...)
	m, _ := followup18Manager(t, keys, map[string]string{
		"e.ts": `export function e1(t: (k: string) => string, period: "week" | "month") { return t(` + "`e1\\x2e${period}`" + `) }
export function e2(t: (k: string) => string, period: "week" | "month") { return t(` + "`e2\\u002e${period}`" + `) }
export function e3(t: (k: string) => string, period: "week" | "month") { return t("e3\x2e" + period) }
export function e4(t: (k: string) => string, period: "week" | "month") { return t("e4\u002e" + period) }
export function e5(t: (k: string) => string, period: "week" | "month") { return t(` + "`e5\\x2e`" + ` + period) }
export function e6(t: (k: string) => string, period: "week" | "month") { return t("e6" + "\x2e" + period) }
export function reportX(t: (k: string) => string, period: "week" | "month") { return t(` + "`views.\\x72eport.${period}`" + `) }
export function reportU4(t: (k: string) => string, period: "week" | "month") { return t(` + "`views.\\u0072eport.${period}`" + `) }
export function reportUB(t: (k: string) => string, period: "week" | "month") { return t(` + "`views.\\u{72}eport.${period}`" + `) }
export function reportLine(t: (k: string) => string, period: "week" | "month") { return t(` + "`views.\\\nreport.${period}`" + `) }
export function star(t: (k: string) => string, period: "week" | "month") { return t(` + "`w\\x2a.${period}`" + `) }
export function plusStar(t: (k: string) => string, period: "week" | "month") { return t("w*." + period) }
`,
		"Esc.vue": `<template>
  <p :title="t(` + "`v1\\x2e${period}`" + `)"></p>
</template>
<script setup lang="ts">
const period: "week" | "month" = "week"
function helper(t: (k: string) => string, p: "week" | "month") {
  return t(` + "`v1\\u002e${p}`" + `)
}
</script>
`,
	})
	followup18AssertUnused(t, m, protected, removable)
}

func TestFollowup18VueDirectiveLocalsAreScopedToSubtree(t *testing.T) {
	protected := []string{
		"forloop.week", "forloop.month", "forloop.extra",
		"slotsib.week", "slotsib.month", "slotsib.extra",
		"slotparen.week", "slotparen.month", "slotparen.extra",
		"after.week", "after.month",
		"after2.week", "after2.month",
		"after3.week", "after3.month",
		"defaultsib.week", "defaultsib.month",
		"computed.week",
	}
	removable := []string{
		"after.extra", "after2.extra", "after3.extra", "defaultsib.extra",
		"computed.extra",
		"ctrl.extra",
	}
	keys := append(append([]string{}, protected...), removable...)
	m, _ := followup18Manager(t, keys, map[string]string{
		"Scope.vue": `<template>
  <li v-for="period in periods">{{ period }} {{ t(` + "`forloop.${period}`" + `) }}</li>
  <p>{{ t(` + "`after.${period}`" + `) }}</p>
  <MyComp v-slot="{ period }">{{ t(` + "`slotsib.${period}`" + `) }}</MyComp>
  <p>{{ t(` + "`after2.${period}`" + `) }}</p>
  <li v-for="({ period = fallback }) in items">{{ t(` + "`forloop.${period}`" + `) }} {{ t(` + "`defaultsib.${fallback}`" + `) }}</li>
  <p>{{ t(` + "`defaultsib.${fallback}`" + `) }}</p>
  <Comp v-slot="({ period })">{{ t(` + "`slotparen.${period}`" + `) }}</Comp>
  <p>{{ t(` + "`after3.${period}`" + `) }}</p>
  <li v-for="({ [keyName]: period }) in items">{{ t(` + "`computed.${keyName}`" + `) }}</li>
</template>
<script setup lang="ts">
const period: "week" | "month" = "week"
const keyName: "week" | "month" = "week"
const fallback: "week" | "month" = "week"
const periods = ["x"]
const items: { period?: "week" | "month" }[] = []
</script>
`,
		"Control.vue": `<template>
  <p>{{ t(` + "`ctrl.${period}`" + `) }}</p>
</template>
<script setup lang="ts">
const period: "week" | "month" = "week"
</script>
`,
	})
	followup18AssertUnused(t, m, protected, removable)
}

func TestFollowup18ConstInitializerVariants(t *testing.T) {
	protected := []string{
		"multi.week",
		"tplinit.week",
		"escinit.week",
		"crlf.week",
		"multitern.week", "multitern.month",
	}
	removable := []string{
		"multi.extra",
		"tplinit.extra",
		"escinit.extra",
		"crlf.extra",
		"multitern.extra",
	}
	keys := append(append([]string{}, protected...), removable...)
	m, _ := followup18Manager(t, keys, map[string]string{
		"consts.ts": `export function multi(t: (k: string) => string) {
  const a = 1, period = "week"
  return t(` + "`multi.${period}`" + `)
}
export function tpl(t: (k: string) => string) {
  const period = ` + "`week`" + `
  return t(` + "`tplinit.${period}`" + `)
}
export function escaped(t: (k: string) => string) {
  const period = "\x77eek"
  return t(` + "`escinit.${period}`" + `)
}
export function multiTern(t: (k: string) => string, flag: boolean) {
  const a = 1, period = flag ? "week" : "month"
  return t(` + "`multitern.${period}`" + `)
}
`,
		"crlf.ts": "export function crlf(t: (k: string) => string) {\r\n  const period = \"we\\\r\nek\"\r\n  return t(`crlf.${period}`)\r\n}\r\n",
	})
	followup18AssertUnused(t, m, protected, removable)
}

func TestFollowup18BatchTagKeyRename(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.GoOutput = "none"
	info, err := m.AddMessage(ai18n.MessageInput{
		Source: "Hello", Key: "hello",
		Translations: map[string]string{"zh-CN": "你好"},
	})
	if err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	report, err := m.AddBatch([]ai18n.MessageInput{{Tag: info.Tag, Key: "common.hello"}}, ai18n.AddOptions{})
	if err != nil {
		t.Fatalf("AddBatch key rename: %v", err)
	}
	if report.Existing != 1 || report.Added != 0 || len(report.Items) != 1 ||
		report.Items[0].Tag != info.Tag || report.Items[0].Key != "common.hello" {
		t.Fatalf("rename report = %+v, want existing tag %s key common.hello", report, info.Tag)
	}
	if len(report.Mappings) != 1 || report.Mappings[0].Tag != info.Tag || report.Mappings[0].Key != "common.hello" {
		t.Fatalf("rename mappings = %+v", report.Mappings)
	}
	manifestPath := filepath.Join(root, "backend", "i18n", "manifest.json")
	doc := libReadManifest(t, manifestPath)
	if len(doc.Messages) != 1 || doc.Messages[0].Tag != info.Tag || doc.Messages[0].Key != "common.hello" {
		t.Fatalf("manifest after rename = %+v, want one message tag %s key common.hello", doc.Messages, info.Tag)
	}
	zh := libReadFile(t, filepath.Join(root, "backend", "i18n", "locales", "zh-CN.json"))
	if !strings.Contains(zh, "你好") {
		t.Fatalf("translation lost after key rename: %s", zh)
	}
	other, err := m.AddMessage(ai18n.MessageInput{Source: "Other", Key: "other"})
	if err != nil {
		t.Fatalf("AddMessage other: %v", err)
	}
	if _, err := m.AddBatch([]ai18n.MessageInput{{Tag: info.Tag, Key: other.Key}}, ai18n.AddOptions{}); err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("conflicting key rename error = %v, want already used", err)
	}
	doc = libReadManifest(t, manifestPath)
	for _, msg := range doc.Messages {
		if msg.Tag == info.Tag && msg.Key != "common.hello" {
			t.Fatalf("failed rename mutated message: %+v", msg)
		}
	}
}
