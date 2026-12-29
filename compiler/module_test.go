package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/parser"
)

func TestModuleErrors(t *testing.T) {
	// searchFile also looks in DREB_PATH
	dir := t.TempDir()
	t.Setenv("DREB_PATH", dir)
	files := map[string]string{
		"a.dreb":      "load b",
		"b.dreb":      "load a",
		"broken.dreb": "let = 1",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	tests := map[string]string{
		"load a":       "circular load",
		"load broken":  "parse error",
		"load missing": "failed to load module",
	}
	for src, want := range tests {
		err := New().Compile(parser.New(lexer.New(src)).ParseProgram())
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got error %v, want %q", src, err, want)
		}
	}
}

func TestLoadSourceAndBadPlugin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DREB_PATH", dir)
	for name, text := range map[string]string{"good.dreb": "let loaded = 1", "bad.so": "not a plugin"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	c := NewWithState(NewSymbolTable(), nil)
	if err := c.Compile(parser.New(lexer.New("load good; loaded")).ParseProgram()); err != nil {
		t.Errorf("load good: %s", err)
	}

	err := New().Compile(parser.New(lexer.New("load bad")).ParseProgram())
	if err == nil || !strings.Contains(err.Error(), "plugin bad") {
		t.Errorf("load bad: got %v", err)
	}
}
