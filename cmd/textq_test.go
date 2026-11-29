package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextCommands(t *testing.T) {
	d, err := readBatch("../subjectb/testdata/GEN-9999_FE-B.json")
	require.NoError(t, err)
	q := &d.Questions[0]
	hl := true
	assert.True(t, textCommand(q, "hl", &hl))
	assert.False(t, hl)
	assert.True(t, textCommand(q, "b?", &hl))
	assert.True(t, textCommand(q, "z?", &hl))
	assert.False(t, textCommand(q, "b", &hl))

	assert.True(t, validTextAnswer(q, "h"))
	assert.True(t, validTextAnswer(q, "idk"))
	assert.False(t, validTextAnswer(q, "i"))

	assert.True(t, fullExamSimulation(practiceFlags{examID: "GEN-0001_FE-B", order: "sequential", timeLimit: 1}))
	assert.False(t, fullExamSimulation(practiceFlags{examID: "GEN-0001_FE-B", order: "random", timeLimit: 1}))
	assert.False(t, fullExamSimulation(practiceFlags{examID: "2025A_FE-B", order: "sequential", timeLimit: 1}))
}
