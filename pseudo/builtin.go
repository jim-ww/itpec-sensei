package pseudo

import (
	"math"
)

// builtin is a function exam programs use without defining it; questions
// describe them in a table or a sentence. A function the program defines
// with the same name takes precedence.
type builtin struct {
	arity int
	fn    func(in *Interp, args []Value) Value
}

var builtins = map[string]builtin{
	"pow":   {2, biPow},
	"sqrt":  {1, biSqrt},
	"abs":   {1, biAbs},
	"floor": {1, biFloor},
	"log":   {1, biLog},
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
