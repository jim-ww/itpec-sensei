package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/core"
	"github.com/jim-ww/itpec-sensei/examdata"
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

func TestBatchIDs(t *testing.T) {
	n, err := batchNumber("GEN-0012_FE-B")
	require.NoError(t, err)
	assert.Equal(t, 12, n)
	_, err = batchNumber("GEN-12_FE-B")
	assert.Error(t, err)
	assert.Equal(t, "GEN-0001_FE-B", nextBatchID(nil))
	assert.Equal(t, "GEN-0004_FE-B", nextBatchID([]*examdata.ExamData{{ExamID: "GEN-0003_FE-B"}, {ExamID: "GEN-0001_FE-B"}}))
}

func TestCalibrationHint(t *testing.T) {
	assert.Equal(t, "", calibrationHint(nil))
	s := &core.GeneratedSummary{Batches: []core.BatchStat{{ExamID: "GEN-0001_FE-B", Flag: core.FlagTooEasy, Accuracy: 0.9, Expected: 0.5}, {ExamID: "GEN-0002_FE-B"}}}
	assert.Equal(t, "- GEN-0001_FE-B was too easy: 90% correct, while the real FE-B accuracy in its topics predicts 50%. Make this batch harder: more interdependent blanks, distractors that pass the stem example, constraints stated only in prose.", calibrationHint(s))
}

func TestMergeBatches(t *testing.T) {
	gen := &examdata.Generated{Phase: "code"}
	a := &examdata.ExamData{ExamID: "GEN-0002_FE-B", Generated: gen, Questions: []examdata.Question{{ID: 2}, {ID: 1}}}
	b := &examdata.ExamData{ExamID: "GEN-0002_FE-B", Questions: []examdata.Question{{ID: 17, Text: &examdata.Text{Kind: examdata.KindSecurity}}, {ID: 2, Tags: []string{"new"}}}}
	d, err := mergeBatches([]*examdata.ExamData{a, b})
	require.NoError(t, err)
	assert.Equal(t, 3, d.ExamInfo.TotalQuestions)
	assert.Equal(t, 15, d.ExamInfo.DurationMinutes)
	assert.Equal(t, "security", d.Generated.Phase)
	assert.Equal(t, []string{"new"}, d.Questions[1].Tags)
	assert.Equal(t, 17, d.Questions[2].ID)

	_, err = mergeBatches([]*examdata.ExamData{a, {ExamID: "GEN-0003_FE-B"}})
	assert.Error(t, err)
}

func TestBatchPaths(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"b.json", "a.json", "notes.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o644))
	}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "sub.json"), 0o755))
	extra := filepath.Join(dir, "notes.txt")

	paths, err := batchPaths([]string{dir, extra})
	require.NoError(t, err)
	assert.Equal(t, []string{filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json"), extra}, paths)

	_, err = batchPaths([]string{t.TempDir()})
	assert.ErrorContains(t, err, "no .json files")
}
