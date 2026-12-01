package subjectb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/examdata"
)

func securityQuestion() examdata.Question {
	opts := []examdata.Option{}
	for i, a := range []string{"brute force", "credential stuffing", "phishing"} {
		for j, b := range []string{"account lockout", "multi-factor authentication"} {
			opts = append(opts, examdata.Option{Label: string(rune('a' + 2*i + j)), Fill: map[string]string{"A": a, "B": b}, Rationale: "why"})
		}
	}
	return examdata.Question{ID: 17, SimpleAnswer: "d", Tags: []string{"credential-stuffing", "authentication"},
		Explanation: &examdata.Explanation{Topic: SecurityTopic, Explanation: "x"},
		Text: &examdata.Text{Kind: "security", Type: "security", Difficulty: 2, Status: "unverified",
			Instruction: "From the answer group below, select the most appropriate combination of answers to be inserted into ⟦A⟧ and ⟦B⟧ in the description.",
			Blocks: []examdata.Block{
				{Para: "Company X found many logins from one IP address with different user IDs."},
				{Table: &examdata.Table{Caption: "Table 1 Findings", Header: []string{"Attack", "Measure"}, Rows: [][]string{{"⟦A⟧", "⟦B⟧"}}}},
			},
			Blanks: []string{"A", "B"}, Options: opts}}
}

func TestCheckSecurity(t *testing.T) {
	q := securityQuestion()
	r := CheckQuestion(&q)
	require.True(t, r.OK(), r.Describe())
	assert.Empty(t, r.Matching, "nothing to run")

	q.Text.Options[2].Rationale = ""
	q.Text.Status = "verified"
	r = CheckQuestion(&q)
	assert.Contains(t, r.Errors, "option c has no rationale")
	assert.Contains(t, r.Errors, `status "verified": the interpreter cannot verify a security question; use "unverified" until reviewed`)
}

func TestCheckSecurityComputable(t *testing.T) {
	q := securityQuestion()
	q.Text.Blocks[0].Para = "A password of length L over R characters has ⌊L × log₂(R)⌋ bits of entropy; for L = 8 and R = 16 it is ⟦A⟧ bits."
	q.Text.Blocks = q.Text.Blocks[:1]
	q.Text.Blanks = []string{"A"}
	q.Tags = []string{"password-entropy", "arith-light"}
	q.Text.Difficulty = 3
	q.Explanation.Explanation = "### Without calculating\n\nx"
	q.Text.Options = nil
	for i, v := range []string{"24", "32", "64", "128"} {
		q.Text.Options = append(q.Text.Options, examdata.Option{Label: string(rune('a' + i)), Fill: map[string]string{"A": v}, Rationale: "why"})
	}
	q.SimpleAnswer = "b"
	q.Text.Verify = &examdata.Verify{Reference: "○integer: entropy()\n  return 8 × 4", Derive: []examdata.Derive{{Blank: "A", Call: "entropy()", Take: "return"}}}
	r := CheckQuestion(&q)
	require.True(t, r.OK(), r.Describe())
	assert.Equal(t, []string{"b"}, r.Matching)
	assert.Empty(t, r.Warnings, "derive uses the reference")
}
