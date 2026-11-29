package pseudo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseExprPrecedence(t *testing.T) {
	tests := []struct {
		src, want string
	}{
		{"1 + 2 × 3", "(1 + (2 × 3))"},
		{"(1 + 2) * 3", "((1 + 2) × 3)"},
		{"a - b - c", "((a - b) - c)"},
		{"a mod 2 = 0 and b ÷ 2 > 1", "(((a mod 2) = 0) and ((b ÷ 2) > 1))"},
		{"a or b and c", "(a or (b and c))"},
		{"not a = b", "(not a = b)"},
		{"not full()", "not full()"},
		{"-1", "-1"},
		{"-x + 1", "(-x + 1)"},
		{"a ≤ b", "(a ≤ b)"},
		{"a <= b", "(a ≤ b)"},
		{"a <> b", "(a ≠ b)"},
		{"m[i][j]", "m[i][j]"},
		{"m[i, j]", "m[i][j]"},
		{"p.left.val", "p.left.val"},
		{"q.enqueue(k)", "q.enqueue(k)"},
		{"f(1, {2, 3}, {})", "f(1, {2, 3}, {})"},
		{"{{1, 2}, {3}}", "{{1, 2}, {3}}"},
		{"{Elements comprising 1000 {undefined}}", "{elements comprising 1000 {undefined}}"},
		{"{n zeros}", "{elements comprising n 0}"},
		{"{7 undefined}", "{elements comprising 7 undefined}"},
		{"getChar(s, i) exists in validChars", "(getChar(s, i) exists in validChars)"},
		{"the number of elements in data", "the number of elements in data"},
		{"number of characters in str", "the number of elements in str"},
		{"integer part of ((low + high) ÷ 2)", "integer part of ((low + high) ÷ 2)"},
		{"the i-th character of string str", "str[i]"},
		{"the (n - 1)-th element of a", "a[(n - 1)]"},
		{"p is undefined", "(p = undefined)"},
		{"p is not undefined", "(p ≠ undefined)"},
		{"q.size() is not equal to 0", "(q.size() ≠ 0)"},
		{"3.5", "3.5"},
		{"a | b ^ c & d << 1 + 2", "(a | (b ^ (c & (d << (1 + 2)))))"},
		{"x & 1 = 0 and y >> 2 ≠ 1", "(((x & 1) = 0) and ((y >> 2) ≠ 1))"},
		{`"a" + 'b'`, `("a" + "b")`},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			e, err := ParseExpr(tt.src)
			require.NoError(t, err)
			assert.Equal(t, tt.want, e.String())
		})
	}
}

func TestParseProgram(t *testing.T) {
	src := `
global: integer: n ← 5, m
integer []: data ← {3, 1,
                    2}
global: integer [][]: grid
    ← {{1}}

○integer: sum(integer array: a)
  integer: i, s ← 0
  for (increase i from 1 to the number of elements in a by 1)
    s ← s + a[i]
  endfor
  return s

○proc()
  do
    while (n > 0)
      n ← n - 1
    endwhile
  while (n > 0)
  exit the while block

class Node
  integer: val
  Node: next ← undefined
  ○Node(integer: v)
    val ← v
  ○integer: get()
    return val
endclass

output sum(data)
`
	prog, err := Parse(src)
	require.NoError(t, err)

	require.Len(t, prog.Top, 4)
	d := prog.Top[0].(*DeclStmt)
	assert.True(t, d.Global)
	assert.Equal(t, Type{Name: "integer"}, d.Type)
	assert.Equal(t, "n", d.Vars[0].Name)
	assert.Equal(t, "m", d.Vars[1].Name)
	assert.Nil(t, d.Vars[1].Init)
	assert.Equal(t, Type{Name: "integer", Dims: 1}, prog.Top[1].(*DeclStmt).Type)
	grid := prog.Top[2].(*DeclStmt)
	assert.Equal(t, Type{Name: "integer", Dims: 2}, grid.Type)
	assert.Equal(t, "{{1}}", grid.Vars[0].Init.String())
	assert.Equal(t, 32, prog.Top[3].line())

	sum := prog.Funcs["sum"]
	require.NotNil(t, sum)
	assert.Equal(t, &Type{Name: "integer"}, sum.Result)
	assert.Equal(t, []Param{{Type{Name: "integer", Dims: 1}, "a"}}, sum.Params)
	require.Len(t, sum.Body, 3)
	f := sum.Body[1].(*ForStmt)
	assert.Equal(t, "i", f.Var)
	assert.False(t, f.Down)
	assert.Equal(t, "the number of elements in a", f.To.String())

	proc := prog.Funcs["proc"]
	require.NotNil(t, proc)
	assert.Nil(t, proc.Result)
	require.Len(t, proc.Body, 2)
	do := proc.Body[0].(*DoWhileStmt)
	require.Len(t, do.Body, 1)
	assert.IsType(t, &WhileStmt{}, do.Body[0])
	assert.IsType(t, &BreakStmt{}, proc.Body[1])

	node := prog.Classes["Node"]
	require.NotNil(t, node)
	require.Len(t, node.Fields, 2)
	assert.Contains(t, node.Methods, "Node")
	assert.Contains(t, node.Methods, "get")
	assert.Same(t, node, node.Methods["get"].Class)
}

func TestParseForForms(t *testing.T) {
	tests := []struct {
		src      string
		v        string
		down     bool
		from, to string
		step     string
	}{
		{"for (increase i from 1 to n by 1)", "i", false, "1", "n", "1"},
		{"for (i increases from 1 to (size - 1) by 2)", "i", false, "1", "(size - 1)", "2"},
		{"for (decrease j from n to 1 by 1)", "j", true, "n", "1", "1"},
		{"for (j decreases from n to 1)", "j", true, "n", "1", "1"},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			prog, err := Parse(tt.src + "\nendfor")
			require.NoError(t, err)
			f := prog.Top[0].(*ForStmt)
			assert.Equal(t, tt.v, f.Var)
			assert.Equal(t, tt.down, f.Down)
			assert.Equal(t, tt.from, f.From.String())
			assert.Equal(t, tt.to, f.To.String())
			assert.Equal(t, tt.step, f.Step.String())
		})
	}

	prog, err := Parse("for (each x in a)\n  output x\nendfor")
	require.NoError(t, err)
	fe := prog.Top[0].(*ForEachStmt)
	assert.Equal(t, "x", fe.Var)
	assert.Equal(t, "a", fe.In.String())
}

func TestParseLoopLabels(t *testing.T) {
	prog, err := Parse("for (each x in a)   // α\n  do  // β\n    exit the for block marked α\n  while (true)\n  while (x)  // a comment\n  endwhile\nendfor")
	require.NoError(t, err)
	f := prog.Top[0].(*ForEachStmt)
	assert.Equal(t, "α", f.Label)
	d := f.Body[0].(*DoWhileStmt)
	assert.Equal(t, "β", d.Label)
	assert.Equal(t, "α", d.Body[0].(*BreakStmt).Label)
	assert.Empty(t, f.Body[1].(*WhileStmt).Label)
}

func TestParseASCIIMarker(t *testing.T) {
	prog, err := Parse("O integer: f(integer: n)\n  return n\no g()\n  output 1\n")
	require.NoError(t, err)
	assert.Contains(t, prog.Funcs, "f")
	assert.Contains(t, prog.Funcs, "g")
}

func TestParseFunctionBodyEndsAtDedent(t *testing.T) {
	prog, err := Parse("○f()\n  output 1\noutput 2\n")
	require.NoError(t, err)
	assert.Len(t, prog.Funcs["f"].Body, 1)
	assert.Len(t, prog.Top, 1)
}

func TestParseOutput(t *testing.T) {
	prog, err := Parse(`output i and ", ", (a and b), c = 1`)
	require.NoError(t, err)
	o := prog.Top[0].(*OutputStmt)
	require.Len(t, o.Args, 4)
	assert.Equal(t, `", "`, o.Args[1].String())
	assert.Equal(t, "(a and b)", o.Args[2].String())
	assert.Equal(t, "(c = 1)", o.Args[3].String())
}

func TestParseAppend(t *testing.T) {
	for _, src := range []string{"append 5 to a", "append 5 to the end of a", "add 5 to the end of a",
		"add the return value of 5 to the end of a", "append the value of 5 at the end of a", "prepend 5 to a"} {
		prog, err := Parse(src)
		require.NoError(t, err, src)
		a := prog.Top[0].(*AppendStmt)
		assert.Equal(t, "5", a.Value.String())
		assert.Equal(t, "a", a.Target.String())
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"missing endif", "if (a)\n  b ← 1\n", "line 3: expected endif, found end of file"},
		{"missing endwhile", "while (a)\n  b ← 1\nendfor", "line 3: expected endwhile, found \"endfor\""},
		{"bad assignment target", "1 ← 2", "line 1: cannot assign to 1"},
		{"bare expression", "x + 1", "line 1: expression (x + 1) is not a statement"},
		{"unclosed paren", "x ← (1 + 2", "line 1: expected ), found end of file"},
		{"duplicate function", "○f()\n  return\n○f()\n  return", "line 3: function f is defined twice"},
		{"reserved name", "integer: if", "line 1: \"if\" is a reserved word"},
		{"unknown loop label", "while (true)   // α\n  exit the while block marked β\nendwhile", "line 2: no enclosing loop is marked β"},
		{"swap without and", "swap a b", "line 1: expected \"and\", found \"b\""},
		{"bad for", "for (i = 1)\nendfor", "line 1: unrecognized for-loop control, expected e.g. \"for (increase i from 1 to n by 1)\""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.src)
			require.Error(t, err)
			assert.Equal(t, tt.want, err.Error())
		})
	}
}
