package pseudo

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextTracer(t *testing.T) {
	src := `○integer: sum(integer array: a)
  integer: s ← 0, i
  for (increase i from 1 to the number of elements in a by 1)
    s ← s + a[i]
  endfor
  if (s > 2)
    output "big"
  endif
  return s`
	prog, err := Parse(src)
	require.NoError(t, err)
	var sb strings.Builder
	tr := NewTextTracer(&sb, false)
	tr.SourceWidth = 30
	in := New(prog, Options{Tracer: tr})
	_, err = in.Eval("sum({3, 4})")
	require.NoError(t, err)

	want := `   1 │ → call sum({3, 4})
   2 │     integer: s ← 0, i         s = 0
   3 │     for (increase i from 1 to the number of elements in a by 1)  i: undefined → 1  → true (1 ≤ 2)
   4 │       s ← s + a[i]            s: 0 → 3
   3 │     for (increase i from 1 to the number of elements in a by 1)  i: 1 → 2  → true (2 ≤ 2)
   4 │       s ← s + a[i]            s: 3 → 7
   3 │     for (increase i from 1 to the number of elements in a by 1)  i: 2 → 3  → false (3 ≤ 2)
   6 │     if (s > 2)                → true
   7 │       output "big"            output: big
   9 │     return s                  returns 7
     │ ← sum returns 7
`
	assert.Equal(t, want, sb.String())
}

func TestTracerSeesChangesInCallee(t *testing.T) {
	prog, err := Parse(`○set(integer array: a)
  a[2] ← 9
○integer array: test()
  integer array: a ← {1, 2}
  set(a)
  append 5 to a
  return a`)
	require.NoError(t, err)
	var changes []string
	in := New(prog, Options{Tracer: TracerFunc(func(ev Event) {
		for _, c := range ev.Changes {
			changes = append(changes, ev.Func+":"+c.Name+"="+Format(c.New))
		}
	})})
	_, err = in.Call("test")
	require.NoError(t, err)

	assert.Equal(t, []string{"test:a={1, 2}", "set:a[2]=9", "test:a[3]=5"}, changes)
}
