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
	assisted := false
	assert.True(t, textCommand(q, "hl", &hl, true, &assisted))
	assert.False(t, hl)
	assert.True(t, textCommand(q, "b?", &hl, true, &assisted))
	assert.True(t, textCommand(q, "z?", &hl, true, &assisted))
	assert.False(t, textCommand(q, "b", &hl, true, &assisted))
	assert.False(t, assisted)
	assert.True(t, textCommand(q, "b!", &hl, true, &assisted))
	assert.True(t, assisted)
	assisted = false
	assert.True(t, textCommand(q, "b!!", &hl, false, &assisted))
	assert.False(t, assisted, "disabled in a full-exam simulation")

	assert.True(t, validTextAnswer(q, "h"))
	assert.True(t, validTextAnswer(q, "idk"))
	assert.False(t, validTextAnswer(q, "i"))

	assert.True(t, fullExamSimulation(practiceFlags{examID: "GEN-0001_FE-B", order: "sequential", timeLimit: 1}))
	assert.False(t, fullExamSimulation(practiceFlags{examID: "GEN-0001_FE-B", order: "random", timeLimit: 1}))
	assert.False(t, fullExamSimulation(practiceFlags{examID: "2025A_FE-B", order: "sequential", timeLimit: 1}))
}
