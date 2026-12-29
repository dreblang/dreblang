package dreblc

import (
	"fmt"
	"io/ioutil"
	"os"

	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/lexer"
	"github.com/dreblang/dreblang/object"
	"github.com/dreblang/dreblang/parser"
	"github.com/dreblang/dreblang/vm"
)

func Main() {
	filename := os.Args[1]

	text, _ := ioutil.ReadFile(filename)
	l := lexer.New(string(text))
	p := parser.New(l)
	program := p.ParseProgram()
	constants := []object.Object{}
	globals := make([]object.Object, vm.GlobalSize)
	symbolTable := compiler.NewSymbolTable()

	comp := compiler.NewWithState(symbolTable, constants)
	err := comp.Compile(program)
	if err != nil {
		fmt.Println("Compile error:", err)
		return
	}
	code := comp.Bytecode()
	constants = code.Constants

	machine := vm.NewWithGlobalsStore(code, globals)
	machine.Run()
}
