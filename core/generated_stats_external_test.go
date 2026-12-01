package core_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/core"
)

func TestGeneratedSummary(t *testing.T) {
	c := newMixedCore(t)
	ctx := context.Background()
	sid, err := c.StartSession(ctx, core.SessionParams{ExamType: "fe", Mode: "normal", OrderStrategy: "random", Source: core.SourceGenerated})
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, sid, "GEN-0001_FE-B#1", "a", false, 1000)
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, sid, "GEN-0001_FE-B#2", "a", false, 3000)
	require.NoError(t, err)
	_, err = c.SubmitAnswerAssisted(ctx, sid, "GEN-0001_FE-B#2", "b", false, 500, true)
	require.NoError(t, err)
	_, err = c.SubmitAnswer(ctx, sid, "2020A_FE-B#1", "C", false, 1000)
	require.NoError(t, err)

	s, err := c.GetGeneratedSummary(ctx, core.PeriodAll)
	require.NoError(t, err)
	assert.Equal(t, 2, s.Answered)
	assert.Equal(t, 1, s.Correct)
	assert.Equal(t, 1, s.Assisted)
	require.Len(t, s.Topics, 2)
	assert.Equal(t, "Sorting", s.Topics[0].Topic)
	require.Len(t, s.Batches, 1)
	assert.Equal(t, 1.0, s.Batches[0].Coverage)
	assert.Equal(t, []core.ArithStat{
		{Tag: "arith-none", Answered: 1, Correct: 1, Accuracy: 1, AvgTimeMs: 1000},
		{Tag: "arith-light", Answered: 1, Correct: 0, Accuracy: 0, AvgTimeMs: 3000},
	}, s.Arith)
	assert.Equal(t, "", s.Batches[0].Flag, "too few answers to calibrate")
	require.Len(t, s.Kinds, 1)
	assert.Equal(t, "code", s.Kinds[0].Tag)
	assert.Equal(t, 2, s.Kinds[0].Answered)

	require.NoError(t, c.ReportQuestion(ctx, "GEN-0001_FE-B#2", "broken"))
	s, err = c.GetGeneratedSummary(ctx, core.PeriodAll)
	require.NoError(t, err)
	assert.Equal(t, 1, s.Answered)
	assert.Equal(t, 1, s.Reported)

	topics, err := c.GetTopicStats(ctx, core.ScopeFilter{Source: core.SourceGenerated})
	require.NoError(t, err)
	total := 0
	for _, tp := range topics {
		total += tp.Answered
	}
	assert.Equal(t, 2, total, "assisted attempts don't count")
}
