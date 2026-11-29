package pseudo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stackClass = `
class Stack
  integer array: items ← {}
  integer: count ← 0
  ○push(integer: v)
    append v to items
    count ← count + 1
  ○integer: pop()
    integer: v ← items[count]
    count ← count - 1
    items ← trimmed()
    return v
  ○integer array: trimmed()
    integer array: out ← {}
    integer: i
    for (increase i from 1 to this.count by 1)
      append items[i] to out
    endfor
    return out
  ○boolean: isEmpty()
    return count = 0
endclass

class Pair
  integer: a
  string: b
endclass
`

func TestObjects(t *testing.T) {
	tests := []struct {
		name string
		src  string
		call string
		want any
	}{
		{
			name: "methods, fields and this",
			src: `○integer array: test()
  Stack: s ← Stack()
  integer array: out ← {}
  s.push(1)
  s.push(2)
  s.push(3)
  append s.pop() to out
  s.push(4)
  while (not s.isEmpty())
    append s.pop() to out
  endwhile
  return out`,
			call: "test()",
			want: []any{int64(3), int64(4), int64(2), int64(1)},
		},
		{
			name: "each instance gets its own initialized fields",
			src: `○integer: test()
  Stack: a ← Stack(), b ← Stack()
  a.push(5)
  return b.count`,
			call: "test()",
			want: int64(0),
		},
		{
			name: "positional constructor without a constructor method",
			src:  "",
			call: `{Pair(1, "x").b, Pair(2).b, Pair().a}`,
			want: []any{"x", nil, nil},
		},
		{
			name: "objects are references",
			src: `○string: test()
  Pair: p ← Pair(1, "x")
  Pair: q ← p
  q.b ← "y"
  return p.b`,
			call: "test()",
			want: "y",
		},
		{
			name: "undefined references",
			src: `○boolean: test()
  Pair: p ← undefined
  return p is undefined and Pair() is not undefined`,
			call: "test()",
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, v, err := run(t, stackClass+tt.src, tt.call)
			require.NoError(t, err)
			assert.Equal(t, tt.want, ToGo(v))
		})
	}
}

func TestInheritance(t *testing.T) {
	src := `
class Animal
  string: name
  ○Animal(string: n)
    name ← n
  ○string: sound()
    return "..."
  ○string: describe()
    return name + " says " + sound()
endclass

class Dog extends Animal
  integer: age ← 3
  ○Dog(string: n)
    super(n + "!")
  ○string: sound()
    return "woof"
  ○string: both()
    return super.sound() + sound()
endclass

class Puppy extends Dog
endclass

class Point
  integer: x
endclass

class Point3 extends Point
  integer: z
endclass
`
	tests := []struct {
		call string
		want any
	}{
		{`Animal("cat").describe()`, "cat says ..."},
		{`Dog("rex").describe()`, "rex! says woof"},
		{`Dog("rex").both()`, "...woof"},
		{`Dog("rex").age`, int64(3)},
		{`Puppy("bo", 2).describe()`, "bo says woof"},
		{`{Point3(1, 2).x, Point3(1, 2).z}`, []any{int64(1), int64(2)}},
	}
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			_, v, err := run(t, src, tt.call)
			require.NoError(t, err)
			assert.Equal(t, tt.want, ToGo(v))
		})
	}

	_, v, err := run(t, src, `Dog("a")`)
	require.NoError(t, err)
	assert.Equal(t, `Dog#1{name: "a!", age: 3}`, Format(v))

	_, err = Parse("class A extends B\nendclass")
	assert.EqualError(t, err, "line 1: class A extends undefined class B")
	_, err = Parse("class A extends B\nendclass\nclass B extends A\nendclass")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "extends itself")
}

func TestObjectErrors(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"field of undefined", "Pair: p\noutput p.a", "cannot read p.a: p is undefined"},
		{"assign field of undefined", "Pair: p\np.a ← 1", "cannot assign to p.a: p is undefined"},
		{"method on undefined", "Stack: s\ns.push(1)", "cannot call s.push(): s is undefined"},
		{"unknown field", "Pair: p ← Pair()\noutput p.c", "class Pair has no member variable c"},
		{"unknown method", "Pair: p ← Pair()\np.go()", "class Pair has no method go"},
		{"too many args", "Pair: p ← Pair(1, \"a\", 3)", "Pair has 2 fields, got 3 constructor arguments"},
		{"pop from empty", "Stack: s ← Stack()\noutput s.pop()", "(in Stack.pop): index 0 out of range for items (length 0; indexes start at 1)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := run(t, stackClass+tt.src, "")
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestFormatObject(t *testing.T) {
	_, v, err := run(t, stackClass+`
class Node
  integer: val
  Node: next
endclass`, "Node(1, Node(2))")
	require.NoError(t, err)
	assert.Equal(t, "Node#2{val: 1, next: Node#1}", Format(v))
}
