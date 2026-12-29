package spec_test

import (
	"path/filepath"
	"strings"
	"testing"
)

type failure struct{ src, want string }

// Each program must fail, at the stated stage and for the stated reason
func TestErrors(t *testing.T) {
	stages := map[string][]failure{
		"parse error": {
			{`let = 5`, "expected next token to be Identifier"},
			{`let x 5`, "expected next token to be ="},
			{`if true {}`, "expected next token to be ("},
			{`if (true) print(1)`, "expected next token to be {"},
			{`if (true) {} else print(1)`, "expected next token to be {"},
			{`loop true {}`, "expected next token to be ("},
			{`fn x() {}`, "expected next token to be ("},
			{`fn(a,) {}`, "expected next token to be Identifier"},
			{`fn(1) {}`, "expected next token to be Identifier"},
			{`fn() {`, "expected }"},
			{`scope {}`, "expected next token to be Identifier"},
			{`class {}`, "expected next token to be Identifier"},
			{`load "math"`, "expected next token to be Identifier"},
			{`export 1`, "expected next token to be Identifier"},
			{`iter 1 over [] {}`, "expected next token to be Identifier"},
			{`iter x [1] {}`, "expected next token to be Over"},
			{`iter x {}`, "expected next token to be Over"},
			{`(1 + 2`, "expected next token to be )"},
			{`[1, 2`, "expected next token to be ]"},
			{`[1, 2,]`, "no prefix parse function"}, // though {1: 2,} is allowed
			{`{1 2}`, "expected next token to be :"},
			{`return;`, "no prefix parse function for ;"},
			{`x = scope s {}`, "no prefix parse function for Scope"},
			{`1 && 2`, "illegal token: &"},
			{`1 || 2`, "illegal token: |"},
			{`@`, "illegal token: @"},
			{`"abc`, "unterminated string"},
			{"`abc", "unterminated string"},
			{`"\q"`, "invalid escape"},
			{`99999999999999999999`, "integer 99999999999999999999 is out of range"},
			{strings.Repeat("9", 400) + `.0`, "is out of range"},
		},
		"compile error": {
			{`x`, "undefined variable x"},
			{`null`, "undefined variable null"},
			{`let x = x`, "undefined variable x"},
			{`y = y + 1`, "undefined variable y"},
			{`nope[0] = 1`, "undefined variable nope"},
			{`export nope`, "undefined variable nope"},
			{`math.PI`, "undefined variable math"}, // needs load
			{`f = fn() { g() }; g = fn() {}`, "undefined variable g"},
			{`if (false) { later }; later = 1`, "undefined variable later"},
			{`load nothing`, "failed to load module nothing"},
			{`load cycle_a`, "circular load"},
			{`load broken`, "parse error"},
			{`len = 1`, "cannot assign to builtin len"},
			{`1 = 2`, "cannot assign to this expression"},
			{`f() = 2`, "cannot assign to this expression"},
			{`a = 1; a + 1 = 2`, "cannot assign to"},
			{`scope s {}; s::x = 1`, "cannot assign to"},
		},
		"runtime error": {
			{`1 / 0`, "division by zero"},
			{`1 % 0`, "division by zero"},
			{`5.5 % 2`, "type mismatch: Float % Integer"},
			{`1 + "a"`, "type mismatch: Integer + String"},
			{`-true`, "unsupported type for negation: Boolean"},
			{`-"a"`, "unsupported type for negation: String"},
			{`5()`, "calling non-function"},
			{`fn(a, b) {}(1)`, "wrong number of arguments: want=2, got=1"},
			{`fn() {}(1)`, "wrong number of arguments: want=0, got=1"},
			{`class C {}; C(1)`, "wrong number of arguments: want=0, got=1"},
			{`f = fn() { f() }; f()`, "overflow"},

			{`5[0]`, "index operator not supported: Integer"},
			{`[1]["x"]`, "index must be an Integer, got String"},
			{`[1][1.5]`, "index must be an Integer, got Float"},
			{`"ab"["a"]`, "index must be an Integer"},
			{`[1]["a", 1]`, "index must be an Integer"},
			{`[1][0, "a"]`, "index must be an Integer"},
			{`[1][0, 1, "a"]`, "index must be an Integer"},
			{`[1, 2][0, 2, 0]`, "slice step must be positive"},
			{`"ab"[,, -1]`, "slice step must be positive"},
			{`{}[[1]]`, "unusable as hash key: Array"},
			{`{[1]: 2}`, "unusable as hash key: Array"},
			{`h = {}; h[{}] = 1`, "unusable as hash key: Hash"},
			{`{bytes("a"): 1}`, "unusable as hash key: Bytes"},
			{`{}[0, 1]`, "cannot slice a hash"},
			{`h = {}; h[0, 1] = 1`, "Cannot assign range"},
			{`a = [1]; a[0, 1] = 2`, "Cannot assign range"},
			{`a = [1]; a[1] = 2`, "index out of bounds"},
			{`a = [1]; a[-10] = 2`, "index out of bounds"},
			{`a = [1]; a["x"] = 2`, "index must be an Integer"},
			{`s = "ab"; s[0] = "c"`, "index set operator not supported: String"},

			{`1 .missing`, "No member named [missing]"},
			{`[1].missing`, "No member named [missing]"},
			{`"a".missing`, "No member named [missing]"},
			{`bytes("a").upper`, "No member named [upper]"},
			{`true.x = 1`, "No member named [x]"},
			{`x = "a"; x.length = 2`, "No member named [length]"},
			{`scope s { let hidden = 1 }; s::hidden`, "No member named [hidden]"},
			{`class C { a = 1; export a }; C().a = 2`, "No member named [a]"},
			{`load math; math.exp(1)`, "No member named [exp]"},
			{`load math; math.pow(1, 2)`, "No member named [pow]"},
			{`load math; math.fact(21)`, "fact argument must be between 0 and 20"},
			{`load math; math.fact(-1)`, "fact argument must be between 0 and 20"},
			{`load math; math.ceil()`, "wrong number of arguments to ceil"},
			{`load math; math.fact(1, 2)`, "wrong number of arguments to fact"},

			{`len()`, "wrong number of arguments. got=0"},
			{`len("a", "b")`, "wrong number of arguments. got=2"},
			{`len(1)`, "not supported, got Integer"},
			{`len({})`, "not supported, got Hash"},
			{`len(bytes("a"))`, "not supported, got Bytes"},
			{`iter x over 5 {}`, "not supported, got Integer"},
			{`iter x over {} {}`, "not supported, got Hash"},
			{`int()`, "wrong number of arguments"},
			{`int("abc")`, "Conversion to int failed"},
			{`int("1.5")`, "Conversion to int failed"},
			{`int([1])`, `argument to "int" not supported, got Array`},
			{`float([1])`, `argument to "float" not supported, got Array`},
			{`float()`, "wrong number of arguments"},
			{`float("x")`, "Conversion to float failed"},
			{`string()`, "wrong number of arguments"},
			{`bytes()`, "wrong number of arguments"},
			{`bytes(1)`, "couldn't convert to bytes"},

			{`"abc".sub(10)`, "out of range"},
			{`"abc".sub(-1)`, "out of range"},
			{`"abc".sub(2, 1)`, "out of range"},
			{`"abc".sub(0, 4)`, "out of range"},
			{`"abc".sub("a")`, "Invalid arguments"},
			{`"abc".sub(1, 2, 3)`, "Invalid arguments"},
			{`"abc".upper(1)`, "Invalid arguments"},
			{`"abc".lower(1)`, "Invalid arguments"},
			{`"abc".strip(1)`, "Invalid arguments"},
			{`"abc".replace("a")`, "Invalid arguments"},
			{`"abc".replace(1, 2)`, "Invalid arguments"},
			{`"abc".split(1)`, "Invalid arguments"},
			{`"abc".split("a", "b")`, "Invalid arguments"},
			{`"abc".starts_with(1)`, "Invalid arguments"},
			{`"abc".ends_with()`, "Invalid arguments"},
			{`bytes("abc").sub(10)`, "out of range"},
			{`bytes("abc").sub(2, 1)`, "out of range"},
			{`bytes("abc").sub("a")`, "Invalid arguments"},
			{`bytes("abc").starts_with("a")`, "Invalid arguments"},
			{`bytes("abc").ends_with()`, "Invalid arguments"},
		},
	}

	modules, err := filepath.Abs(filepath.Join("testdata", "modules"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DREB_PATH", modules)

	for stage, tests := range stages {
		t.Run(stage, func(t *testing.T) {
			for _, tt := range tests {
				_, err := execute(t, tt.src)
				switch {
				case err == nil:
					t.Errorf("%.60q: ran without error, want %q", tt.src, tt.want)
				case !strings.HasPrefix(err.Error(), stage+": "):
					t.Errorf("%.60q: got %q, want a %s", tt.src, err, stage)
				case !strings.Contains(err.Error(), tt.want):
					t.Errorf("%.60q: got %q, want %q", tt.src, err, tt.want)
				}
			}
		})
	}
}

// Output written before a runtime error is kept, and nothing after it runs
func TestRuntimeErrorStopsProgram(t *testing.T) {
	out, err := execute(t, `print("a"); 1 / 0; print("b")`)
	if err == nil || out != "a\n" {
		t.Errorf("got output %q and error %v", out, err)
	}
}
