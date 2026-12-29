package math

import (
	"testing"

	"github.com/dreblang/dreblang/object"
)

func TestBadArgumentsReturnErrors(t *testing.T) {
	calls := map[string]object.Object{
		"ceil()":   ceil(),
		"floor()":  floor(),
		"fact()":   fact(),
		"fact(-1)": fact(&object.Integer{Value: -1}),
		"fact(50)": fact(&object.Integer{Value: 50}),
	}
	for name, result := range calls {
		if result.Type() != object.ErrorObj {
			t.Errorf("%s: got %s, want an error", name, result.Inspect())
		}
	}
}
