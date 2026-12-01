package termui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/fatih/color"
	"github.com/mattn/go-runewidth"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/subjectb"
)

// QuestionStyle controls how RenderQuestion draws a text question.
type QuestionStyle struct {
	Width     int  // wrap width; 0 means 80
	Colors    bool // ANSI colors and reverse-video blanks
	Highlight bool // syntax highlighting of the program and code-like option cells
	Markdown  bool // put the program in a fenced code block, for chat clients
}

func (s QuestionStyle) width() int {
	if s.Width <= 0 {
		return 80
	}
	return s.Width
}

func (s QuestionStyle) paint(text string, attrs ...color.Attribute) string {
	if !s.Colors || text == "" || len(attrs) == 0 {
		return text
	}
	c := color.New(attrs...)
	c.EnableColor()
	return c.Sprint(text)
}

// numberedRe matches the number of a numbered figure line, so wrapped
// lines align with its text.
var numberedRe = regexp.MustCompile(`^\d+\. `)

var blankRe = regexp.MustCompile(`⟦([^⟦⟧]*)⟧`)

// blank draws one blank: [ A ], or an empty box when the question has a
// single blank, as the exam does.
func (s QuestionStyle) blank(name string, single bool) string {
	label := " " + name + " "
	if single {
		label = "   "
	}
	if s.Colors {
		return s.paint(label, color.ReverseVideo)
	}
	return "[" + label + "]"
}

func (s QuestionStyle) blanks(text string, single bool) string {
	return blankRe.ReplaceAllStringFunc(text, func(m string) string {
		return s.blank(blankRe.FindStringSubmatch(m)[1], single)
	})
}

// RenderQuestion draws a text question for the terminal: instruction,
// content blocks, [Program] and the answer group. It never shows the
// answer, explanation or verification data.
func RenderQuestion(t *examdata.Text, st QuestionStyle) string {
	single := len(t.Blanks) == 1
	var sb strings.Builder
	sb.WriteString(st.paint(st.wrapText(t.Instruction, single, st.width()), color.Bold) + "\n\n")
	for _, b := range t.Blocks {
		switch {
		case b.Para != "":
			sb.WriteString(st.wrapText(b.Para, single, st.width()) + "\n\n")
		case len(b.List) > 0:
			for _, item := range b.List {
				sb.WriteString(st.expandBlanks(indentWrap("- ", protectBlanks(item), st.width()), single) + "\n")
			}
			sb.WriteString("\n")
		case b.Table != nil:
			sb.WriteString(st.table(b.Table.Caption, b.Table.Header, b.Table.Rows, single))
		case b.Functions != nil:
			sb.WriteString(st.table(b.Functions.Caption, b.Functions.Header, b.Functions.Rows, single))
		case b.ClassTable != nil:
			sb.WriteString(st.classTable(b.ClassTable, single))
		case b.Box != "":
			sb.WriteString(frame(st.blanks(b.Box, single)) + "\n")
		case b.Formula != "":
			sb.WriteString("    " + st.blanks(b.Formula, single) + "\n\n")
		case b.Figure != "":
			sb.WriteString(st.blanks(b.Figure, single) + "\n\n")
		case b.Sequence != nil || b.Topology != nil || b.Diagram != nil:
			caption, lines := b.FigureText()
			if caption != "" {
				sb.WriteString(st.paint(caption, color.Bold) + "\n")
			}
			for _, l := range lines {
				lead := len(l) - len(strings.TrimLeft(l, " "))
				lead += len(numberedRe.FindString(l[lead:]))
				sb.WriteString(st.expandBlanks(indentWrap("  "+l[:lead], protectBlanks(l[lead:]), st.width()), single) + "\n")
			}
			sb.WriteString("\n")
		case b.Program != "":
			sb.WriteString(st.paint("[Program]", color.Bold) + "\n\n")
			if st.Markdown {
				sb.WriteString("```\n" + RenderProgram(b.Program, nil, single, st) + "\n```\n\n")
			} else {
				sb.WriteString(RenderProgram(b.Program, nil, single, st) + "\n\n")
			}
		}
	}
	sb.WriteString(st.answerGroup(t))
	return sb.String()
}

// RenderProgram draws a program with blanks marked; marks are spans of
// inserted option text to underline (see subjectb.Fill).
func RenderProgram(src string, marks []subjectb.Span, single bool, st QuestionStyle) string {
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		var lineMarks []subjectb.Span
		for _, m := range marks {
			if m.Line == i {
				lineMarks = append(lineMarks, m)
			}
		}
		lines[i] = st.codeLine(l, lineMarks, single)
	}
	return strings.Join(lines, "\n")
}

// codeLine draws one line of code: blanks, inserted text and (with
// Highlight) token colors.
func (st QuestionStyle) codeLine(line string, marks []subjectb.Span, single bool) string {
	runes := []rune(line)
	marked := make([]bool, len(runes))
	for _, m := range marks {
		for i := m.Start; i < m.End && i < len(runes); i++ {
			marked[i] = true
		}
	}
	if !st.Colors {
		if len(marks) == 0 {
			return st.blanks(line, single)
		}
		// no colors: bracket inserted text with »…«
		var sb strings.Builder
		for i, r := range runes {
			if marked[i] && (i == 0 || !marked[i-1]) {
				sb.WriteString("»")
			}
			sb.WriteRune(r)
			if marked[i] && (i == len(runes)-1 || !marked[i+1]) {
				sb.WriteString("«")
			}
		}
		return st.blanks(sb.String(), single)
	}
	attrs := make([][]color.Attribute, len(runes))
	if st.Highlight {
		for _, tok := range highlightLine(line) {
			for i := tok.start; i < tok.end && i < len(runes); i++ {
				attrs[i] = tok.attrs
			}
		}
	}
	var sb strings.Builder
	for i := 0; i < len(runes); {
		// blanks
		if runes[i] == '⟦' {
			if j := indexRune(runes[i:], '⟧'); j > 0 {
				sb.WriteString(st.blank(string(runes[i+1:i+j]), single))
				i += j + 1
				continue
			}
		}
		j := i + 1
		for j < len(runes) && marked[j] == marked[i] && sameAttrs(attrs[j], attrs[i]) && runes[j] != '⟦' {
			j++
		}
		a := attrs[i]
		if marked[i] {
			a = append(append([]color.Attribute{}, a...), color.Underline, color.Bold)
		}
		sb.WriteString(st.paint(string(runes[i:j]), a...))
		i = j
	}
	return sb.String()
}

func indexRune(rs []rune, r rune) int {
	for i, x := range rs {
		if x == r {
			return i
		}
	}
	return -1
}

func sameAttrs(a, b []color.Attribute) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type coloredSpan struct {
	start, end int
	attrs      []color.Attribute
}

func (st QuestionStyle) classTable(ct *examdata.ClassTable, single bool) string {
	var sb strings.Builder
	if len(ct.Members) > 0 {
		sb.WriteString(st.table("Member variables of the class "+ct.Class, []string{"Member variable", "Type", "Description"}, ct.Members, single))
	}
	if len(ct.Constructors) > 0 {
		sb.WriteString(st.table("Constructor of the class "+ct.Class, []string{"Constructor", "Description"}, ct.Constructors, single))
	}
	if len(ct.Methods) > 0 {
		sb.WriteString(st.table("Methods of the class "+ct.Class, []string{"Method", "Return value", "Description"}, ct.Methods, single))
	}
	return sb.String()
}

// table draws a box table with an optional caption, wrapping cells so it
// fits the width.
func (st QuestionStyle) table(caption string, header []string, rows [][]string, single bool) string {
	var sb strings.Builder
	if caption != "" {
		sb.WriteString(st.paint(caption, color.Bold) + "\n")
	}
	all := append([][]string{header}, rows...)
	cols := len(header)
	widths := make([]int, cols)
	for _, r := range all {
		for i := 0; i < cols && i < len(r); i++ {
			widths[i] = max(widths[i], runewidth.StringWidth(protectBlanks(r[i])))
		}
	}
	// shrink the widest column until the table fits
	for total(widths)+3*cols+1 > st.width() {
		w := 0
		for i := range widths {
			if widths[i] > widths[w] {
				w = i
			}
		}
		if widths[w] <= 8 {
			break
		}
		widths[w]--
	}
	line := func(l, m, r string) string {
		parts := make([]string, cols)
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		return l + strings.Join(parts, m) + r + "\n"
	}
	row := func(cells []string, bold bool) {
		wrapped := make([][]string, cols)
		height := 1
		for i := range cols {
			cell := ""
			if i < len(cells) {
				cell = protectBlanks(cells[i])
			}
			wrapped[i] = strings.Split(wrap(cell, widths[i]), "\n")
			height = max(height, len(wrapped[i]))
		}
		for h := range height {
			sb.WriteString("│")
			for i := range cols {
				text := ""
				if h < len(wrapped[i]) {
					text = wrapped[i][h]
				}
				pad := widths[i] - runewidth.StringWidth(text)
				text = st.expandBlanks(text, single)
				if bold {
					text = st.paint(text, color.Bold)
				}
				sb.WriteString(" " + text + strings.Repeat(" ", max(pad, 0)) + " │")
			}
			sb.WriteString("\n")
		}
	}
	sb.WriteString(line("┌", "┬", "┐"))
	row(header, true)
	sb.WriteString(line("├", "┼", "┤"))
	for _, r := range rows {
		row(r, false)
	}
	sb.WriteString(line("└", "┴", "┘"))
	sb.WriteString("\n")
	return sb.String()
}

// protectBlanks writes each blank as one word as wide as its plain
// drawing "[ A ]" (doubled private-use brackets), so wrapping never splits
// it and never overflows; expandBlanks draws them.
func protectBlanks(s string) string {
	return blankRe.ReplaceAllString(s, "\ue000\ue000$1\ue001\ue001")
}

var protectedRe = regexp.MustCompile(`\x{e000}\x{e000}([^\x{e000}\x{e001}]*)\x{e001}\x{e001}`)

func (st QuestionStyle) expandBlanks(s string, single bool) string {
	return protectedRe.ReplaceAllStringFunc(s, func(m string) string {
		return st.blank(protectedRe.FindStringSubmatch(m)[1], single)
	})
}

func (st QuestionStyle) wrapText(s string, single bool, width int) string {
	return st.expandBlanks(wrap(protectBlanks(s), width), single)
}

func total(ws []int) int {
	n := 0
	for _, w := range ws {
		n += w
	}
	return n
}

// answerGroup draws the options: a list for one blank, a grid with one
// column per blank otherwise.
func (st QuestionStyle) answerGroup(t *examdata.Text) string {
	var sb strings.Builder
	sb.WriteString(st.paint("Answer group", color.Bold) + "\n")
	if t.Kind == examdata.KindSecurity {
		return sb.String() + st.proseOptions(t)
	}
	if len(t.Blanks) == 1 {
		b := t.Blanks[0]
		multiline := false
		for _, o := range t.Options {
			multiline = multiline || strings.Contains(o.Fill[b], "\n")
		}
		for _, o := range t.Options {
			fill := o.Fill[b]
			if multiline {
				sb.WriteString(fmt.Sprintf("  %s)\n", o.Label))
				for _, l := range strings.Split(fill, "\n") {
					sb.WriteString("      " + st.optionCell(l) + "\n")
				}
				continue
			}
			sb.WriteString(fmt.Sprintf("  %s) %s\n", o.Label, st.optionCell(fill)))
		}
		return sb.String()
	}

	header := append([]string{""}, t.Blanks...)
	rows := make([][]string, len(t.Options))
	for i, o := range t.Options {
		rows[i] = []string{o.Label + ")"}
		for _, b := range t.Blanks {
			rows[i] = append(rows[i], o.Fill[b])
		}
	}
	sb.WriteString(st.optionGrid(header, rows))
	return sb.String()
}

// proseOptions draws the options of a security question: sentences
// wrapped to the width, as a list for one blank and a table otherwise.
func (st QuestionStyle) proseOptions(t *examdata.Text) string {
	if len(t.Blanks) == 1 {
		var sb strings.Builder
		for _, o := range t.Options {
			sb.WriteString(indentWrap("  "+o.Label+") ", o.Fill[t.Blanks[0]], st.width()) + "\n")
		}
		return sb.String()
	}
	header := append([]string{""}, t.Blanks...)
	rows := make([][]string, len(t.Options))
	for i, o := range t.Options {
		rows[i] = []string{o.Label + ")"}
		for _, b := range t.Blanks {
			rows[i] = append(rows[i], o.Fill[b])
		}
	}
	return strings.TrimSuffix(st.table("", header, rows, false), "\n")
}

// optionGrid draws the multi-blank answer table; cells keep their line
// breaks (statement blocks) and are highlighted like code.
func (st QuestionStyle) optionGrid(header []string, rows [][]string) string {
	cols := len(header)
	widths := make([]int, cols)
	for _, r := range append([][]string{header}, rows...) {
		for i, c := range r {
			for _, l := range strings.Split(c, "\n") {
				widths[i] = max(widths[i], runewidth.StringWidth(l))
			}
		}
	}
	var sb strings.Builder
	line := func(l, m, r string) {
		parts := make([]string, cols)
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		sb.WriteString(l + strings.Join(parts, m) + r + "\n")
	}
	write := func(cells []string, head bool) {
		split := make([][]string, cols)
		height := 1
		for i, c := range cells {
			split[i] = strings.Split(c, "\n")
			height = max(height, len(split[i]))
		}
		for h := range height {
			sb.WriteString("│")
			for i := range cols {
				text := ""
				if h < len(split[i]) {
					text = split[i][h]
				}
				pad := widths[i] - runewidth.StringWidth(text)
				switch {
				case head:
					text = st.paint(text, color.Bold)
				case i > 0:
					text = st.optionCell(text)
				}
				sb.WriteString(" " + text + strings.Repeat(" ", pad) + " │")
			}
			sb.WriteString("\n")
		}
	}
	line("┌", "┬", "┐")
	write(header, true)
	line("├", "┼", "┤")
	multiline := false
	for _, r := range rows {
		for _, c := range r {
			multiline = multiline || strings.Contains(c, "\n")
		}
	}
	for i, r := range rows {
		if i > 0 && multiline {
			line("├", "┼", "┤")
		}
		write(r, false)
	}
	line("└", "┴", "┘")
	return sb.String()
}

// optionCell highlights an option's text like code.
func (st QuestionStyle) optionCell(s string) string {
	if !st.Colors || !st.Highlight {
		return s
	}
	return st.codeLine(s, nil, false)
}

// frame draws a box around preformatted text.
func frame(text string) string {
	lines := strings.Split(text, "\n")
	w := 0
	for _, l := range lines {
		w = max(w, runewidth.StringWidth(l))
	}
	var sb strings.Builder
	sb.WriteString("┌" + strings.Repeat("─", w+2) + "┐\n")
	for _, l := range lines {
		sb.WriteString("│ " + l + strings.Repeat(" ", w-runewidth.StringWidth(l)) + " │\n")
	}
	sb.WriteString("└" + strings.Repeat("─", w+2) + "┘\n")
	return sb.String()
}

// wrap breaks text into lines of at most width columns at spaces,
// keeping existing line breaks.
func wrap(text string, width int) string {
	var out []string
	for _, para := range strings.Split(text, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := words[0]
		for _, w := range words[1:] {
			if runewidth.StringWidth(stripANSI(line))+1+runewidth.StringWidth(stripANSI(w)) > width {
				out = append(out, line)
				line = w
				continue
			}
			line += " " + w
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// IndentWrap wraps text to width with prefix before the first line and
// the following lines indented to match.
func IndentWrap(prefix, text string, width int) string { return indentWrap(prefix, text, width) }

func indentWrap(prefix, text string, width int) string {
	lines := strings.Split(wrap(text, width-len(prefix)), "\n")
	pad := strings.Repeat(" ", runewidth.StringWidth(prefix))
	for i := range lines {
		if i == 0 {
			lines[i] = prefix + lines[i]
		} else {
			lines[i] = pad + lines[i]
		}
	}
	return strings.Join(lines, "\n")
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }
