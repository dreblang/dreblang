package math

import (
	"math"
	"testing"

	"github.com/dreblang/dreblang/object"
)

func TestFunctions(t *testing.T) {
	f := func(v float64) object.Object { return &object.Float{Value: v} }
	i := func(v int64) object.Object { return &object.Integer{Value: v} }

	tests := []struct {
		name string
		fn   object.BuiltinFunction
		args []object.Object
		want float64
	}{
		{"ceil", ceil, []object.Object{f(1.2)}, 2},
		{"floor", floor, []object.Object{f(1.8)}, 1},
		{"sin", sin, []object.Object{f(0.5)}, math.Sin(0.5)},
		{"cos", cos, []object.Object{f(0.5)}, math.Cos(0.5)},
		{"tan", tan, []object.Object{f(0.5)}, math.Tan(0.5)},
		{"asin", asin, []object.Object{f(0.5)}, math.Asin(0.5)},
		{"acos", acos, []object.Object{f(0.5)}, math.Acos(0.5)},
		{"atan", atan, []object.Object{i(1)}, math.Atan(1)},
		{"sinh", sinh, []object.Object{f(0.5)}, math.Sinh(0.5)},
		{"cosh", cosh, []object.Object{f(0.5)}, math.Cosh(0.5)},
		{"tanh", tanh, []object.Object{f(0.5)}, math.Tanh(0.5)},
		{"asinh", asinh, []object.Object{f(0.5)}, math.Asinh(0.5)},
		{"acosh", acosh, []object.Object{f(1.5)}, math.Acosh(1.5)},
		{"atanh", atanh, []object.Object{f(0.5)}, math.Atanh(0.5)},
		{"loge", loge, []object.Object{f(2)}, math.Log(2)},
		{"log2", log2, []object.Object{f(8)}, 3},
		{"log10", log10, []object.Object{f(100)}, 2},
		{"log", log, []object.Object{f(8), i(2)}, 3},
		{"pow", pow, []object.Object{i(2), i(3)}, 8},
		{"exp", exp, []object.Object{f(1)}, math.E},
		{"exp", exp, []object.Object{i(0)}, 1},
		{"deg2rad", deg2rad, []object.Object{i(180)}, math.Pi},
		{"rad2deg", rad2deg, []object.Object{f(math.Pi)}, 180},
	}

	for _, tt := range tests {
		got, ok := tt.fn(tt.args...).(*object.Float)
		if !ok || math.Abs(got.Value-tt.want) > 1e-9 {
			t.Errorf("%s = %v, want %v", tt.name, got, tt.want)
		}
		// a value of the wrong type gives null
		bad := []object.Object{object.True, object.True}[:len(tt.args)]
		if result := tt.fn(bad...); result != object.NullObject {
			t.Errorf("%s(true) = %s, want null", tt.name, result.Inspect())
		}
	}
}

func TestIntegersAndLoad(t *testing.T) {
	seven := &object.Integer{Value: 7}
	if ceil(seven) != seven || floor(seven) != seven {
		t.Errorf("ceil and floor should return integers unchanged")
	}
	if got := fact(&object.Integer{Value: 20}).Inspect(); got != "2432902008176640000" {
		t.Errorf("fact(20) = %s", got)
	}
	if fact(object.True) != object.NullObject {
		t.Errorf("fact(true) should be null")
	}
	if Load().GetMember("PI").Type() != object.FloatObj {
		t.Errorf("math.PI is missing")
	}
}
