package pseudo

import "strings"

// construct creates an instance of cls. Field initializers run first; then
// the constructor (the method named like the class) runs with args. A class
// without a constructor takes its fields as optional positional arguments,
// in declaration order.
func (in *Interp) construct(cls *ClassDecl, args []Value) Value {
	in.objects++
	obj := &Object{Class: cls, fields: map[string]*variable{}, ID: in.objects}
	for _, d := range cls.AllFields() {
		for _, f := range d.Vars {
			typ := d.Type
			var val Value
			if f.Init != nil {
				val = in.coerce(in.eval(f.Init), &typ, f.Name)
			}
			obj.fields[f.Name] = &variable{val: val, typ: &typ}
		}
	}
	in.initObject(cls, obj, args)
	return obj
}

// initObject runs the constructor of cls on obj, which is an instance of
// cls or of a subclass ("super(…)" in a subclass constructor). Without a
// constructor, the arguments are assigned to the fields of cls and its
// superclasses in declaration order.
func (in *Interp) initObject(cls *ClassDecl, obj *Object, args []Value) {
	if ctor, ok := cls.Methods[cls.Name]; ok {
		in.call(ctor, obj, args)
		return
	}
	var order []string
	for _, d := range cls.AllFields() {
		for _, f := range d.Vars {
			order = append(order, f.Name)
		}
	}
	if len(args) > len(order) {
		in.failf("%s has %d fields, got %d constructor arguments", cls.Name, len(order), len(args))
	}
	for i, a := range args {
		v := obj.fields[order[i]]
		v.val = in.coerce(a, v.typ, order[i])
	}
}

// superclass returns the superclass of the class whose method is running.
func (in *Interp) superclass() *ClassDecl {
	f := in.top()
	if f.fn == nil || f.fn.Class == nil {
		in.failf("super used outside of a method")
	}
	if f.fn.Class.Super == nil {
		in.failf("class %s has no superclass", f.fn.Class.Name)
	}
	return f.fn.Class.Super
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

// callMethod calls x.method(args), or super.method(args): the superclass's
// method on the current object.
func (in *Interp) callMethod(f *Field, args []Value) Value {
	if id, ok := f.X.(*Ident); ok && id.Name == "super" && in.top().this != nil {
		cls := in.superclass()
		m := cls.Method(f.Name)
		if m == nil {
			in.failf("class %s has no method %s", cls.Name, f.Name)
		}
		return in.call(m, in.top().this, args)
	}
	x, base := in.evalNamed(f.X)
	obj := in.object(x, base, "call "+base+"."+f.Name+"()")
	m := obj.Class.Method(f.Name)
	if m == nil {
		in.failf("class %s has no method %s", obj.Class.Name, f.Name)
	}
	return in.call(m, obj, args)
}
