package pseudo

import "strings"

// construct creates an instance of cls. Field initializers run first; then
// the constructor (the method named like the class) runs with args. A class
// without a constructor takes its fields as optional positional arguments,
// in declaration order.
func (in *Interp) construct(cls *ClassDecl, args []Value) Value {
	in.objects++
	obj := &Object{Class: cls, fields: map[string]*variable{}, ID: in.objects}
	var order []string
	for _, d := range cls.Fields {
		for _, f := range d.Vars {
			typ := d.Type
			var val Value
			if f.Init != nil {
				val = in.coerce(in.eval(f.Init), &typ, f.Name)
			}
			obj.fields[f.Name] = &variable{val: val, typ: &typ}
			order = append(order, f.Name)
		}
	}
	if ctor, ok := cls.Methods[cls.Name]; ok {
		in.call(ctor, obj, args)
		return obj
	}
	if len(args) > len(order) {
		in.failf("%s has %d fields, got %d constructor arguments", cls.Name, len(order), len(args))
	}
	for i, a := range args {
		v := obj.fields[order[i]]
		v.val = in.coerce(a, v.typ, order[i])
	}
	return obj
}

func isConstructor(fn *FuncDecl) bool {
	return fn.Class != nil && fn.Name == fn.Class.Name
}

// object checks that x, described by name, is an object.
func (in *Interp) object(x Value, name, action string) *Object {
	obj, ok := x.(*Object)
	if !ok {
		if x == nil {
			in.failf("cannot %s: %s is undefined", action, name)
		}
		in.failf("cannot %s: %s is %s, not an object", action, name, typeName(x))
	}
	return obj
}

func (in *Interp) fieldVar(obj *Object, field string) *variable {
	v, ok := obj.fields[field]
	if !ok {
		in.failf("class %s has no member variable %s", obj.Class.Name, field)
	}
	return v
}

// getField reads x.field; name is the full description, e.g. "p.next.val".
func (in *Interp) getField(x Value, field, name string) Value {
	base := strings.TrimSuffix(name, "."+field)
	obj := in.object(x, base, "read "+name)
	return in.fieldVar(obj, field).val
}

func (in *Interp) setField(f *Field, val Value) {
	x, base := in.evalNamed(f.X)
	name := base + "." + f.Name
	obj := in.object(x, base, "assign to "+name)
	v := in.fieldVar(obj, f.Name)
	old := v.val
	v.val = in.coerce(val, v.typ, name)
	in.record(Change{Name: name, Old: old, New: v.val})
}

func (in *Interp) callMethod(f *Field, args []Value) Value {
	x, base := in.evalNamed(f.X)
	obj := in.object(x, base, "call "+base+"."+f.Name+"()")
	m, ok := obj.Class.Methods[f.Name]
	if !ok || isConstructor(m) {
		in.failf("class %s has no method %s", obj.Class.Name, f.Name)
	}
	return in.call(m, obj, args)
}
