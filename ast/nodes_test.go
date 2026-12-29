package ast_test

import (
	"strings"
	"testing"

	"github.com/dreblang/dreblang/ast"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/parser"
)

func TestStringAndTokenLiteral(t *testing.T) {
	tests := []struct{ src, want, literal string }{
		{`let x = 1.5;`, "let x = 1.5;", "let"},
		{`return true`, "return true;", "return"},
		{`load math`, "math", "load"},
		{`export x`, "export x;", "export"},
		{`-a`, "(-a)", "-"},
		{`a + "s"`, "(a + s)", "a"},
		{`if (a) { 1 } else { 2 }`, "ifa 1else 2", "if"},
		{`loop (a) { 1 }`, "loopa 1", "loop"},
		{`fn(a, b) { a }`, "fn(a, b)a", "fn"},
		{`f(1, 2)`, "f(1, 2)", "f"},
		{`[1, 2]`, "[1, 2]", "["},
		{`{1: 2}`, "{1:2}", "{"},
		{`a[1]`, "(a[1])", "a"},
		{`a[,2]`, "(a[,2])", "a"},
		{`a[1,,2]`, "(a[1,,2])", "a"},
		{`scope s { 1 }`, "scope s", "scope"},
	}

	for _, tt := range tests {
		p := parser.New(lexer.New(tt.src))
		program := p.ParseProgram()
		if len(p.Errors()) > 0 {
			t.Fatalf("%q: %v", tt.src, p.Errors())
		}
		if got := program.String(); !strings.Contains(got, tt.want) {
			t.Errorf("%q: String() = %q, want it to contain %q", tt.src, got, tt.want)
		}
		if got := program.TokenLiteral(); got != tt.literal {
			t.Errorf("%q: TokenLiteral() = %q, want %q", tt.src, got, tt.literal)
		}
		// every node reports its own literal without panicking
		switch s := program.Statements[0].(type) {
		case *ast.ExpressionStatement:
			_ = s.Expression.TokenLiteral()
		}
	}
}

func TestDesugaredNodes(t *testing.T) {
	name := &ast.Identifier{Value: "a"}
	block := &ast.BlockStatement{Statements: []ast.Statement{&ast.ExportStatement{Identifier: name}}}

	class := &ast.ClassDefinition{Name: name, Block: block}
	if !strings.HasPrefix(class.String(), "Class a {") {
		t.Errorf("class String() = %q", class.String())
	}

	nodes := []ast.Node{class, block, &ast.IterStatement{}, &ast.ScopeDefinition{Name: name, Block: block}, &ast.LoadStatement{Identifier: name}}
	for _, n := range nodes {
		_ = n.TokenLiteral()
		_ = n.String()
	}

	if got := (&ast.Program{}).TokenLiteral(); got != "" {
		t.Errorf("empty program TokenLiteral() = %q", got)
	}
}
