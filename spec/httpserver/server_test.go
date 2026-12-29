// Package httpserver_test serves real requests from a program written in
// dreblang. It has its own package because listenAndServe never returns, and
// handlers run on the most recently started VM.
package httpserver_test

import (
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/parser"
	"github.com/dreblang/dreblang/vm"

	_ "github.com/dreblang/dreblang/lib/http"
)

// serve runs the program with ADDRESS replaced by a free local port
func serve(t *testing.T, src string) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()

	p := parser.New(lexer.New(strings.ReplaceAll(src, "ADDRESS", address)))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile error: %s", err)
	}

	failed := make(chan error, 1)
	go func() { failed <- vm.New(comp.Bytecode()).Run() }()

	for range 500 {
		select {
		case err := <-failed:
			t.Fatalf("server stopped: %v", err)
		default:
		}
		if conn, err := net.Dial("tcp", address); err == nil {
			conn.Close()
			return "http://" + address
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("server did not start")
	return ""
}

func TestServer(t *testing.T) {
	src, err := os.ReadFile("server.dreb")
	if err != nil {
		t.Fatal(err)
	}
	base := serve(t, string(src))

	client := &http.Client{
		Timeout: 5 * time.Second,
		// Redirects are outcomes to check, not to follow
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	// Requests run in order: the /count ones depend on it
	tests := []struct {
		method, path string
		status       int
		body         string
		header       map[string]string
	}{
		{"GET", "/hello", 200, "hello from dreblang", nil},
		{"GET", "/greet/bob", 200, "hi bob", nil},
		{"POST", "/items", 201, `{"made":true}`, map[string]string{"content-type": "application/json"}},
		{"PUT", "/items/7", 200, `[7,8]`, nil},
		{"DELETE", "/items/7", 204, "", nil},
		{"GET", "/headers", 200, "ok", map[string]string{"x-set": "1", "x-add": "2", "x-del": ""}},
		{"GET", "/old", 302, "", map[string]string{"location": "/hello"}},
		{"GET", "/count", 200, "1", nil},
		{"GET", "/count", 200, "2", nil},
		{"GET", "/nothing", 200, "", nil},
		{"GET", "/fail", 500, "", nil},
		{"GET", "/hello", 200, "hello from dreblang", nil}, // still serving after a failure
		{"GET", "/unknown", 404, "Not Found", nil},
	}

	for _, tt := range tests {
		request, err := http.NewRequest(tt.method, base+tt.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("%s %s: %s", tt.method, tt.path, err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}

		if response.StatusCode != tt.status {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.path, response.StatusCode, tt.status)
		}
		if string(body) != tt.body {
			t.Errorf("%s %s: body %q, want %q", tt.method, tt.path, body, tt.body)
		}
		for name, want := range tt.header {
			got := response.Header.Get(name)
			if name == "content-type" {
				// Handlers returning JSON set this themselves
				got, _, _ = strings.Cut(got, ";")
			}
			if got != want {
				t.Errorf("%s %s: header %s = %q, want %q", tt.method, tt.path, name, got, want)
			}
		}
	}
}
