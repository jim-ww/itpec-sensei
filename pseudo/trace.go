package pseudo

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/fatih/color"
)

// TextTracer writes a human-readable trace: one row per executed line with
// its line number, the source indented by call depth, and what the line did
// (variables changed, condition result, output, returned value).
//
//	7 │ for (increase i from 1 to n by 1)        i = 1  → true
//	8 │   s ← s + a[i]                           s: 0 → 3
type TextTracer struct {
	w      io.Writer
	colors bool
	// SourceWidth is the column the details start at; 0 means 44.
	SourceWidth int
}

// NewTextTracer returns a tracer writing to w, with ANSI colors if colors is set.
func NewTextTracer(w io.Writer, colors bool) *TextTracer {
	return &TextTracer{w: w, colors: colors}
}

func (t *TextTracer) paint(s string, attrs ...color.Attribute) string {
	if !t.colors {
		return s
	}
	c := color.New(attrs...)
	c.EnableColor()
	return c.Sprint(s)
}

// Trace implements Tracer.
func (t *TextTracer) Trace(ev Event) {
	indent := strings.Repeat("  ", ev.Depth)
	switch ev.Kind {
	case EventCall:
		args := make([]string, len(ev.Args))
		for i, a := range ev.Args {
			args[i] = Format(a)
		}
		fmt.Fprintf(t.w, "%s %s%s\n", t.gutter(ev.Line), strings.Repeat("  ", max(ev.Depth-1, 0)),
			t.paint(fmt.Sprintf("→ call %s(%s)", ev.Func, strings.Join(args, ", ")), color.FgMagenta, color.Bold))
		return
	case EventReturn:
		msg := fmt.Sprintf("← %s returns %s", ev.Func, Format(ev.Value))
		if ev.Value == nil {
			msg = fmt.Sprintf("← %s done", ev.Func)
		}
		fmt.Fprintf(t.w, "%s %s%s\n", t.gutter(0), strings.Repeat("  ", max(ev.Depth-1, 0)),
			t.paint(msg, color.FgMagenta))
		return
	}

	var details []string
	for _, c := range ev.Changes {
		if c.Created {
			details = append(details, t.paint(fmt.Sprintf("%s = %s", c.Name, Format(c.New)), color.FgYellow))
		} else {
			details = append(details, t.paint(fmt.Sprintf("%s: %s → %s", c.Name, Format(c.Old), Format(c.New)), color.FgYellow))
		}
	}
	if ev.Cond != nil {
		msg, c := "→ true", color.FgGreen
		if !*ev.Cond {
			msg, c = "→ false", color.FgRed
		}
		if ev.Check != "" {
			msg += " (" + ev.Check + ")"
		}
		details = append(details, t.paint(msg, c))
	}
	if ev.Output != "" {
		details = append(details, t.paint(fmt.Sprintf("output: %s", ev.Output), color.FgCyan))
	}
	if ev.Return {
		details = append(details, t.paint("returns "+Format(ev.Value), color.FgMagenta))
	}

	src := indent + ev.Source
	line := t.gutter(ev.Line) + " " + src
	if len(details) > 0 {
		width := t.SourceWidth
		if width == 0 {
			width = 44
		}
		pad := max(width-utf8.RuneCountInString(src), 2)
		line += strings.Repeat(" ", pad) + strings.Join(details, "  ")
	}
	fmt.Fprintln(t.w, line)
}

func (t *TextTracer) gutter(line int) string {
	if line == 0 {
		return t.paint("     │", color.FgHiBlack)
	}
	return t.paint(fmt.Sprintf("%4d │", line), color.FgHiBlack)
}
