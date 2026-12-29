package spec_test

import (
	"fmt"
	"strings"
	"testing"
)

// Every binary operator applied to every pair of types. A pair either gives
// the result listed here or is a runtime error; == and != work on all pairs.
func TestEveryOperatorOnEveryType(t *testing.T) {
	// In each case `a` is the left operand and `b` the right one
	values := []struct{ kind, a, b string }{
		{"int", "7", "2"},
		{"float", "7.5", "2.5"},
		{"bool", "true", "false"},
		{"string", `"b"`, `"a"`},
		{"bytes", `bytes("b")`, `bytes("a")`},
		{"null", "if (false) {}", "if (false) {}"},
		{"array", "[1]", "[2]"},
		{"hash", `{"x": 1}`, `{"y": 2}`},
		{"function", "fn() {}", "fn(x) {}"},
	}
	operators := []string{"+", "-", "*", "/", "%", "<", "<=", ">", ">=", "==", "!="}

	results := map[string]string{}
	// expect lists one result per operator, "" meaning not supported
	expect := func(left, right string, byOperator ...string) {
		for i, result := range byOperator {
			if result != "" {
				results[left+" "+operators[i]+" "+right] = result
			}
		}
	}
	//                  +           -          *            /           %    <        <=       >       >=
	expect("int", "int", "9", "5", "14", "3", "1", "false", "false", "true", "true")
	expect("int", "float", "9.500000", "4.500000", "17.500000", "2.800000", "", "false", "false", "true", "true")
	expect("float", "int", "9.500000", "5.500000", "15.000000", "3.750000", "", "false", "false", "true", "true")
	expect("float", "float", "10.000000", "5.000000", "18.750000", "3.000000", "", "false", "false", "true", "true")
	expect("string", "string", "ba", "", "", "", "", "false", "false", "true", "true")
	expect("bytes", "bytes", "bytes(ba)", "", "", "", "", "false", "false", "true", "true")
	expect("array", "array", "[1, 2]")

	for _, left := range values {
		for _, right := range values {
			for _, op := range operators {
				name := left.kind + " " + op + " " + right.kind
				src := fmt.Sprintf("a = %s\nb = %s\nprint(a %s b)", left.a, right.b, op)

				want, supported := results[name]
				if op == "==" || op == "!=" {
					// The two operands always differ, except for null
					equal := left.kind == "null" && right.kind == "null"
					want, supported = fmt.Sprint(equal == (op == "==")), true
				}

				got, err := execute(t, src)
				got = strings.TrimSuffix(got, "\n")
				switch {
				case supported && err != nil:
					t.Errorf("%s: unexpected error: %s", name, err)
				case supported && got != want:
					t.Errorf("%s: got %q, want %q", name, got, want)
				case !supported && err == nil:
					t.Errorf("%s: got %q, want an error", name, got)
				case !supported && !strings.HasPrefix(err.Error(), "runtime error: "):
					t.Errorf("%s: got %q, want a runtime error", name, err)
				}
			}
		}
	}
}

// Every value is equal to itself, apart from the float NaN
func TestEveryTypeEqualsItself(t *testing.T) {
	for _, value := range []string{"1", "1.5", "true", `"a"`, `bytes("a")`, "if (false) {}",
		"[1]", `{"x": 1}`, "fn() {}", "len"} {
		got, err := execute(t, fmt.Sprintf("a = %s\nprint(a == a, a != a)", value))
		if err != nil || got != "truefalse\n" {
			t.Errorf("%s: got %q, %v", value, got, err)
		}
	}
}

// Prefix operators on every type
func TestEveryPrefixOperator(t *testing.T) {
	tests := []struct{ value, not, minus string }{
		{"7", "false", "-7"},
		{"0", "false", "0"},
		{"7.5", "false", "-7.500000"},
		{"true", "false", ""},
		{"false", "true", ""},
		{`""`, "false", ""},
		{`bytes("")`, "false", ""},
		{"if (false) {}", "true", ""},
		{"[]", "false", ""},
		{"{}", "false", ""},
		{"fn() {}", "false", ""},
	}

	for _, tt := range tests {
		got, err := execute(t, fmt.Sprintf("a = %s\nprint(!a)", tt.value))
		if err != nil || got != tt.not+"\n" {
			t.Errorf("!%s: got %q, %v, want %q", tt.value, got, err, tt.not)
		}

		got, err = execute(t, fmt.Sprintf("a = %s\nprint(-a)", tt.value))
		if tt.minus == "" {
			if err == nil {
				t.Errorf("-%s: got %q, want an error", tt.value, got)
			}
		} else if err != nil || got != tt.minus+"\n" {
			t.Errorf("-%s: got %q, %v, want %q", tt.value, got, err, tt.minus)
		}
	}
}
