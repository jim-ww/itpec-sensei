package examdata

import (
	"fmt"
	"strings"
)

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
	// Review is the latest blind review's verdict, kept for repairs.
	Review *Review `json:"review,omitempty"`
}

// Review is a blind reviewer's verdict on a question: the option it
// chose, any second defensible option, missing clue or wording note, and
// whether that confirms the question.
type Review struct {
	Answer     string `json:"answer"`
	Defensible string `json:"defensible,omitempty"`
	Missing    string `json:"missing,omitempty"`
	Wording    string `json:"wording,omitempty"`
	Agrees     bool   `json:"agrees"`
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
	Sequence   *Sequence   `json:"sequence,omitempty"`
	Topology   *Topology   `json:"topology,omitempty"`
	Diagram    *Diagram    `json:"diagram,omitempty"`
}

// Arrow is a labelled connection between two named parts of a figure.
type Arrow struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
}

// Sequence is a sequence diagram as numbered messages.
type Sequence struct {
	Caption  string  `json:"caption,omitempty"`
	Messages []Arrow `json:"messages"`
}

// Topology is a network drawing as zones with their nodes and the links
// between nodes (undirected).
type Topology struct {
	Caption string  `json:"caption,omitempty"`
	Zones   []Zone  `json:"zones"`
	Links   []Arrow `json:"links,omitempty"`
}

// Zone is one network zone of a Topology.
type Zone struct {
	Name  string   `json:"name"`
	Nodes []string `json:"nodes"`
}

// Diagram is an architecture drawing: components as an indented tree
// (two spaces per level, a component inside the one above it), arrows
// between components, and notes such as markers.
type Diagram struct {
	Caption    string   `json:"caption,omitempty"`
	Components []string `json:"components"`
	Arrows     []Arrow  `json:"arrows,omitempty"`
	Notes      []string `json:"notes,omitempty"`
}

func (a Arrow) text(sep string) string {
	s := a.From + " " + sep + " " + a.To
	if a.Label != "" {
		s += ": " + a.Label
	}
	return s
}

// Lines returns the sequence in text form, one numbered message per line.
func (s *Sequence) Lines() []string {
	var out []string
	for i, m := range s.Messages {
		out = append(out, fmt.Sprintf("%d. %s", i+1, m.text("→")))
	}
	return out
}

// Lines returns the topology in text form: one line per zone, then the
// links.
func (t *Topology) Lines() []string {
	var out []string
	for _, z := range t.Zones {
		out = append(out, z.Name+": "+strings.Join(z.Nodes, ", "))
	}
	if len(t.Links) > 0 {
		out = append(out, "Links:")
		for _, l := range t.Links {
			out = append(out, "  "+l.text("—"))
		}
	}
	return out
}

// Lines returns the diagram in text form: the component tree, the arrows
// and the notes.
func (d *Diagram) Lines() []string {
	out := append([]string{"Components:"}, indent(d.Components)...)
	if len(d.Arrows) > 0 {
		out = append(out, "Connections:")
		for _, a := range d.Arrows {
			out = append(out, "  "+a.text("→"))
		}
	}
	return append(out, d.Notes...)
}

func indent(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = "  " + l
	}
	return out
}

// FigureText returns the caption and text form of a sequence, topology or
// diagram block, or "" for other blocks.
func (b Block) FigureText() (caption string, lines []string) {
	switch {
	case b.Sequence != nil:
		return b.Sequence.Caption, b.Sequence.Lines()
	case b.Topology != nil:
		return b.Topology.Caption, b.Topology.Lines()
	case b.Diagram != nil:
		return b.Diagram.Caption, b.Diagram.Lines()
	}
	return "", nil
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
	// Rationale says why the option is right or wrong (security
	// questions); shown after answering, never to a reviewer.
	Rationale string `json:"rationale,omitempty"`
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
