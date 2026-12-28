package tests

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func goTestTempModule(t *testing.T, dir, testName string) {
	t.Helper()
	libWriteFile(t, filepath.Join(dir, "go.mod"), "module example.com/out\n\ngo 1.22\n")
	libWriteFile(t, filepath.Join(dir, testName), `package i18n

import "testing"

func TestGeneratedCompiles(t *testing.T) {}
`)
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package in %s failed to build: %v\n%s", dir, err, out)
	}
}

func TestV113GoOutputSelfContainedMinimalMessageKey(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	info := libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
	gen := libReadFile(t, m.Paths().GoOutput)
	if strings.Count(gen, "type MessageKey struct") != 1 {
		t.Fatalf("messages_gen.go should define minimal MessageKey once:\n%s", gen)
	}
	if !strings.Contains(gen, "source string") || !strings.Contains(gen, "tag    string") {
		t.Fatalf("minimal MessageKey missing fields:\n%s", gen)
	}
	dir := filepath.Dir(m.Paths().GoOutput)
	libWriteFile(t, filepath.Join(dir, "generated_fields_test.go"), fmt.Sprintf(`package i18n

import "testing"

func TestGeneratedMessageKeyFields(t *testing.T) {
	if %s.source != "Hello" || %s.tag != %s {
		t.Fatalf("fields = %%q/%%q, want Hello/%s", %s.source, %s.tag)
	}
}
`, info.VarName, info.VarName, fmt.Sprintf("%q", info.Tag), info.Tag, info.VarName, info.VarName))
	goTestTempModule(t, dir, "compile_marker_test.go")
	libCheckClean(t, m, "self-contained go_output")
}

func TestV113GoOutputOmitsTypeWithGoRuntimeTarget(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "go_runtime",
		Output:   "backend/i18n/runtime_gen.go",
		Package:  "i18n",
	}}
	libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
	genPath := m.Paths().GoOutput
	gen := libReadFile(t, genPath)
	if strings.Contains(gen, "type MessageKey struct") {
		t.Fatalf("messages_gen.go duplicated MessageKey despite same-dir go_runtime target:\n%s", gen)
	}
	runtime := libReadFile(t, filepath.Join(root, "backend", "i18n", "runtime_gen.go"))
	if !strings.Contains(runtime, "type MessageKey struct") {
		t.Fatalf("runtime_gen.go missing MessageKey:\n%s", runtime)
	}
	goTestTempModule(t, filepath.Dir(genPath), "compile_marker_test.go")
	libCheckClean(t, m, "go_output + go_runtime target")
}

func TestV113GoOutputOmitsTypeWithHandwrittenMessageKey(t *testing.T) {
	root := libNewRoot(t)
	dir := filepath.Join(root, "backend", "i18n")
	libWriteFile(t, filepath.Join(dir, "i18n.go"), `package i18n

type MessageKey struct {
	source string
	tag    string
}

func M(k MessageKey) string { return k.tag }
`)
	m := ai18n.New(root)
	libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
	gen := libReadFile(t, m.Paths().GoOutput)
	if strings.Contains(gen, "type MessageKey struct") {
		t.Fatalf("messages_gen.go duplicated handwritten MessageKey:\n%s", gen)
	}
	goTestTempModule(t, dir, "compile_marker_test.go")
	libCheckClean(t, m, "handwritten MessageKey runtime")
}

func TestV113GoOutputKeepsTypeWithRuntimeInOtherDir(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.CodegenTargets = []ai18n.CodegenTarget{{
		Language: "go_runtime",
		Output:   "backend/runtime/runtime_gen.go",
		Package:  "rt",
	}}
	libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
	gen := libReadFile(t, m.Paths().GoOutput)
	if !strings.Contains(gen, "type MessageKey struct") {
		t.Fatalf("messages_gen.go missing minimal MessageKey when runtime is in another directory:\n%s", gen)
	}
	libCheckClean(t, m, "go_output with separate runtime directory")
}

func TestV113ConfiguredGeneratedOutputsExcludedFromScans(t *testing.T) {
	root := libNewRoot(t)
	libWriteFile(t, filepath.Join(root, "templates", "frontend.txt"), `const hardcoded = "Hello hardcoded user-facing text";
export const ref = "EN_ZZZZ_not_a_real_message";
export function bad(t: (key: string) => string) { return t("missing.key"); }
`)
	libWriteFile(t, filepath.Join(root, "templates", "go.txt"), `package server

func Bad() {
	_ = "Hardcoded user-facing Go message"
	_ = i18n.M("literal hardcoded call")
}
`)
	m := ai18n.New(root)
	m.FrontendSourceDirs = []string{"frontend/src"}
	m.GoSourceDirs = []string{"backend"}
	m.ScanDirs = []string{"frontend/src", "backend"}
	m.CodegenTargets = []ai18n.CodegenTarget{
		{Language: "template", Output: "frontend/src/generated/custom.ts", Template: "templates/frontend.txt"},
		{Language: "template", Output: "backend/server/generated_messages.go", Template: "templates/go.txt"},
	}
	libAddOK(t, m, "Hello", map[string]string{"zh-CN": "你好"})
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}

	// Configured generated outputs must not be scanned as source.
	check := libCheckClean(t, m, "configured outputs auto-excluded")
	if check.Usages != 0 {
		t.Fatalf("Usages = %d, want 0 (generated Go output must not be scanned)", check.Usages)
	}
	scan, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, finding := range append(append([]ai18n.ScanFinding{}, scan.Errors...), scan.Warnings...) {
		if strings.Contains(finding.File, "generated/custom.ts") || strings.Contains(finding.File, "generated_messages.go") {
			t.Fatalf("Scan reported configured generated output %s: %+v", finding.File, finding)
		}
	}
	rows, err := m.Locations(ai18n.LocationFilter{})
	if err != nil {
		t.Fatalf("Locations: %v", err)
	}
	for _, row := range rows {
		if strings.Contains(row.File, "generated_messages.go") || strings.Contains(row.File, "generated/custom.ts") {
			t.Fatalf("Locations indexed configured generated output: %+v", row)
		}
	}

	// Freshness verification is unaffected by scan exclusion.
	frontendOut := filepath.Join(root, "frontend", "src", "generated", "custom.ts")
	original := libReadFile(t, frontendOut)
	libWriteFile(t, frontendOut, original+"\n// stale\n")
	stale, err := m.Check()
	if err != nil {
		t.Fatalf("Check stale: %v", err)
	}
	if !strings.Contains(strings.Join(stale.Violations, "\n"), "generated template interface") {
		t.Fatalf("stale configured output not reported: %v", stale.Violations)
	}
	if _, err := m.Update(); err != nil {
		t.Fatalf("Update after stale edit: %v", err)
	}
	libCheckClean(t, m, "configured output refreshed")
}
