package pseudo

import (
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

// Options configures an Interp.
type Options struct {
	Output   io.Writer // receives one line per output statement; nil discards
	Tracer   Tracer    // receives an Event per executed line; nil disables tracing
	MaxSteps int       // executed-statement limit guarding against endless loops; 0 means 10,000,000
	MaxDepth int       // call depth limit; 0 means 2,000

	// ZeroBased makes array and string indexes start at 0, for questions
	// stating "the array index starts at 0".
	ZeroBased bool

	// Seed seeds random_int, so runs are reproducible.
	Seed uint64

	// RealDivision makes ÷ on two integers real division, for questions
	// stating "division is performed in data type real".
	RealDivision bool
}

// Interp runs a Program. Globals persist across Run, Call and Eval, so a
// program can be run once and its functions called repeatedly.
type Interp struct {
	prog    *Program
	opts    Options
	globals map[string]*variable
	frames  []*frame
	ran     bool
	steps   int
	objects int
	exitTo  string // label of the loop a running "exit … marked" leaves
	rng     *rand.Rand
}

type variable struct {
	val Value
	typ *Type // declared type, nil if implicitly created
}

// frame is one function activation; frames[0] is the top level.
type frame struct {
	fn      *FuncDecl
	this    *Object
	locals  map[string]*variable
	line    int
	changes []Change
	output  string
	ret     Value
}

type ctrl int

const (
	ctrlNone ctrl = iota
	ctrlBreak
	ctrlContinue
	ctrlReturn
)

// New creates an interpreter for prog.
func New(prog *Program, opts Options) *Interp {
	if opts.Output == nil {
		opts.Output = io.Discard
	}
	if opts.MaxSteps == 0 {
		opts.MaxSteps = 10_000_000
	}
	if opts.MaxDepth == 0 {
		opts.MaxDepth = 2_000
	}
	in := &Interp{prog: prog, opts: opts, globals: map[string]*variable{},
		rng: rand.New(rand.NewPCG(opts.Seed, 0))}
	in.frames = []*frame{{locals: in.globals}}
	return in
}

// Run executes the program's top-level statements (global declarations and
// script code) once; later calls do nothing.
func (in *Interp) Run() (err error) {
	if in.ran {
		return nil
	}
	in.ran = true
	defer in.recover(&err)
	if in.execBlock(in.prog.Top) == ctrlBreak {
		in.failf("exit/break outside of a loop")
	}
	return nil
}

// Call runs the program's top level if it hasn't run yet, then calls the
// named function with Go or pseudocode arguments (see FromGo).
func (in *Interp) Call(name string, args ...any) (v Value, err error) {
	if err := in.Run(); err != nil {
		return nil, err
	}
	fn, ok := in.prog.Funcs[name]
	if !ok {
		return nil, fmt.Errorf("no function named %s", name)
	}
	vals := make([]Value, len(args))
	for i, a := range args {
		if vals[i], err = FromGo(a); err != nil {
			return nil, err
		}
	}
	defer in.recover(&err)
	return in.call(fn, nil, vals), nil
}

// Eval runs the program's top level if it hasn't run yet, then evaluates
// an expression such as "sort({3, 1, 2})" in the global scope.
func (in *Interp) Eval(src string) (v Value, err error) {
	e, err := ParseExpr(src)
	if err != nil {
		return nil, err
	}
	if err := in.Run(); err != nil {
		return nil, err
	}
	defer in.recover(&err)
	return in.eval(e), nil
}

// Global returns the current value of a global variable.
func (in *Interp) Global(name string) (Value, bool) {
	v, ok := in.globals[name]
	if !ok {
		return nil, false
	}
	return v.val, true
}

func (in *Interp) recover(err *error) {
	r := recover()
	if r == nil {
		return
	}
	e, ok := r.(*Error)
	if !ok {
		panic(r)
	}
	*err = e
	in.frames = in.frames[:1]
}

// base is the index of the first array element.
func (in *Interp) base() int64 {
	if in.opts.ZeroBased {
		return 0
	}
	return 1
}

func (in *Interp) top() *frame { return in.frames[len(in.frames)-1] }

// failf aborts execution with a runtime error at the current line.
func (in *Interp) failf(format string, args ...any) {
	f := in.top()
	e := &Error{Line: f.line, Msg: fmt.Sprintf(format, args...)}
	if f.fn != nil {
		e.Func = f.fn.Name
		if f.fn.Class != nil {
			e.Func = f.fn.Class.Name + "." + f.fn.Name
		}
	}
	panic(e)
}

// Statements

func (in *Interp) execBlock(stmts []Stmt) ctrl {
	for _, s := range stmts {
		if c := in.exec(s); c != ctrlNone {
			return c
		}
	}
	return ctrlNone
}

func (in *Interp) step(line int) {
	in.top().line = line
	in.steps++
	if in.steps > in.opts.MaxSteps {
		in.failf("step limit of %d exceeded (endless loop?)", in.opts.MaxSteps)
	}
}

func (in *Interp) exec(s Stmt) ctrl {
	in.step(s.line())
	switch s := s.(type) {
	case *DeclStmt:
		in.execDecl(s, in.top().locals)
	case *AssignStmt:
		in.assign(s.Target, in.eval(s.Value))
	case *ExprStmt:
		in.eval(s.X)
	case *OutputStmt:
		var sb strings.Builder
		prevString := true
		for _, a := range s.Args {
			v := in.eval(a)
			_, isString := v.(string)
			if sb.Len() > 0 && !isString && !prevString {
				sb.WriteByte(' ')
			}
			sb.WriteString(outputText(v))
			prevString = isString
		}
		in.top().output = sb.String()
		fmt.Fprintln(in.opts.Output, sb.String())
	case *SwapStmt:
		a, b := in.eval(s.A), in.eval(s.B)
		in.assign(s.A, b)
		in.assign(s.B, a)
	case *AppendStmt:
		in.execAppend(s)
	case *ReturnStmt:
		f := in.top()
		f.ret = nil
		if s.Value != nil {
			f.ret = in.eval(s.Value)
		}
		in.emit(Event{Kind: EventLine, Line: s.Line, Value: f.ret, Return: true})
		return ctrlReturn
	case *BreakStmt:
		in.emitLine(s.Line, nil)
		in.exitTo = s.Label
		return ctrlBreak
	case *ContinueStmt:
		in.emitLine(s.Line, nil)
		return ctrlContinue
	case *IfStmt:
		return in.execIf(s)
	case *WhileStmt:
		for {
			c := in.cond(s.Cond)
			in.emitLine(s.Line, &c)
			if !c {
				return ctrlNone
			}
			if r, stop := in.endLoop(in.execBlock(s.Body), s.Label); stop {
				return r
			}
			in.step(s.Line)
		}
	case *DoWhileStmt:
		for {
			if r, stop := in.endLoop(in.execBlock(s.Body), s.Label); stop {
				return r
			}
			in.step(s.CondLine)
			c := in.cond(s.Cond)
			in.emitLine(s.CondLine, &c)
			if !c {
				return ctrlNone
			}
		}
	case *ForStmt:
		return in.execFor(s)
	case *ForEachStmt:
		return in.execForEach(s)
	default:
		in.failf("unsupported statement %T", s)
	}
	in.emitLine(s.line(), nil)
	return ctrlNone
}

// endLoop handles how a loop body ended: it reports whether the loop
// labelled label stops, and what the loop statement returns. A break
// marked with another label leaves this loop and continues outward.
func (in *Interp) endLoop(r ctrl, label string) (ctrl, bool) {
	switch r {
	case ctrlBreak:
		if in.exitTo != "" && in.exitTo != label {
			return ctrlBreak, true
		}
		in.exitTo = ""
		return ctrlNone, true
	case ctrlReturn:
		return r, true
	}
	return ctrlNone, false
}

// execAppend adds an element to an array in place, or a character or
// string to a string variable.
func (in *Interp) execAppend(s *AppendStmt) {
	v := in.eval(s.Value)
	target, name := in.evalNamed(s.Target)
	switch t := target.(type) {
	case string:
		add, ok := v.(string)
		if !ok {
			in.failf("cannot append %s to string %s: it is %s, not a string", s.Value, name, typeName(v))
		}
		if s.Front {
			in.assign(s.Target, add+t)
		} else {
			in.assign(s.Target, t+add)
		}
	case *Array:
		i := len(t.Elems)
		if s.Front {
			t.Elems = slices.Insert(t.Elems, 0, v)
			i = 0
		} else {
			t.Elems = append(t.Elems, v)
		}
		in.record(Change{Name: fmt.Sprintf("%s[%d]", name, int64(i)+in.base()), New: v, Created: true})
	default:
		in.failf("cannot append to %s: it is %s, not an array or string", name, typeName(target))
	}
}

func (in *Interp) execDecl(d *DeclStmt, scope map[string]*variable) {
	if d.Global {
		scope = in.globals
	}
	for _, v := range d.Vars {
		typ := d.Type
		var val Value
		if v.Init != nil {
			val = in.coerce(in.eval(v.Init), &typ, v.Name)
		}
		scope[v.Name] = &variable{val: val, typ: &typ}
		if v.Init != nil {
			in.record(Change{Name: v.Name, New: val, Created: true})
		}
	}
}

func (in *Interp) execIf(s *IfStmt) ctrl {
	for i, c := range s.Clauses {
		if i > 0 {
			in.step(c.Line)
		}
		ok := in.cond(c.Cond)
		in.emitLine(c.Line, &ok)
		if ok {
			return in.execBlock(c.Body)
		}
	}
	return in.execBlock(s.Else)
}

// execFor runs a counting loop. The bound and step are re-evaluated before
// every check, like the equivalent while loop; after the loop the variable
// holds the first value that failed the check.
func (in *Interp) execFor(s *ForStmt) ctrl {
	v := &Ident{s.Var}
	in.assign(v, in.eval(s.From))
	for {
		cur, to, step := in.eval(v), in.eval(s.To), in.eval(s.Step)
		if isZero(step) {
			in.failf("for loop step is 0")
		}
		op := "≤"
		if s.Down {
			op = "≥"
		}
		c := in.compare(op, cur, to, v, s.To)
		in.emit(Event{Kind: EventLine, Line: s.Line, Cond: &c,
			Check: fmt.Sprintf("%s %s %s", Format(cur), op, Format(to))})
		if !c {
			return ctrlNone
		}
		if r, stop := in.endLoop(in.execBlock(s.Body), s.Label); stop {
			return r
		}
		in.step(s.Line)
		next := "+"
		if s.Down {
			next = "-"
		}
		in.assign(v, in.arith(next, in.eval(v), step, v, s.Step))
	}
}

func (in *Interp) execForEach(s *ForEachStmt) ctrl {
	coll, name := in.evalNamed(s.In)
	var items []Value
	switch c := coll.(type) {
	case *Array:
		items = append(items, c.Elems...)
	case string:
		for _, r := range c {
			items = append(items, string(r))
		}
	default:
		in.failf("cannot iterate over %s: it is %s", name, typeName(coll))
	}
	for i, item := range items {
		if i > 0 {
			in.step(s.Line)
		}
		in.assign(&Ident{s.Var}, item)
		in.emitLine(s.Line, nil)
		if r, stop := in.endLoop(in.execBlock(s.Body), s.Label); stop {
			return r
		}
	}
	return ctrlNone
}

func (in *Interp) cond(e Expr) bool {
	v := in.eval(e)
	b, ok := v.(bool)
	if !ok {
		in.failf("condition %s is %s %s, not a boolean", e, typeName(v), Format(v))
	}
	return b
}

// lookup finds a variable: locals, then the fields of the object whose
// method is running, then globals.
func (in *Interp) lookup(name string) (*variable, bool) {
	f := in.top()
	if v, ok := f.locals[name]; ok {
		return v, true
	}
	if f.this != nil {
		if v, ok := f.this.fields[name]; ok {
			return v, true
		}
	}
	v, ok := in.globals[name]
	return v, ok
}

// coerce converts val to the declared type where that is lossless
// (integer → real, whole real → integer) and rejects a fractional real
// for an integer variable.
func (in *Interp) coerce(val Value, typ *Type, what string) Value {
	if typ == nil || typ.Dims > 0 {
		return val
	}
	switch typ.Name {
	case "real":
		if i, ok := val.(int64); ok {
			return float64(i)
		}
	case "bit8":
		if i, ok := val.(int64); ok {
			return i & 0xFF
		}
	case "integer":
		// ∞ stays real: exams initialize a running maximum with -∞
		if f, ok := val.(float64); ok && !math.IsInf(f, 0) {
			if f != math.Trunc(f) {
				in.failf("cannot store real %s in integer %s (use \"integer part of\")", formatReal(f), what)
			}
			return int64(f)
		}
	}
	return val
}

// assign stores val into an assignable expression.
func (in *Interp) assign(target Expr, val Value) {
	switch t := target.(type) {
	case *Ident:
		if v, ok := in.lookup(t.Name); ok {
			old := v.val
			v.val = in.coerce(val, v.typ, t.Name)
			in.record(Change{Name: t.Name, Old: old, New: v.val})
			return
		}
		in.top().locals[t.Name] = &variable{val: val}
		in.record(Change{Name: t.Name, New: val, Created: true})
	case *Index:
		container, name := in.evalNamed(t.X)
		arr, ok := container.(*Array)
		if !ok {
			in.failf("cannot assign to %s[…]: %s is %s, not an array", name, name, typeName(container))
		}
		i, elem := in.index(t.I, t.Ordinal, len(arr.Elems), name)
		old := arr.Elems[i]
		arr.Elems[i] = val
		in.record(Change{Name: elem, Old: old, New: val})
	case *Field:
		in.setField(t, val)
	default:
		in.failf("cannot assign to %s", target)
	}
}

// index evaluates an array index, or with ordinal a 1-based position ("the
// i-th element"), and checks it against length. It returns the Go slice
// position and the element's name, such as "a[3]".
func (in *Interp) index(e Expr, ordinal bool, length int, name string) (int, string) {
	v := in.eval(e)
	i, ok := v.(int64)
	if !ok {
		in.failf("index %s of %s is %s %s, not an integer", e, name, typeName(v), Format(v))
	}
	first := in.base()
	if ordinal {
		first = 1
	}
	if i < first || i >= first+int64(length) {
		if ordinal {
			in.failf("%s has no %d-th element (length %d)", name, i, length)
		}
		in.failf("index %d out of range for %s (length %d; indexes start at %d)", i, name, length, first)
	}
	pos := int(i - first)
	return pos, fmt.Sprintf("%s[%d]", name, int64(pos)+in.base())
}

// Expressions

// evalNamed evaluates e and describes it for messages, with indexes
// evaluated: "a[3]", "m[2][1]", "p.next".
func (in *Interp) evalNamed(e Expr) (Value, string) {
	switch e := e.(type) {
	case *Ident:
		return in.eval(e), e.Name
	case *Index:
		x, name := in.evalNamed(e.X)
		return in.indexValue(x, e.I, e.Ordinal, name)
	case *Field:
		x, name := in.evalNamed(e.X)
		name += "." + e.Name
		return in.getField(x, e.Name, name), name
	}
	return in.eval(e), e.String()
}

func (in *Interp) indexValue(x Value, ie Expr, ordinal bool, name string) (Value, string) {
	switch c := x.(type) {
	case *Array:
		i, elem := in.index(ie, ordinal, len(c.Elems), name)
		return c.Elems[i], elem
	case string:
		rs := []rune(c)
		i, elem := in.index(ie, ordinal, len(rs), name)
		return string(rs[i]), elem
	}
	in.failf("cannot index %s: it is %s, not an array", name, typeName(x))
	return nil, ""
}

func (in *Interp) eval(e Expr) Value {
	switch e := e.(type) {
	case *IntLit:
		return e.Val
	case *RealLit:
		return e.Val
	case *StringLit:
		return e.Val
	case *BoolLit:
		return e.Val
	case *UndefinedLit:
		return nil
	case *Ident:
		if v, ok := in.lookup(e.Name); ok {
			return v.val
		}
		in.failf("undeclared variable %s", e.Name)
	case *ThisExpr:
		if in.top().this == nil {
			in.failf("this used outside of a method")
		}
		return in.top().this
	case *ArrayLit:
		arr := &Array{Elems: make([]Value, len(e.Elems))}
		for i, x := range e.Elems {
			arr.Elems[i] = in.eval(x)
		}
		return arr
	case *FillArray:
		n, ok := in.eval(e.Count).(int64)
		if !ok || n < 0 {
			in.failf("element count %s must be a non-negative integer", e.Count)
		}
		elem := in.eval(e.Elem)
		arr := &Array{Elems: make([]Value, n)}
		for i := range arr.Elems {
			arr.Elems[i] = deepCopy(elem)
		}
		return arr
	case *Unary:
		return in.unary(e)
	case *Binary:
		return in.binary(e)
	case *Index, *Field:
		v, _ := in.evalNamed(e)
		return v
	case *Call:
		return in.evalCall(e)
	case *Length:
		v, name := in.evalNamed(e.X)
		switch v := v.(type) {
		case *Array:
			return int64(len(v.Elems))
		case string:
			return int64(len([]rune(v)))
		}
		in.failf("cannot take the number of elements of %s: it is %s", name, typeName(v))
	case *Pow:
		return in.power(e)
	case *valueExpr:
		return e.v
	case *IntPart:
		switch v := in.eval(e.X).(type) {
		case int64:
			return v
		case float64:
			return int64(math.Trunc(v))
		default:
			in.failf("integer part of %s: value is %s, not a number", e.X, typeName(v))
		}
	}
	in.failf("unsupported expression %s", e)
	return nil
}

func (in *Interp) unary(e *Unary) Value {
	v := in.eval(e.X)
	switch e.Op {
	case "not":
		b, ok := v.(bool)
		if !ok {
			in.failf("not %s: value is %s, not a boolean", e.X, typeName(v))
		}
		return !b
	case "-":
		switch v := v.(type) {
		case int64:
			return -v
		case float64:
			return -v
		}
	case "+":
		switch v.(type) {
		case int64, float64:
			return v
		}
	}
	in.failf("%s%s: %s is %s, not a number", e.Op, e.X, e.X, typeName(v))
	return nil
}

func (in *Interp) binary(e *Binary) Value {
	switch e.Op {
	case "and", "or":
		// short-circuit: the right side is evaluated only when needed
		l := in.cond(e.L)
		if (e.Op == "and" && !l) || (e.Op == "or" && l) {
			return l
		}
		return in.cond(e.R)
	}
	l, r := in.eval(e.L), in.eval(e.R)
	switch e.Op {
	case "=":
		return equal(l, r)
	case "≠":
		return !equal(l, r)
	case "<", "≤", ">", "≥":
		return in.compare(e.Op, l, r, e.L, e.R)
	case "exists in":
		return in.contains(l, r, e)
	}
	return in.arith(e.Op, l, r, e.L, e.R)
}

// contains reports whether x is an element of the array c, or a substring
// of the string c.
func (in *Interp) contains(x, c Value, e *Binary) bool {
	switch c := c.(type) {
	case *Array:
		return slices.ContainsFunc(c.Elems, func(v Value) bool { return equal(x, v) })
	case string:
		if s, ok := x.(string); ok {
			return strings.Contains(c, s)
		}
	}
	in.failf("cannot compute %s: %s", e, describePair(x, c, e.L, e.R))
	return false
}

// equal compares numbers by value (1 = 1.0), arrays and objects by
// identity, and is false between values of different types; undefined
// equals only undefined.
func equal(a, b Value) bool {
	if fa, fb, ok := numbers(a, b); ok {
		return fa == fb
	}
	return a == b
}

func numbers(a, b Value) (float64, float64, bool) {
	fa, ok1 := toFloat(a)
	fb, ok2 := toFloat(b)
	return fa, fb, ok1 && ok2
}

func toFloat(v Value) (float64, bool) {
	switch v := v.(type) {
	case int64:
		return float64(v), true
	case float64:
		return v, true
	}
	return 0, false
}

func isZero(v Value) bool {
	f, ok := toFloat(v)
	return ok && f == 0
}

func (in *Interp) compare(op string, l, r Value, le, re Expr) bool {
	var c int
	if li, ok := l.(int64); ok {
		if ri, ok := r.(int64); ok {
			c = cmpOrdered(li, ri)
			return cmpResult(op, c)
		}
	}
	if fl, fr, ok := numbers(l, r); ok {
		return cmpResult(op, cmpOrdered(fl, fr))
	}
	ls, ok1 := l.(string)
	rs, ok2 := r.(string)
	if ok1 && ok2 {
		return cmpResult(op, strings.Compare(ls, rs))
	}
	in.failf("cannot compare %s %s %s: %s", le, op, re, describePair(l, r, le, re))
	return false
}

func cmpOrdered[T int64 | float64](a, b T) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func cmpResult(op string, c int) bool {
	switch op {
	case "<":
		return c < 0
	case "≤":
		return c <= 0
	case ">":
		return c > 0
	}
	return c >= 0
}

func describePair(l, r Value, le, re Expr) string {
	if l == nil {
		return le.String() + " is undefined"
	}
	if r == nil {
		return re.String() + " is undefined"
	}
	return fmt.Sprintf("%s is %s, %s is %s", le, typeName(l), re, typeName(r))
}

// arith applies + - × ÷ mod. ÷ on two integers is integer division
// (quotient truncated toward zero) unless Options.RealDivision is set; mod
// takes the sign of the dividend.
func (in *Interp) arith(op string, l, r Value, le, re Expr) Value {
	if li, ok := l.(int64); ok {
		if ri, ok := r.(int64); ok {
			switch op {
			case "+":
				return li + ri
			case "-":
				return li - ri
			case "×":
				return li * ri
			case "÷", "mod":
				if ri == 0 {
					in.failf("division by zero in %s %s %s", le, op, re)
				}
				switch {
				case op == "mod":
					return li % ri
				case in.opts.RealDivision:
					return float64(li) / float64(ri)
				}
				return li / ri
			case "&":
				return li & ri
			case "|":
				return li | ri
			case "^":
				return li ^ ri
			case "<<", ">>":
				if ri < 0 {
					in.failf("negative shift count in %s %s %s", le, op, re)
				}
				if op == "<<" {
					return li << ri
				}
				return int64(uint64(li) >> ri) // logical shift
			}
		}
	}
	if fl, fr, ok := numbers(l, r); ok {
		switch op {
		case "+":
			return fl + fr
		case "-":
			return fl - fr
		case "×":
			return fl * fr
		case "÷":
			if fr == 0 {
				in.failf("division by zero in %s %s %s", le, op, re)
			}
			return fl / fr
		case "mod":
			if fr == 0 {
				in.failf("division by zero in %s %s %s", le, op, re)
			}
			return math.Mod(fl, fr)
		}
	}
	if op == "+" {
		ls, ok1 := l.(string)
		rs, ok2 := r.(string)
		if ok1 && ok2 {
			return ls + rs
		}
	}
	in.failf("cannot compute %s %s %s: %s", le, op, re, describePair(l, r, le, re))
	return nil
}

// Calls

func (in *Interp) evalCall(c *Call) Value {
	args := make([]Value, len(c.Args))
	for i, a := range c.Args {
		args[i] = in.eval(a)
	}
	switch fn := c.Fn.(type) {
	case *Ident:
		if this := in.top().this; this != nil {
			if fn.Name == "super" {
				in.initObject(in.superclass(), this, args)
				return nil
			}
			if m := this.Class.Method(fn.Name); m != nil {
				return in.call(m, this, args)
			}
		}
		if f, ok := in.prog.Funcs[fn.Name]; ok {
			return in.call(f, nil, args)
		}
		if cls, ok := in.prog.Classes[fn.Name]; ok {
			return in.construct(cls, args)
		}
		if v, ok := in.callBuiltin(fn.Name, args); ok {
			return v
		}
		in.failf("undefined function %s", fn.Name)
	case *Field:
		return in.callMethod(fn, args)
	}
	in.failf("cannot call %s", c.Fn)
	return nil
}

// call runs fn with args. Arrays and objects are passed by reference, so
// the callee can modify the caller's array elements and object fields.
func (in *Interp) call(fn *FuncDecl, this *Object, args []Value) Value {
	if len(args) != len(fn.Params) {
		in.failf("%s expects %d arguments, got %d", fn.Name, len(fn.Params), len(args))
	}
	if len(in.frames) > in.opts.MaxDepth {
		in.failf("call depth limit of %d exceeded (endless recursion?)", in.opts.MaxDepth)
	}
	f := &frame{fn: fn, this: this, locals: map[string]*variable{}, line: fn.Line}
	in.frames = append(in.frames, f)
	for i, p := range fn.Params {
		typ := p.Type
		var tp *Type
		if typ.Name != "" {
			tp = &typ
		}
		f.locals[p.Name] = &variable{val: in.coerce(args[i], tp, p.Name), typ: tp}
	}
	in.emit(Event{Kind: EventCall, Line: fn.Line, Args: args})

	switch in.execBlock(fn.Body) {
	case ctrlBreak, ctrlContinue:
		in.failf("exit/break outside of a loop")
	case ctrlNone:
		f.ret = nil
		if fn.Result != nil && !isConstructor(fn) {
			in.failf("function %s ended without returning a value", fn.Name)
		}
	}
	ret := in.coerce(f.ret, fn.Result, "return value of "+fn.Name)
	in.emit(Event{Kind: EventReturn, Line: f.line, Value: ret})
	in.frames = in.frames[:len(in.frames)-1]
	return ret
}

// Tracing hooks

// record notes a change made by the statement being executed.
func (in *Interp) record(c Change) {
	if in.opts.Tracer == nil {
		return
	}
	f := in.top()
	f.changes = append(f.changes, c)
}

func (in *Interp) emitLine(line int, cond *bool) {
	in.emit(Event{Kind: EventLine, Line: line, Cond: cond})
}

// emit sends ev to the tracer, filling in context and the changes and
// output collected since the last event of this frame.
func (in *Interp) emit(ev Event) {
	if in.opts.Tracer == nil {
		return
	}
	f := in.top()
	ev.Depth = len(in.frames) - 1
	if f.fn != nil {
		ev.Func = f.fn.Name
		if f.fn.Class != nil {
			ev.Func = f.fn.Class.Name + "." + f.fn.Name
		}
	}
	if ev.Line > 0 && ev.Line <= len(in.prog.Lines) {
		ev.Source = strings.TrimRight(strings.ReplaceAll(in.prog.Lines[ev.Line-1], "\t", "    "), " \r")
	}
	if ev.Kind == EventLine {
		ev.Changes, f.changes = f.changes, nil
		ev.Output, f.output = f.output, ""
	}
	in.opts.Tracer.Trace(ev)
}
