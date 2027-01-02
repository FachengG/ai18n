package jsparse

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func parseTree(root string) (units, failed int, failures []string, err error) {
	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info == nil {
			return nil
		}
		if info.IsDir() {
			switch info.Name() {
			case "node_modules", ".git", "dist", "build", "tests", "test":
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".vue" && ext != ".js" && ext != ".ts" && ext != ".tsx" && ext != ".jsx" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if ext == ".vue" {
			sfc := SplitVue(string(raw))
			for _, script := range sfc.Scripts {
				units++
				if _, err := Parse(path, script.Content, script.Lang); err != nil {
					failed++
					if len(failures) < 5 {
						failures = append(failures, err.Error())
					}
				}
			}
			return nil
		}
		lang, _ := LangForExt(ext)
		units++
		if _, err := Parse(path, string(raw), lang); err != nil {
			failed++
			if len(failures) < 5 {
				failures = append(failures, err.Error())
			}
		}
		return nil
	})
	return units, failed, failures, walkErr
}

func TestParseSmokeExamples(t *testing.T) {
	root := filepath.Join("..", "..", "..", "examples")
	if _, err := os.Stat(root); err != nil {
		t.Skip("examples directory not present")
	}
	totalUnits := 0
	for _, sub := range []string{"vue/frontend", "react/frontend", "angular/frontend"} {
		dir := filepath.Join(root, sub)
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		units, failed, failures, err := parseTree(dir)
		if err != nil {
			t.Fatalf("%s: walk: %v", dir, err)
		}
		if units == 0 {
			t.Fatalf("%s: no parse units found", dir)
		}
		if failed > 0 {
			t.Fatalf("%s: %d/%d units failed to parse: %v", dir, failed, units, failures)
		}
		totalUnits += units
	}
	if totalUnits == 0 {
		t.Fatal("no example frontend directories were found to parse")
	}
}

// TestParseSmokeOptionalRoot parses an optional workspace selected with
// AI18N_SMOKE_ROOT (for example a local real project); it is skipped by
// default so CI and other machines do not depend on personal paths.
func TestParseSmokeOptionalRoot(t *testing.T) {
	root := strings.TrimSpace(os.Getenv("AI18N_SMOKE_ROOT"))
	if root == "" {
		t.Skip("AI18N_SMOKE_ROOT is not set")
	}
	if _, err := os.Stat(root); err != nil {
		t.Skipf("AI18N_SMOKE_ROOT %s is not present", root)
	}
	units, failed, failures, err := parseTree(root)
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	if units == 0 {
		t.Skipf("no parse units found under %s", root)
	}
	if failed > 0 {
		t.Fatalf("%d/%d units failed to parse: %v", failed, units, failures)
	}
}
