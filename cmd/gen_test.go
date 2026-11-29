package cmd

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/subjectb"
)

func TestReadBatchAndCheck(t *testing.T) {
	d, err := readBatch("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	assert.Equal(t, "b", d.Questions[0].SimpleAnswer)
	corpus, err := subjectb.NewCorpus(nil)
	require.NoError(t, err)
	_, reports := checkBatch(d, corpus)
	assert.Contains(t, reports[0].Errors[0], "similar to real 2024a_q08_stack", "transcriptions of real questions are copies")
	assert.False(t, printCheck(d, corpus, false))

	empty, err := loadCorpus(t.TempDir())
	require.NoError(t, err)
	_, reports = checkBatch(d, empty)
	assert.Contains(t, reports[0].Errors[0], "similar to real")
}

func TestImportBatch(t *testing.T) {
	dir := t.TempDir()
	d, err := readBatch("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	empty, err := subjectb.NewCorpus(nil)
	require.NoError(t, err)

	dest := filepath.Join(generatedDir(dir), d.ExamID+".json")
	assert.Error(t, importBatch(d, empty, dest), "copies of real programs are rejected")

	require.NoError(t, importBatch(d, &subjectb.Corpus{}, dest), "without the real corpus the same questions pass")
	assert.Error(t, importBatch(d, empty, dest))
	imported, err := loadImported(dir)
	require.NoError(t, err)
	require.Len(t, imported, 1)
	assert.Contains(t, batchLine(imported[0]), "GEN-9999_FE-B  4 questions, 20 min")
}

func TestImportedBatchKeepsReport(t *testing.T) {
	dir := t.TempDir()
	d, err := readBatch("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	dest := filepath.Join(generatedDir(dir), d.ExamID+".json")
	require.NoError(t, importBatch(d, &subjectb.Corpus{}, dest))
	got, err := readBatch(dest)
	require.NoError(t, err)
	q := got.Questions[0]
	assert.Equal(t, "b", q.SimpleAnswer)
	assert.Equal(t, "verified", q.Text.Status)
	require.Len(t, q.Text.Report, 8)
	assert.True(t, q.Text.Report[1].Matches)
}
