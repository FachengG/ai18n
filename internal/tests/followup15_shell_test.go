package tests

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCLIFollowup15SuggestionCommandsAreShellRunnable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell suggestion round-trip")
	}
	root := t.TempDir()
	work := t.TempDir()
	cliRunOK(t, work, "", "--root", root, "init", "--source-locale", "en-US", "--go-output", "none")
	src := "const lang = navigator.language\n" +
		"const a = lang === 'zh' ? 'Café break' : 'English unicode escape'\n" +
		"const b = lang === 'zh' ? 'It\\'s here' : 'English quote'\n" +
		"const c = lang === 'zh' ? 'Costs \\x245 today' : 'English price'\n" +
		"const d = lang === 'en' ? `K11 total \\${amount} items` : 'English escape'\n" +
		"const e = lang === 'zh' ? `Tick \\x60cmd\\x60 text` : 'English tick'\n" +
		"const f = lang === 'zh' ? 'Line one\\nLine two' : 'English newline'\n"
	cliWriteFile(t, filepath.Join(root, "src", "escapes.js"), src)
	genericSrc := "export function G() {\n" +
		"  return <div title=\"Costs $5 today\" aria-label=\"Use `cmd` now\">Run $(id) now</div>\n" +
		"}\n"
	cliWriteFile(t, filepath.Join(root, "src", "generic.tsx"), genericSrc)
	cliWriteFile(t, filepath.Join(root, "src", "goerr", "err.go"), "package goerr\n\nimport \"errors\"\n\nvar ErrA = errors.New(\"Go Costs $5 today\")\nvar ErrB = errors.New(\"Go Tick `cmd` today\")\n")
	cliWriteFile(t, filepath.Join(root, "src", "pyapp.py"), "def f():\n    raise ValueError(\"Py Tick `cmd` now\")\n")
	cliWriteFile(t, filepath.Join(root, "src", "Native.swift"), "import SwiftUI\nstruct V: View { var body: some View { Text(\"Swift Backtick `cmd` now\") } }\n")

	res := cliRunOK(t, work, "", "--root", root, "scan", "--json")
	var report struct {
		Warnings []struct {
			Kind       string `json:"kind"`
			Text       string `json:"text"`
			Suggestion string `json:"suggestion"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &report); err != nil {
		t.Fatalf("scan json: %v\n%s", err, res.Stdout)
	}
	want := map[string]string{
		"Café break":                "",
		"It's here":                 "",
		"Costs $5 today":            "",
		"K11 total ${amount} items": "",
		"Tick `cmd` text":           "",
		"Line one\nLine two":        "",
		"Use `cmd` now":             "",
		"Run $(id) now":             "",
		"Go Costs $5 today":         "",
		"Go Tick `cmd` today":       "",
		"Py Tick `cmd` now":         "",
		"Swift Backtick `cmd` now":  "",
	}
	commands := map[string]string{}
	for _, w := range report.Warnings {
		if _, ok := want[w.Text]; ok {
			commands[w.Text] = w.Suggestion
		}
	}
	for text := range want {
		if _, ok := commands[text]; !ok {
			t.Fatalf("missing warning for %q; warnings=%+v", text, report.Warnings)
		}
	}
	quotedBin := "'" + strings.ReplaceAll(cliBinPath, "'", `'\''`) + "'"
	for text, suggestion := range commands {
		cmd := suggestion
		if idx := strings.Index(cmd, `"; `); idx >= 0 {
			cmd = cmd[:idx+1]
		} else if idx := strings.Index(cmd, `", then `); idx >= 0 {
			cmd = cmd[:idx+1]
		}
		cmd = strings.Replace(cmd, "ain ", quotedBin+" ", 1)
		execCmd := exec.Command("/bin/sh", "-c", cmd)
		execCmd.Dir = root
		if out, err := execCmd.CombinedOutput(); err != nil {
			t.Fatalf("suggestion for %q is not shell-runnable: %v\ncmd=%s\nout=%s", text, err, cmd, out)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, "backend", "i18n", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Messages []struct {
			Source string `json:"source"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	stored := map[string]bool{}
	for _, msg := range manifest.Messages {
		stored[msg.Source] = true
	}
	for text := range want {
		if !stored[text] {
			t.Errorf("ain add suggestion stored wrong source; missing %q in manifest sources %v", text, stored)
		}
	}
}
