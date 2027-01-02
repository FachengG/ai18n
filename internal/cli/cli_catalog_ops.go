package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/FachengG/ai18n"
)

func handleMigrate(g globals, args []string, stdout, stderr io.Writer) int {
	var dryRun, noGenerate, jsonOut bool
	var namespace, scope, namespaceFrom, mappingOut string
	c := newCommand("migrate", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&dryRun, "dry-run", false, "preview mapping without writing files")
		fs.BoolVar(&noGenerate, "no-generate", false, "skip refreshing configured codegen targets")
		fs.BoolVar(&jsonOut, "json", false, "print the migration report as JSON")
		fs.StringVar(&namespace, "namespace", "", "default namespace for imported messages")
		fs.StringVar(&namespaceFrom, "namespace-from", "", "JSON map of key/glob -> namespace")
		fs.StringVar(&scope, "scope", "", "default scope for imported messages: frontend, backend, or shared")
		fs.StringVar(&mappingOut, "mapping-out", "", "write key -> tag/variable mapping JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("migrate", "usage: ai18n migrate <legacy.json> [--dry-run] [--no-generate] [--namespace <name>] [--namespace-from <map.json>] [--scope <scope>] [--mapping-out <path>] [--json]", stderr)
	}
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope != "" && scope != "frontend" && scope != "backend" && scope != "shared" {
		return usageError("migrate", "--scope must be frontend, backend, or shared", stderr)
	}
	legacyPath := pos[0]
	raw, err := os.ReadFile(legacyPath)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s: legacy catalog must be a JSON object of key -> text\n", legacyPath)
		return 1
	}
	var inputs []ai18n.MessageInput
	if err := flattenLegacyCatalog("", raw, strings.TrimSpace(namespace), &inputs); err != nil {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s: %v\n", legacyPath, err)
		return 1
	}
	if scope != "" {
		for i := range inputs {
			if strings.TrimSpace(inputs[i].Scope) == "" {
				inputs[i].Scope = scope
			}
		}
	}
	if strings.TrimSpace(namespaceFrom) != "" {
		mapping, err := loadNamespaceMapping(namespaceFrom)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "ai18n: --namespace-from %s: %v\n", namespaceFrom, err)
			return 1
		}
		applyNamespaceMapping(inputs, mapping)
	}
	if len(inputs) == 0 {
		_, _ = fmt.Fprintf(stderr, "ai18n: %s: no messages found\n", legacyPath)
		return 1
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.AddBatch(inputs, ai18n.AddOptions{DryRun: dryRun, NoGenerate: noGenerate, AllowLegacyKey: true})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if strings.TrimSpace(mappingOut) != "" {
		if err := writeMigrationMappingFile(mappingOut, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
	}
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		return 0
	}
	verb := "migrated"
	if dryRun {
		verb = "dry-run migrate"
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: %s %s total=%d added=%d existing=%d translations=%d\n",
		verb, legacyPath, report.Total, report.Added, report.Existing, report.Translations)
	if len(report.SourceCollisions) > 0 {
		conflictGroups := 0
		for _, group := range report.SourceCollisions {
			if len(group.Conflicts) > 0 {
				conflictGroups++
			}
		}
		_, _ = fmt.Fprintf(stdout, "  source_collisions=%d translation_conflict_groups=%d\n", len(report.SourceCollisions), conflictGroups)
	}
	if strings.TrimSpace(mappingOut) != "" {
		_, _ = fmt.Fprintf(stdout, "  mapping_out=%s\n", mappingOut)
	}
	for i, info := range report.Items {
		action := "added"
		if info.Existed {
			action = "reused"
		}
		_, _ = fmt.Fprintf(stdout, "  [%d] %s -> %s %s variable=%s (%s)\n",
			i+1, inputs[i].Key, info.Tag, strconv.Quote(info.Source), info.VarName, action)
	}
	if !noGenerate && !dryRun {
		printGeneratedTargets(m, stdout)
	}
	return 0
}

func handleConvert(g globals, args []string, stdout, stderr io.Writer) int {
	var to, layout, stripPrefix, seed, renameMap, scope, promoteLocale string
	var replace, dryRun, jsonOut bool
	c := newCommand("convert", g, func(fs *flag.FlagSet) {
		fs.StringVar(&to, "to", "", "target locale format: i18n or json")
		fs.StringVar(&layout, "layout", "", ".i18n layout: bundle (default) or split")
		fs.StringVar(&stripPrefix, "strip-tag-prefix", "", "legacy tag prefix to strip (default manifest tag_prefix)")
		fs.StringVar(&seed, "seed", "", "adopt a legacy catalog seed when the manifest has no seed")
		fs.StringVar(&scope, "scope", "", "assign a default scope (frontend/backend/shared) to messages with unset scope")
		fs.StringVar(&renameMap, "rename-map", "", "write old_tag -> new_tag/new_variable mapping JSON (relative to root)")
		fs.StringVar(&promoteLocale, "promote-locale", "", "promote an existing locale to the canonical source locale (alias for set-source-locale)")
		fs.BoolVar(&replace, "replace", false, "remove old locale source files after writing")
		fs.BoolVar(&dryRun, "dry-run", false, "preview without writing files")
		fs.BoolVar(&jsonOut, "json", false, "print conversion report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("convert", "convert does not take positional arguments", stderr)
	}
	if strings.TrimSpace(promoteLocale) != "" {
		if strings.TrimSpace(to) != "" || layout != "" || stripPrefix != "" || seed != "" || scope != "" || renameMap != "" || replace {
			return usageError("convert", "--promote-locale cannot be combined with --to or other conversion flags; run set-source-locale separately", stderr)
		}
		return runSetSourceLocale(*c.root, *c.config, c.configExplicit, promoteLocale, dryRun, jsonOut, "", stdout, stderr)
	}
	if strings.TrimSpace(to) == "" {
		return usageError("convert", "usage: ai18n convert --to <i18n|json> [--layout bundle|split] [--replace] [--dry-run] [--json]", stderr)
	}
	m, configPath, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.ConvertWithOptions(ai18n.ConvertOptions{
		To: to, Layout: layout, StripTagPrefix: stripPrefix, Seed: seed, Scope: scope, RenameMap: renameMap, Replace: replace, DryRun: dryRun,
	})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if !dryRun && configPath != "" {
		if _, statErr := os.Stat(configPath); statErr == nil {
			if cfg, loadErr := ai18n.LoadConfig(configPath); loadErr == nil {
				cfg.LocaleFormat = report.To
				if report.To == "i18n" {
					cfg.LocaleLayout = report.Layout
				} else {
					cfg.LocaleLayout = ""
				}
				if report.Seed != "" {
					cfg.Seed = report.Seed
				}
				if saveErr := ai18n.SaveConfig(configPath, cfg); saveErr != nil {
					_, _ = fmt.Fprintln(stderr, "ai18n:", saveErr)
					return 1
				}
			}
		}
	}
	if jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: convert to=%s", report.To)
	if report.Layout != "" {
		_, _ = fmt.Fprintf(stdout, " layout=%s", report.Layout)
	}
	_, _ = fmt.Fprintf(stdout, " messages=%d locales=%s dry_run=%v\n", report.Messages, strings.Join(report.Locales, ","), report.DryRun)
	if report.StrippedTagPrefix != "" {
		_, _ = fmt.Fprintf(stdout, "  stripped_tag_prefix=%q\n", report.StrippedTagPrefix)
	}
	if report.AdoptedSeed != "" {
		_, _ = fmt.Fprintf(stdout, "  adopted_seed=%q\n", report.AdoptedSeed)
	}
	if report.AssignedScope != "" {
		_, _ = fmt.Fprintf(stdout, "  assigned_scope=%q\n", report.AssignedScope)
	}
	if report.RenameMap != "" {
		_, _ = fmt.Fprintf(stdout, "  rename_map=%s\n", report.RenameMap)
	}
	for _, path := range report.Outputs {
		_, _ = fmt.Fprintf(stdout, "  output: %s\n", path)
	}
	for _, path := range report.Removed {
		_, _ = fmt.Fprintf(stdout, "  removed: %s\n", path)
	}
	return 0
}

func updateConfigSourceLocale(configPath, locale string) error {
	if strings.TrimSpace(configPath) == "" {
		return nil
	}
	if _, err := os.Stat(configPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	cfg, err := ai18n.LoadConfig(configPath)
	if err != nil {
		return err
	}
	if strings.TrimSpace(cfg.SourceLocale) == "" || cfg.SourceLocale == locale {
		return nil
	}
	cfg.SourceLocale = locale
	return ai18n.SaveConfig(configPath, cfg)
}

func printSetSourceLocaleReport(stdout io.Writer, report ai18n.SetSourceLocaleReport) {
	_, _ = fmt.Fprintf(stdout, "ai18n: set-source-locale from=%s to=%s messages=%d dry_run=%v\n", report.From, report.To, report.Messages, report.DryRun)
	if report.RenamedVariables > 0 {
		_, _ = fmt.Fprintf(stdout, "  variable_prefix %s -> %s; renamed_variables=%d (update source references; run ain update afterwards)\n",
			report.OldVariablePrefix, report.NewVariablePrefix, report.RenamedVariables)
	}
	if report.MappingOut != "" {
		_, _ = fmt.Fprintf(stdout, "  mapping_out=%s\n", report.MappingOut)
	}
	for _, r := range report.Rejected {
		label := r.Tag
		if r.Key != "" {
			label += " (" + r.Key + ")"
		}
		_, _ = fmt.Fprintf(stdout, "  rejected: %s source=%q reason=%s\n", label, r.Source, r.Reason)
	}
}

func runSetSourceLocale(root, config string, configExplicit bool, locale string, dryRun, jsonOut bool, mappingOut string, stdout, stderr io.Writer) int {
	m, configPath, ok := loadManager(root, config, configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.SetSourceLocaleWithOptions(locale, ai18n.SetSourceLocaleOptions{DryRun: dryRun, MappingOut: mappingOut})
	if err != nil {
		if jsonOut && len(report.Rejected) > 0 {
			_ = writeJSON(stdout, report)
		}
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if !dryRun {
		if err := updateConfigSourceLocale(configPath, report.To); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
	}
	if jsonOut {
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	printSetSourceLocaleReport(stdout, report)
	return 0
}

func handleSetSourceLocale(g globals, args []string, stdout, stderr io.Writer) int {
	var dryRun, jsonOut bool
	var mappingOut string
	c := newCommand("set-source-locale", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&dryRun, "dry-run", false, "preview validation and report without writing files")
		fs.BoolVar(&jsonOut, "json", false, "print the promotion report as JSON")
		fs.StringVar(&mappingOut, "mapping-out", "", "write old_variable -> new_variable mapping JSON (relative to root)")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("set-source-locale", "usage: ai18n set-source-locale <locale> [--dry-run] [--json]", stderr)
	}
	return runSetSourceLocale(*c.root, *c.config, c.configExplicit, pos[0], dryRun, jsonOut, mappingOut, stdout, stderr)
}

func handleRemove(g globals, args []string, stdout, stderr io.Writer) int {
	var dryRun, jsonOut, keepSlots, pruneUnused, compact bool
	c := newCommand("remove", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&dryRun, "dry-run", false, "preview the removal and tag changes without writing files")
		fs.BoolVar(&keepSlots, "keep-slots", false, "tombstone the removed slot instead of compacting later tags/variables")
		fs.BoolVar(&pruneUnused, "prune-unused", false, "remove every currently unused message from check (stable slots by default)")
		fs.BoolVar(&compact, "compact", false, "with --prune-unused, compact remaining messages into sequential slots (retags later messages)")
		fs.BoolVar(&jsonOut, "json", false, "print the removal report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if pruneUnused {
		if len(pos) != 0 {
			return usageError("remove", "--prune-unused does not take a tag/key selector", stderr)
		}
		if keepSlots && compact {
			return usageError("remove", "--compact and --keep-slots cannot be used together", stderr)
		}
	} else if compact {
		return usageError("remove", "--compact is only valid with --prune-unused", stderr)
	} else if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("remove", "usage: ai18n remove <tag|key> [--keep-slots] [--dry-run] [--json] | ai18n remove --prune-unused [--compact] [--dry-run] [--json]", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	var report ai18n.RemoveReport
	var err error
	if pruneUnused {
		report, err = m.PruneUnusedMessages(dryRun, !compact)
	} else {
		report, err = m.RemoveMessageWithOptions(pos[0], ai18n.RemoveOptions{DryRun: dryRun, KeepSlots: keepSlots})
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	if pruneUnused {
		_, _ = fmt.Fprintf(stdout, "ai18n: prune-unused removed=%d remaining=%d keep_slots=%v retagged=%d removed_translations=%d dry_run=%v\n",
			len(report.RemovedTags), report.Remaining, report.KeepSlots, report.Retagged, report.RemovedTranslations, report.DryRun)
		for i, tag := range report.RemovedTags {
			if i >= 20 {
				_, _ = fmt.Fprintf(stdout, "  ... %d more removed tag(s) (use --json for the full list)\n", len(report.RemovedTags)-i)
				break
			}
			key := ""
			if i < len(report.RemovedKeys) {
				key = report.RemovedKeys[i]
			}
			_, _ = fmt.Fprintf(stdout, "  removed %s (key=%s)\n", tag, key)
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: remove tag=%s key=%s source=%q remaining=%d retagged=%d keep_slots=%v removed_translations=%d dry_run=%v\n",
		report.RemovedTag, report.RemovedKey, report.RemovedSource, report.Remaining, report.Retagged, report.KeepSlots, report.RemovedTranslations, report.DryRun)
	if len(report.TombstonedSlots) > 0 {
		_, _ = fmt.Fprintf(stdout, "  tombstoned_slots=%v\n", report.TombstonedSlots)
	}
	for i, mapping := range report.Mappings {
		if i >= 20 {
			_, _ = fmt.Fprintf(stdout, "  ... %d more retag(s) (use --json for the full mapping)\n", len(report.Mappings)-i)
			break
		}
		_, _ = fmt.Fprintf(stdout, "  retag %s -> %s (key=%s, var %s -> %s)\n", mapping.OldTag, mapping.NewTag, mapping.Key, mapping.OldVariable, mapping.NewVariable)
	}
	if report.Retagged > 0 && !report.KeepSlots {
		_, _ = fmt.Fprintln(stdout, "  tip: use --keep-slots (or --prune-unused) to avoid retagging later messages")
	}
	return 0
}

func handleEditSource(g globals, args []string, stdout, stderr io.Writer) int {
	var tag, key, source, stringsKey, usage string
	var dryRun, jsonOut bool
	c := newCommand("edit-source", g, func(fs *flag.FlagSet) {
		fs.StringVar(&tag, "tag", "", "select by stable tag/UNID")
		fs.StringVar(&key, "key", "", "select by semantic key")
		fs.StringVar(&source, "source", "", "new canonical source text")
		fs.StringVar(&stringsKey, "strings-key", "", "new Apple .strings key override (for example CFBundleDisplayName)")
		fs.StringVar(&usage, "usage", "", "usage metadata: resource or empty to clear")
		fs.BoolVar(&dryRun, "dry-run", false, "preview validation and report without writing files")
		fs.BoolVar(&jsonOut, "json", false, "print the edit report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("edit-source", "edit-source does not take positional arguments (use --tag or --key with --source and/or --strings-key)", stderr)
	}
	if strings.TrimSpace(tag) == "" && strings.TrimSpace(key) == "" {
		return usageError("edit-source", "usage: ai18n edit-source (--tag <tag> | --key <key>) [--source <text>] [--strings-key <key>] [--dry-run] [--json]", stderr)
	}
	explicitSource, explicitStringsKey, explicitUsage := false, false, false
	c.fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "source":
			explicitSource = true
		case "strings-key":
			explicitStringsKey = true
		case "usage":
			explicitUsage = true
		}
	})
	if !explicitSource && !explicitStringsKey && !explicitUsage {
		return usageError("edit-source", "provide --source <text>, --strings-key <key> and/or --usage <usage>", stderr)
	}
	if explicitSource && strings.TrimSpace(source) == "" {
		return usageError("edit-source", "--source <text> must not be empty", stderr)
	}
	opts := ai18n.EditMessageOptions{DryRun: dryRun}
	if explicitSource {
		opts.Source = &source
	}
	if explicitStringsKey {
		opts.StringsKey = &stringsKey
	}
	if explicitUsage {
		opts.Usage = &usage
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.EditMessage(ai18n.MessageSelector{Tag: tag, Key: key}, opts)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: edit-source tag=%s key=%s changed=%v variable_changed=%v strings_key_changed=%v usage_changed=%v old_variable=%s new_variable=%s old_strings_key=%s new_strings_key=%s old_usage=%s new_usage=%s translations_checked=%d dry_run=%v\n",
		report.Tag, report.Key, report.Changed, report.VariableChanged, report.StringsKeyChanged, report.UsageChanged, report.OldVariable, report.NewVariable, report.OldStringsKey, report.NewStringsKey, report.OldUsage, report.NewUsage, report.TranslationsCheck, report.DryRun)
	return 0
}

func handleMerge(g globals, args []string, stdout, stderr io.Writer) int {
	var dryRun, noGenerate, jsonOut bool
	c := newCommand("merge", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&dryRun, "dry-run", false, "preview the merge and tag mapping without writing files")
		fs.BoolVar(&noGenerate, "no-generate", false, "skip refreshing configured codegen targets")
		fs.BoolVar(&jsonOut, "json", false, "print the merge report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("merge", "usage: ai18n merge <manifest.json|dir> [--dry-run] [--no-generate] [--json]", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.MergeCatalog(pos[0], ai18n.MergeOptions{DryRun: dryRun, NoGenerate: noGenerate})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: merge source=%s added=%d reused=%d remapped=%d translations=%d dry_run=%v\n",
		report.Source, report.Added, report.Reused, report.Remapped, report.Translations, report.DryRun)
	for i, change := range report.Changes {
		if i >= 20 {
			_, _ = fmt.Fprintf(stdout, "  ... %d more change(s) (use --json for the full tag_map)\n", len(report.Changes)-i)
			break
		}
		_, _ = fmt.Fprintf(stdout, "  %s %s -> %s (key=%s)\n", change.Action, change.OldTag, change.NewTag, change.Key)
	}
	return 0
}

func handleExport(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("export", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the export report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 1 {
		return usageError("export", "export accepts at most one output path", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	path := "translations.csv"
	if strings.TrimSpace(m.TableOutput) != "" {
		path = m.TableOutput
	}
	if len(pos) == 1 && pos[0] != "" {
		path = pos[0]
	}
	report, err := m.ExportTable(path)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if report.Locales == nil {
			report.Locales = []string{}
		}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: exported table %s rows=%d locales=%s\n",
		report.Path, report.Rows, strings.Join(report.Locales, ","))
	return 0
}

func handleImport(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("import", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the import report as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) != 1 || strings.TrimSpace(pos[0]) == "" {
		return usageError("import", "import requires exactly one table path", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.ImportTable(pos[0])
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		if report.Locales == nil {
			report.Locales = []string{}
		}
		if report.IgnoredColumns == nil {
			report.IgnoredColumns = []string{}
		}
		if err := writeJSON(stdout, report); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: imported table %s rows=%d changed=%d locales=%s",
		report.Path, report.Rows, report.Changed, strings.Join(report.Locales, ","))
	if len(report.IgnoredColumns) > 0 {
		_, _ = fmt.Fprintf(stdout, " ignored_columns=%s", strings.Join(report.IgnoredColumns, ","))
	}
	_, _ = fmt.Fprintln(stdout)
	return 0
}

func handleScan(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut, strict bool
	c := newCommand("scan", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the ScanReport as JSON")
		fs.BoolVar(&strict, "strict", false, "treat warnings as failures")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("scan", "scan does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	report, err := m.Scan()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
	} else {
		_, _ = fmt.Fprintf(stdout, "ai18n: scan files=%d errors=%d warnings=%d ignored=%d (paths=%d allowlist=%d kinds=%d lines=%d)\n",
			report.Files, len(report.Errors), len(report.Warnings), report.Ignored,
			report.IgnoredPaths, report.IgnoredAllowlist, report.IgnoredKinds, report.IgnoredLines)
		for _, finding := range report.Errors {
			_, _ = fmt.Fprintln(stdout, "  "+ai18n.FormatScanFinding(finding))
		}
		for _, finding := range report.Warnings {
			_, _ = fmt.Fprintln(stdout, "  "+ai18n.FormatScanFinding(finding))
		}
	}
	if len(report.Errors) > 0 || (strict && len(report.Warnings) > 0) {
		return 1
	}
	return 0
}

func handleLocations(g globals, args []string, stdout, stderr io.Writer) int {
	var tag, variable, source, file string
	var jsonOut bool
	c := newCommand("locations", g, func(fs *flag.FlagSet) {
		fs.StringVar(&tag, "tag", "", "filter by exact tag")
		fs.StringVar(&variable, "variable", "", "filter by exact generated variable name or key:<semantic-key>")
		fs.StringVar(&source, "source", "", "filter by source text substring")
		fs.StringVar(&file, "file", "", "filter by file path substring")
		fs.BoolVar(&jsonOut, "json", false, "print rows as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("locations", "locations does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	rows, err := m.Locations(ai18n.LocationFilter{Tag: tag, Variable: variable, Source: source, File: file})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	if jsonOut {
		raw, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
		return 0
	}
	for _, row := range rows {
		_, _ = fmt.Fprintf(stdout, "%s:%d\t%d-%d\t%s\t%s\t%s\n",
			row.File, row.Line, row.StartByte, row.EndByte, row.Tag, row.Variable, row.Source)
	}
	_, _ = fmt.Fprintf(stderr, "ai18n: %d location(s)\n", len(rows))
	return 0
}

func handleWatch(g globals, args []string, stdout, stderr io.Writer) int {
	var intervalText string
	var once, jsonOut bool
	c := newCommand("watch", g, func(fs *flag.FlagSet) {
		fs.StringVar(&intervalText, "interval", "", "polling interval (for example 2s; allowed 100ms..24h)")
		fs.BoolVar(&once, "once", false, "run one update and exit")
		fs.BoolVar(&jsonOut, "json", false, "emit update reports as JSON objects (one per line when watching)")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("watch", "watch does not take positional arguments", stderr)
	}
	m, _, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	interval := m.WatchInterval
	if strings.TrimSpace(intervalText) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(intervalText))
		if err != nil || ai18n.ValidateWatchInterval(d) != nil {
			return usageError("watch", "--interval must be a duration in 100ms..24h (for example 2s)", stderr)
		}
		interval = d
	}
	onChange := func(report ai18n.UpdateReport) {
		if jsonOut {
			if err := writeJSON(stdout, makeUpdateCLIReport(m, report)); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			}
			return
		}
		_, _ = fmt.Fprintln(stdout, updateSummaryLine(report))
	}
	if once {
		report, err := m.Update()
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		onChange(report)
		return 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := m.Watch(ctx, interval, onChange); err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	return 0
}

func handleStatus(g globals, args []string, stdout, stderr io.Writer) int {
	var jsonOut bool
	c := newCommand("status", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&jsonOut, "json", false, "print the status as JSON")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 0 {
		return usageError("status", "status does not take positional arguments", stderr)
	}
	m, configPath, ok := loadManager(*c.root, *c.config, c.configExplicit, false, stderr)
	if !ok {
		return 1
	}
	paths := m.Paths()
	locales, err := m.Locales()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	missing, err := m.Missing()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	report, err := m.Check()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "ai18n:", err)
		return 1
	}
	missingByLocale := map[string]int{}
	for _, item := range missing {
		missingByLocale[item.Locale]++
	}
	type statusReport struct {
		Root                   string         `json:"root"`
		Config                 string         `json:"config,omitempty"`
		Manifest               string         `json:"manifest"`
		Seed                   string         `json:"seed"`
		SeedDisplay            string         `json:"seed_display"`
		SeedKind               string         `json:"seed_kind"`
		SeedProfile            string         `json:"seed_profile"`
		SeedMinLength          int            `json:"seed_min_length"`
		SeedMaxLength          int            `json:"seed_max_length"`
		SeedChecksum           bool           `json:"seed_checksum"`
		SeedReadability        bool           `json:"seed_readability"`
		SeedCryptographic      bool           `json:"seed_cryptographic"`
		GeneratorVersion       string         `json:"generator_version"`
		GeneratorVersionSource string         `json:"generator_version_source"`
		CLIVersion             string         `json:"cli_version,omitempty"`
		GeneratedVersionPinned bool           `json:"generated_version_pinned"`
		PrimaryLocale          string         `json:"primary_locale"`
		Locales                []string       `json:"locales"`
		Messages               int            `json:"messages"`
		Missing                map[string]int `json:"missing"`
		MissingTotal           int            `json:"missing_total"`
		Violations             []string       `json:"violations"`
		OK                     bool           `json:"ok"`
	}
	configShown := ""
	if _, statErr := os.Stat(configPath); statErr == nil {
		configShown = configPath
	}
	statusSeed := readManifestSeed(paths.Manifest)
	statusSeedInfo := ai18n.InspectSeed(statusSeed)
	statusGeneratorVersion, statusVersionSource := m.GeneratorVersionInfo()
	status := statusReport{
		Root:                   *c.root,
		Config:                 configShown,
		Manifest:               paths.Manifest,
		Seed:                   statusSeed,
		SeedDisplay:            ai18n.DisplaySeed(statusSeed),
		SeedKind:               statusSeedInfo.Kind,
		SeedProfile:            statusSeedInfo.Profile,
		SeedMinLength:          statusSeedInfo.MinLength,
		SeedMaxLength:          statusSeedInfo.MaxLength,
		SeedChecksum:           statusSeedInfo.Checksum,
		SeedReadability:        statusSeedInfo.Readability,
		SeedCryptographic:      statusSeedInfo.Cryptographic,
		GeneratorVersion:       statusGeneratorVersion,
		GeneratorVersionSource: statusVersionSource,
		CLIVersion:             m.CLIVersion,
		GeneratedVersionPinned: m.GeneratedVersionPinned,
		PrimaryLocale:          m.ResolveSourceLocale(),
		Locales:                locales,
		Messages:               report.Messages,
		Missing:                missingByLocale,
		MissingTotal:           len(missing),
		Violations:             report.Violations,
		OK:                     len(report.Violations) == 0,
	}
	if status.Locales == nil {
		status.Locales = []string{}
	}
	if status.Violations == nil {
		status.Violations = []string{}
	}
	if jsonOut {
		raw, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "ai18n: status messages=%d locales=%d missing=%d violations=%d\n",
		status.Messages, len(status.Locales), status.MissingTotal, len(status.Violations))
	_, _ = fmt.Fprintf(stdout, "  manifest=%s seed=%s profile=%s primary=%s\n", status.Manifest, ai18n.DisplaySeed(status.Seed), seedProfileLabel(status.SeedProfile), status.PrimaryLocale)
	_, _ = fmt.Fprintf(stdout, "  locales=%s\n", strings.Join(status.Locales, ","))
	if len(missingByLocale) == 0 {
		_, _ = fmt.Fprintln(stdout, "  missing: none")
	} else {
		parts := make([]string, 0, len(missingByLocale))
		for locale, count := range missingByLocale {
			parts = append(parts, fmt.Sprintf("%s=%d", locale, count))
		}
		sort.Strings(parts)
		_, _ = fmt.Fprintf(stdout, "  missing: %s\n", strings.Join(parts, " "))
	}
	if status.OK {
		_, _ = fmt.Fprintln(stdout, "  check: ok")
	} else {
		_, _ = fmt.Fprintf(stdout, "  check: %d violation(s); run 'ain check'\n", len(status.Violations))
	}
	return 0
}

const bashCompletionScript = `# bash completion for ain
_ain_completions() {
  local cur="${COMP_WORDS[COMP_CWORD]}"
  local commands="init new-locale add set search update check generate missing scan locations watch status doctor migrate convert set-source-locale remove edit-source merge export import agent-read completion version help"
  local global_flags="--root --config --help"
  if [[ ${COMP_CWORD} -eq 1 ]]; then
    COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
  elif [[ "${COMP_WORDS[1]}" == "completion" && ${COMP_CWORD} -eq 2 ]]; then
    COMPREPLY=( $(compgen -W "bash zsh fish powershell" -- "${cur}") )
  else
    COMPREPLY=( $(compgen -W "${global_flags}" -- "${cur}") )
  fi
}
complete -F _ain_completions ain
`

const zshCompletionScript = `#compdef ain
_ain() {
  local -a commands
  commands=(
    'init:Create config, manifest and primary locale'
    'new-locale:Create an empty locale file'
    'add:Add a canonical source message'
    'set:Set a translation by source, context, semantic key, or tag/UNID'
    'search:Search messages by tag/UNID, key, source, or translation'
    'update:Refresh locations, scaffolds and generated files'
    'check:Validate catalog, translations and generated files'
    'generate:Generate the Go MessageKey file and configured targets'
    'missing:List untranslated messages'
    'scan:Scan for hardcoded user-facing copy'
    'locations:Query the SQLite variable-location index'
    'watch:Watch sources and refresh incrementally'
    'status:Summarize catalog status'
    'doctor:Diagnose catalog health and workflow hints'
    'migrate:Import a legacy nested JSON catalog'
    'convert:Convert locale format/layout and migrate legacy tag prefixes'
    'set-source-locale:Promote a locale to the canonical source locale'
    'remove:Remove a message by tag or key'
    'edit-source:Update a message source preserving tag and key'
    'merge:Merge another catalog preserving tags where possible'
    'export:Export a CSV/TSV translation table'
    'import:Import a CSV/TSV translation table'
    'agent-read:Print embedded offline i18n docs for agents'
    'completion:Print shell completion'
    'version:Print the version'
    'help:Show help'
  )
  if (( CURRENT == 2 )); then
    _describe 'command' commands
  else
    _arguments '--root[project root directory]:dir:_files -/' '--config[project config file]:file:_files' '--help[show help]'
  fi
}
_ain "$@"
`

const fishCompletionScript = `# fish completion for ain
complete -c ain -f -n '__fish_use_subcommand' -a 'init new-locale add set search update check generate missing scan locations watch status doctor migrate convert set-source-locale remove edit-source merge export import agent-read completion version help'
complete -c ain -l root -r -d 'Project root directory'
complete -c ain -l config -r -d 'Project config file'
complete -c ain -l help -s h -d 'Show help'
complete -c ain -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish powershell'
`

const powershellCompletionScript = `# PowerShell completion for ain
Register-ArgumentCompleter -Native -CommandName ain -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @('init', 'new-locale', 'add', 'set', 'search', 'update', 'check', 'generate', 'missing', 'scan', 'locations', 'watch', 'status', 'doctor', 'migrate', 'convert', 'set-source-locale', 'remove', 'edit-source', 'merge', 'export', 'import', 'agent-read', 'completion', 'version', 'help')
    $commands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
`
