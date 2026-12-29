package main

import (
	"github.com/dreblang/dreblang/pkg/dreblc"

	// Core Lib
	_ "github.com/dreblang/dreblang/lib/http"
	_ "github.com/dreblang/dreblang/lib/math"
)

func main() {
	dreblc.Main()
}
