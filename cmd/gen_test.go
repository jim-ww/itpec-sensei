package cmd

import (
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
