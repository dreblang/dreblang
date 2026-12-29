// Package spec_test describes the behaviour of the language with programs
// written in dreblang.
//
// Each testdata/*.dreb file states what it expects in comments:
//
//	print(1 + 1) // out: 2
//
// The `// out:` comments, read top to bottom, must equal the program's output
// line for line. A loop that prints several lines needs one comment per line.
package spec_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/parser"
	"github.com/dreblang/dreblang/vm"

	_ "github.com/dreblang/dreblang/lib/http"
	_ "github.com/dreblang/dreblang/lib/math"
)

// execute runs a program as dreblc does, returning everything it printed
func execute(t *testing.T, src string) (string, error) {
	t.Helper()

	// A file rather than a pipe, so that long output cannot block
	capture, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()

	stdout := os.Stdout
	os.Stdout = capture
	defer func() { os.Stdout = stdout }()

	runErr := interpret(src)

	if _, err := capture.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(capture)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), runErr
}

func interpret(src string) error {
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return fmt.Errorf("parse error: %s", strings.Join(p.Errors(), "; "))
	}

	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		return fmt.Errorf("compile error: %w", err)
	}

	if err := vm.New(comp.Bytecode()).Run(); err != nil {
		return fmt.Errorf("runtime error: %w", err)
	}
	return nil
}

func expectedOutput(src string) string {
	var out strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if _, want, ok := strings.Cut(line, "// out:"); ok {
			out.WriteString(strings.TrimPrefix(want, " ") + "\n")
		}
	}
	return out.String()
}

func programs(t *testing.T) map[string]string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("testdata", "*.dreb"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no test programs found: %v", err)
	}

	sources := map[string]string{}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		sources[strings.TrimSuffix(filepath.Base(file), ".dreb")] = string(src)
	}
	return sources
}

func TestPrograms(t *testing.T) {
	modules, err := filepath.Abs(filepath.Join("testdata", "modules"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DREB_PATH", modules)

	for name, src := range programs(t) {
		t.Run(name, func(t *testing.T) {
			got, err := execute(t, src)
			if err != nil {
				t.Fatalf("%s\noutput so far:\n%s", err, got)
			}

			want := expectedOutput(src)
			if got == want {
				return
			}
			gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
			for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
				g, w := "<nothing>", "<nothing>"
				if i < len(gotLines) {
					g = gotLines[i]
				}
				if i < len(wantLines) {
					w = wantLines[i]
				}
				if g != w {
					t.Fatalf("output line %d: got %q, want %q", i+1, g, w)
				}
			}
		})
	}
}
