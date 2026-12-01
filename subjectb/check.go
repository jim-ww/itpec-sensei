package subjectb

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
)

// Report is the checker's verdict on one question.
type Report struct {
	ID       int
	Errors   []string // reasons the question is rejected
	Warnings []string
	Options  []examdata.OptionReport
	Matching []string // labels of the options that matched everything
}

// OK reports whether the question passed.
func (r *Report) OK() bool { return len(r.Errors) == 0 }

func (r *Report) errorf(format string, args ...any) {
	r.Errors = append(r.Errors, fmt.Sprintf(format, args...))
}

func (r *Report) warnf(format string, args ...any) {
	r.Warnings = append(r.Warnings, fmt.Sprintf(format, args...))
}

// CheckQuestion verifies one question: static rules and, for code
// questions and computable security parts, the reference
// against the stem's examples, and that exactly one option, the one named
// by the answer, behaves like the reference (or yields the derived values).
func CheckQuestion(q *examdata.Question) Report {
	r := Report{ID: q.ID}
	t := q.Text
	if t == nil {
		r.errorf("not a text question")
		return r
	}
	if t.Kind == examdata.KindSecurity {
		checkSecurity(q, &r)
		if !r.OK() || t.Verify == nil {
			return r
		}
	} else {
		checkStatic(q, &r)
		if !r.OK() {
			return r
		}
	}
	v := t.Verify
	if v == nil {
		r.errorf("code question without verify")
		return r
	}
	opts := runOpts(t)
	program := t.Program()
	withPrelude := func(s string) string {
		if v.Prelude == "" {
			return s
		}
		return v.Prelude + "\n" + s
	}
	ref := withPrelude(v.Reference)

	type check struct {
		examdata.Check
		want result
	}
	var checks []check
	if len(v.Checks) > 0 || v.Random != nil || len(v.LineLimit) > 0 {
		if v.Reference == "" {
			r.errorf("checks need a hidden reference program")
			return r
		}
		all := v.Checks
		if v.Random != nil {
			calls, err := randomCalls(v.Random)
			if err != nil {
				r.errorf("%v", err)
				return r
			}
			for _, c := range calls {
				all = append(all, examdata.Check{Call: c})
			}
		}
		stem := stemText(t)
		for _, c := range all {
			want := run(ref, opts, c.Call, v.Compare, "")
			if want.Err != "" {
				r.errorf("reference: %s: %s", callLabel(c.Call), want.Err)
				continue
			}
			if c.Expect != "" && !sameText(want.Value, c.Expect) {
				r.errorf("reference: %s returned %s, check expects %s", callLabel(c.Call), want.Value, c.Expect)
			}
			if c.Output != "" && !sameText(want.Output, strings.TrimRight(c.Output, "\n")) {
				r.errorf("reference: %s printed %q, check expects %q", callLabel(c.Call), want.Output, c.Output)
			}
			if c.Stem {
				for _, lit := range literals(c.Call + " " + c.Expect + " " + c.Output) {
					if !strings.Contains(stem, lit) {
						r.errorf("stem example %s: %s does not appear in the stem", callLabel(c.Call), lit)
					}
				}
			}
			checks = append(checks, check{c, want})
		}
		if !r.OK() {
			return r
		}
	} else if v.Reference != "" && (program != "" || len(v.Derive) == 0) {
		r.Warnings = append(r.Warnings, "reference is never used: no checks")
	}
	if len(checks) == 0 && len(v.Derive) == 0 {
		r.errorf("nothing to verify: no checks and no derive")
		return r
	}
	if program == "" && len(v.Derive) > 0 && v.Reference == "" {
		r.errorf("a question without a program needs a reference to derive values from")
		return r
	}

	// line limits measured on the reference, unless a fixed max is given
	refLines := make([]int, len(v.LineLimit))
	for i, ll := range v.LineLimit {
		if ll.Max == 0 {
			refLines[i] = run(ref, opts, ll.Call, nil, ll.Pattern).Lines
		}
	}

	for _, o := range t.Options {
		rep := examdata.OptionReport{Label: o.Label, Matches: true}
		fail := func(format string, args ...any) {
			if rep.Matches {
				rep.Matches = false
				rep.Reason = fmt.Sprintf(format, args...)
			}
		}
		src := program
		if src != "" {
			filled, _, err := Fill(program, o.Fill)
			if err != nil {
				fail("%v", err)
			}
			src = withPrelude(filled)
		}
		for _, c := range checks {
			if !rep.Matches {
				break
			}
			got := run(src, opts, c.Call, v.Compare, "")
			switch {
			case got.Err != "":
				fail("%s: %s", callLabel(c.Call), got.Err)
			case !sameText(got.Value, c.want.Value):
				fail("%s returned %s, expected %s", callLabel(c.Call), orNothing(got.Value), orNothing(c.want.Value))
			case !sameText(got.Output, c.want.Output):
				fail("%s printed %s, expected %s", callLabel(c.Call), quoteOutput(got.Output), quoteOutput(c.want.Output))
			default:
				for _, g := range v.Compare {
					if !sameText(got.Globals[g], c.want.Globals[g]) {
						fail("after %s, %s is %s, expected %s", callLabel(c.Call), g, got.Globals[g], c.want.Globals[g])
						break
					}
				}
			}
		}
		for i, ll := range v.LineLimit {
			if !rep.Matches {
				break
			}
			limit := ll.Max
			if limit == 0 {
				limit = refLines[i]
			}
			if n := run(src, opts, ll.Call, nil, ll.Pattern).Lines; n > limit {
				fail("%s runs %q %d times, the minimum is %d", callLabel(ll.Call), ll.Pattern, n, limit)
			}
		}
		for _, d := range v.Derive {
			if !rep.Matches {
				break
			}
			on := src
			if on == "" {
				on = ref
			}
			val, err := derive(on, opts, d)
			if err != nil {
				fail("%v", err)
				break
			}
			if !sameValue(o.Fill[d.Blank], val) {
				fail("%s is %s, not %s", d.Blank, val, o.Fill[d.Blank])
			}
		}
		if rep.Matches {
			r.Matching = append(r.Matching, o.Label)
		}
		r.Options = append(r.Options, rep)
	}

	switch {
	case len(r.Matching) == 0:
		r.errorf("no option matches")
	case len(r.Matching) > 1:
		r.errorf("several options match: %s", strings.Join(r.Matching, ", "))
	case r.Matching[0] != q.SimpleAnswer:
		r.errorf("option %s matches, but the answer says %s", r.Matching[0], q.SimpleAnswer)
	}
	return r
}

// CheckBatch checks every question of a batch plus batch-level rules.
func CheckBatch(d *examdata.ExamData) (batch []string, reports []Report) {
	if !strings.HasPrefix(d.ExamID, "GEN-") || !strings.HasSuffix(d.ExamID, "_FE-B") {
		batch = append(batch, fmt.Sprintf("exam id %q must look like GEN-0001_FE-B", d.ExamID))
	}
	if d.Generated == nil {
		batch = append(batch, "missing generated metadata")
	}
	if d.ExamInfo.TotalQuestions != len(d.Questions) {
		batch = append(batch, fmt.Sprintf("examInfo.totalQuestions is %d, the batch has %d questions", d.ExamInfo.TotalQuestions, len(d.Questions)))
	}
	seen := map[int]bool{}
	for i := range d.Questions {
		q := &d.Questions[i]
		if seen[q.ID] {
			batch = append(batch, fmt.Sprintf("question id %d used twice", q.ID))
		}
		seen[q.ID] = true
		if q.SimpleAnswer == "" && len(q.SubAnswers) == 0 {
			q.DecodeAnswer()
		}
		reports = append(reports, CheckQuestion(q))
	}
	return batch, reports
}

func callLabel(call string) string {
	if call == "" {
		return "the program"
	}
	return call
}

func orNothing(v string) string {
	if v == "" {
		return "nothing"
	}
	return v
}

func quoteOutput(s string) string {
	if s == "" {
		return "nothing"
	}
	return fmt.Sprintf("%q", s)
}

// stemText joins everything the user reads before the program.
func stemText(t *examdata.Text) string {
	var sb strings.Builder
	for _, b := range t.Blocks {
		sb.WriteString(b.Para + "\n" + b.Formula + "\n" + b.Box + "\n" + b.Figure + "\n")
		if caption, lines := b.FigureText(); lines != nil {
			sb.WriteString(caption + "\n" + strings.Join(lines, "\n") + "\n")
		}
		for _, l := range b.List {
			sb.WriteString(l + "\n")
		}
		for _, tb := range []*examdata.Table{b.Table, b.Functions} {
			if tb != nil {
				sb.WriteString(strings.Join(tb.Header, " ") + "\n")
				for _, row := range tb.Rows {
					sb.WriteString(strings.Join(row, " ") + "\n")
				}
			}
		}
	}
	return sb.String()
}

var literalRe = regexp.MustCompile(`"[^"]*"|-?\d+(\.\d+)?`)

// literals returns the number and string literals of s, strings without
// their quotes.
func literals(s string) []string {
	var out []string
	for _, m := range literalRe.FindAllString(s, -1) {
		m = strings.Trim(m, `"`)
		if m != "" && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}
