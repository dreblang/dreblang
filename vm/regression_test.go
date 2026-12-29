package vm

import (
	"strings"
	"testing"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/parser"
)

// run compiles and executes src, returning the value of its last statement
func run(t *testing.T, src string) (string, error) {
	t.Helper()

	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return "", errorList(p.Errors())
	}

	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		return "", err
	}

	machine := New(comp.Bytecode())
	if err := machine.Run(); err != nil {
		return "", err
	}
	return machine.LastPoppedStackElem().Inspect(), nil
}

type errorList []string

func (e errorList) Error() string { return strings.Join(e, "; ") }

func TestRegressionValues(t *testing.T) {
	tests := []struct{ src, want string }{
		// stack balance
		{`i = 0; loop (i < 9000) { let y = i; i = i + 1 }; i`, "9000"},
		{`f = fn(arr, k) { arr[0] = 9; k }; f([1], 5)`, "5"},
		{`f = fn() { i = 0; loop (i < 2) { i = i + 1 } }; f()`, "null"},
		{`f = fn() { let a = 1 }; f()`, "null"},
		{`i = 0; v = if (true) { loop (i < 1) { i = i + 1 } }; v`, "null"},
		{`v = if (true) {}; v`, "null"},
		{`f = fn(k) { if (true) {}; k }; f(4)`, "4"},
		{`f = fn() { n = 0; iter i over [1, 2, 3] { n = n + i }; n }; f()`, "6"},

		// scoping
		{`let x = 10; let f = fn(x) { x }; f(1)`, "1"},
		{`let x = 10; let f = fn() { let x = 1; x }; f(); x`, "10"},
		{`let x = 10; f = fn() { let x = x + 1; x }; [f(), x]`, "[11, 10]"},
		{`x = 1; f = fn() { x = 2 }; f(); x`, "2"},
		{`f = fn(string) { string }; f("a")`, "a"},
		{`let len = 5; f = fn() { len }; f()`, "5"},
		{`let len = 5; n = 0; iter i over [1, 2] { n = n + i }; n + len`, "8"},

		// constants
		{`let a = 1; let b = 1.0; b / 2`, "0.500000"},
		{`let a = 2.0; 7 / 2`, "3"},

		// closures share variables
		{`c = fn() { let n = 0; inc = fn() { n = n + 1 }; inc(); inc(); n }; c()`, "2"},
		{`mk = fn() { let v = 0; [fn(x) { v = x }, fn() { v }] }; p = mk(); p[0](5); p[1]()`, "5"},
		{`o = fn() { let r = fn(n) { if (n == 0) { 0 } else { r(n - 1) } }; r(3) }; o()`, "0"},
		{`mk = fn() { let v = 1; let get = fn() { v }; v = 2; get }; a = mk(); mk(); a()`, "2"},
		{`mk = fn(x) { fn() { fn() { x = x + 1 } } }; g = mk(1)(); g(); g()`, "3"},
		{`scope s { let n = 0; let inc = fn() { n = n + 1 }; export inc }; s::inc(); s::inc()`, "2"},

		{`f = fn() { let v = 3; scope s { g = fn() { v }; export g }; s::g() }; f()`, "3"},
		{`f = fn(v) { class A { get = fn() { v }; export get }; A().get() }; f(8)`, "8"},

		// language features
		{`"a" != "b"`, "true"},
		{`f = fn() { n = 0; iter x over [1, 2] { n = n + x }; n }; f()`, "3"},
		{`if (true) { class A { a = 7; export a }; A().a }`, "7"},
		{`a = b = 5; [a, b]`, "[5, 5]"},
		{`x = 0; if (x > 0) { 1 } else if (x < 0) { 2 } else { 3 }`, "3"},
		{"a = [1, // one\n// two\n2]; a", "[1, 2]"},
		{`a = [1]; b = a + [2]; c = b + [3]; d = b + [4]; c`, "[1, 2, 3]"},
		{`[[1, [2]] == [1, [2]], {1: 2} != {1: 2}]`, "[true, false]"},
		{`f = fn() {}; g = fn() {}; [f == f, f == g, len == len]`, "[true, false, true]"},
		{`s = ""; iter c over "abc" { s = c + s }; s`, "cba"},
		{`a = [1, 2, 3]; [a[1, 10], a[-10,], a[2, 1], a[,, 9223372036854775807]]`, "[[2, 3], [1, 2, 3], [], [1]]"},
		{`h = {"a": 1}; if (h.missing) { 1 } else { 2 }`, "2"},
		{`return 5; 6`, "5"},
		{`010 + 09`, "19"},
		{"\"a\nb\"", "a\nb"},
		{`'say "hi" \'there\''`, `say "hi" 'there'`},
		{"`a\\`", `a\`},
		{`if (false) { let z = 1 }; z`, "null"},
	}

	for _, tt := range tests {
		got, err := run(t, tt.src)
		if err != nil {
			t.Errorf("%q: unexpected error: %s", tt.src, err)
		} else if got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.src, got, tt.want)
		}
	}
}

func TestRegressionErrors(t *testing.T) {
	locals := "f = fn() {"
	for i := 0; i < 300; i++ {
		locals += " let v" + strings.Repeat("a", i+1) + " = 1;"
	}
	locals += " }"

	tests := []struct{ src, want string }{
		{`1 / 0`, "division by zero"},
		{`1 % 0`, "division by zero"},
		{`let x = x`, "undefined variable x"},
		{`y = y + 1`, "undefined variable y"},
		{`nope[0] = 1`, "undefined variable nope"},
		{`len = 1`, "cannot assign to builtin len"},
		{`1 = 2`, "cannot assign"},
		{`let = 5`, "expected next token"},
		{`let x 5`, "expected next token"},
		{`fn() {`, "expected }"},
		{`a = [1]; a[-10] = 1`, "index out of bounds"},
		{`[1]["x"]`, "index must be an Integer"},
		{`[1, 2][0, 2, 0]`, "slice step must be positive"},
		{`"abc".sub(10)`, "out of range"},
		{`"abc".split(1)`, "Invalid arguments"},
		{`"abc".starts_with(1)`, "Invalid arguments"},
		{`bytes("abc").sub(2, 1)`, "out of range"},
		{`5.5 % 2`, "type mismatch: Float % Integer"},
		{`int("abc")`, "Conversion to int failed"},
		{`1 .missing`, "No member named [missing]"},
		{`99999999999999999999`, "out of range"},
		{`"abc`, "unterminated string"},
		{`"\q"`, "invalid escape"},
		{`f = fn() { f() }; f()`, "overflow"},
		{locals, "program too large"},
	}

	for _, tt := range tests {
		_, err := run(t, tt.src)
		if err == nil {
			t.Errorf("%.40q: expected an error containing %q", tt.src, tt.want)
		} else if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%.40q: got error %q, want %q", tt.src, err, tt.want)
		}
	}
}
