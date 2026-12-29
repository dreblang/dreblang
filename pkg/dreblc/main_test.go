package dreblc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func script(t *testing.T, text string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "s.dreb")
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestRun(t *testing.T) {
	tests := map[string]string{
		"let = 1": "Parse error",
		"missing": "Compile error",
		"1 / 0":   "Runtime error",
	}
	for text, want := range tests {
		err := run(script(t, text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", text, err, want)
		}
	}
	if err := run("does-not-exist.dreb"); err == nil {
		t.Errorf("a missing file should be an error")
	}
}

func TestMainRunsFile(t *testing.T) {
	old := os.Args
	defer func() { os.Args = old }()

	os.Args = []string{"dreblc", script(t, "1 + 1")}
	Main() // exits the process, failing the test, if anything goes wrong
}
