package cmd

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestClockLeft(t *testing.T) {
	for d, want := range map[time.Duration]string{
		-time.Second:                          "time's up",
		0:                                     "time's up",
		59*time.Second + 600*time.Millisecond: "1:00 left",
		9*time.Minute + 59*time.Second:        "9:59 left",
		150 * time.Minute:                     "2:30:00 left",
	} {
		assert.Equal(t, want, clockLeft(d), d)
	}
}
