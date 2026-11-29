package core_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/core"
)

func newMixedCore(t *testing.T) *core.Core {
	t.Helper()
	bank := newTestBank(t)
	dir := t.TempDir()
	writeGenerated(t, dir)
	require.NoError(t, bank.LoadGenerated(dir))
	return core.New(bank, newTestRepo(t))
}

func TestSourcesNeverMix(t *testing.T) {
	c := newMixedCore(t)
	ctx := context.Background()
	sid, err := c.StartSession(ctx, core.SessionParams{ExamType: "fe", Mode: "normal", OrderStrategy: "random"})
	require.NoError(t, err)
	gid, err := c.StartSession(ctx, core.SessionParams{ExamType: "fe", ExamID: "GEN-0001_FE-B", Mode: "normal", OrderStrategy: "sequential", Source: core.SourceGenerated})
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, sid, "2020A_FE-B#1", "C", false, 1000)
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, gid, "GEN-0001_FE-B#1", "b", false, 1000)
	require.NoError(t, err)

	real, err := c.GetProgressSummary(ctx, core.ScopeFilter{}, core.PeriodAll)
	require.NoError(t, err)
	assert.Equal(t, 1, real.Answered)
	require.Len(t, real.PartStats, 1)
	assert.Equal(t, 1.0, real.PartStats[0].Accuracy)
	assert.Equal(t, 0, real.ReviewQueue, "the real answer was right, so it is not due yet")

	gen, err := c.GetProgressSummary(ctx, core.ScopeFilter{Source: core.SourceGenerated}, core.PeriodAll)
	require.NoError(t, err)
	assert.Equal(t, 1, gen.Answered)
	assert.Equal(t, 0.0, gen.PartStats[0].Accuracy)

	topics, err := c.GetTopicStats(ctx, core.ScopeFilter{Part: "pm"})
	require.NoError(t, err)
	require.Len(t, topics, 1)
	assert.Equal(t, "Databases", topics[0].Topic)

	exams, err := c.GetExamStats(ctx, core.ScopeFilter{})
	require.NoError(t, err)
	for _, e := range exams {
		assert.False(t, core.IsGenerated(e.ExamID), e.ExamID)
	}

	hist, err := c.GetHistory(ctx, core.ScopeFilter{}, core.HistoryNewestFirst, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)
	assert.Equal(t, "2020A_FE-B#1", hist[0].QuestionID)
	hist, err = c.GetHistory(ctx, core.ScopeFilter{ExamID: "GEN-0001_FE-B"}, core.HistoryNewestFirst, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)

	sessions, err := c.GetSessions(ctx, core.ScopeFilter{}, core.HistoryNewestFirst, 0)
	require.NoError(t, err)
	require.Len(t, sessions, 1)
	assert.Equal(t, sid, sessions[0].ID)
	sessions, err = c.GetSessions(ctx, core.ScopeFilter{Source: core.SourceGenerated}, core.HistoryNewestFirst, 0)
	require.NoError(t, err)
	require.Len(t, sessions, 1)
	assert.Equal(t, gid, sessions[0].ID)
}

func TestNextQuestionSource(t *testing.T) {
	c := newMixedCore(t)
	ctx := context.Background()
	for range 20 {
		q, err := c.GetNextQuestion(ctx, core.QuestionFilter{})
		require.NoError(t, err)
		assert.False(t, core.IsGenerated(q.ExamID))
		q, err = c.GetNextQuestion(ctx, core.QuestionFilter{Source: core.SourceGenerated, Mode: "weak"})
		require.NoError(t, err)
		assert.True(t, core.IsGenerated(q.ExamID))
	}
	q, err := c.GetNextQuestion(ctx, core.QuestionFilter{ExamID: "GEN-0001_FE-B", Mode: "sequential"})
	require.NoError(t, err)
	assert.Equal(t, 1, q.ID)
}

func TestResetBySource(t *testing.T) {
	c := newMixedCore(t)
	ctx := context.Background()
	sid, err := c.StartSession(ctx, core.SessionParams{ExamType: "fe", Mode: "normal", OrderStrategy: "random"})
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, sid, "2020A_FE-B#1", "C", false, 0)
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, sid, "GEN-0001_FE-B#1", "a", false, 0)
	require.NoError(t, err)

	require.NoError(t, c.ResetProgress(ctx, core.ScopeAll, core.SourceGenerated))
	all, err := c.AnsweredQuestionIDs(ctx, 0)
	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"2020A_FE-B#1": true}, all)

	_, err = c.SubmitAnswer(ctx, sid, "GEN-0001_FE-B#2", "a", false, 0)
	require.NoError(t, err)
	require.NoError(t, c.ResetProgress(ctx, "exam:GEN-0001_FE-B", ""))
	all, err = c.AnsweredQuestionIDs(ctx, 0)
	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"2020A_FE-B#1": true}, all)

	_, err = c.SubmitAnswer(ctx, sid, "GEN-0001_FE-B#2", "a", false, 0)
	require.NoError(t, err)
	require.NoError(t, c.ResetProgress(ctx, core.ScopeAll, ""))
	all, err = c.AnsweredQuestionIDs(ctx, 0)
	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"GEN-0001_FE-B#2": true}, all, "reset all keeps generated progress unless --source generated")
}
