package pseudo

import (
	"math"
	"strings"
)

// builtin is a function exam programs use without defining it; questions
// describe them in a table or a sentence. A function the program defines
// with the same name takes precedence.
type builtin struct {
	arity int
	fn    func(in *Interp, args []Value) Value
}

var builtins map[string]builtin

// init fills builtins; a plain initializer would be an initialization cycle
// (built-ins evaluate expressions, which call built-ins).
func init() {
	builtins = map[string]builtin{
		"pow":   {2, biPow},
		"sqrt":  {1, biSqrt},
		"abs":   {1, biAbs},
		"floor": {1, biFloor},
		"log":   {1, biLog},

		"split":         {1, biSplit},
		"length":        {1, biLength},
		"getChar":       {2, biGetChar},
		"findSubstring": {3, biFindSubstring},

		"random_int": {2, biRandomInt},
	}
}

// callBuiltin runs the named built-in, reporting false if there is none.
// max and min take any number of numbers, or one array of numbers.
func (in *Interp) callBuiltin(name string, args []Value) (Value, bool) {
	if name == "max" || name == "min" {
		return in.extremum(name, args), true
	}
	b, ok := builtins[name]
	if !ok {
		return nil, false
	}
	if len(args) != b.arity {
		in.failf("%s expects %d arguments, got %d", name, b.arity, len(args))
	}
	return b.fn(in, args), true
}

// number returns v as a float64, failing if it isn't a number.
func (in *Interp) number(fn string, v Value) float64 {
	f, ok := toFloat(v)
	if !ok {
		in.failf("%s: argument is %s %s, not a number", fn, typeName(v), Format(v))
	}
	return f
}

// biPow returns x raised to the power of y as a real, as the exam tables
// describe pow.
func biPow(in *Interp, args []Value) Value {
	return math.Pow(in.number("pow", args[0]), in.number("pow", args[1]))
}

func biSqrt(in *Interp, args []Value) Value {
	x := in.number("sqrt", args[0])
	if x < 0 {
		in.failf("square root of negative number %s", Format(args[0]))
	}
	return math.Sqrt(x)
}

func biAbs(in *Interp, args []Value) Value {
	if i, ok := args[0].(int64); ok {
		if i < 0 {
			return -i
		}
		return i
	}
	return math.Abs(in.number("abs", args[0]))
}

func biFloor(in *Interp, args []Value) Value {
	return int64(math.Floor(in.number("floor", args[0])))
}

func biLog(in *Interp, args []Value) Value {
	x := in.number("log", args[0])
	if x <= 0 {
		in.failf("log of non-positive number %s", Format(args[0]))
	}
	return math.Log(x)
}

func (in *Interp) extremum(name string, args []Value) Value {
	if len(args) == 1 {
		if arr, ok := args[0].(*Array); ok {
			args = arr.Elems
		}
	}
	if len(args) == 0 {
		in.failf("%s of no values", name)
	}
	best := args[0]
	in.number(name, best)
	for _, v := range args[1:] {
		in.number(name, v)
		if (name == "max" && in.compare(">", v, best, nil, nil)) ||
			(name == "min" && in.compare("<", v, best, nil, nil)) {
			best = v
		}
	}
	return best
}

// power evaluates a raised-to-the-power-of expression: integer when both
// operands are integers and the exponent is not negative, real otherwise.
func (in *Interp) power(e *Pow) Value {
	x, y := in.eval(e.X), in.eval(e.Y)
	if xi, ok := x.(int64); ok {
		if yi, ok := y.(int64); ok && yi >= 0 {
			r := int64(1)
			for range yi {
				r *= xi
			}
			return r
		}
	}
	fx, fy, ok := numbers(x, y)
	if !ok {
		in.failf("cannot compute %s: %s", e, describePair(x, y, e.X, e.Y))
	}
	return math.Pow(fx, fy)
}

// str returns v as a string, failing if it isn't one.
func (in *Interp) str(fn string, v Value) string {
	s, ok := v.(string)
	if !ok {
		in.failf("%s: argument is %s %s, not a string", fn, typeName(v), Format(v))
	}
	return s
}

// biSplit returns the words of a string separated by spaces.
func biSplit(in *Interp, args []Value) Value {
	words := strings.Fields(in.str("split", args[0]))
	arr := &Array{Elems: make([]Value, len(words))}
	for i, w := range words {
		arr.Elems[i] = w
	}
	return arr
}

// biLength returns the number of characters of a string or elements of an
// array.
func biLength(in *Interp, args []Value) Value {
	return in.eval(&Length{X: &valueExpr{args[0]}})
}

// biGetChar returns the character at a position of a string.
func biGetChar(in *Interp, args []Value) Value {
	s := in.str("getChar", args[0])
	v, _ := in.indexValue(s, &valueExpr{args[1]}, false, "getChar string")
	return v
}

// biFindSubstring returns the position of the first occurrence of substr
// in str at or after position start, or base - 1 (0 for 1-based arrays) if
// there is none.
func biFindSubstring(in *Interp, args []Value) Value {
	str := []rune(in.str("findSubstring", args[0]))
	sub := in.str("findSubstring", args[1])
	start, ok := args[2].(int64)
	if !ok {
		in.failf("findSubstring: start is %s %s, not an integer", typeName(args[2]), Format(args[2]))
	}
	base := in.base()
	n := len([]rune(sub))
	for i := max(int(start-base), 0); i+n <= len(str); i++ {
		if string(str[i:i+n]) == sub {
			return base + int64(i)
		}
	}
	return base - 1
}

// valueExpr wraps an already evaluated value, so built-ins can reuse the
// evaluation of phrases such as "the number of elements in".
type valueExpr struct{ v Value }

func (e *valueExpr) String() string { return Format(e.v) }

// biRandomInt returns a random integer from lo to hi inclusive, from the
// generator seeded by Options.Seed.
func biRandomInt(in *Interp, args []Value) Value {
	lo, ok1 := args[0].(int64)
	hi, ok2 := args[1].(int64)
	if !ok1 || !ok2 || lo > hi {
		in.failf("random_int(%s, %s): bounds must be integers with low ≤ high", Format(args[0]), Format(args[1]))
	}
	return lo + in.rng.Int64N(hi-lo+1)
}
