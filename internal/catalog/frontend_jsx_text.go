package catalog

import scantext "github.com/FachengG/ai18n/internal/scan/text"

// The frontend dynamic-key analyzer is lexical and tokenizes raw source.
// JSX/TSX text nodes can contain arbitrary prose that looks like JavaScript
// declarations (`<pre>const period = "month"</pre>`), so declarations must not
// be collected from those text nodes. The helpers below find JSX text byte
// ranges with a conservative tag/parenthesis scanner (offsets preserved) and
// mask only text nodes; JSX tag syntax and `{...}` expressions stay visible.

func frontendIsJSXTagStart(c byte) bool {
	return c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func frontendIsJSXTagChar(c byte) bool {
	return frontendIsJSXTagStart(c) || (c >= '0' && c <= '9') || c == '-' || c == '.' || c == ':'
}

func frontendAppendTextRange(ranges [][2]int, start, end int) [][2]int {
	if len(ranges) > 0 && ranges[len(ranges)-1][1] == start {
		ranges[len(ranges)-1][1] = end
		return ranges
	}
	return append(ranges, [2]int{start, end})
}

func frontendJSXStartContext(src string, pos, rangeStart int) bool {
	if pos+1 >= len(src) {
		return false
	}
	next := src[pos+1]
	if next != '>' && !frontendIsJSXTagStart(next) {
		return false
	}
	prev := pos - 1
	for prev >= rangeStart && (src[prev] == ' ' || src[prev] == '\t' || src[prev] == '\r' || src[prev] == '\n') {
		prev--
	}
	if prev < rangeStart {
		return true
	}
	c := src[prev]
	switch c {
	case '=', '(', '[', '{', ',', ':', ';', '?', '!', '&', '|':
		return true
	case '>':
		// Arrow `=>` (possibly with whitespace before `>`, but the `=` must be
		// immediately before `>`).
		return prev > rangeStart && src[prev-1] == '='
	}
	if !frontendIsIdentByte(c) {
		return false
	}
	start := prev
	for start > rangeStart && frontendIsIdentByte(src[start-1]) {
		start--
	}
	switch src[start : prev+1] {
	case "return", "case", "default", "yield", "await", "throw", "else", "do",
		"typeof", "void", "delete", "new", "in", "of":
		return true
	}
	return false
}

func frontendParseJSXCloseTag(src string, pos, limit int) (int, string, bool) {
	if pos+1 >= limit || src[pos] != '<' || src[pos+1] != '/' {
		return 0, "", false
	}
	i := pos + 2
	for i < limit && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}
	if i < limit && src[i] == '>' {
		return i + 1, "", true
	}
	if i >= limit || !frontendIsJSXTagStart(src[i]) {
		return 0, "", false
	}
	start := i
	i++
	for i < limit && frontendIsJSXTagChar(src[i]) {
		i++
	}
	name := src[start:i]
	for i < limit && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i++
	}
	if i >= limit || src[i] != '>' {
		return 0, "", false
	}
	return i + 1, name, true
}

func frontendJSXScanCode(src string, start, end int, out *[][2]int) {
	for i := start; i < end; {
		c := src[i]
		if c == '/' && i+1 < end {
			if src[i+1] == '/' {
				i += 2
				for i < end && src[i] != '\n' && src[i] != '\r' {
					i++
				}
				continue
			}
			if src[i+1] == '*' {
				i += 2
				for i+1 < end && (src[i] != '*' || src[i+1] != '/') {
					i++
				}
				if i+1 < end {
					i += 2
				}
				continue
			}
		}
		if c == '\'' || c == '"' {
			if frontendQuoteCanStartLiteral(src, i) {
				if _, next, ok := frontendLiteralValueAt(src, i); ok && next <= end {
					i = next
					continue
				}
			}
			i++
			continue
		}
		if c == '`' {
			if next := frontendSkipTemplateSource(src, i); next > i && next <= end {
				i = next
				continue
			}
		}
		if c == '/' && i+1 < end && frontendRegexStartsAt(src, i) {
			if next := frontendSkipRegexSource(src, i); next > i+1 && next <= end {
				i = next
				continue
			}
		}
		if c == '<' && frontendJSXStartContext(src, i, start) {
			if endPos, ranges, ok := frontendParseJSXElement(src, i, end); ok {
				*out = append(*out, ranges...)
				i = endPos
				continue
			}
		}
		i++
	}
}

func frontendParseJSXElement(src string, start, limit int) (int, [][2]int, bool) {
	if start >= limit || src[start] != '<' || start+1 >= limit {
		return 0, nil, false
	}
	i := start + 1
	name := ""
	if src[i] == '>' {
		i++
	} else {
		if !frontendIsJSXTagStart(src[i]) {
			return 0, nil, false
		}
		nameStart := i
		i++
		for i < limit && frontendIsJSXTagChar(src[i]) {
			i++
		}
		name = src[nameStart:i]
		var attrRanges [][2]int
		selfClose := false
		closed := false
		for i < limit {
			c := src[i]
			if c == '\'' || c == '"' {
				quote := c
				i++
				for i < limit && src[i] != quote {
					if src[i] == '\\' && i+1 < limit {
						i += 2
						continue
					}
					i++
				}
				if i >= limit {
					return 0, nil, false
				}
				i++
				continue
			}
			if c == '{' {
				closePos := scantext.SkipBraceExpression(src, i)
				if closePos <= i+1 || closePos > limit {
					return 0, nil, false
				}
				frontendJSXScanCode(src, i+1, closePos-1, &attrRanges)
				i = closePos
				continue
			}
			if c == '/' && i+1 < limit && src[i+1] == '>' {
				selfClose = true
				i += 2
				closed = true
				break
			}
			if c == '>' {
				i++
				closed = true
				break
			}
			i++
		}
		if !closed {
			return 0, nil, false
		}
		if selfClose {
			return i, attrRanges, true
		}
		ranges := attrRanges
		for i < limit {
			c := src[i]
			if c == '{' {
				closePos := scantext.SkipBraceExpression(src, i)
				if closePos <= i+1 || closePos > limit {
					return 0, nil, false
				}
				frontendJSXScanCode(src, i+1, closePos-1, &ranges)
				i = closePos
				continue
			}
			if c == '<' {
				if i+1 < limit && src[i+1] == '/' {
					endPos, closeName, ok := frontendParseJSXCloseTag(src, i, limit)
					if !ok || closeName != name {
						return 0, nil, false
					}
					return endPos, ranges, true
				}
				if i+1 < limit && (src[i+1] == '>' || frontendIsJSXTagStart(src[i+1])) {
					endPos, childRanges, ok := frontendParseJSXElement(src, i, limit)
					if !ok {
						return 0, nil, false
					}
					ranges = append(ranges, childRanges...)
					i = endPos
					continue
				}
			}
			ranges = frontendAppendTextRange(ranges, i, i+1)
			i++
		}
		return 0, nil, false
	}
	ranges := [][2]int(nil)
	for i < limit {
		c := src[i]
		if c == '{' {
			closePos := scantext.SkipBraceExpression(src, i)
			if closePos <= i+1 || closePos > limit {
				return 0, nil, false
			}
			frontendJSXScanCode(src, i+1, closePos-1, &ranges)
			i = closePos
			continue
		}
		if c == '<' {
			if i+1 < limit && src[i+1] == '/' {
				endPos, closeName, ok := frontendParseJSXCloseTag(src, i, limit)
				if !ok || closeName != name {
					return 0, nil, false
				}
				return endPos, ranges, true
			}
			if i+1 < limit && (src[i+1] == '>' || frontendIsJSXTagStart(src[i+1])) {
				endPos, childRanges, ok := frontendParseJSXElement(src, i, limit)
				if !ok {
					return 0, nil, false
				}
				ranges = append(ranges, childRanges...)
				i = endPos
				continue
			}
		}
		ranges = frontendAppendTextRange(ranges, i, i+1)
		i++
	}
	return 0, nil, false
}

// frontendMaskJSXText returns source with JSX text nodes in scanRanges replaced
// by spaces (newlines preserved, byte offsets unchanged).
func frontendMaskJSXText(source string, scanRanges [][2]int) string {
	var ranges [][2]int
	for _, r := range scanRanges {
		start, end := r[0], r[1]
		if start < 0 {
			start = 0
		}
		if end > len(source) {
			end = len(source)
		}
		if end > start {
			frontendJSXScanCode(source, start, end, &ranges)
		}
	}
	if len(ranges) == 0 {
		return source
	}
	out := []byte(source)
	for _, r := range ranges {
		for k := r[0]; k < r[1] && k < len(out); k++ {
			if out[k] != '\n' && out[k] != '\r' {
				out[k] = ' '
			}
		}
	}
	return string(out)
}
