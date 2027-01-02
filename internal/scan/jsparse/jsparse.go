// Package jsparse centralizes parsing options and source-position helpers
// over the vendored esbuild parser. Third-party parser types are confined to
// the internal/scan subtree (this adapter and the internal/scan/js rules); no
// code outside internal/scan imports them.
package jsparse

import (
	"fmt"
	"strings"

	scantext "github.com/FachengG/ai18n/internal/scan/text"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/ast"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/config"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/helpers"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_ast"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/js_parser"
	"github.com/FachengG/ai18n/internal/thirdparty/esbuild/logger"
)

// Lang selects the parser grammar for a source unit.
type Lang int

const (
	LangJS Lang = iota
	LangJSX
	LangTS
	LangTSX
)

func (l Lang) isTS() bool {
	return l == LangTS || l == LangTSX
}

func (l Lang) isJSX() bool {
	return l == LangJSX || l == LangTSX
}

// LangForExt maps a lowercase file extension (with leading dot) to a grammar.
func LangForExt(ext string) (Lang, bool) {
	switch strings.ToLower(ext) {
	case ".js", ".mjs", ".cjs":
		return LangJS, true
	case ".jsx":
		return LangJSX, true
	case ".ts", ".mts", ".cts":
		return LangTS, true
	case ".tsx":
		return LangTSX, true
	default:
		return LangJS, false
	}
}

// LangForVueScript maps a Vue <script lang="..."> attribute to a grammar.
func LangForVueScript(lang string) Lang {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "ts", "typescript":
		return LangTS
	case "tsx":
		return LangTSX
	case "jsx":
		return LangJSX
	default:
		return LangJS
	}
}

// ParseMessage is one parser error with positions relative to the parsed text.
type ParseMessage struct {
	Text   string
	Line   int // 1-based line
	Column int // 1-based byte column
	Offset int // byte offset in the parsed text
}

// ParseError is the structured parse failure returned by Parse.
type ParseError struct {
	Path     string
	Messages []ParseMessage
}

func (e *ParseError) Error() string {
	parts := make([]string, 0, len(e.Messages))
	for _, m := range e.Messages {
		where := ""
		if m.Line > 0 {
			where = fmt.Sprintf(" (%d:%d)", m.Line, m.Column)
		}
		parts = append(parts, m.Text+where)
	}
	if len(parts) == 0 {
		parts = append(parts, "parse failed")
	}
	path := e.Path
	if path == "" {
		path = "source"
	}
	return fmt.Sprintf("%s: %s", path, strings.Join(parts, "; "))
}

func lineStartsForText(text string) []int {
	starts := []int{0}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

func offsetForLineColumn(starts []int, textLen, line, column0 int) int {
	if line < 1 {
		line = 1
	}
	if line > len(starts) {
		return textLen
	}
	off := starts[line-1] + column0
	if column0 < 0 {
		off = starts[line-1]
	}
	if off > textLen {
		off = textLen
	}
	return off
}

// Unit is one parsed source unit with source-position helpers.
type Unit struct {
	Path    string
	Text    string
	Lang    Lang
	AST     *js_ast.AST
	Symbols []ast.Symbol
}

// Parse parses text as the given language. JSX is preserved in the AST.
func Parse(path, text string, lang Lang) (*Unit, error) {
	log := logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil)
	opts := config.Options{
		JSX: config.JSXOptions{Parse: lang.isJSX(), Preserve: true},
		TS: config.TSOptions{
			Parse:  lang.isTS(),
			Config: config.TSConfig{ExperimentalDecorators: config.True},
		},
	}
	src := logger.Source{
		Index:          0,
		KeyPath:        logger.Path{Text: path},
		PrettyPaths:    logger.PrettyPaths{Abs: path, Rel: path},
		Contents:       text,
		IdentifierName: "source",
	}
	tree, ok := js_parser.Parse(log, src, js_parser.OptionsFromConfig(&opts))
	msgs := log.Done()
	hasErrors := false
	for _, msg := range msgs {
		if msg.Kind == logger.Error {
			hasErrors = true
			break
		}
	}
	if !ok || hasErrors {
		pe := &ParseError{Path: path}
		starts := lineStartsForText(text)
		for _, msg := range msgs {
			if msg.Kind != logger.Error {
				continue
			}
			pm := ParseMessage{Text: msg.Data.Text, Line: 1, Column: 1}
			if msg.Data.Location != nil {
				pm.Line = msg.Data.Location.Line
				pm.Column = msg.Data.Location.Column + 1
				pm.Offset = offsetForLineColumn(starts, len(text), pm.Line, msg.Data.Location.Column)
			}
			pe.Messages = append(pe.Messages, pm)
		}
		if len(pe.Messages) == 0 {
			pe.Messages = append(pe.Messages, ParseMessage{Text: "parse failed", Line: 1, Column: 1})
		}
		return nil, pe
	}
	u := &Unit{
		Path:    path,
		Text:    text,
		Lang:    lang,
		AST:     &tree,
		Symbols: tree.Symbols,
	}
	return u, nil
}

// StringValue decodes an esbuild UTF-16 string literal value.
func StringValue(value []uint16) string {
	return helpers.UTF16ToString(value)
}

// SymbolName returns the original declared name for a symbol reference.
func (u *Unit) SymbolName(ref ast.Ref) string {
	if int(ref.InnerIndex) >= len(u.Symbols) || ref.SourceIndex != 0 {
		return ""
	}
	return u.Symbols[ref.InnerIndex].OriginalName
}

// Stmts returns all top-level statements across parser parts.
func (u *Unit) Stmts() []js_ast.Stmt {
	var out []js_ast.Stmt
	for _, part := range u.AST.Parts {
		out = append(out, part.Stmts...)
	}
	return out
}

// LiteralContentSpan returns the raw source byte range of the content of a
// string or template literal whose opening delimiter is at offset loc. For
// example, `'abc'` at loc yields (loc+1, loc+4, true) with text "abc".
func LiteralContentSpan(text string, loc int) (start, end int, ok bool) {
	if loc < 0 || loc >= len(text) {
		return 0, 0, false
	}
	switch text[loc] {
	case '\'', '"':
		quote := text[loc]
		i := loc + 1
		for i < len(text) {
			c := text[i]
			if c == '\\' {
				i += 2
				continue
			}
			if c == quote {
				return loc + 1, i, true
			}
			i++
		}
		return 0, 0, false
	case '`':
		i := loc + 1
		for i < len(text) {
			c := text[i]
			if c == '\\' {
				i += 2
				continue
			}
			if c == '`' {
				return loc + 1, i, true
			}
			if c == '$' && i+1 < len(text) && text[i+1] == '{' {
				next := scantext.SkipBraceExpression(text, i+1)
				if next > i+2 && next <= len(text) && text[next-1] == '}' {
					i = next
					continue
				}
				i += 2
				continue
			}
			i++
		}
		return 0, 0, false
	default:
		return 0, 0, false
	}
}
