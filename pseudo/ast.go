package pseudo

import (
	"fmt"
	"strings"
)

// Program is a parsed pseudocode source file.
type Program struct {
	Funcs   map[string]*FuncDecl
	Classes map[string]*ClassDecl
	Top     []Stmt   // top-level statements (globals and script code), in order
	Lines   []string // source lines, for traces and error messages
}

// Type is a declared type such as "integer", "integer array" or "ListElement".
type Type struct {
	Name string // element type name
	Dims int    // array dimensions, 0 for scalars
}

func (t Type) String() string {
	if t.Dims == 0 {
		return t.Name
	}
	return t.Name + strings.Repeat(" array", t.Dims)
}

// Param is a function parameter.
type Param struct {
	Type Type
	Name string
}

// FuncDecl is a function, procedure, method or constructor.
type FuncDecl struct {
	Name   string
	Result *Type // nil for procedures
	Params []Param
	Body   []Stmt
	Line   int
	Class  *ClassDecl // owning class for methods
}

// ClassDecl declares a class: fields (declarations, initialized per
// instance) and methods. A method named like the class is its constructor.
// A subclass (class Cuboid extends Rectangle) inherits the fields and
// methods of Super and may override methods.
type ClassDecl struct {
	Name      string
	SuperName string
	Super     *ClassDecl
	Fields    []*DeclStmt
	Methods   map[string]*FuncDecl
	Line      int
}

// AllFields returns the field declarations of c and its superclasses,
// superclass fields first.
func (c *ClassDecl) AllFields() []*DeclStmt {
	if c.Super == nil {
		return c.Fields
	}
	return append(c.Super.AllFields(), c.Fields...)
}

// Method finds a method of c or, if c doesn't define it, of its nearest
// superclass that does. Constructors are not inherited.
func (c *ClassDecl) Method(name string) *FuncDecl {
	for k := c; k != nil; k = k.Super {
		if m, ok := k.Methods[name]; ok && !isConstructor(m) {
			return m
		}
	}
	return nil
}

// Stmt is a statement.
type Stmt interface{ line() int }

// Pos is the source line of a statement.
type Pos struct{ Line int }

func (p Pos) line() int { return p.Line }

type (
	// DeclVar is one variable of a declaration, with optional initializer.
	DeclVar struct {
		Name string
		Init Expr
	}
	DeclStmt struct {
		Pos
		Global bool
		Type   Type
		Vars   []DeclVar
	}
	AssignStmt struct {
		Pos
		Target Expr // *Ident, *Index or *Field
		Value  Expr
	}
	ExprStmt struct {
		Pos
		X Expr
	}
	IfClause struct {
		Line int
		Cond Expr
		Body []Stmt
	}
	IfStmt struct {
		Pos
		Clauses []IfClause // if, then elseifs
		Else    []Stmt
	}
	// Loops carry the label of a "// α" comment on their first line, for
	// "exit the for block marked α".
	WhileStmt struct {
		Pos
		Cond  Expr
		Body  []Stmt
		Label string
	}
	DoWhileStmt struct {
		Pos
		Body     []Stmt
		Cond     Expr
		CondLine int
		Label    string
	}
	// ForStmt is a counting loop: Var runs from From to To by Step,
	// upward unless Down is set.
	ForStmt struct {
		Pos
		Var            string
		From, To, Step Expr
		Down           bool
		Body           []Stmt
		Label          string
	}
	// ForEachStmt iterates over the elements of an array or string.
	ForEachStmt struct {
		Pos
		Var   string
		In    Expr
		Body  []Stmt
		Label string
	}
	ReturnStmt struct {
		Pos
		Value Expr // nil for a bare return
	}
	// BreakStmt leaves the innermost loop, or the loop marked Label.
	BreakStmt struct {
		Pos
		Label string
	}
	ContinueStmt struct{ Pos }
	OutputStmt   struct {
		Pos
		Args []Expr
	}
	// SwapStmt is "swap a and b" / "swap the values of a and b".
	SwapStmt struct {
		Pos
		A, B Expr
	}
	// AppendStmt adds Value to the end (or with Front, the start) of the
	// array or string Target.
	AppendStmt struct {
		Pos
		Value  Expr
		Target Expr
		Front  bool
	}
)

// Expr is an expression.
type Expr interface{ String() string }

type (
	IntLit       struct{ Val int64 }
	RealLit      struct{ Val float64 }
	StringLit    struct{ Val string }
	BoolLit      struct{ Val bool }
	UndefinedLit struct{}
	Ident        struct{ Name string }
	ThisExpr     struct{}
	ArrayLit     struct{ Elems []Expr }
	// FillArray is "{elements comprising N V}": N copies of V.
	FillArray struct{ Count, Elem Expr }
	Unary     struct {
		Op string // "-", "+", "not"
		X  Expr
	}
	Binary struct {
		Op   string // canonical spelling: + - × ÷ mod = ≠ < ≤ > ≥ and or
		L, R Expr
	}
	// Index is X[I], or with Ordinal "the I-th element of X", which counts
	// from 1 whatever the array base.
	Index struct {
		X, I    Expr
		Ordinal bool
	}
	Field struct {
		X    Expr
		Name string
	}
	Call struct {
		Fn   Expr // *Ident for functions/constructors, *Field for methods
		Args []Expr
	}
	// Length is "the number of elements in X" / "number of characters in X".
	Length struct{ X Expr }
	// IntPart is "integer part of X".
	IntPart struct{ X Expr }
	// Pow is X raised to the power of Y: "x²", "x raised to the power of y",
	// "x squared".
	Pow struct{ X, Y Expr }
)

func (e *IntLit) String() string     { return fmt.Sprint(e.Val) }
func (e *RealLit) String() string    { return formatReal(e.Val) }
func (e *StringLit) String() string  { return fmt.Sprintf("%q", e.Val) }
func (e *BoolLit) String() string    { return fmt.Sprint(e.Val) }
func (*UndefinedLit) String() string { return "undefined" }
func (e *Ident) String() string      { return e.Name }
func (*ThisExpr) String() string     { return "this" }
func (e *ArrayLit) String() string   { return "{" + joinExprs(e.Elems) + "}" }
func (e *FillArray) String() string {
	return fmt.Sprintf("{elements comprising %s %s}", e.Count, e.Elem)
}
func (e *Unary) String() string {
	if e.Op == "not" {
		return "not " + e.X.String()
	}
	return e.Op + e.X.String()
}
func (e *Binary) String() string  { return "(" + e.L.String() + " " + e.Op + " " + e.R.String() + ")" }
func (e *Index) String() string   { return e.X.String() + "[" + e.I.String() + "]" }
func (e *Field) String() string   { return e.X.String() + "." + e.Name }
func (e *Call) String() string    { return e.Fn.String() + "(" + joinExprs(e.Args) + ")" }
func (e *Length) String() string  { return "the number of elements in " + e.X.String() }
func (e *IntPart) String() string { return "integer part of " + e.X.String() }
func (e *Pow) String() string     { return e.X.String() + " raised to the power of " + e.Y.String() }

func joinExprs(es []Expr) string {
	parts := make([]string, len(es))
	for i, e := range es {
		parts[i] = e.String()
	}
	return strings.Join(parts, ", ")
}
