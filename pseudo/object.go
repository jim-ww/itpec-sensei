package pseudo

func (in *Interp) thisField(name string) (Value, bool) { return nil, false }

func (in *Interp) setThisField(name string, val Value) bool { return false }

func (in *Interp) getField(x Value, field, name string) Value {
	in.failf("cannot read %s: classes are not supported", name)
	return nil
}

func (in *Interp) setField(f *Field, val Value) {
	in.failf("cannot assign %s: classes are not supported", f)
}

func (in *Interp) callMethod(f *Field, args []Value) Value {
	in.failf("cannot call %s: classes are not supported", f)
	return nil
}

func (in *Interp) construct(cls *ClassDecl, args []Value) Value {
	in.failf("cannot create %s: classes are not supported", cls.Name)
	return nil
}

func isConstructor(fn *FuncDecl) bool { return false }
