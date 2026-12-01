package subjectb

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jim-ww/itpec-sensei/examdata"
)

var verdictHeadRe = regexp.MustCompile(`^\**Q(\d+)\**\s*:\s*\**\s*([a-j])\b`)

// ParseVerdicts reads a blind reviewer's answer: one block per question,
// "Q<n>: <letter>" followed by "wrong:", "defensible:", "missing:" and
// "wording:" lines (see ReviewPrompt).
func ParseVerdicts(text string) (map[int]*examdata.Review, error) {
	out := map[int]*examdata.Review{}
	var cur *examdata.Review
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimLeft(sc.Text(), "-* "))
		if m := verdictHeadRe.FindStringSubmatch(line); m != nil {
			id, _ := strconv.Atoi(m[1])
			cur = &examdata.Review{Answer: m[2]}
			out[id] = cur
			continue
		}
		if cur == nil {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "defensible":
			cur.Defensible = val
		case "missing":
			cur.Missing = val
		case "wording":
			cur.Wording = val
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no \"Q<n>: <letter>\" verdict found")
	}
	return out, nil
}

// none reports whether a verdict field says "none", also when the
// reviewer adds a remark in parentheses: "none (minor: …)".
func none(s string) bool {
	s = strings.ToLower(strings.TrimRight(strings.TrimSpace(s), "."))
	return s == "" || s == "none" || strings.HasPrefix(s, "none (")
}

// ApplyVerdict records a review on q and sets its status: a reviewer who
// picks the answer and finds no second defensible option or missing clue
// confirms it (security questions become reviewed, code questions keep
// their status); anything else makes it disputed. It reports whether the
// reviewer agreed.
func ApplyVerdict(q *examdata.Question, v *examdata.Review) bool {
	t := q.Text
	v.Agrees = v.Answer == q.SimpleAnswer && none(v.Defensible) && none(v.Missing)
	t.Review = v
	switch {
	case !v.Agrees:
		t.Status = examdata.StatusDisputed
	case t.Kind == examdata.KindSecurity:
		t.Status = examdata.StatusReviewed
	case t.Status == examdata.StatusDisputed:
		t.Status = examdata.StatusUnverified
	}
	return v.Agrees
}
