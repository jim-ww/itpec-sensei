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

func TestPreviewSubmitReport(t *testing.T) {
	cs, c := newTestClient(t)
	var q getNextQuestionOut
	callTool(t, cs, "get_next_question", map[string]any{"examId": "GEN-9999_FE-B", "mode": "sequential"}, &q)

	var p previewOptionOut
	callTool(t, cs, "preview_option", map[string]any{"questionId": q.QuestionID, "option": "b"}, &p)
	assert.Contains(t, p.Program, "index ← »index - 1«")
	assert.False(t, p.Assisted)
	callTool(t, cs, "preview_option", map[string]any{"questionId": q.QuestionID, "option": "b", "run": true}, &p)
	assert.Equal(t, []string{"{push(1), push(2), pop()}: returned {true, true, 2}"}, p.Results)

	var a submitAnswerOut
	callTool(t, cs, "submit_answer", map[string]any{"sessionId": q.SessionID, "questionId": q.QuestionID, "answer": "b"}, &a)
	assert.True(t, a.Correct)
	assert.True(t, a.Assisted)

	s, err := c.GetGeneratedSummary(t.Context(), "all")
	require.NoError(t, err)
	assert.Equal(t, 0, s.Answered)
	assert.Equal(t, 1, s.Assisted)

	callTool(t, cs, "report_question", map[string]any{"questionId": q.QuestionID, "reason": "typo"}, nil)
	var sum getProgressSummaryOut
	callTool(t, cs, "get_progress_summary", map[string]any{"source": "generated"}, &sum)
	require.NotNil(t, sum.Generated)
	assert.Equal(t, 1, sum.Generated.Reported)
	var realSum getProgressSummaryOut
	callTool(t, cs, "get_progress_summary", map[string]any{}, &realSum)
	assert.Nil(t, realSum.Generated)
	assert.Equal(t, 0, realSum.Answered)

	var topics listTopicsOut
	callTool(t, cs, "list_topics", map[string]any{}, &topics)
	assert.Equal(t, []string{"2025A_FE-B"}, topics.Exams)
	require.Len(t, topics.GeneratedExams, 1)
	assert.Equal(t, 4, topics.GeneratedExams[0].Questions)

	var h getHistoryOut
	callTool(t, cs, "get_history", map[string]any{"source": "generated"}, &h)
	assert.Len(t, h.Attempts, 1)
	callTool(t, cs, "get_history", map[string]any{}, &h)
	assert.Empty(t, h.Attempts)
}
