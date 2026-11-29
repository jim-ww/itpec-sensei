package pseudo

import "fmt"

// Error is a syntax or runtime error tied to a source line.
type Error struct {
	Line int    // 1-based source line, 0 if unknown
	Func string // function the error happened in, empty at top level
	Msg  string
}

func (e *Error) Error() string {
	switch {
	case e.Line == 0:
		return e.Msg
	case e.Func != "":
		return fmt.Sprintf("line %d (in %s): %s", e.Line, e.Func, e.Msg)
	}
	return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
}
