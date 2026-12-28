package tests

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func v114NewRetagProject(t *testing.T) (string, *ai18n.Manager) {
	t.Helper()
	root := libNewRoot(t)
	m := ai18n.New(root)
	return root, m
}

func v114AddMessageInfo(t *testing.T, m *ai18n.Manager, source, key string) ai18n.MessageInfo {
	t.Helper()
	info, err := m.AddMessage(ai18n.MessageInput{
		Source:       source,
		Key:          key,
		Translations: map[string]string{"zh-CN": "译文"},
	})
	if err != nil {
		t.Fatalf("AddMessage(%q, %q): %v", source, key, err)
	}
	return info
}

func TestV114RetagHintGoCheckUpdateLocations(t *testing.T) {
	root, m := v114NewRetagProject(t)
	info := v114AddMessageInfo(t, m, "Save changes", "save_changes")
	if !strings.HasPrefix(info.VarName, "EN_") || !strings.HasSuffix(info.VarName, "_save_changes") {
		t.Fatalf("unexpected current variable name %q", info.VarName)
	}
	handler := `package server

import "example.com/app/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_OLD1_save_changes)
}
`
	libWriteGo(t, root, "backend/server/handler.go", handler)

	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	wantBase := "backend/server/handler.go:6 unknown message variable EN_OLD1_save_changes"
	wantHint := wantBase + " (did you mean " + info.VarName + "? the catalog seed changed; generated variable names use the new tag)"
	libContains(t, joined, wantHint, "Check retag hint")

	// Update goes through the SQLite locations index error path.
	_, err = m.Update()
	libErrContains(t, err, wantHint, "Update locations retag hint")
}

func TestV114RetagHintNoCandidateKeepsExactBaseLine(t *testing.T) {
	root, m := v114NewRetagProject(t)
	if _, err := m.AddMessage(ai18n.MessageInput{
		Source:       "Save changes",
		Key:          "save_changes",
		Translations: map[string]string{"zh-CN": "译文"},
	}); err != nil {
		t.Fatalf("AddMessage: %v", err)
	}

	libWriteGo(t, root, "backend/server/handler.go", `package server

import "example.com/app/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_XXXX_missing)
}
`)
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	base := "backend/server/handler.go:6 unknown message variable EN_XXXX_missing"
	foundExact := false
	for _, v := range report.Violations {
		if v == base {
			foundExact = true
		}
		if strings.Contains(v, base+" (") {
			t.Fatalf("unrelated unknown variable received a retag hint: %s", v)
		}
	}
	if !foundExact {
		t.Fatalf("Check violations missing exact base line %q: %v", base, report.Violations)
	}
	_, err = m.Update()
	if err == nil || !strings.Contains(err.Error(), "unknown message variables:\n  "+base) || strings.Contains(err.Error(), "did you mean") {
		t.Fatalf("Update error = %v, want exact base line without hint", err)
	}

	// Same shape as a current slug but different slug: still no hint.
	libWriteGo(t, root, "backend/server/handler.go", `package server

import "example.com/app/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_OLD1_different_slug)
}
`)
	report, err = m.Check()
	if err != nil {
		t.Fatalf("Check slug mismatch: %v", err)
	}
	for _, v := range report.Violations {
		if strings.Contains(v, "EN_OLD1_different_slug") && strings.Contains(v, "did you mean") {
			t.Fatalf("slug mismatch received a retag hint: %s", v)
		}
	}
}

func TestV114RetagHintMultipleCandidatesSorted(t *testing.T) {
	root, m := v114NewRetagProject(t)
	first := v114AddMessageInfo(t, m, "Save changes", "save.changes")
	second := v114AddMessageInfo(t, m, "Save changes now", "save-changes")
	candidates := []string{first.VarName, second.VarName}
	sort.Strings(candidates)
	if candidates[0] == candidates[1] {
		t.Fatalf("expected distinct candidates, got %v", candidates)
	}
	if !strings.HasSuffix(candidates[0], "_save_changes") || !strings.HasSuffix(candidates[1], "_save_changes") {
		t.Fatalf("candidates do not share expected slug: %v", candidates)
	}

	libWriteGo(t, root, "backend/server/handler.go", `package server

import "example.com/app/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_OLD1_save_changes)
}
`)
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	want := "backend/server/handler.go:6 unknown message variable EN_OLD1_save_changes (did you mean one of " +
		candidates[0] + ", " + candidates[1] + "? the catalog seed changed; generated variable names use the new tag)"
	libContains(t, joined, want, "Check sorted multi-candidate hint")
}

func TestV114RetagHintFrontendScan(t *testing.T) {
	root, m := v114NewRetagProject(t)
	info := v114AddMessageInfo(t, m, "Save changes", "save_changes")
	m.FrontendSourceDirs = []string{"frontend/src"}
	libWriteFile(t, filepath.Join(root, "frontend", "src", "app.ts"),
		"export const stale = EN_OLD1_save_changes;\n")

	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	want := "frontend/src/app.ts:1 unknown frontend message variable EN_OLD1_save_changes (did you mean " +
		info.VarName + "? the catalog seed changed; generated variable names use the new tag)"
	libContains(t, joined, want, "frontend retag hint")
}

func TestV114RetagHintMoreThanThreeCandidates(t *testing.T) {
	root, m := v114NewRetagProject(t)
	var candidates []string
	for i, key := range []string{"save.changes", "save-changes", "save/changes", "save:changes"} {
		info := v114AddMessageInfo(t, m, fmt.Sprintf("Save changes %d", i+1), key)
		candidates = append(candidates, info.VarName)
	}
	sort.Strings(candidates)
	if len(candidates) != 4 {
		t.Fatalf("expected 4 candidates, got %v", candidates)
	}
	// All four messages deliberately share the same slug via keys.
	for _, info := range []string{candidates[0], candidates[1], candidates[2], candidates[3]} {
		if !strings.HasSuffix(info, "_save_changes") {
			t.Fatalf("unexpected slug in %q", info)
		}
	}
	libWriteGo(t, root, "backend/server/handler.go", `package server

import "example.com/app/backend/i18n"

func Message() string {
	return i18n.M(i18n.EN_OLD1_save_changes)
}
`)
	report, err := m.Check()
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	joined := strings.Join(report.Violations, "\n")
	want := "did you mean one of " + candidates[0] + ", " + candidates[1] + ", " + candidates[2] + ", ...?"
	if !strings.Contains(joined, want) {
		t.Fatalf("expected capped sorted candidates %q in %s", want, joined)
	}
}
