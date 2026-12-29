package spec_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/dreblang/dreblang/lib/http"
	"github.com/dreblang/dreblang/lib/math"
	"github.com/dreblang/dreblang/object"
)

// A new keyword, builtin, method or library member fails this test until one
// of the programs in testdata uses it
func TestProgramsUseEveryFeature(t *testing.T) {
	var corpus strings.Builder
	for _, src := range programs(t) {
		for _, line := range strings.Split(src, "\n") {
			code, _, _ := strings.Cut(line, "//")
			corpus.WriteString(code + "\n")
		}
	}

	var patterns []string
	for _, keyword := range []string{"fn", "let", "true", "false", "if", "else", "return",
		"loop", "scope", "export", "load", "iter", "over", "class"} {
		patterns = append(patterns, `\b`+keyword+`\b`)
	}
	for _, builtin := range object.Builtins {
		patterns = append(patterns, `\b`+builtin.Name+`\(`)
	}
	// String and bytes members
	for _, member := range []string{"length", "sub", "upper", "lower", "replace", "strip",
		"split", "starts_with", "ends_with"} {
		patterns = append(patterns, `\.`+member+`\b`)
	}
	for name := range math.Load().Exports {
		patterns = append(patterns, `math(\.|::)`+name+`\b`)
	}
	for name := range http.Load().Exports {
		// createServer is exercised by the httpserver package
		if name != "createServer" {
			patterns = append(patterns, `http(\.|::)`+name+`\b`)
		}
	}

	for _, pattern := range patterns {
		if !regexp.MustCompile(pattern).MatchString(corpus.String()) {
			t.Errorf("no program in testdata matches %s", pattern)
		}
	}
}
