package examdata

// Generated is the metadata of a generated question batch (see
// docs/generated-subject-b.md). Real exam files leave it nil.
type Generated struct {
	Format       int    `json:"format"`
	CreatedAt    string `json:"createdAt"`
	Generator    string `json:"generator"`
	BriefVersion int    `json:"briefVersion"`
	Phase        string `json:"phase"` // "code" | "security"
}

// Question kinds and types of a text question.
const (
	KindCode     = "code"
	KindSecurity = "security"

	TypeFillProgram = "fill-program" // blanks in the program
	TypeTrace       = "trace"        // blanks in the description, values come from running
	TypeMixed       = "mixed"        // blanks in both
	TypeCompute     = "compute"      // no visible program; a hidden reference computes the values
	TypeSecurity    = "security"
)

// Statuses of a text question.
const (
	StatusVerified   = "verified"
	StatusUnverified = "unverified"
	StatusReviewed   = "reviewed"
	StatusDisputed   = "disputed"
)

// Text is a question stored as structured text instead of an image.
type Text struct {
	Kind         string   `json:"kind"`
	Type         string   `json:"type"`
	Difficulty   int      `json:"difficulty"`
	ArrayBase    *int     `json:"arrayBase,omitempty"` // 1 (default) or 0
	RealDivision bool     `json:"realDivision,omitempty"`
	Instruction  string   `json:"instruction"`
	Blocks       []Block  `json:"blocks"`
	Blanks       []string `json:"blanks"`
	Options      []Option `json:"options"`
	Verify       *Verify  `json:"verify,omitempty"`
	Status       string   `json:"status,omitempty"`
	// Report says, per option, which check rejected it; written by the
	// checker and shown after answering.
	Report []OptionReport `json:"report,omitempty"`
}

// ZeroBased reports whether the question's arrays start at index 0.
func (t *Text) ZeroBased() bool {
	return t.ArrayBase != nil && *t.ArrayBase == 0
}

// Program returns the source of the question's program block, or "" if it
// has none.
func (t *Text) Program() string {
	for _, b := range t.Blocks {
		if b.Program != "" {
			return b.Program
		}
	}
	return ""
}

// Option returns the option with the given label, or nil.
func (t *Text) Option(label string) *Option {
	for i := range t.Options {
		if t.Options[i].Label == label {
			return &t.Options[i]
		}
	}
	return nil
}

// Block is one piece of a text question's content, in display order.
// Exactly one field is set.
type Block struct {
	Para       string      `json:"para,omitempty"`
	List       []string    `json:"list,omitempty"`
	Table      *Table      `json:"table,omitempty"`
	ClassTable *ClassTable `json:"classTable,omitempty"`
	Functions  *Table      `json:"functions,omitempty"` // built-in functions: Function | Return value | Description
	Box        string      `json:"box,omitempty"`       // framed preformatted text
	Formula    string      `json:"formula,omitempty"`
	Program    string      `json:"program,omitempty"`
	Figure     string      `json:"figure,omitempty"` // a figure in text form, shown preformatted
}

// Table is a captioned table; cells may contain blanks (⟦A⟧).
type Table struct {
	Caption string     `json:"caption,omitempty"`
	Header  []string   `json:"header"`
	Rows    [][]string `json:"rows"`
}

// ClassTable describes a class the way exams do: member variables
// (name, type, description), constructors (signature, description) and
// methods (signature, return value, description). Any part may be empty.
type ClassTable struct {
	Class        string     `json:"class"`
	Members      [][]string `json:"members,omitempty"`
	Constructors [][]string `json:"constructors,omitempty"`
	Methods      [][]string `json:"methods,omitempty"`
}

// Option is one row of the answer group: a fill for every blank.
type Option struct {
	Label string            `json:"label"`
	Fill  map[string]string `json:"fill"`
}

// Verify is what the checker needs to verify a code question.
type Verify struct {
	Checks    []Check     `json:"checks,omitempty"`
	Reference string      `json:"reference,omitempty"` // hidden independent solution
	Prelude   string      `json:"prelude,omitempty"`   // hidden code, such as class declarations, put before the program and the reference
	Random    *Random     `json:"random,omitempty"`
	Derive    []Derive    `json:"derive,omitempty"`  // trace/mixed/compute: how description blanks get their values
	Compare   []string    `json:"compare,omitempty"` // globals compared after each check
	LineLimit []LineLimit `json:"lineLimit,omitempty"`
}

// Check is one call evaluated on the reference and on every option. An
// empty Call only runs the program's top level. Expect (pseudo.Format of
// the value) and Output (printed lines), when set, must match the
// reference; Stem marks an example the stem states, whose literals must
// appear in the stem text.
type Check struct {
	Call   string `json:"call,omitempty"`
	Expect string `json:"expect,omitempty"`
	Output string `json:"output,omitempty"`
	Stem   bool   `json:"stem,omitempty"`
}

// Random runs Call Cases times with generated inputs: randint(lo, hi),
// randarray(n, lo, hi) and randstring(n, "alphabet") in Call are replaced
// by literals drawn with Seed.
type Random struct {
	Call  string `json:"call"`
	Cases int    `json:"cases"`
	Seed  uint64 `json:"seed"`
}

// Derive computes the value of a description blank by running Call:
// Take "output" joins the printed lines with Join (default ", "),
// "return" formats the returned value, "count" counts output lines equal
// to Match. Round, if set, rounds a real result to that many decimals.
type Derive struct {
	Blank string `json:"blank"`
	Call  string `json:"call"`
	Take  string `json:"take"`
	Join  string `json:"join,omitempty"`
	Match string `json:"match,omitempty"`
	Round *int   `json:"round,omitempty"`
}

// LineLimit bounds how often lines containing Pattern may run during
// Call, for stems requiring "the minimum number of iterations".
type LineLimit struct {
	Call    string `json:"call"`
	Pattern string `json:"pattern"`
	Max     int    `json:"max"`
}

// OptionReport is the checker's verdict on one option.
type OptionReport struct {
	Label   string `json:"label"`
	Matches bool   `json:"matches"`
	Reason  string `json:"reason,omitempty"` // first failing check, e.g. "sumDigits(4096) returned 4, expected 19"
}
