package subjectb

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlanBatch(t *testing.T) {
	for n := 1; n <= 20; n++ {
		plan := PlanBatch(n)
		assert.Len(t, plan, 16)
		traces, mixed := 0, 0
		for _, s := range plan {
			assert.Contains(t, slotTemplates[s.ID-1].topics, s.Topic)
			assert.GreaterOrEqual(t, s.Blanks, 1)
			assert.LessOrEqual(t, s.Blanks, 3)
			assert.GreaterOrEqual(t, s.Options, 4)
			assert.LessOrEqual(t, s.Options, 10)
			assert.Less(t, int(s.Answer[0]-'a'), s.Options)
			switch s.Type {
			case "trace":
				traces++
			case "mixed":
				traces++
				mixed++
			}
		}
		assert.GreaterOrEqual(t, traces, 3)
		assert.LessOrEqual(t, traces, 4)
		assert.LessOrEqual(t, mixed, 1)
	}
	assert.Equal(t, PlanBatch(3), PlanBatch(3))
	assert.NotEqual(t, PlanBatch(3), PlanBatch(4))
}

func TestBrief(t *testing.T) {
	b := Brief(BriefInput{ExamID: "GEN-0002_FE-B", CreatedAt: "2026-12-01", Slots: PlanBatch(2)[:1], Avoid: []string{"2025A_FE-B q12 palindrome"}, Path: "x.json"})
	assert.Contains(t, b, "batch GEN-0002_FE-B")
	assert.Contains(t, b, "- Q1  ")
	assert.Contains(t, b, "- 2025A_FE-B q12 palindrome")
	assert.Contains(t, b, `"examId": "GEN-9999_FE-B"`, "exemplars")
	assert.Contains(t, b, "for (increase i from 1 to n by 1)", "notation")
	assert.Contains(t, b, NoCalcHeading)
	assert.False(t, regexp.MustCompile(`\{\{[a-zA-Z]+\}\}`).MatchString(b), "all placeholders replaced")
}
