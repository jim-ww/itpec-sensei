package pseudo

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Parse parses a pseudocode source file.
func Parse(src string) (prog *Program, err error) {
	toks, comments, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, comments: comments}
	defer p.recover(&err)
	prog = &Program{
		Funcs:   map[string]*FuncDecl{},
		Classes: map[string]*ClassDecl{},
		Lines:   strings.Split(src, "\n"),
	}
	for {
		p.skipNewlines()
		switch {
		case p.at(tokEOF):
			p.linkClasses(prog)
			return prog, nil
		case p.atMarker():
			fn := p.parseFunc(nil)
			if _, dup := prog.Funcs[fn.Name]; dup {
				p.failAt(fn.Line, "function %s is defined twice", fn.Name)
			}
			prog.Funcs[fn.Name] = fn
		case p.isWord("class"):
			c := p.parseClass()
			if _, dup := prog.Classes[c.Name]; dup {
				p.failAt(c.Line, "class %s is defined twice", c.Name)
			}
			prog.Classes[c.Name] = c
		default:
			prog.Top = append(prog.Top, p.parseStmt())
		}
	}
}

// ParseExpr parses a single expression, such as the call "f(5, {3, 1, 2})".
func ParseExpr(src string) (e Expr, err error) {
	toks, _, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	defer p.recover(&err)
	e = p.parseExpr()
	p.skipNewlines()
	if !p.at(tokEOF) {
		p.fail("unexpected %s after expression", p.tok())
	}
	return e, nil
}

type parser struct {
	toks     []token
	pos      int
	comments map[int]string // // comments by line
	loops    []string       // labels of the enclosing loops, innermost last
}

// reserved words can't be used as variable names in expressions.
var reserved = map[string]bool{
	"if": true, "elseif": true, "else": true, "endif": true, "while": true, "endwhile": true,
	"do": true, "for": true, "endfor": true, "return": true, "and": true, "or": true, "not": true,
	"mod": true, "true": true, "false": true, "undefined": true, "class": true, "endclass": true,
	"global": true, "output": true, "this": true, "is": true,
}

// closers end nested blocks.
var closers = []string{"elseif", "else", "endif", "endwhile", "endfor", "endclass"}

var builtinTypes = map[string]bool{
	"integer": true, "real": true, "character": true, "string": true, "boolean": true, "bit8": true,
}

func (p *parser) recover(err *error) {
	if r := recover(); r != nil {
		e, ok := r.(*Error)
		if !ok {
			panic(r)
		}
		*err = e
	}
}

func (p *parser) failAt(line int, format string, args ...any) {
	panic(&Error{Line: line, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) fail(format string, args ...any) {
	p.failAt(p.tok().line, format, args...)
}

func (p *parser) tok() token { return p.peek(0) }

func (p *parser) peek(n int) token {
	if p.pos+n < len(p.toks) {
		return p.toks[p.pos+n]
	}
	return p.toks[len(p.toks)-1]
}

func (p *parser) next() token {
	t := p.tok()
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

func (p *parser) at(k tokKind) bool { return p.tok().kind == k }

func (p *parser) accept(k tokKind) bool {
	if p.at(k) {
		p.next()
		return true
	}
	return false
}

func (p *parser) expect(k tokKind) token {
	if !p.at(k) {
		p.fail("expected %s, found %s", k, p.tok())
	}
	return p.next()
}

func isWord(t token, words ...string) bool {
	if t.kind != tokIdent {
		return false
	}
	for _, w := range words {
		if strings.EqualFold(t.text, w) {
			return true
		}
	}
	return false
}

func (p *parser) isWord(words ...string) bool { return isWord(p.tok(), words...) }

func (p *parser) acceptWord(words ...string) bool {
	if p.isWord(words...) {
		p.next()
		return true
	}
	return false
}

func (p *parser) expectWord(w string) {
	if !p.acceptWord(w) {
		p.fail("expected %q, found %s", w, p.tok())
	}
}

func (p *parser) ident() string {
	t := p.expect(tokIdent)
	if reserved[strings.ToLower(t.text)] {
		p.failAt(t.line, "%q is a reserved word", t.text)
	}
	return t.text
}

func (p *parser) skipNewlines() {
	for p.accept(tokNewline) {
	}
}

func (p *parser) endStmt() {
	if !p.accept(tokNewline) && !p.at(tokEOF) {
		p.fail("unexpected %s at end of statement", p.tok())
	}
}

// atMarker reports whether a function definition starts here: ○, or an
// ASCII "o"/"O" directly followed by a word on the same line.
func (p *parser) atMarker() bool {
	t := p.tok()
	if t.kind == tokMarker {
		return true
	}
	n := p.peek(1)
	return (t.text == "o" || t.text == "O") && t.kind == tokIdent && n.kind == tokIdent && n.line == t.line
}

// typeAhead reports whether a declaration "TYPE:" starts at the current
// token, returning the type and how many tokens it spans (including ':').
// Accepted forms: "integer", "integer array", "integer []", "integer [][]",
// "integer [,]", "ListElement", ...
func (p *parser) typeAhead() (Type, int, bool) {
	t := p.tok()
	if t.kind != tokIdent || reserved[strings.ToLower(t.text)] {
		return Type{}, 0, false
	}
	typ := Type{Name: t.text}
	if builtinTypes[strings.ToLower(t.text)] {
		typ.Name = strings.ToLower(t.text)
	}
	i := 1
	for {
		switch n := p.peek(i); {
		case isWord(n, "array"):
			typ.Dims++
			i++
		case n.kind == tokLBracket:
			j := i + 1
			for p.peek(j).kind == tokComma {
				j++
			}
			if p.peek(j).kind != tokRBracket {
				return Type{}, 0, false
			}
			typ.Dims += j - i
			i = j + 1
		case n.kind == tokColon:
			return typ, i + 1, true
		default:
			return Type{}, 0, false
		}
	}
}

func (p *parser) parseType() Type {
	typ, n, ok := p.typeAhead()
	if !ok {
		p.fail("expected a type such as \"integer:\", found %s", p.tok())
	}
	p.pos += n
	return typ
}

// parseFunc parses "○[TYPE:] name(params)" and its body. The body ends at
// the next definition, at endclass, or at the first line indented no deeper
// than the ○ marker.
func (p *parser) parseFunc(cls *ClassDecl) *FuncDecl {
	marker := p.next()
	fn := &FuncDecl{Line: marker.line, Class: cls}
	if typ, _, ok := p.typeAhead(); ok {
		p.parseType()
		fn.Result = &typ
	}
	// any word may name a method, such as output() in 2025B Q6
	fn.Name = p.expect(tokIdent).text
	p.expect(tokLParen)
	for !p.at(tokRParen) {
		var prm Param
		if typ, _, ok := p.typeAhead(); ok {
			p.parseType()
			prm.Type = typ
		}
		prm.Name = p.ident()
		fn.Params = append(fn.Params, prm)
		if !p.accept(tokComma) {
			break
		}
	}
	p.expect(tokRParen)
	p.endStmt()
	fn.Body = p.parseBlock(func() bool {
		return p.atMarker() || p.isWord("class", "endclass") ||
			(p.isWord("global") && p.peek(1).kind == tokColon) ||
			p.tok().col <= marker.col
	})
	return fn
}

// linkClasses resolves each class's superclass.
func (p *parser) linkClasses(prog *Program) {
	for _, c := range prog.Classes {
		if c.SuperName == "" {
			continue
		}
		c.Super = prog.Classes[c.SuperName]
		if c.Super == nil {
			p.failAt(c.Line, "class %s extends undefined class %s", c.Name, c.SuperName)
		}
	}
	for _, c := range prog.Classes {
		for k, n := c.Super, 0; k != nil; k, n = k.Super, n+1 {
			if k == c || n > len(prog.Classes) {
				p.failAt(c.Line, "class %s extends itself", c.Name)
			}
		}
	}
}

func (p *parser) parseClass() *ClassDecl {
	line := p.next().line
	c := &ClassDecl{Name: p.ident(), Methods: map[string]*FuncDecl{}, Line: line}
	if p.acceptWord("extends") {
		c.SuperName = p.ident()
	}
	p.endStmt()
	for {
		p.skipNewlines()
		switch {
		case p.acceptWord("endclass"):
			p.endStmt()
			return c
		case p.at(tokEOF):
			p.fail("missing endclass for class %s", c.Name)
		case p.atMarker():
			m := p.parseFunc(c)
			if _, dup := c.Methods[m.Name]; dup {
				p.failAt(m.Line, "method %s.%s is defined twice", c.Name, m.Name)
			}
			c.Methods[m.Name] = m
		default:
			if _, _, ok := p.typeAhead(); !ok {
				p.fail("expected a field declaration, method or endclass in class %s, found %s", c.Name, p.tok())
			}
			c.Fields = append(c.Fields, p.parseDecl(false))
		}
	}
}

// parseBlock parses statements until stop reports true at a statement start
// (or the input ends).
func (p *parser) parseBlock(stop func() bool) []Stmt {
	var out []Stmt
	for {
		p.skipNewlines()
		if p.at(tokEOF) || stop() {
			return out
		}
		out = append(out, p.parseStmt())
	}
}

// parseNested parses a nested block that ends at one of the given words.
func (p *parser) parseNested(words ...string) []Stmt {
	body := p.parseBlock(func() bool { return p.isWord(closers...) || p.atMarker() })
	if !p.isWord(words...) {
		p.fail("expected %s, found %s", words[len(words)-1], p.tok())
	}
	return body
}

func (p *parser) parseStmt() Stmt {
	line := p.tok().line
	pos := Pos{line}
	var s Stmt
	switch {
	case p.isWord(closers...):
		p.fail("unexpected %s", p.tok())
	case p.isWord("global") && p.peek(1).kind == tokColon:
		p.next()
		p.next()
		return p.parseDecl(true)
	case p.isDecl():
		return p.parseDecl(false)
	case p.isWord("if"):
		return p.parseIf()
	case p.isWord("while"):
		p.next()
		w := &WhileStmt{Pos: pos, Cond: p.parseExpr(), Label: p.label(line)}
		p.endStmt()
		p.loops = append(p.loops, w.Label)
		w.Body = p.parseNested("endwhile")
		p.loops = p.loops[:len(p.loops)-1]
		p.next()
		s = w
	case p.isWord("do") && (p.peek(1).kind == tokNewline || p.peek(1).kind == tokEOF):
		// the closing "while" is told apart from a nested while loop by
		// being indented no deeper than "do"
		col := p.next().col
		p.endStmt()
		d := &DoWhileStmt{Pos: pos, Label: p.label(line)}
		p.loops = append(p.loops, d.Label)
		d.Body = p.parseBlock(func() bool {
			return p.atMarker() || (p.isWord("while") && p.tok().col <= col)
		})
		p.loops = p.loops[:len(p.loops)-1]
		if !p.isWord("while") {
			p.fail("expected \"while (condition)\" closing the do block, found %s", p.tok())
		}
		d.CondLine = p.next().line
		d.Cond = p.parseExpr()
		s = d
	case p.isWord("for"):
		return p.parseFor()
	case p.isWord("return"):
		p.next()
		r := &ReturnStmt{Pos: pos}
		if !p.at(tokNewline) && !p.at(tokEOF) {
			r.Value = p.parseExpr()
		}
		s = r
	case p.isWord("exit", "break") && !p.callOrAssign():
		// "exit the while block", "exit the for loop", "break",
		// "exit the for block marked α"
		b := &BreakStmt{Pos: pos}
		for !p.at(tokNewline) && !p.at(tokEOF) {
			if p.next().text == "marked" {
				b.Label = p.next().text
				if !slices.Contains(p.loops, b.Label) {
					p.failAt(line, "no enclosing loop is marked %s", b.Label)
				}
			}
		}
		s = b
	case p.isWord("continue") && (p.peek(1).kind == tokNewline || p.peek(1).kind == tokEOF):
		p.next()
		s = &ContinueStmt{pos}
	case p.isWord("output"):
		// "output a, b" and "output a and b" print the items on one line;
		// a boolean and/or needs parentheses here
		p.next()
		o := &OutputStmt{Pos: pos, Args: []Expr{p.parseRel()}}
		for p.accept(tokComma) || p.acceptWord("and") {
			o.Args = append(o.Args, p.parseRel())
		}
		s = o
	case p.isWord("swap") && !p.callOrAssign():
		// "swap a and b", "swap the values of a and b"
		p.next()
		if p.acceptWord("the") {
			p.expectWord("values")
			p.expectWord("of")
		}
		sw := &SwapStmt{Pos: pos, A: p.assignable(p.parsePostfix())}
		p.expectWord("and")
		sw.B = p.assignable(p.parsePostfix())
		s = sw
	case p.isWord("append", "add", "prepend") && !p.callOrAssign():
		// "append x to a", "append x to the end of a", "add x to the end of a",
		// "add the return value of f(…) to the end of a",
		// "append the value of s at the end of a", "prepend x to s"
		a := &AppendStmt{Pos: pos, Front: p.isWord("prepend")}
		p.next()
		if p.isWord("the") && isWord(p.peek(1), "value", "return") {
			p.next()
			p.acceptWord("return")
			p.expectWord("value")
			p.expectWord("of")
		}
		a.Value = p.parseExpr()
		if !p.acceptWord("to") {
			p.expectWord("at")
		}
		if p.acceptWord("the") {
			p.expectWord("end")
			p.expectWord("of")
		}
		a.Target = p.assignable(p.parsePostfix())
		s = a
	default:
		x := p.parseExpr()
		if p.accept(tokAssign) {
			s = &AssignStmt{Pos: pos, Target: p.assignable(x), Value: p.parseExpr()}
		} else {
			if _, ok := x.(*Call); !ok {
				p.failAt(line, "expression %s is not a statement", x)
			}
			s = &ExprStmt{Pos: pos, X: x}
		}
	}
	p.endStmt()
	return s
}

// label returns the label a loop header on line carries: a // comment of
// one word, as in "for (…)  // α".
func (p *parser) label(line int) string {
	c := p.comments[line]
	if c == "" || strings.ContainsFunc(c, unicode.IsSpace) {
		return ""
	}
	return c
}

// callOrAssign reports whether the word at the current position is used as
// a variable or function name rather than as a statement keyword.
func (p *parser) callOrAssign() bool {
	switch p.peek(1).kind {
	case tokAssign, tokLParen, tokLBracket, tokDot:
		return true
	}
	return false
}

// assignable checks that x can be assigned to.
func (p *parser) assignable(x Expr) Expr {
	switch x.(type) {
	case *Ident, *Index, *Field:
		return x
	}
	p.fail("cannot assign to %s", x)
	return nil
}

func (p *parser) isDecl() bool {
	_, _, ok := p.typeAhead()
	return ok
}

func (p *parser) parseDecl(global bool) *DeclStmt {
	d := &DeclStmt{Pos: Pos{p.tok().line}, Global: global, Type: p.parseType()}
	for {
		v := DeclVar{Name: p.ident()}
		if p.accept(tokAssign) {
			v.Init = p.parseExpr()
		}
		d.Vars = append(d.Vars, v)
		if !p.accept(tokComma) {
			break
		}
	}
	p.endStmt()
	return d
}

func (p *parser) parseIf() Stmt {
	s := &IfStmt{Pos: Pos{p.tok().line}}
	for {
		line := p.next().line // "if" or "elseif"
		c := IfClause{Line: line, Cond: p.parseExpr()}
		p.endStmt()
		c.Body = p.parseNested("elseif", "else", "endif")
		s.Clauses = append(s.Clauses, c)
		if !p.isWord("elseif") {
			break
		}
	}
	if p.acceptWord("else") {
		p.endStmt()
		s.Else = p.parseNested("endif")
	}
	p.expectWord("endif")
	p.endStmt()
	return s
}

// parseFor parses the for-loop control forms:
//
//	for (increase i from 1 to n by 1)   for (i increases from 1 to n by 1)
//	for (decrease i from n to 1 by 1)   for (i decreases from n to 1 by 1)
//	for (each x in a)                   for (x in a)
//
// "by STEP" is optional and defaults to 1.
func (p *parser) parseFor() Stmt {
	pos := Pos{p.next().line}
	label := p.label(pos.Line)
	p.expect(tokLParen)
	var s Stmt
	switch {
	case p.isWord("increase", "decrease"):
		down := p.isWord("decrease")
		p.next()
		s = p.parseCounting(pos, p.ident(), down)
	case p.tok().kind == tokIdent && isWord(p.peek(1), "increases", "decreases"):
		name := p.ident()
		down := p.isWord("decreases")
		p.next()
		s = p.parseCounting(pos, name, down)
	case p.acceptWord("each") || isWord(p.peek(1), "in"):
		p.acceptWord("element")
		f := &ForEachStmt{Pos: pos, Var: p.ident()}
		if !p.acceptWord("in") {
			p.expectWord("of")
		}
		f.In = p.parseExpr()
		s = f
	default:
		p.fail("unrecognized for-loop control, expected e.g. \"for (increase i from 1 to n by 1)\"")
	}
	p.expect(tokRParen)
	p.endStmt()
	p.loops = append(p.loops, label)
	body := p.parseNested("endfor")
	p.loops = p.loops[:len(p.loops)-1]
	p.next()
	p.endStmt()
	switch f := s.(type) {
	case *ForStmt:
		f.Body, f.Label = body, label
	case *ForEachStmt:
		f.Body, f.Label = body, label
	}
	return s
}

func (p *parser) parseCounting(pos Pos, name string, down bool) *ForStmt {
	f := &ForStmt{Pos: pos, Var: name, Down: down, Step: &IntLit{1}}
	p.expectWord("from")
	f.From = p.parseExpr()
	p.expectWord("to")
	f.To = p.parseExpr()
	if p.acceptWord("by") {
		f.Step = p.parseExpr()
	}
	return f
}

// Expressions, lowest precedence first (per the IPA notation table):
//
//	or
//	and
//	= ≠ < ≤ > ≥, "is [not] undefined", "is [not] equal to", "exists in"
//	|
//	^
//	&
//	<< >>
//	+ -
//	× ÷ mod
//	not, unary + and -
//	postfix: a[i], a[i, j], x.f, f(...)
func (p *parser) parseExpr() Expr { return p.parseOr() }

func (p *parser) parseOr() Expr {
	x := p.parseAnd()
	for p.acceptWord("or") {
		x = &Binary{Op: "or", L: x, R: p.parseAnd()}
	}
	return x
}

func (p *parser) parseAnd() Expr {
	x := p.parseRel()
	for p.acceptWord("and") {
		x = &Binary{Op: "and", L: x, R: p.parseRel()}
	}
	return x
}

var relOps = map[tokKind]string{tokEq: "=", tokNe: "≠", tokLt: "<", tokLe: "≤", tokGt: ">", tokGe: "≥"}

func (p *parser) parseRel() Expr {
	x := p.parseBitOr()
	if op, ok := relOps[p.tok().kind]; ok {
		p.next()
		return &Binary{Op: op, L: x, R: p.parseBitOr()}
	}
	if p.isWord("exists") && isWord(p.peek(1), "in") {
		p.next()
		p.next()
		return &Binary{Op: "exists in", L: x, R: p.parseBitOr()}
	}
	if p.acceptWord("is") {
		op := "="
		if p.acceptWord("not") {
			op = "≠"
		}
		if p.acceptWord("equal") {
			p.expectWord("to")
		}
		return &Binary{Op: op, L: x, R: p.parseBitOr()}
	}
	return x
}

// Bitwise operators, which exams define in a table when they use them,
// bind tighter than comparisons and looser than + and - (as in Python), so
// "x & 1 = 0" compares x & 1.
var (
	bitOrOps  = map[tokKind]string{tokBitOr: "|"}
	bitXorOps = map[tokKind]string{tokBitXor: "^"}
	bitAndOps = map[tokKind]string{tokBitAnd: "&"}
	shiftOps  = map[tokKind]string{tokShl: "<<", tokShr: ">>"}
)

func (p *parser) parseBitOr() Expr  { return p.parseLeft(bitOrOps, p.parseBitXor) }
func (p *parser) parseBitXor() Expr { return p.parseLeft(bitXorOps, p.parseBitAnd) }
func (p *parser) parseBitAnd() Expr { return p.parseLeft(bitAndOps, p.parseShift) }
func (p *parser) parseShift() Expr  { return p.parseLeft(shiftOps, p.parseAdd) }

// parseLeft parses a left-associative chain of the operators in ops.
func (p *parser) parseLeft(ops map[tokKind]string, operand func() Expr) Expr {
	x := operand()
	for {
		op, ok := ops[p.tok().kind]
		if !ok {
			return x
		}
		p.next()
		x = &Binary{Op: op, L: x, R: operand()}
	}
}

func (p *parser) parseAdd() Expr {
	x := p.parseMul()
	for {
		switch {
		case p.accept(tokPlus):
			x = &Binary{Op: "+", L: x, R: p.parseMul()}
		case p.accept(tokMinus):
			x = &Binary{Op: "-", L: x, R: p.parseMul()}
		default:
			return x
		}
	}
}

func (p *parser) parseMul() Expr {
	x := p.parseUnary()
	for {
		switch {
		case p.accept(tokMul):
			x = &Binary{Op: "×", L: x, R: p.parseUnary()}
		case p.accept(tokDiv):
			x = &Binary{Op: "÷", L: x, R: p.parseUnary()}
		case p.acceptWord("mod"):
			x = &Binary{Op: "mod", L: x, R: p.parseUnary()}
		default:
			return x
		}
	}
}

func (p *parser) parseUnary() Expr {
	switch {
	case p.acceptWord("not"):
		return &Unary{Op: "not", X: p.parseUnary()}
	case p.accept(tokMinus):
		x := p.parseUnary()
		switch lit := x.(type) {
		case *IntLit:
			return &IntLit{-lit.Val}
		case *RealLit:
			return &RealLit{-lit.Val}
		}
		return &Unary{Op: "-", X: x}
	case p.accept(tokPlus):
		return &Unary{Op: "+", X: p.parseUnary()}
	}
	return p.parsePostfix()
}

func (p *parser) parsePostfix() Expr {
	x := p.parsePrimary()
	for {
		switch {
		case p.accept(tokLBracket):
			// a[i, j] is the same as a[i][j]
			for {
				x = &Index{X: x, I: p.parseExpr()}
				if !p.accept(tokComma) {
					break
				}
			}
			p.expect(tokRBracket)
		case p.accept(tokDot):
			x = &Field{X: x, Name: p.expect(tokIdent).text}
		case p.at(tokSup):
			t := p.next()
			y, err := ParseExpr(t.text)
			if err != nil {
				p.failAt(t.line, "unsupported superscript %q", t.text)
			}
			x = &Pow{X: x, Y: y}
		case p.acceptWord("squared"):
			x = &Pow{X: x, Y: &IntLit{2}}
		case p.isWord("raised") && isWord(p.peek(1), "to"):
			for _, w := range []string{"raised", "to", "the", "power", "of"} {
				p.expectWord(w)
			}
			x = &Pow{X: x, Y: p.parseUnary()}
		case p.at(tokLParen):
			switch x.(type) {
			case *Ident, *Field:
			default:
				return x
			}
			p.next()
			c := &Call{Fn: x}
			for !p.at(tokRParen) {
				c.Args = append(c.Args, p.parseExpr())
				if !p.accept(tokComma) {
					break
				}
			}
			p.expect(tokRParen)
			x = c
		default:
			return x
		}
	}
}

func (p *parser) parsePrimary() Expr {
	t := p.tok()
	switch t.kind {
	case tokInt:
		p.next()
		base := 10
		if len(t.text) == 8 && strings.Trim(t.text, "01") == "" {
			base = 2 // 8-bit binary literal such as 00001100
		}
		v, err := strconv.ParseInt(t.text, base, 64)
		if err != nil {
			p.fail("integer literal %s out of range", t.text)
		}
		return &IntLit{v}
	case tokReal:
		p.next()
		v, _ := strconv.ParseFloat(t.text, 64)
		return &RealLit{v}
	case tokString:
		p.next()
		return &StringLit{t.text}
	case tokLParen:
		p.next()
		x := p.parseExpr()
		p.expect(tokRParen)
		return x
	case tokLBrace:
		return p.parseArrayLit()
	case tokIdent:
		return p.parseWordExpr()
	}
	p.fail("unexpected %s in expression", t)
	return nil
}

// parseArrayLit parses "{a, b, ...}", "{}", "{elements comprising N V}",
// "{N zeros}" and "{N undefined}".
func (p *parser) parseArrayLit() Expr {
	p.expect(tokLBrace)
	if p.isWord("elements") && isWord(p.peek(1), "comprising") {
		p.next()
		p.next()
		f := &FillArray{Count: p.parseAdd(), Elem: p.parseExpr()}
		p.expect(tokRBrace)
		return f
	}
	lit := &ArrayLit{}
	for !p.at(tokRBrace) {
		lit.Elems = append(lit.Elems, p.parseExpr())
		if len(lit.Elems) == 1 && p.isWord("zeros", "undefined") {
			// {n zeros}, {7 undefined}
			f := &FillArray{Count: lit.Elems[0], Elem: &IntLit{0}}
			if p.next().text != "zeros" {
				f.Elem = &UndefinedLit{}
			}
			p.expect(tokRBrace)
			return f
		}
		if !p.accept(tokComma) {
			break
		}
	}
	p.expect(tokRBrace)
	return lit
}

// parseWordExpr parses literals spelled as words, the natural-language
// phrases exam programs use, and plain identifiers:
//
//	[the] number of elements in X     [the] number of characters in X
//	[the] length of X                 [the] integer part of X
//	the i-th character of [string] X  the k-th element of [array] X
//	[the] square root of X            [the] absolute value of X
//	π                                 ∞
func (p *parser) parseWordExpr() Expr {
	the := p.acceptWord("the")
	next := p.peek(1)
	switch {
	case p.isWord("true", "false") && !the:
		return &BoolLit{strings.EqualFold(p.next().text, "true")}
	case p.isWord("undefined") && !the:
		p.next()
		return &UndefinedLit{}
	case p.isWord("this") && !the:
		p.next()
		return &ThisExpr{}
	case p.isWord("number") && isWord(next, "of"):
		p.next()
		p.next()
		if !p.acceptWord("elements", "characters", "items") {
			p.fail("expected \"elements\" or \"characters\" after \"number of\", found %s", p.tok())
		}
		if !p.acceptWord("in") {
			p.expectWord("of")
		}
		return &Length{X: p.parsePostfix()}
	case p.isWord("length") && isWord(next, "of"):
		p.next()
		p.next()
		return &Length{X: p.parsePostfix()}
	case p.isWord("integer") && isWord(next, "part"):
		p.next()
		p.next()
		p.expectWord("of")
		return &IntPart{X: p.parseUnary()}
	case p.isWord("square") && isWord(next, "root"), p.isWord("absolute") && isWord(next, "value"):
		fn := "sqrt"
		if p.isWord("absolute") {
			fn = "abs"
		}
		p.next()
		p.next()
		p.expectWord("of")
		return &Call{Fn: &Ident{fn}, Args: []Expr{p.parseUnary()}}
	case p.isWord("π") && !the:
		p.next()
		return &RealLit{math.Pi}
	case p.isWord("∞") && !the:
		p.next()
		return &RealLit{math.Inf(1)}
	case the:
		// ordinal: the i-th character of string s
		var n Expr
		switch p.tok().kind {
		case tokInt:
			n = p.parsePrimary()
		case tokLParen:
			n = p.parsePrimary()
		default:
			n = &Ident{p.ident()}
		}
		p.accept(tokMinus) // "i-th", also "1st"
		if !p.acceptWord("th", "st", "nd", "rd") {
			p.fail("expected an ordinal like \"i-th\", found %s", p.tok())
		}
		if !p.acceptWord("character", "element") {
			p.fail("expected \"character\" or \"element\", found %s", p.tok())
		}
		if !p.acceptWord("of") {
			p.expectWord("in")
		}
		p.acceptWord("string", "array")
		return &Index{X: p.parsePostfix(), I: n, Ordinal: true}
	}
	return &Ident{p.ident()}
}
