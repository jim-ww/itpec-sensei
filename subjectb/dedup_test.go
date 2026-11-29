package subjectb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jim-ww/itpec-sensei/examdata"
)

func TestFingerprintIgnoresNames(t *testing.T) {
	a := Fingerprint("○integer: f(integer: n)\n  return n + 1 // add")
	b := Fingerprint("○integer: g(integer: k)\n  return k + 1")
	c := Fingerprint("○integer: g(integer: k)\n  return k × 2")
	assert.Equal(t, 1.0, Jaccard(a, b))
	assert.Less(t, Jaccard(a, c), 1.0)
	assert.Equal(t, 0.0, Jaccard(map[string]bool{}, map[string]bool{}))
}

func TestDedupFindsRealCopies(t *testing.T) {
	d := loadTestBatch(t) // transcriptions of real questions
	c, err := NewCorpus(nil)
	require.NoError(t, err)
	errs, _ := c.Dedup(d)
	assert.Contains(t, errs[1][0], "similar to real 2024a_q08_stack")
	assert.Contains(t, errs[3][0], "similar to real 2025a_q07_binary_search")
}

func TestDedupAgainstImported(t *testing.T) {
	prev := loadTestBatch(t)
	prev.ExamID = "GEN-0001_FE-B"
	d := loadTestBatch(t)
	d.ExamID = "GEN-0002_FE-B"
	d.Questions = d.Questions[:2]
	d.Questions[1].Tags = []string{"stack", "arith-none"}

	c, err := NewCorpus([]*examdata.ExamData{prev})
	require.NoError(t, err)
	errs, warns := c.Dedup(d)
	assert.Contains(t, errs[1], "algorithm stack was in the same slot of GEN-0001_FE-B")
	assert.Contains(t, errs[2], "algorithm stack is already used by q1 of this batch")
	assert.Contains(t, errs[1], "program is 100% similar to GEN-0001_FE-B#1")
	assert.Contains(t, warns[1], "stem is 100% similar to GEN-0001_FE-B#1")

	// rechecking an imported batch ignores its own copy
	errs, _ = c.Dedup(prev)
	for _, e := range errs[1] {
		assert.NotContains(t, e, "GEN-0001_FE-B#")
	}
}
