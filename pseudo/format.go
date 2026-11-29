package pseudo

import (
	"strconv"
	"strings"
)

// formatReal prints a real so it stays recognizable as one: 2 → "2.0".
func formatReal(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.ContainsAny(s, ".eEnN") {
		s += ".0"
	}
	return s
}
