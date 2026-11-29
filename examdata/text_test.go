package examdata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextQuestionJSON(t *testing.T) {
	raw := `{
  "examId": "GEN-0001_FE-B",
  "examInfo": {"exam": "generated", "totalQuestions": 16, "durationMinutes": 80},
  "generated": {"format": 1, "createdAt": "2026-12-01", "generator": "claude-opus", "briefVersion": 1, "phase": "code"},
  "questions": [{
    "id": 4, "answer": "b",
    "text": {
      "kind": "code", "type": "fill-program", "difficulty": 3, "arrayBase": 0,
      "instruction": "select",
      "blocks": [{"para": "p"}, {"program": "○f()\n  return ⟦A⟧"}, {"classTable": {"class": "Node", "members": [["val", "integer", "value"]]}}],
      "blanks": ["A"],
      "options": [{"label": "a", "fill": {"A": "1"}}],
      "verify": {"checks": [{"call": "f()", "expect": "1", "stem": true}], "reference": "○f()\n  return 1"},
      "status": "verified"
    }
  }]
}`
	var d ExamData
	require.NoError(t, json.Unmarshal([]byte(raw), &d))
	require.NotNil(t, d.Generated)
	assert.Equal(t, "code", d.Generated.Phase)
	require.Len(t, d.Questions, 1)
	txt := d.Questions[0].Text
	require.NotNil(t, txt)
	assert.True(t, txt.ZeroBased())
	assert.Equal(t, "○f()\n  return ⟦A⟧", txt.Program())
	assert.Equal(t, "1", txt.Option("a").Fill["A"])
	assert.Nil(t, txt.Option("z"))
	assert.Equal(t, "Node", txt.Blocks[2].ClassTable.Class)
	assert.True(t, txt.Verify.Checks[0].Stem)

	one := 1
	assert.False(t, (&Text{ArrayBase: &one}).ZeroBased())
	assert.False(t, (&Text{}).ZeroBased())
}
