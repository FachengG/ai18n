package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV118FrontendScanIgnoresBackendOnlyScopeMessages(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	for _, in := range []ai18n.MessageInput{
		{Source: "Save", Key: "ui.save", Namespace: "ui", Scope: "frontend", Translations: map[string]string{"zh-CN": "保存"}},
		{Source: "Shared label", Key: "common.shared", Namespace: "common", Scope: "shared", Translations: map[string]string{"zh-CN": "共享"}},
		{Source: "Backend only error", Key: "api.only_backend", Namespace: "api", Scope: "backend", Translations: map[string]string{"zh-CN": "仅后端"}},
	} {
		if _, err := m.AddMessage(in); err != nil {
			t.Fatalf("AddMessage(%s): %v", in.Key, err)
		}
	}
	libWriteFile(t, filepath.Join(root, "frontend", "src", "app.ts"), `export const saveKey = "ui.save";
export const sharedKey = "common.shared";
export const backendKey = "api.only_backend";
export function run(t: (key: string) => string) {
  return [t("ui.save"), t("api.only_backend")];
}
`)
	report, err := m.Check()
	if err != nil {
		t.Fatal(err)
	}
	if report.FrontendDynamicUsages != 2 {
		t.Fatalf("FrontendDynamicUsages = %d, want 2 (backend scope literal must not count): %+v", report.FrontendDynamicUsages, report)
	}
	if report.FrontendUsages != 2 {
		t.Fatalf("FrontendUsages = %d, want 2: %+v", report.FrontendUsages, report)
	}
	if report.Unused != 1 {
		t.Fatalf("Unused = %d, want 1 (backend-only message): %+v", report.Unused, report)
	}
	if len(report.Violations) != 1 || !strings.Contains(report.Violations[0], `unknown frontend message key "api.only_backend"`) {
		t.Fatalf("violations = %v, want unknown backend-only frontend key", report.Violations)
	}
}
