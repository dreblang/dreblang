package dreblc

import (
	"fmt"
	"os"
	"strings"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/parser"
	"github.com/dreblang/dreblang/vm"
)

func Main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: dreblc <file>")
		os.Exit(2)
	}

	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(filename string) error {
	text, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	p := parser.New(lexer.New(string(text)))
	program := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return fmt.Errorf("Parse error:\n\t%s", strings.Join(p.Errors(), "\n\t"))
	}

	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		return fmt.Errorf("Compile error: %w", err)
	}

	if err := vm.New(comp.Bytecode()).Run(); err != nil {
		return fmt.Errorf("Runtime error: %w", err)
	}
	return nil
}
