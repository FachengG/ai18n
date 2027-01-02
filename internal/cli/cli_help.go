package cli

import (
	"flag"
	"fmt"
	"io"
	"runtime"
	"strings"
)

func handleCompletion(g globals, args []string, stdout, stderr io.Writer) int {
	c := newCommand("completion", g, nil)
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("completion", "completion requires exactly one shell: bash, zsh, fish or powershell", stderr)
	}
	var script string
	switch strings.ToLower(strings.TrimSpace(pos[0])) {
	case "bash":
		script = bashCompletionScript
	case "zsh":
		script = zshCompletionScript
	case "fish":
		script = fishCompletionScript
	case "powershell", "pwsh":
		script = powershellCompletionScript
	default:
		return usageError("completion", fmt.Sprintf("unsupported shell %q (supported: bash, zsh, fish, powershell)", pos[0]), stderr)
	}
	_, _ = fmt.Fprint(stdout, script)
	return 0
}

func handleVersion(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("version", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print version metadata as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("version", "version does not take positional arguments", stderr)
	}
	if jsonOut {
		report := versionCLIReport{Name: "ai18n", Version: effectiveVersion(), OS: runtime.GOOS, Arch: runtime.GOARCH}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n %s\n", effectiveVersion())
	return 0
}

// versionCLIReport is the machine-readable report emitted by
// `ain version --json`.
type versionCLIReport struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	OS      string `json:"os"`
	Arch    string `json:"arch"`
}

func handleHelp(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("help", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print command metadata or the selected command help as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) == 0 {
		if jsonOut {
			report := rootHelpCLIReport()
			if err := writeJSON(stdout, report); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		_, _ = fmt.Fprint(stdout, rootHelpText())
		return 0
	}
	if len(pos) > 1 {
		return usageError("help", "help accepts at most one command", stderr)
	}
	target := pos[0]
	h, ok := commandHelp(target)
	if !ok {
		_, _ = fmt.Fprintf(stderr, "ai18n: unknown command %q\n", target)
		_, _ = fmt.Fprint(stderr, rootHelpText())
		return 2
	}
	if jsonOut {
		report := commandHelpCLIReport{Command: target, Help: h}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprint(stdout, h)
	return 0
}

// helpCLIReport is the machine-readable command catalog emitted by
// `ain help --json`.
type helpCLIReport struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Usage       string            `json:"usage"`
	Commands    []helpCommandInfo `json:"commands"`
	GlobalFlags []string          `json:"global_flags"`
	Examples    []string          `json:"examples"`
}

type helpCommandInfo struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

type commandHelpCLIReport struct {
	Command string `json:"command"`
	Help    string `json:"help"`
}

func rootHelpCLIReport() helpCLIReport {
	return helpCLIReport{
		Name:    "ai18n",
		Version: effectiveVersion(),
		Usage:   "ai18n <command> [flags] [args]",
		Commands: []helpCommandInfo{
			{Name: "init", Summary: "Create .ai18n.json, manifest and primary locale file"},
			{Name: "new-locale", Summary: "Create an empty locale file scaffolded with every manifest tag"},
			{Name: "add", Summary: "Add a canonical source message and print its generated variable"},
			{Name: "set", Summary: "Set a translation for a canonical source message"},
			{Name: "search", Summary: "Search messages by tag/UNID, key, source, or translation text"},
			{Name: "update", Summary: "Refresh usage locations, locale scaffolds and generated files"},
			{Name: "check", Summary: "Validate the catalog, generated files and translations"},
			{Name: "generate", Summary: "Generate the Go MessageKey file and configured codegen targets"},
			{Name: "missing", Summary: "List untranslated messages (locale<TAB>tag<TAB>source)"},
			{Name: "scan", Summary: "Scan sources for raw i18n calls and suspected hardcoded copy"},
			{Name: "locations", Summary: "Query the SQLite variable-location index maintained by update"},
			{Name: "watch", Summary: "Watch source files and incrementally refresh locations/generated files"},
			{Name: "status", Summary: "Summarize the catalog, locales, missing translations and check result"},
			{Name: "doctor", Summary: "Diagnose catalog health, seed/tag integrity, index and generated files"},
			{Name: "migrate", Summary: "Import a legacy nested JSON key -> text catalog with semantic keys"},
			{Name: "convert", Summary: "Convert locale source format/layout and/or migrate legacy tag prefixes"},
			{Name: "set-source-locale", Summary: "Promote an existing locale to the canonical source locale"},
			{Name: "remove", Summary: "Remove a message by tag or key (compacts slots and reports tag changes)"},
			{Name: "edit-source", Summary: "Update a message's canonical source while preserving its tag and key"},
			{Name: "merge", Summary: "Merge another catalog with the same seed, preserving tags where possible"},
			{Name: "export", Summary: "Export a complete CSV/TSV translation table"},
			{Name: "import", Summary: "Import a CSV/TSV translation table"},
			{Name: "agent-read", Summary: "Print embedded offline i18n standards/reference docs for agents (alias: agent_read)"},
			{Name: "completion", Summary: "Print shell completion for bash, zsh, fish or powershell"},
			{Name: "version", Summary: "Print the version"},
			{Name: "help", Summary: "Show help (optionally for one command)"},
		},
		GlobalFlags: []string{
			"--root <dir>",
			"--config <path>",
			"-h, --help",
			"--version",
		},
		Examples: rootHelpExamples(),
	}
}

func rootHelpExamples() []string {
	return []string{
		"ain init --source-locale en-US --locale-format i18n --locale-layout bundle",
		"ain add \"Save changes\" --key common.save_changes --namespace common --json",
		"ain update --json",
		"ain check --json",
		"ain scan --strict --json",
		"ain agent-read python-standard",
		"ain help --json",
		"ain version --json",
	}
}

func run(args []string, stdinIsTerminal bool, stdin io.Reader, stdout, stderr io.Writer) int {
	g, helpFirst, versionFirst, rest, err := parseLeading(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "ai18n: %v\n", err)
		printShortUsage(stderr)
		return 2
	}
	if versionFirst {
		_, _ = fmt.Fprintf(stdout, "ai18n %s\n", effectiveVersion())
		return 0
	}
	if len(rest) == 0 {
		if helpFirst {
			_, _ = fmt.Fprint(stdout, rootHelpText())
			return 0
		}
		printShortUsage(stderr)
		return 2
	}
	cmd := rest[0]
	cmdArgs := rest[1:]
	if helpFirst {
		if h, ok := commandHelp(cmd); ok {
			_, _ = fmt.Fprint(stdout, h)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "ai18n: unknown command %q\n", cmd)
		printShortUsage(stderr)
		return 2
	}
	switch cmd {
	case "init":
		return handleInit(g, cmdArgs, stdout, stderr)
	case "new-locale":
		return handleNewLocale(g, cmdArgs, stdout, stderr)
	case "add":
		return handleAdd(g, cmdArgs, stdinIsTerminal, stdin, stdout, stderr)
	case "set":
		return handleSet(g, cmdArgs, stdout, stderr)
	case "search":
		return handleSearch(g, cmdArgs, stdout, stderr)
	case "update":
		return handleUpdate(g, cmdArgs, stdout, stderr)
	case "check":
		return handleCheck(g, cmdArgs, stdout, stderr)
	case "generate":
		return handleGenerate(g, cmdArgs, stdout, stderr)
	case "missing":
		return handleMissing(g, cmdArgs, stdout, stderr)
	case "scan":
		return handleScan(g, cmdArgs, stdout, stderr)
	case "locations":
		return handleLocations(g, cmdArgs, stdout, stderr)
	case "watch":
		return handleWatch(g, cmdArgs, stdout, stderr)
	case "status":
		return handleStatus(g, cmdArgs, stdout, stderr)
	case "doctor":
		return handleDoctor(g, cmdArgs, stdout, stderr)
	case "migrate":
		return handleMigrate(g, cmdArgs, stdout, stderr)
	case "convert":
		return handleConvert(g, cmdArgs, stdout, stderr)
	case "set-source-locale":
		return handleSetSourceLocale(g, cmdArgs, stdout, stderr)
	case "remove":
		return handleRemove(g, cmdArgs, stdout, stderr)
	case "edit-source":
		return handleEditSource(g, cmdArgs, stdout, stderr)
	case "merge":
		return handleMerge(g, cmdArgs, stdout, stderr)
	case "export":
		return handleExport(g, cmdArgs, stdout, stderr)
	case "import":
		return handleImport(g, cmdArgs, stdout, stderr)
	case "agent-read", "agent_read":
		return handleAgentRead(g, cmdArgs, stdout, stderr)
	case "completion":
		return handleCompletion(g, cmdArgs, stdout, stderr)
	case "version":
		return handleVersion(g, cmdArgs, stdout, stderr)
	case "help":
		return handleHelp(g, cmdArgs, stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "ai18n: unknown command %q\n", cmd)
		printShortUsage(stderr)
		return 2
	}
}
