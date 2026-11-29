package pseudo

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Value is a runtime value. Its dynamic type is one of:
//
//	nil       undefined
//	int64     integer
//	float64   real
//	string    string or character (a character is a 1-character string)
//	bool      boolean
//	*Array    array (reference semantics: assignment and argument passing share it)
//	*Object   class instance (reference semantics)
type Value = any

// Array is a 1-based pseudocode array; Elems[0] is element 1.
type Array struct {
	Elems []Value
}

// Object is an instance of a class declared in the program.
type Object struct {
	Class  *ClassDecl
	fields map[string]*variable
	ID     int // creation order, used to tell instances apart in traces
}

// typeName describes v's runtime type for error messages.
func typeName(v Value) string {
	switch v := v.(type) {
	case nil:
		return "undefined"
	case int64:
		return "integer"
	case float64:
		return "real"
	case string:
		return "string"
	case bool:
		return "boolean"
	case *Array:
		return "array"
	case *Object:
		return v.Class.Name
	}
	return fmt.Sprintf("%T", v)
}

// maxShown caps how many array elements Format prints.
const maxShown = 20

// Format renders v for traces and error messages: strings are quoted,
// arrays printed as {1, 2, 3}, objects as Class#id{field: value, ...} with
// nested objects shown only as Class#id (so cyclic lists terminate).
func Format(v Value) string {
	return format(v, true)
}

func format(v Value, expandObj bool) string {
	switch v := v.(type) {
	case nil:
		return "undefined"
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return formatReal(v)
	case string:
		return strconv.Quote(v)
	case bool:
		return strconv.FormatBool(v)
	case *Array:
		var sb strings.Builder
		sb.WriteByte('{')
		for i, e := range v.Elems {
			if i == maxShown {
				fmt.Fprintf(&sb, ", … (%d elements)", len(v.Elems))
				break
			}
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(format(e, false))
		}
		sb.WriteByte('}')
		return sb.String()
	case *Object:
		name := fmt.Sprintf("%s#%d", v.Class.Name, v.ID)
		if !expandObj {
			return name
		}
		var parts []string
		for _, d := range v.Class.AllFields() {
			for _, f := range d.Vars {
				parts = append(parts, f.Name+": "+format(v.Field(f.Name), false))
			}
		}
		return name + "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(v)
}

// outputText renders v as the output statement prints it: like Format,
// but strings unquoted.
func outputText(v Value) string {
	if s, ok := v.(string); ok {
		return s
	}
	return Format(v)
}

// FromGo converts a Go value to a pseudocode Value: integers become int64,
// floats float64, slices *Array (recursively). Values already in pseudocode
// form pass through.
func FromGo(v any) (Value, error) {
	switch v := v.(type) {
	case nil, int64, float64, string, bool, *Array, *Object:
		return v, nil
	case int:
		return int64(v), nil
	case int32:
		return int64(v), nil
	case float32:
		return float64(v), nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, fmt.Errorf("cannot convert %T to a pseudocode value", v)
	}
	arr := &Array{Elems: make([]Value, rv.Len())}
	for i := range arr.Elems {
		e, err := FromGo(rv.Index(i).Interface())
		if err != nil {
			return nil, err
		}
		arr.Elems[i] = e
	}
	return arr, nil
}

// ToGo converts v to plain Go values: arrays become []any (recursively);
// everything else is returned as is.
func ToGo(v Value) any {
	arr, ok := v.(*Array)
	if !ok {
		return v
	}
	out := make([]any, len(arr.Elems))
	for i, e := range arr.Elems {
		out[i] = ToGo(e)
	}
	return out
}

// deepCopy copies arrays recursively; objects stay shared.
func deepCopy(v Value) Value {
	arr, ok := v.(*Array)
	if !ok {
		return v
	}
	out := &Array{Elems: make([]Value, len(arr.Elems))}
	for i, e := range arr.Elems {
		out.Elems[i] = deepCopy(e)
	}
	return out
}

// Field returns the value of the named field, nil if it is undefined or
// doesn't exist.
func (o *Object) Field(name string) Value {
	if v, ok := o.fields[name]; ok {
		return v.val
	}
	return nil
}
