package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeBatch(t *testing.T, dir string, d ExamData) {
	t.Helper()
	raw, err := json.Marshal(d)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, d.ExamID+".json"), raw, 0o644))
}

func TestLoadGenerated(t *testing.T) {
	b := newTestBank(t)
	dir := t.TempDir()
	writeBatch(t, dir, ExamData{
		ExamID:    "GEN-0001_FE-B",
		ExamInfo:  ExamInfo{Exam: "generated", TotalQuestions: 1, DurationMinutes: 80},
		Generated: &Generated{Format: 1, Phase: "code"},
		Questions: []Question{{
			ID: 1, Answer: json.RawMessage(`"b"`), Tags: []string{"stack", "arith-none"},
			Explanation: &Explanation{Topic: "Stack"},
			Text:        &Text{Kind: "code", Type: "fill-program"},
		}},
	})

	require.NoError(t, b.LoadGenerated(dir))
	q := b.Question("GEN-0001_FE-B#1")
	require.NotNil(t, q)
	assert.Equal(t, "b", q.SimpleAnswer)
	assert.Contains(t, b.Exams(), "GEN-0001_FE-B")
	assert.Contains(t, b.Tags(), "arith-none")
	assert.Contains(t, b.Topics(), "Stack")
	_, pm, _ := b.TopicsByPart()
	assert.Contains(t, pm, "Stack")

	_, err := b.Image(q)
	assert.ErrorIs(t, err, ErrTextQuestion)

	assert.NoError(t, b.LoadGenerated(filepath.Join(dir, "missing")))
	assert.Error(t, b.LoadGenerated(dir), "loading the same batch twice")
}

func TestLoadGeneratedRejectsNonGenName(t *testing.T) {
	b := newTestBank(t)
	dir := t.TempDir()
	writeBatch(t, dir, ExamData{ExamID: "2020A_FE-B"})
	assert.Error(t, b.LoadGenerated(dir))
}

func TestIsGenerated(t *testing.T) {
	assert.True(t, IsGenerated("GEN-0001_FE-B"))
	assert.False(t, IsGenerated("2025A_FE-B"))
	assert.Equal(t, "pm", ExamPart("GEN-0001_FE-B"))
}
