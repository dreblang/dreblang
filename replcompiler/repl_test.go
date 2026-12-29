package replcompiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestSession(t *testing.T) {
	input := []string{
		`let x = 5`,
		``,
		`x + 1`,
		`let = 1`,
		`missing`,
		`1 / 0`,
		`f = fn() { x }`,
		`f()`,
	}
	var out bytes.Buffer
	Start(strings.NewReader(strings.Join(input, "\n")), &out)

	for _, want := range []string{
		"5\n", "null\n", "6\n", "expected next token", "Compilation failed", "division by zero",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output is missing %q:\n%s", want, out.String())
		}
	}
}
