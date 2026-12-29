package drebli

import (
	"os"
	"testing"
)

func TestMainExitsAtEndOfInput(t *testing.T) {
	in, out, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out.WriteString("1 + 1\n")
	out.Close()

	old := os.Stdin
	defer func() { os.Stdin = old }()
	os.Stdin = in

	Main()
}
