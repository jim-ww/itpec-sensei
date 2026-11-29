package pseudo

import (
	_ "embed"
	"strings"
)

//go:embed doc.go
var docSource string

// Notation returns the Notation and Semantics sections of the package
// documentation as plain text: the pseudocode subset the interpreter
// accepts, for prompts that must only use supported notation.
func Notation() string {
	var lines []string
	in := false
	for _, l := range strings.Split(docSource, "\n") {
		if !strings.HasPrefix(l, "//") {
			continue
		}
		l = strings.TrimPrefix(strings.TrimPrefix(l, "//"), " ")
		switch {
		case l == "# Notation":
			in = true
		case l == "# Not supported":
			in = false
		}
		if in {
			lines = append(lines, l)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
