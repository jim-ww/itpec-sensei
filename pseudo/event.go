package pseudo

// EventKind distinguishes trace events.
type EventKind int

const (
	EventLine   EventKind = iota // a line was executed
	EventCall                    // a function was entered
	EventReturn                  // a function returned
)

// Event describes one step of execution, for tracing. Values are live
// references: format them when the event is received.
type Event struct {
	Kind    EventKind
	Line    int    // 1-based source line
	Source  string // the source line, with its indentation (tabs expanded)
	Depth   int    // call depth, 0 at top level
	Func    string // current function ("Class.method" for methods), empty at top level
	Changes []Change
	Cond    *bool   // result of the condition checked on this line (if, elseif, while, for)
	Check   string  // for loops: the bound comparison behind Cond, e.g. "6 ≤ 5"
	Output  string  // text printed by an output statement on this line
	Return  bool    // the line is a return statement; Value holds the returned value
	Value   Value   // returned value (Return lines and EventReturn)
	Args    []Value // EventCall: the arguments
}

// Change is a variable, array element or field written by a statement.
type Change struct {
	Name     string // "x", "a[3]", "node.next"
	Old, New Value
	Created  bool // newly declared or appended: Old is meaningless
}

// Tracer receives execution events.
type Tracer interface {
	Trace(Event)
}

// TracerFunc adapts a function to Tracer.
type TracerFunc func(Event)

func (f TracerFunc) Trace(ev Event) { f(ev) }
