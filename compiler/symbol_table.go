package compiler

import "github.com/dreblang/dreblang/object"

type SymbolScope string

const (
	GlobalScope  SymbolScope = "Global"
	LocalScope   SymbolScope = "Local"
	BuiltinScope SymbolScope = "Builtin"
	FreeScope    SymbolScope = "Free"
)

type Symbol struct {
	Name  string
	Scope SymbolScope
	Index int
}

type SymbolTable struct {
	Outer *SymbolTable

	store          map[string]Symbol
	numDefinitions int

	FreeSymbols []Symbol
}

func NewSymbolTable() *SymbolTable {
	s := make(map[string]Symbol)
	free := []Symbol{}
	st := &SymbolTable{store: s, FreeSymbols: free}

	for i, v := range object.Builtins {
		st.DefineBuiltin(i, v.Name)
		if v.Name == object.BuiltinFuncNameLen {
			// Used by `iter`; `$` cannot appear in source, so it can't be shadowed
			st.DefineBuiltin(i, "$"+v.Name)
		}
	}

	return st
}

func NewEnclosedSymbolTable(outer *SymbolTable) *SymbolTable {
	// Builtins live only in the outermost table, so that globals can shadow them
	return &SymbolTable{Outer: outer, store: map[string]Symbol{}, FreeSymbols: []Symbol{}}
}

// Define declares name in this scope, shadowing outer names and builtins
func (s *SymbolTable) Define(name string) Symbol {
	if symbol, ok := s.store[name]; ok && (symbol.Scope == GlobalScope || symbol.Scope == LocalScope) {
		return symbol
	}

	symbol := Symbol{Name: name, Index: s.numDefinitions}
	if s.Outer == nil {
		symbol.Scope = GlobalScope
	} else {
		symbol.Scope = LocalScope
	}

	s.store[name] = symbol
	s.numDefinitions++
	return symbol
}

func (s *SymbolTable) DefineBuiltin(index int, name string) Symbol {
	symbol := Symbol{Name: name, Index: index, Scope: BuiltinScope}
	s.store[name] = symbol
	return symbol
}

func (s *SymbolTable) Resolve(name string) (Symbol, bool) {
	obj, ok := s.store[name]
	if !ok && s.Outer != nil {
		obj, ok = s.Outer.Resolve(name)
		if !ok {
			return obj, ok
		}

		if obj.Scope == GlobalScope || obj.Scope == BuiltinScope {
			return obj, ok
		}

		free := s.defineFree(obj)
		return free, true
	}
	return obj, ok
}

func (s *SymbolTable) defineFree(original Symbol) Symbol {
	s.FreeSymbols = append(s.FreeSymbols, original)

	symbol := Symbol{Name: original.Name, Index: len(s.FreeSymbols) - 1}
	symbol.Scope = FreeScope

	s.store[original.Name] = symbol
	return symbol
}
