package subjectb

import (
	"fmt"
	"io"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
	"github.com/jim-ww/itpec-sensei/pseudo"
)

// Preview is what one of the stem's example calls did with an option
// filled in.
type Preview struct {
	Call   string
	Output string
	Value  string
	Err    string
}

// PreviewOption runs the stem's example calls (checks marked stem) on the
// program with option label filled in. With trace set, only the first
// example runs, and its line trace is written to trace.
func PreviewOption(t *examdata.Text, label string, trace io.Writer, colors bool) ([]Preview, error) {
	o := t.Option(label)
	if o == nil {
		return nil, fmt.Errorf("no option %s", label)
	}
	program := t.Program()
	if program == "" {
		return nil, fmt.Errorf("this question has no program to run")
	}
	var calls []string
	if t.Verify != nil {
		for _, c := range t.Verify.Checks {
			if c.Stem {
				calls = append(calls, c.Call)
			}
		}
	}
	if len(calls) == 0 {
		return nil, fmt.Errorf("the description states no example to run")
	}
	src, _, err := Fill(program, o.Fill)
	if err != nil {
		return nil, err
	}
	if t.Verify.Prelude != "" {
		src = t.Verify.Prelude + "\n" + src
	}
	if trace != nil {
		calls = calls[:1]
	}
	var out []Preview
	for _, call := range calls {
		opts := runOpts(t)
		if trace != nil {
			opts.Tracer = pseudo.NewTextTracer(trace, colors)
		}
		r := run(src, opts, call, nil, "")
		out = append(out, Preview{Call: callLabel(call), Output: r.Output, Value: r.Value, Err: r.Err})
	}
	return out, nil
}

// String describes a preview in one or two lines.
func (p Preview) String() string {
	var parts []string
	if p.Output != "" {
		parts = append(parts, "printed "+quoteOutput(p.Output))
	}
	if p.Value != "" {
		parts = append(parts, "returned "+p.Value)
	}
	if p.Err != "" {
		parts = append(parts, "error: "+p.Err)
	}
	if len(parts) == 0 {
		parts = append(parts, "printed and returned nothing")
	}
	return p.Call + ": " + strings.Join(parts, ", ")
}
