package objects

import (
	"strings"
	"testing"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/object"
	"github.com/dreblang/dreblang/parser"
	"github.com/dreblang/dreblang/vm"
	routing "github.com/qiangxue/fasthttp-routing"
	"github.com/valyala/fasthttp"
)

// handle defines a handler in dreblang and sends it one request, without a socket
func handle(t *testing.T, method, route, uri, handler string) *fasthttp.RequestCtx {
	t.Helper()

	server := NewServer()
	comp := compiler.New()
	program := parser.New(lexer.New(handler)).ParseProgram()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile error: %s", err)
	}
	machine := vm.New(comp.Bytecode())
	if err := machine.Run(); err != nil {
		t.Fatalf("vm error: %s", err)
	}

	register := server.GetMember(method).(*object.MemberFn)
	result := register.Fn(register.Obj, &object.String{Value: route}, machine.LastPoppedStackElem())
	if result.Type() == object.ErrorObj {
		t.Fatalf("could not add route: %s", result.Inspect())
	}

	ctx := &fasthttp.RequestCtx{}
	ctx.Request.Header.SetMethod(strings.ToUpper(method))
	ctx.Request.SetRequestURI(uri)
	server.router.HandleRequest(ctx)
	return ctx
}

func TestResponses(t *testing.T) {
	tests := []struct {
		method, handler, body string
		status                int
	}{
		{"get", `fn(req, res) { "text " + req.params.name }`, "text bob", 200},
		{"post", `fn(req, res) { {"name": req.params.name} }`, `{"name":"bob"}`, 200},
		{"put", `fn(req, res) { res.status(201) }`, "", 201},
		{"delete", `fn(req, res) { [1, 2] }`, "[1,2]", 200},
		{"get", `fn(req, res) { fn() {} }`, "{", 200},
		{"get", `fn(req, res) { 1 / 0 }`, "", 500},
		{"get", `fn(req, res) { res.status("x") }`, "", 500},
		{"get", `fn(req, res) { res.redirect(1) }`, "", 500},
	}

	for _, tt := range tests {
		ctx := handle(t, tt.method, "/u/<name>", "/u/bob", tt.handler)
		if ctx.Response.StatusCode() != tt.status {
			t.Errorf("%s: status %d, want %d", tt.handler, ctx.Response.StatusCode(), tt.status)
		}
		if body := string(ctx.Response.Body()); !strings.HasPrefix(body, tt.body) {
			t.Errorf("%s: body %q, want %q", tt.handler, body, tt.body)
		}
	}
}

func TestHeadersAndRedirect(t *testing.T) {
	ctx := handle(t, "get", "/", "/", `fn(req, res) {
		res.headers.set("x-one", "1")
		res.headers.add("x-two", "2")
		res.headers.set("x-three", "3")
		res.headers.del("x-three")
		res.redirect("/there")
	}`)

	header := &ctx.Response.Header
	for name, want := range map[string]string{"x-one": "1", "x-two": "2", "x-three": "", "location": "/there"} {
		if got := string(header.Peek(name)); got != want {
			t.Errorf("header %s = %q, want %q", name, got, want)
		}
	}
	if ctx.Response.StatusCode() != fasthttp.StatusFound {
		t.Errorf("status = %d", ctx.Response.StatusCode())
	}
}

func TestObjects(t *testing.T) {
	ctx := &routing.Context{RequestCtx: &fasthttp.RequestCtx{}}
	request := NewRequest(ctx)
	response := NewResponse(ctx)
	headers := response.GetMember("headers")

	for _, o := range []object.Object{request, response, headers, NewParams(ctx)} {
		if o.Type() == "" || o.String() == "" || !strings.HasPrefix(o.Inspect(), "http:") {
			t.Errorf("unexpected object %s", o.Inspect())
		}
		if o.Equals(o) {
			t.Errorf("%s should not be comparable", o.Inspect())
		}
		if o.SetMember("x", object.True).Type() != object.ErrorObj {
			t.Errorf("%s: SetMember should fail", o.Inspect())
		}
	}
	for _, o := range []object.Object{request, response, headers} {
		if o.GetMember("nothing").Type() != object.ErrorObj {
			t.Errorf("%s: missing member should be an error", o.Inspect())
		}
	}
	for _, name := range []string{"add", "set", "del"} {
		member := headers.GetMember(name).(*object.MemberFn)
		if member.Fn(member.Obj).Type() != object.ErrorObj {
			t.Errorf("headers.%s without arguments should fail", name)
		}
	}
}
