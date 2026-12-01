package subjectb

import (
	"slices"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
)

// SecurityTopic is the topic of every security question (Q17–Q20).
const SecurityTopic = "Security Scenarios"

// checkSecurity applies the static rules of a security question: blanks
// in the description, a 4–9 option grid, a rationale per option. The
// interpreter can only check a computable part (verify), so the status
// is never "verified".
func checkSecurity(q *examdata.Question, r *Report) {
	t := q.Text
	if t.Type != examdata.TypeSecurity {
		r.errorf("type %q, expected %s", t.Type, examdata.TypeSecurity)
	}
	if len(q.SubAnswers) > 0 || len(q.SimpleAnswer) != 1 {
		r.errorf("answer must be one letter, got %s", string(q.Answer))
	}
	if topic := q.Topic(); topic != SecurityTopic {
		r.errorf("topic %q, expected %q", topic, SecurityTopic)
	}
	if q.ID > 0 && q.ID < 17 {
		r.errorf("security questions are Q17–Q20")
	}
	if !strings.Contains(t.Instruction, "answer group") || !strings.Contains(t.Instruction, "in the description") {
		r.errorf("instruction must be the \"From the answer group below, … in the description.\" line")
	}
	all := strings.ToLower(t.Instruction + "\n" + stemText(t))
	for _, w := range oldFormatWords {
		if strings.Contains(all, w) {
			r.errorf("old FE-PM shape (%q): only the new Subject B format is generated", w)
		}
	}
	var content strings.Builder
	for _, b := range t.Blocks {
		if b.Program != "" {
			r.errorf("security questions have no program block")
		}
		content.WriteString(blockText(b) + "\n")
	}
	if found := BlanksIn(content.String()); !slices.Equal(found, t.Blanks) {
		r.errorf("blanks %v, but the description has %v (in order of first appearance)", t.Blanks, found)
	}
	if n := len(t.Blanks); n < 1 || n > 3 {
		r.errorf("%d blanks, expected 1 to 3", n)
	}
	checkOptions(q, r)
	if n := len(t.Options); n > 9 {
		r.errorf("%d options, security answer groups have at most 9", n)
	} else if n != 4 && n != 6 && n != 9 {
		r.warnf("%d options: real security answer groups have 6 (3×2), 9 (3×3) or 4", n)
	}
	for _, o := range t.Options {
		if strings.TrimSpace(o.Rationale) == "" {
			r.errorf("option %s has no rationale", o.Label)
		}
	}
	if t.Status == examdata.StatusVerified {
		r.errorf("status %q: the interpreter cannot verify a security question; use %q until reviewed", t.Status, examdata.StatusUnverified)
	}
	tag := ArithTag(q.Tags)
	if want := Difficulty(q.Topic(), q.Tags); t.Difficulty != want {
		r.errorf("difficulty %d, the rules give %d", t.Difficulty, want)
	}
	if q.Explanation == nil || strings.TrimSpace(q.Explanation.Explanation) == "" {
		r.errorf("missing explanation")
	} else if (tag == ArithLight || tag == ArithHeavy) && !strings.Contains(q.Explanation.Explanation, NoCalcHeading) {
		r.errorf("%s question: the explanation needs a %q section", tag, NoCalcHeading)
	}
	if v := t.Verify; v != nil && (v.Reference == "" || len(v.Derive) == 0) {
		r.errorf("a computable security part needs verify.reference and verify.derive")
	}
}
