package http

import "github.com/dreblang/dreblang/compiler"

func init() {
	compiler.RegisterLib("http", Load)
}
