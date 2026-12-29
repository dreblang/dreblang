package object

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dreblang/dreblang/token"
)

func str(s string) *String   { return &String{Value: s} }
func num(i int64) *Integer   { return &Integer{Value: i} }
func flt(f float64) *Float   { return &Float{Value: f} }
func byt(s string) *Bytes    { return &Bytes{Value: []byte(s)} }
func arr(o ...Object) *Array { return &Array{Elements: o} }
func dict(key string, value Object) *Hash {
	h := &Hash{Pairs: map[HashKey]HashPair{}}
	h.SetMember(key, value)
	return h
}

func allObjects() []Object {
	builtin := &Builtin{Fn: func(args ...Object) Object { return nil }}
	return []Object{
		num(1), flt(1.5), True, False, NullObject, str("s"), byt("b"),
		arr(num(1)), dict("a", num(1)),
		&Closure{}, &CompiledFunction{}, builtin, &MemberFn{},
		&Error{Message: "boom"}, &ReturnValue{Value: num(1)},
		&Scope{Name: "s"}, &Cell{Value: num(1)},
	}
}

func TestCommonMethods(t *testing.T) {
	for _, o := range allObjects() {
		if o.Type() == "" || o.Inspect() == "" {
			t.Errorf("%T: empty Type or Inspect", o)
		}
		_ = o.String()
		if o.GetMember("no_such_member").Type() != ErrorObj {
			t.Errorf("%T: GetMember of a missing name should be an error", o)
		}
		switch o.(type) {
		case *Hash, *Cell:
		default:
			if o.SetMember("x", num(1)).Type() != ErrorObj {
				t.Errorf("%T: SetMember should be an error", o)
			}
		}
		if o.Equals(&Scope{}) {
			t.Errorf("%T: should not equal an unrelated scope", o)
		}
		if op, ok := o.(InfixOperatorObject); ok {
			if op.InfixOperation("?", num(1)).Type() != ErrorObj {
				t.Errorf("%T: unknown operator should be an error", o)
			}
		}
	}
}

func TestEquals(t *testing.T) {
	closure := &Closure{}
	equal := [][2]Object{
		{num(1), flt(1)}, {flt(1), num(1)}, {flt(2), flt(2)}, {num(2), num(2)},
		{True, True}, {NullObject, NullObject}, {str("a"), str("a")}, {byt("a"), byt("a")},
		{arr(num(1)), arr(num(1))}, {dict("a", num(1)), dict("a", num(1))},
		{closure, closure}, {&Error{Message: "x"}, &Error{Message: "x"}},
		{&ReturnValue{Value: num(1)}, num(1)}, {&Cell{Value: num(1)}, num(1)},
	}
	for _, pair := range equal {
		if !pair[0].Equals(pair[1]) {
			t.Errorf("%s should equal %s", pair[0].Inspect(), pair[1].Inspect())
		}
	}

	different := [][2]Object{
		{arr(num(1)), arr(num(2))}, {arr(num(1)), arr()},
		{dict("a", num(1)), dict("b", num(1))}, {dict("a", num(1)), dict("a", num(2))},
	}
	for _, pair := range different {
		if pair[0].Equals(pair[1]) {
			t.Errorf("%s should not equal %s", pair[0].Inspect(), pair[1].Inspect())
		}
	}
}

func TestInfixOperations(t *testing.T) {
	tests := []struct {
		left  InfixOperatorObject
		op    string
		right Object
		want  string
	}{
		{True, token.Equal, True, "true"},
		{True, token.Equal, num(1), "false"},
		{True, token.NotEqual, False, "true"},
		{True, token.NotEqual, num(1), "true"},
		{NullObject, token.Equal, NullObject, "true"},
		{NullObject, token.Equal, num(1), "false"},
		{NullObject, token.NotEqual, NullObject, "false"},
		{NullObject, token.NotEqual, num(1), "true"},
		{byt("a"), token.Plus, byt("b"), "bytes(ab)"},
		{byt("a"), token.LessThan, byt("b"), "true"},
		{byt("a"), token.LessOrEqual, byt("a"), "true"},
		{byt("a"), token.GreaterThan, byt("b"), "false"},
		{byt("a"), token.GreaterOrEqual, byt("b"), "false"},
		{byt("a"), token.Equal, byt("a"), "true"},
		{byt("a"), token.Equal, num(1), "false"},
		{str("a"), token.Plus, str("b"), "ab"},
		{str("a"), token.LessThan, str("b"), "true"},
		{str("a"), token.LessOrEqual, str("a"), "true"},
		{str("a"), token.GreaterThan, str("b"), "false"},
		{str("a"), token.GreaterOrEqual, str("b"), "false"},
		{str("a"), token.Equal, num(1), "false"},
		{str("a"), token.NotEqual, num(1), "true"},
		{num(1), token.Equal, str("a"), "false"},
		{num(1), token.NotEqual, str("a"), "true"},
		{num(1), token.LessThan, flt(2), "true"},
		{num(1), token.Minus, flt(2), "-1.000000"},
		{num(1), token.Slash, num(0), "ERROR: division by zero"},
	}
	for _, tt := range tests {
		if got := tt.left.InfixOperation(tt.op, tt.right).Inspect(); got != tt.want {
			t.Errorf("%s %s %s = %q, want %q", tt.left.Inspect(), tt.op, tt.right.Inspect(), got, tt.want)
		}
	}
}

func call(t *testing.T, obj Object, name string, args ...Object) Object {
	t.Helper()
	member, ok := obj.GetMember(name).(*MemberFn)
	if !ok {
		t.Fatalf("%s is not a member function of %s", name, obj.Type())
	}
	return member.Fn(member.Obj, args...)
}

func TestStringAndBytesMembers(t *testing.T) {
	tests := []struct {
		obj  Object
		name string
		args []Object
		want string
	}{
		{str("hello"), "sub", nil, "hello"},
		{str("hello"), "sub", []Object{num(1)}, "ello"},
		{str("hello"), "sub", []Object{num(1), num(3)}, "el"},
		{str("hello"), "upper", nil, "HELLO"},
		{str("HI"), "lower", nil, "hi"},
		{str("aa"), "replace", []Object{str("a"), str("b")}, "bb"},
		{str(" a \n"), "strip", nil, "a"},
		{str("a b"), "split", nil, "[a, b]"},
		{str("a,b"), "split", []Object{str(",")}, "[a, b]"},
		{str("abc"), "starts_with", []Object{str("ab")}, "true"},
		{str("abc"), "starts_with", []Object{str("abcd")}, "false"},
		{str("abc"), "ends_with", []Object{str("bc")}, "true"},
		{str("abc"), "ends_with", []Object{str("abcd")}, "false"},
		{byt("hello"), "sub", nil, "bytes(hello)"},
		{byt("hello"), "sub", []Object{num(1)}, "bytes(ello)"},
		{byt("hello"), "sub", []Object{num(1), num(3)}, "bytes(el)"},
		{byt("abc"), "starts_with", []Object{byt("ab")}, "true"},
		{byt("abc"), "starts_with", []Object{byt("abcd")}, "false"},
		{byt("abc"), "ends_with", []Object{byt("bc")}, "true"},
		{byt("abc"), "ends_with", []Object{byt("abcd")}, "false"},
	}
	for _, tt := range tests {
		if got := call(t, tt.obj, tt.name, tt.args...).Inspect(); got != tt.want {
			t.Errorf("%s.%s = %q, want %q", tt.obj.Inspect(), tt.name, got, tt.want)
		}
	}
}

func TestMembersRejectBadArguments(t *testing.T) {
	three := []Object{num(1), num(2), num(3)}
	for _, obj := range []Object{str("abc"), byt("abc")} {
		names := []string{"sub", "starts_with", "ends_with"}
		if obj.Type() == StringObj {
			names = append(names, "upper", "lower", "replace", "strip", "split")
		}
		for _, name := range names {
			if got := call(t, obj, name, three...); got.Type() != ErrorObj {
				t.Errorf("%s.%s with three arguments = %s", obj.Type(), name, got.Inspect())
			}
		}
		for _, bad := range [][]Object{{num(9)}, {num(-1)}, {num(0), num(9)}} {
			if got := call(t, obj, "sub", bad...); got.Type() != ErrorObj {
				t.Errorf("%s.sub out of range = %s", obj.Type(), got.Inspect())
			}
		}
		for _, name := range []string{"starts_with", "ends_with"} {
			if got := call(t, obj, name, num(1)); got.Type() != ErrorObj {
				t.Errorf("%s.%s(1) = %s", obj.Type(), name, got.Inspect())
			}
		}
	}
}

func TestLengthHashKeyNativeAndJSON(t *testing.T) {
	for _, o := range []Object{str("ab"), byt("ab"), arr(num(1), num(2))} {
		if got := o.GetMember("length").Inspect(); got != "2" {
			t.Errorf("%s length = %s", o.Type(), got)
		}
	}
	hash := dict("a", num(1))
	if hash.GetMember("length").Inspect() != "1" || hash.GetMember("a").Inspect() != "1" {
		t.Errorf("unexpected hash members")
	}
	if True.HashKey() == False.HashKey() {
		t.Errorf("true and false share a hash key")
	}
	scope := &Scope{Exports: map[string]Object{"x": num(1)}}
	if scope.GetMember("x").Inspect() != "1" || scope.Native() != nil {
		t.Errorf("unexpected scope behaviour")
	}
	if NewError("n%d", 1).Message != "n1" {
		t.Errorf("NewError did not format")
	}

	for _, o := range []Object{num(1), flt(1), True, NullObject, str("s"), byt("b"), arr(num(1)), hash, &Error{Message: "e"}, &MemberFn{}} {
		native, ok := o.(NativeObject)
		if !ok {
			t.Errorf("%T is not a NativeObject", o)
			continue
		}
		_ = native.Native()
	}

	cell := &Cell{Value: hash}
	cell.SetMember("b", num(2))
	if len(hash.Pairs) != 2 {
		t.Errorf("Cell.SetMember did not reach the value")
	}

	for want, o := range map[string]Object{
		`1`: num(1), `1.5`: flt(1.5), `true`: True, `null`: NullObject, `"s"`: str("s"),
		`[1]`: arr(num(1)), `{}`: &Hash{Pairs: map[HashKey]HashPair{}},
		`{"a":1}`: dict("a", num(1)),
	} {
		got, err := json.Marshal(o)
		if err != nil || string(got) != want {
			t.Errorf("json of %s = %s, %v; want %s", o.Inspect(), got, err, want)
		}
	}
	if !strings.HasPrefix(hash.Inspect(), "{") {
		t.Errorf("hash Inspect = %s", hash.Inspect())
	}
}

func TestBuiltinFunctions(t *testing.T) {
	builtins := map[string]BuiltinFunction{}
	for _, b := range Builtins {
		builtins[b.Name] = b.Builtin.Fn
	}

	tests := []struct {
		name string
		args []Object
		want string
	}{
		{"int", []Object{num(1)}, "1"},
		{"int", []Object{flt(1.9)}, "1"},
		{"int", []Object{str("12")}, "12"},
		{"int", []Object{str("x")}, "ERROR: Conversion to int failed!"},
		{"float", []Object{num(1)}, "1.000000"},
		{"float", []Object{flt(1.5)}, "1.500000"},
		{"float", []Object{str("2.5")}, "2.500000"},
		{"float", []Object{str("x")}, "ERROR: Conversion to float failed!"},
		{"string", []Object{num(7)}, "7"},
		{"bytes", []Object{str("ab")}, "bytes(ab)"},
		{"bytes", []Object{num(1)}, "ERROR: couldn't convert to bytes!"},
	}
	for _, tt := range tests {
		if got := builtins[tt.name](tt.args...).Inspect(); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, got, tt.want)
		}
	}

	for _, name := range []string{"len", "int", "float", "string", "bytes"} {
		if builtins[name]().Type() != ErrorObj {
			t.Errorf("%s with no arguments should be an error", name)
		}
	}
	for _, name := range []string{"int", "float"} {
		if builtins[name](True).Type() != ErrorObj {
			t.Errorf("%s(true) should be an error", name)
		}
	}
	if builtins["print"](str("")) != nil {
		t.Errorf("print should return nothing")
	}
}
