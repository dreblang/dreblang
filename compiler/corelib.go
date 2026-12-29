package compiler

import (
	"github.com/dreblang/dreblang/object"
)

var coreModules = map[string]func() *object.Scope{}

func RegisterLib(name string, loader func() *object.Scope) {
	coreModules[name] = loader
}
