package subjectb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerdicts(t *testing.T) {
	v, err := ParseVerdicts("intro\n\n**Q17: d**\nwrong: a) x; b) y\ndefensible: none\nmissing: none\nwording: none\n\nQ18: b\nwrong: …\ndefensible: c: also stops it\nmissing: none\nwording: \"staff\" twice\n")
	require.NoError(t, err)
	require.Len(t, v, 2)
	assert.Equal(t, "d", v[17].Answer)
	assert.Equal(t, "c: also stops it", v[18].Defensible)
	assert.Equal(t, `"staff" twice`, v[18].Wording)

	q := securityQuestion()
	assert.True(t, ApplyVerdict(&q, v[17]))
	assert.Equal(t, "reviewed", q.Text.Status)
	q.SimpleAnswer = "b"
	assert.False(t, ApplyVerdict(&q, v[18]))
	assert.Equal(t, "disputed", q.Text.Status)
	assert.Equal(t, v[18], q.Text.Review)

	code := securityQuestion()
	code.Text.Kind, code.Text.Status = "code", "verified"
	assert.True(t, ApplyVerdict(&code, v[17]))
	assert.Equal(t, "verified", code.Text.Status)

	assert.True(t, none("none (relies on the usual for-loop rule)"))
	assert.False(t, none("nonetheless b works"))

	_, err = ParseVerdicts("nothing here")
	assert.Error(t, err)
}

func TestStatusMarker(t *testing.T) {
	q := securityQuestion()
	assert.Equal(t, "unverified: not reviewed yet", StatusMarker(q.Text))
	q.Text.Status = "reviewed"
	assert.Equal(t, "reviewed, not machine-verified", StatusMarker(q.Text))
	q.Text.Kind, q.Text.Status = "code", "verified"
	assert.Equal(t, "", StatusMarker(q.Text))
	q.Text.Status = "disputed"
	assert.Equal(t, "disputed", StatusMarker(q.Text))
}
