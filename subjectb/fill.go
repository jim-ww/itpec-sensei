// Package subjectb checks and prepares generated Subject B questions (see
// docs/generated-subject-b.md): filling blanks with an option, verifying
// that exactly one option matches a hidden reference, and fingerprinting
// programs for dedup.
package subjectb

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Placeholder returns how blank name is written in a question: ⟦A⟧.
func Placeholder(name string) string {
	return "⟦" + name + "⟧"
}

var placeholderRe = regexp.MustCompile(`⟦([^⟦⟧]*)⟧`)

// BlanksIn returns the blank names in s, in order of first appearance.
func BlanksIn(s string) []string {
	var names []string
	seen := map[string]bool{}
	for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			names = append(names, m[1])
		}
	}
	return names
}

// Span marks inserted text in a filled program: Line is 0-based, Start
// and End are rune columns (End exclusive).
type Span struct {
	Line, Start, End int
}

// Fill replaces every blank in program with its text from fill. A line
// holding only a blank is a statement blank: its fill may be several
// lines, each inserted with that line's indentation. Elsewhere a fill must
// be a single line. It also returns where the inserted text ended up.
func Fill(program string, fill map[string]string) (string, []Span, error) {
	var out []string
	var spans []Span
	for _, line := range strings.Split(program, "\n") {
		trimmed := strings.TrimSpace(line)
		if m := placeholderRe.FindStringSubmatch(trimmed); m != nil && m[0] == trimmed {
			text, ok := fill[m[1]]
			if !ok {
				return "", nil, fmt.Errorf("no fill for blank %s", m[1])
			}
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			for _, fl := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
				ins := indent + fl
				spans = append(spans, Span{Line: len(out), Start: utf8.RuneCountInString(indent), End: utf8.RuneCountInString(ins)})
				out = append(out, ins)
			}
			continue
		}

		var sb strings.Builder
		rest := line
		for {
			loc := placeholderRe.FindStringSubmatchIndex(rest)
			if loc == nil {
				sb.WriteString(rest)
				break
			}
			name := rest[loc[2]:loc[3]]
			text, ok := fill[name]
			if !ok {
				return "", nil, fmt.Errorf("no fill for blank %s", name)
			}
			if strings.Contains(text, "\n") {
				return "", nil, fmt.Errorf("blank %s is inside a line, its fill must be one line", name)
			}
			sb.WriteString(rest[:loc[0]])
			start := utf8.RuneCountInString(sb.String())
			sb.WriteString(text)
			spans = append(spans, Span{Line: len(out), Start: start, End: start + utf8.RuneCountInString(text)})
			rest = rest[loc[1]:]
		}
		out = append(out, sb.String())
	}
	return strings.Join(out, "\n"), spans, nil
}
