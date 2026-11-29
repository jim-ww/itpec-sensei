package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadBatchAndCheck(t *testing.T) {
	d, err := readBatch("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	assert.Equal(t, "b", d.Questions[0].SimpleAnswer)
	assert.True(t, printCheck(d, false))

	d.Questions[0].SimpleAnswer = "a"
	assert.False(t, printCheck(d, false))
}
