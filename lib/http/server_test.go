package http_test

import (
	"strings"
	"testing"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/lib/http"
	"github.com/dreblang/dreblang/lib/http/objects"
	"github.com/dreblang/dreblang/object"
	"github.com/dreblang/dreblang/parser"
	"github.com/dreblang/dreblang/vm"
)

// run executes src with the http module available, returning the last value
func run(t *testing.T, src string) (object.Object, error) {
	t.Helper()

	p := parser.New(lexer.New("load http\n" + src))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile error: %s", err)
	}
	machine := vm.New(comp.Bytecode())
	if err := machine.Run(); err != nil {
		return nil, err
	}
	return machine.LastPoppedStackElem(), nil
}

func TestStartupErrors(t *testing.T) {
	if http.Load().Name != "http" {
		t.Fatalf("unexpected scope name")
	}

	tests := map[string]string{
		`http.createServer().listenAndServe("nonsense")`: "http:Server error",
		`http.createServer().listenAndServe(1)`:          "must be a String",
		`http.createServer().listenAndServe("a", "b")`:   "at most one argument",
		`http.createServer().get("/x")`:                  "a route needs a path",
		`http.createServer().post(1, fn(a, b) {})`:       "a route needs a path",
		`http.createServer().put("/x", fn() {})`:         "a route needs a path",
		`http.createServer().delete("/x", 1)`:            "a route needs a path",
		`http.createServer().patch`:                      "No member named",
		`s = http.createServer(); s.x = 1`:               "No member named",
	}
	for src, want := range tests {
		_, err := run(t, src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got error %v, want %q", src, err, want)
		}
	}

	server, err := run(t, `http.createServer()`)
	if err != nil {
		t.Fatal(err)
	}
	if server.Type() != objects.ServerObj || server.String() != "Server" ||
		!strings.HasPrefix(server.Inspect(), "http:Server[") || server.Equals(server) {
		t.Errorf("unexpected server object %s", server.Inspect())
	}
}
