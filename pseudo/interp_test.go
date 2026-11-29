package pseudo

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// run parses src, runs its top level, then evaluates call if non-empty.
// It returns everything printed by output statements and the call's value.
func run(t *testing.T, src, call string) (string, Value, error) {
	t.Helper()
	prog, err := Parse(src)
	require.NoError(t, err)
	var out strings.Builder
	in := New(prog, Options{Output: &out, MaxSteps: 100_000})
	if err := in.Run(); err != nil {
		return out.String(), nil, err
	}
	if call == "" {
		return out.String(), nil, nil
	}
	v, err := in.Eval(call)
	return out.String(), v, err
}

func TestEvalExpressions(t *testing.T) {
	tests := []struct {
		expr string
		want Value
	}{
		{"1 + 2 × 3", int64(7)},
		{"7 ÷ 2", int64(3)},
		{"-7 ÷ 2", int64(-3)},
		{"7 mod 3", int64(1)},
		{"7.0 / 2", 3.5},
		{"1 + 0.5", 1.5},
		{"integer part of (7.9)", int64(7)},
		{"integer part of ((3 + 4) ÷ 2)", int64(3)},
		{"1 = 1.0", true},
		{"2 ≠ 3", true},
		{"3 ≥ 3 and 2 < 1", false},
		{"3 > 4 or not false", true},
		{"undefined = undefined", true},
		{"1 = undefined", false},
		{`"abc" < "abd"`, true},
		{`"ab" + "cd"`, "abcd"},
		{"the number of elements in {4, 5, 6}", int64(3)},
		{`number of characters in "MADAM"`, int64(5)},
		{`the 2-th character of string "abc"`, "b"},
		{"{{1, 2}, {3, 4}}[2][1]", int64(3)},
		{"{{1, 2}, {3, 4}}[2, 2]", int64(4)},
		{"pow(2, 10)", 1024.0},
		{"sqrt(16)", 4.0},
		{"abs(-3)", int64(3)},
		{"abs(-2.5)", 2.5},
		{"floor(7.75)", int64(7)},
		{"floor(-0.5)", int64(-1)},
		{"log(1)", 0.0},
		{"max(3, 9, 4)", int64(9)},
		{"min({3.5, 9, -4})", int64(-4)},
		{"3²", int64(9)},
		{"2³ × 2", int64(16)},
		{"10⁻²", 0.01},
		{"(1 + 2) squared", int64(9)},
		{"2 raised to the power of (2 × 3)", int64(64)},
		{"the square root of 9 + 1", 4.0},
		{"absolute value of (2 - 5)", int64(3)},
		{"integer part of the square root of 10", int64(3)},
		{"integer part of (π × 100)", int64(314)},
		{"-∞ < -1000000 and ∞ > 1000000", true},
		{"12 & 10", int64(8)},
		{"12 | 10", int64(14)},
		{"12 ^ 10", int64(6)},
		{"1 << 3 + 1", int64(16)},
		{"256 >> 4", int64(16)},
		{"-1 >> 60", int64(15)},
		{"5 & 1 = 1", true},
		{"00001100", int64(12)},
		{"11111111 & 00000011", int64(3)},
		{"{3 zeros}", &Array{Elems: []Value{int64(0), int64(0), int64(0)}}},
		{"{2 undefined}", &Array{Elems: []Value{nil, nil}}},
		{"2 exists in {1, 2}", true},
		{`"c" exists in "abc" and not ("d" exists in "abc")`, true},
		{`split("to be  or")`, &Array{Elems: []Value{"to", "be", "or"}}},
		{`{length("abc"), length({1, 2})}`, &Array{Elems: []Value{int64(3), int64(2)}}},
		{`getChar("abc", 2)`, "b"},
		{`{findSubstring("a@b@c", "@", 1), findSubstring("a@b@c", "@", 3), findSubstring("a@b@c", "@", 5), findSubstring("abc", "bc", 1)}`,
			&Array{Elems: []Value{int64(2), int64(4), int64(0), int64(2)}}},
		// short-circuit: the out-of-range index is never evaluated
		{"false and {1}[5] = 1", false},
		{"true or {1}[5] = 1", true},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			_, v, err := run(t, "", tt.expr)
			require.NoError(t, err)
			assert.Equal(t, tt.want, v)
		})
	}
}

func TestPrograms(t *testing.T) {
	tests := []struct {
		name string
		src  string
		call string
		out  string // expected output (lines)
		want any    // expected call result, converted with ToGo
	}{
		{
			name: "globals and output joining",
			src: `integer: x ← 5, y ← 7
string: s ← "MADAM"
output x, y
output s, " is a palindrome."
output x + y`,
			out: "5 7\nMADAM is a palindrome.\n12\n",
		},
		{
			name: "for loop up, down and by step",
			src: `integer: i
for (increase i from 1 to 3 by 1)
  output i
endfor
output i
for (i decreases from 10 to 1 by 4)
  output i
endfor`,
			out: "1\n2\n3\n4\n10\n6\n2\n",
		},
		{
			name: "for loop that never runs",
			src: `integer: i
for (increase i from 5 to 1 by 1)
  output i
endfor
output "done", i`,
			out: "done5\n",
		},
		{
			name: "while, do-while and exit",
			src: `integer: n ← 0
while (n < 10)
  n ← n + 1
  if (n = 4)
    exit the while block
  endif
endwhile
output n
do
  n ← n - 1
while (n > 0)
output n
do
  n ← n + 100
while (false)
output n`,
			out: "4\n0\n100\n",
		},
		{
			name: "if elseif else",
			src: `○character: grade(integer: score)
  character: ret
  if (score ≥ 80)
    ret ← "D"
  elseif (score ≥ 50)
    ret ← "P"
  else
    ret ← "F"
  endif
  return ret`,
			call: `{grade(100), grade(80), grade(79), grade(50), grade(49), grade(0)}`,
			want: []any{"D", "D", "P", "P", "F", "F"},
		},
		{
			name: "recursion",
			src: `○integer: fact(integer: n)
  if (n ≤ 1)
    return 1
  endif
  return n × fact(n - 1)`,
			call: "fact(10)",
			want: int64(3628800),
		},
		{
			name: "arrays are passed by reference",
			src: `○swap(integer array: a, integer: i, integer: j)
  integer: t ← a[i]
  a[i] ← a[j]
  a[j] ← t
○integer array: test()
  integer array: a ← {1, 2, 3}
  integer array: b ← a
  swap(b, 1, 3)
  return a`,
			call: "test()",
			want: []any{int64(3), int64(2), int64(1)},
		},
		{
			name: "scalars are passed by value",
			src: `○inc(integer: n)
  n ← n + 1
○integer: test()
  integer: n ← 1
  inc(n)
  return n`,
			call: "test()",
			want: int64(1),
		},
		{
			name: "append and fill",
			src: `○integer array: evens(integer: n)
  integer array: out ← {}
  integer: i
  for (increase i from 1 to n by 1)
    if (i mod 2 = 0)
      append i to the end of out
    endif
  endfor
  return out`,
			call: "{evens(7), {elements comprising 3 {undefined}}}",
			want: []any{[]any{int64(2), int64(4), int64(6)}, []any{[]any{nil}, []any{nil}, []any{nil}}},
		},
		{
			name: "for each",
			src: `○integer: sum(integer array: a)
  integer: s ← 0
  for (each x in a)
    s ← s + x
  endfor
  return s`,
			call: "sum({1, 2, 3, 4})",
			want: int64(10),
		},
		{
			name: "swap",
			src: `○integer array: test()
  integer array: a ← {1, 2, 3}
  integer: x ← 7, y ← 8
  swap a[1] and a[3]
  swap the values of x and y
  swap x and a[2]
  return {a, x, y}`,
			call: "test()",
			want: []any{[]any{int64(3), int64(8), int64(1)}, int64(2), int64(7)},
		},
		{
			name: "exit the loop marked by a comment",
			src: `○integer array: test()
  integer array: out ← {}
  integer: i, j
  for (increase i from 1 to 3 by 1)   // α
    j ← 0
    while (true)   // β
      j ← j + 1
      if (j = 2)
        exit the while block marked β
      endif
      if (i = 2)
        exit the for block marked α
      endif
      append i × 10 + j to out
    endwhile
    append i to out
  endfor
  return out`,
			call: "test()",
			want: []any{int64(11), int64(1)},
		},
		{
			name: "append and prepend to strings and arrays",
			src: `○test()
  string: s ← "b"
  integer array: a ← {2}
  append "c" to s
  prepend "a" to s
  prepend 1 to a
  add the return value of f() to the end of a
  append the value of s at the end of a
  output s, a
○integer: f()
  return 3`,
			call: "test()",
			out:  "abc{1, 2, 3, \"abc\"}\n",
		},
		{
			name: "8-bit variables keep the low 8 bits",
			src: `○bit8: shift(bit8: b)
  bit8: r ← b << 1
  return r`,
			call: "{shift(10000001), shift(00000011)}",
			want: []any{int64(2), int64(6)},
		},
		{
			name: "program functions take precedence over built-ins",
			src: `○integer: max(integer: a, integer: b)
  return 0`,
			call: "{max(1, 2), min(1, 2)}",
			want: []any{int64(0), int64(1)},
		},
		{
			name: "real variables",
			src: `○real: avg(integer array: a)
  real: s ← 0
  for (each x in a)
    s ← s + x
  endfor
  return s ÷ the number of elements in a`,
			call: "avg({1, 2})",
			want: 1.5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, v, err := run(t, tt.src, tt.call)
			require.NoError(t, err)
			assert.Equal(t, tt.out, out)
			assert.Equal(t, tt.want, ToGo(v))
		})
	}
}

func TestRealDivision(t *testing.T) {
	prog, err := Parse("integer: n ← 4")
	require.NoError(t, err)
	tests := []struct {
		expr string
		real bool
		want Value
	}{
		{"1 ÷ n", false, int64(0)},
		{"1 ÷ n", true, 0.25},
		{"-7 ÷ 2", true, -3.5},
		{"7 mod n", true, int64(3)},
		{"integer part of (7 ÷ 2)", true, int64(3)},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.expr, " real=", tt.real), func(t *testing.T) {
			v, err := New(prog, Options{RealDivision: tt.real}).Eval(tt.expr)
			require.NoError(t, err)
			assert.Equal(t, tt.want, v)
		})
	}
}

func TestZeroBased(t *testing.T) {
	prog, err := Parse(`integer array: a ← {10, 20, 30}
string: s ← "abc"`)
	require.NoError(t, err)
	tests := []struct {
		expr string
		want Value
		err  string
	}{
		{expr: "{a[0], a[2], s[0], getChar(s, 2)}", want: &Array{Elems: []Value{int64(10), int64(30), "a", "c"}}},
		{expr: "{the 1st element of a, the 3-th character of s}", want: &Array{Elems: []Value{int64(10), "c"}}},
		{expr: `{findSubstring("abcb", "b", 0), findSubstring("abcb", "b", 2), findSubstring("abc", "x", 0)}`,
			want: &Array{Elems: []Value{int64(1), int64(3), int64(-1)}}},
		{expr: "a[3]", err: "index 3 out of range for a (length 3; indexes start at 0)"},
		{expr: "the 0-th element of a", err: "a has no 0-th element (length 3)"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			v, err := New(prog, Options{ZeroBased: true}).Eval(tt.expr)
			if tt.err != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, v)
		})
	}
}

func TestRandomInt(t *testing.T) {
	prog, err := Parse(`○integer array: rolls(integer: n)
  integer array: out ← {}
  integer: i
  for (increase i from 1 to n by 1)
    append random_int(1, 6) to out
  endfor
  return out`)
	require.NoError(t, err)
	roll := func(seed uint64) []any {
		v, err := New(prog, Options{Seed: seed}).Call("rolls", 200)
		require.NoError(t, err)
		return ToGo(v).([]any)
	}
	a := roll(1)
	assert.Equal(t, a, roll(1), "same seed, same numbers")
	assert.NotEqual(t, a, roll(2))
	seen := map[int64]bool{}
	for _, v := range a {
		seen[v.(int64)] = true
	}
	assert.Equal(t, map[int64]bool{1: true, 2: true, 3: true, 4: true, 5: true, 6: true}, seen)

	_, err = New(prog, Options{}).Eval("random_int(3, 1)")
	assert.EqualError(t, err, "random_int(3, 1): bounds must be integers with low ≤ high")
}

func TestRuntimeErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		call string
		want string
	}{
		{"index past end", "integer array: a ← {1, 2, 3}\noutput a[4]", "",
			"line 2: index 4 out of range for a (length 3; indexes start at 1)"},
		{"index zero in function", "○f(integer array: a)\n  integer: i ← 0\n  a[i] ← 1", "f({5})",
			"line 3 (in f): index 0 out of range for a (length 1; indexes start at 1)"},
		{"nested index", "integer array array: m ← {{1, 2}, {3}}\noutput m[2][2]", "",
			"line 2: index 2 out of range for m[2] (length 1; indexes start at 1)"},
		{"undefined arithmetic", "integer: x\noutput x + 1", "", "line 2: cannot compute x + 1: x is undefined"},
		{"undefined comparison", "integer: x\nif (x < 1)\nendif", "", "line 2: cannot compare x < 1: x is undefined"},
		{"undeclared", "output y", "", "line 1: undeclared variable y"},
		{"division by zero", "output 1 ÷ 0", "", "line 1: division by zero in 1 ÷ 0"},
		{"real into integer", "integer: x ← 7 / 2.0", "", "line 1: cannot store real 3.5 in integer x (use \"integer part of\")"},
		{"non-boolean condition", "if (1)\nendif", "", "line 1: condition 1 is integer 1, not a boolean"},
		{"missing return", "○integer: f()\n  output 1", "f()", "line 2 (in f): function f ended without returning a value"},
		{"wrong arity", "○f(integer: a)\n  return", "f()", "f expects 1 arguments, got 0"},
		{"endless loop", "while (true)\nendwhile", "", "line 1: step limit of 100000 exceeded (endless loop?)"},
		{"endless recursion", "○f()\n  f()", "f()", "line 2 (in f): call depth limit of 2000 exceeded (endless recursion?)"},
		{"sqrt of negative", "output sqrt(-1)", "", "line 1: square root of negative number -1"},
		{"builtin arity", "output pow(2)", "", "line 1: pow expects 2 arguments, got 1"},
		{"builtin argument type", `output abs("x")`, "", `line 1: abs: argument is string "x", not a number`},
		{"append undefined to string", "string: s ← \"\"\ncharacter: c\nappend c to s", "", "line 3: cannot append c to string s: it is undefined, not a string"},
		{"exists in a number", "output 1 exists in 2", "", "line 1: cannot compute (1 exists in 2): 1 is integer, 2 is integer"},
		{"bitwise on reals", "output 1.5 & 1", "", "line 1: cannot compute 1.5 & 1: 1.5 is real, 1 is integer"},
		{"negative shift", "output 1 << -1", "", "line 1: negative shift count in 1 << -1"},
		{"getChar out of range", `output getChar("ab", 3)`, "", "index 3 out of range for getChar string (length 2"},
		{"break outside loop", "exit the while block", "", "line 1: exit/break outside of a loop"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := run(t, tt.src, tt.call)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestCallFromGo(t *testing.T) {
	prog, err := Parse(`global: integer: calls ← 0
○integer: sum(integer array: a)
  integer: s ← 0, i
  calls ← calls + 1
  for (increase i from 1 to the number of elements in a by 1)
    s ← s + a[i]
  endfor
  return s`)
	require.NoError(t, err)
	in := New(prog, Options{})
	v, err := in.Call("sum", []int{1, 2, 3})
	require.NoError(t, err)
	assert.Equal(t, int64(6), v)
	_, err = in.Call("sum", []int{4})
	require.NoError(t, err)
	calls, ok := in.Global("calls")
	require.True(t, ok)
	assert.Equal(t, int64(2), calls)

	_, err = in.Call("nope")
	assert.EqualError(t, err, "no function named nope")
}
