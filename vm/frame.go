package vm

import (
	"github.com/dreblang/dreblang/code"
	"github.com/dreblang/dreblang/object"
)

type Frame struct {
	cl          *object.Closure
	ip          int
	basePointer int

	instructions code.Instructions
}

func NewFrame(cl *object.Closure, basePointer int) *Frame {
	return &Frame{
		cl:          cl,
		ip:          -1,
		basePointer: basePointer,

		instructions: cl.Fn.Instructions,
	}
}
