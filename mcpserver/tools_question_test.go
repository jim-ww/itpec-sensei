package mcpserver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetNextQuestionGenerated(t *testing.T) {
	cs, _ := newTestClient(t)
	var out getNextQuestionOut
	callTool(t, cs, "get_next_question", map[string]any{"source": "generated", "mode": "sequential"}, &out)
	assert.Equal(t, "GEN-9999_FE-B#1", out.QuestionID)
	assert.Equal(t, "text", out.Format)
	assert.Empty(t, out.ImageURL)
	assert.Contains(t, out.Text, "[Program]\n\n```\nglobal: integer []: content")
	assert.Equal(t, []string{"A", "B", "C"}, out.Blanks)
	require.Len(t, out.Options, 8)
	assert.NotContains(t, out.Text, "reference")

	// later calls in the session stay generated
	callTool(t, cs, "get_next_question", map[string]any{}, &out)
	assert.Equal(t, "GEN-9999_FE-B", out.ExamID)
}

func TestGetQuestionGenerated(t *testing.T) {
	cs, _ := newTestClient(t)
	var out getQuestionOut
	callTool(t, cs, "get_question", map[string]any{"examId": "GEN-9999_FE-B", "number": 3}, &out)
	assert.Equal(t, "text", out.Format)
	assert.Contains(t, out.Text, "is output is [   ].")
	assert.Empty(t, out.SimpleAnswer)
}
