package vm

import (
	"errors"
	"fmt"

	"github.com/dreblang/dreblang/code"
	"github.com/dreblang/dreblang/compiler"
	"github.com/dreblang/dreblang/object"
)

const StackSize = 4096
const GlobalSize = 65536
const MaxFrames = 2048

var True = object.True
var False = object.False
var Null = object.NullValue

var stackOverflowErr = errors.New("stack overflow")
var frameOverflowErr = errors.New("frame overflow")

type VM struct {
	constants   []object.Object
	stack       []object.Object
	sp          int // Always points to the next value. Top of stack is stack[sp-1]
	globals     []object.Object
	frames      []*Frame
	framesIndex int

	curFrame *Frame
}

var currentVM *VM

func GetCurrentVM() *VM {
	return currentVM
}

func New(bytecode *compiler.Bytecode) *VM {
	mainFn := &object.CompiledFunction{Instructions: bytecode.Instructions}
	mainClosure := &object.Closure{Fn: mainFn, Exports: map[string]object.Object{}}
	mainFrame := NewFrame(mainClosure, 0)

	frames := make([]*Frame, MaxFrames)
	frames[0] = mainFrame

	return &VM{
		constants:   bytecode.Constants,
		stack:       make([]object.Object, StackSize),
		sp:          0,
		globals:     make([]object.Object, GlobalSize),
		frames:      frames,
		framesIndex: 1,
		curFrame:    mainFrame,
	}
}

func NewWithGlobalsStore(bytecode *compiler.Bytecode, s []object.Object) *VM {
	vm := New(bytecode)
	vm.globals = s
	return vm
}

func (vm *VM) Run() error {
	var ip int
	var ins code.Instructions
	var op code.Opcode

	currentVM = vm

	for vm.curFrame.ip < len(vm.curFrame.instructions)-1 {
		var err error
		vm.curFrame.ip++

		ip = vm.curFrame.ip
		ins = vm.curFrame.instructions
		op = code.Opcode(ins[ip])

		switch op {
		case code.OpConstant:
			constIndex := code.ReadUint16(ins[ip+1:])
			vm.curFrame.ip += 2

			err = vm.push(vm.constants[constIndex])
		case code.OpPop:
			vm.pop()

		case code.OpAdd:
			err = vm.executeBinaryOperation("+")
		case code.OpSub:
			err = vm.executeBinaryOperation("-")
		case code.OpMul:
			err = vm.executeBinaryOperation("*")
		case code.OpDiv:
			err = vm.executeBinaryOperation("/")
		case code.OpMod:
			err = vm.executeBinaryOperation("%")
		case code.OpMember:
			err = vm.executeMemberOperation(op)
		case code.OpMemberSet:
			err = vm.executeMemberSetOperation(op)
		case code.OpTrue:
			err = vm.push(True)
		case code.OpFalse:
			err = vm.push(False)
		case code.OpEqual:
			err = vm.executeComparison("==")
		case code.OpNotEqual:
			err = vm.executeComparison("!=")
		case code.OpLessThan:
			err = vm.executeComparison("<")
		case code.OpLessOrEqual:
			err = vm.executeComparison("<=")
		case code.OpGreaterThan:
			err = vm.executeComparison(">")
		case code.OpGreaterOrEqual:
			err = vm.executeComparison(">=")
		case code.OpBang:
			err = vm.executeBangOperator()
		case code.OpMinus:
			err = vm.executeMinusOperator()
		case code.OpJumpNotTruthy:
			pos := int(code.ReadUint16(ins[ip+1:]))
			vm.curFrame.ip += 2

			condition := vm.pop()
			if !isTruthy(condition) {
				vm.curFrame.ip = pos - 1
			}
		case code.OpJump:
			pos := int(code.ReadUint16(ins[ip+1:]))
			vm.curFrame.ip = pos - 1
		case code.OpNull:
			err = vm.push(Null)
		case code.OpSetGlobal:
			globalIndex := code.ReadUint16(ins[ip+1:])
			vm.curFrame.ip += 2

			val := vm.pop()
			vm.globals[globalIndex] = val
			err = vm.push(val)
		case code.OpGetGlobal:
			globalIndex := code.ReadUint16(ins[ip+1:])
			vm.curFrame.ip += 2

			val := vm.globals[globalIndex]
			if val == nil {
				val = Null
			}
			err = vm.push(val)
		case code.OpArray:
			numElements := int(code.ReadUint16(ins[ip+1:]))
			vm.curFrame.ip += 2

			array := vm.buildArray(vm.sp-numElements, vm.sp)
			vm.sp = vm.sp - numElements

			err = vm.push(array)
		case code.OpHash:
			numElements := int(code.ReadUint16(ins[ip+1:]))
			vm.curFrame.ip += 2

			hash, hashErr := vm.buildHash(vm.sp-numElements, vm.sp)
			if hashErr != nil {
				return hashErr
			}
			vm.sp = vm.sp - numElements

			err = vm.push(hash)
		case code.OpIndex:
			hasSkip := vm.pop()
			indexSkip := vm.pop()
			hasUpper := vm.pop()
			indexUpper := vm.pop()
			index := vm.pop()
			left := vm.pop()
			err = vm.executeIndexExpression(left, index, indexUpper, indexSkip, hasUpper, hasSkip)

		case code.OpIndexSet:
			hasSkip := vm.pop()
			indexSkip := vm.pop()
			hasUpper := vm.pop()
			indexUpper := vm.pop()
			index := vm.pop()
			left := vm.pop()
			right := vm.pop()
			err = vm.executeIndexSetExpression(left, index, indexUpper, indexSkip, hasUpper, hasSkip, right)
			if err == nil {
				// An assignment evaluates to the assigned value
				err = vm.push(right)
			}

		case code.OpCall:
			numArgs := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			err = vm.executeCall(int(numArgs))
		case code.OpReturnValue:
			returnValue := vm.pop()

			// `return` at the top level ends the program
			if vm.framesIndex == 1 {
				return nil
			}

			frame := vm.popFrame()
			vm.sp = frame.basePointer - 1

			err = vm.push(returnValue)
		case code.OpReturn:
			frame := vm.popFrame()
			vm.sp = frame.basePointer - 1

			err = vm.push(Null)
		case code.OpSetLocal:
			localIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			slot := vm.curFrame.basePointer + int(localIndex)
			val := vm.pop()
			if cell, ok := vm.stack[slot].(*object.Cell); ok {
				cell.Value = val
			} else {
				vm.stack[slot] = val
			}
			err = vm.push(val)
		case code.OpGetLocal:
			localIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			err = vm.push(deref(vm.stack[vm.curFrame.basePointer+int(localIndex)]))
		case code.OpCaptureLocal:
			localIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			// Move the variable into a cell that the closure shares
			slot := vm.curFrame.basePointer + int(localIndex)
			cell, ok := vm.stack[slot].(*object.Cell)
			if !ok {
				cell = &object.Cell{Value: vm.stack[slot]}
				vm.stack[slot] = cell
			}
			err = vm.push(cell)
		case code.OpCaptureFree:
			freeIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			err = vm.push(vm.curFrame.cl.Free[freeIndex])
		case code.OpGetBuiltin:
			builtinIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			definition := object.Builtins[builtinIndex]

			err = vm.push(definition.Builtin)
		case code.OpClosure:
			constIndex := code.ReadUint16(ins[ip+1:])
			numFree := code.ReadUint8(ins[ip+3:])
			vm.curFrame.ip += 3

			err = vm.pushClosure(int(constIndex), int(numFree))

		case code.OpSetFree:
			freeIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			val := vm.pop()
			if cell, ok := vm.curFrame.cl.Free[freeIndex].(*object.Cell); ok {
				cell.Value = val
			} else {
				vm.curFrame.cl.Free[freeIndex] = val
			}
			err = vm.push(val)

		case code.OpGetFree:
			freeIndex := code.ReadUint8(ins[ip+1:])
			vm.curFrame.ip++

			err = vm.push(deref(vm.curFrame.cl.Free[freeIndex]))

		case code.OpScope:
			scopeObj := &object.Scope{
				Exports: vm.curFrame.cl.Exports,
			}
			err = vm.push(scopeObj)

		case code.OpScopeResolve:
			name := vm.pop()
			scope := vm.pop()
			err = vm.pushMember(scope, name.String())

		case code.OpExport:
			val := vm.pop()
			name := vm.pop()
			vm.curFrame.cl.Exports[name.(*object.String).Value] = val
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (vm *VM) LastPoppedStackElem() object.Object {
	if vm.sp >= StackSize || vm.stack[vm.sp] == nil {
		return Null
	}
	return deref(vm.stack[vm.sp])
}

func deref(o object.Object) object.Object {
	if cell, ok := o.(*object.Cell); ok {
		return cell.Value
	}
	return o
}

func (vm *VM) push(o object.Object) error {
	if vm.sp >= StackSize {
		return stackOverflowErr
	}

	vm.stack[vm.sp] = o
	vm.sp++

	return nil
}

func (vm *VM) pop() object.Object {
	if vm.sp == 0 {
		return object.NullObject
	}

	o := vm.stack[vm.sp-1]
	vm.sp--
	return o
}

func (vm *VM) executeBinaryOperation(op string) error {
	right := vm.pop()
	left := vm.pop()

	leftOp, ok := left.(object.InfixOperatorObject)
	if !ok {
		return fmt.Errorf("unknown eval operator: %s %s %s", left.Type(), op, right.Type())
	}

	result := leftOp.InfixOperation(op, right)
	if errObj, isErr := result.(*object.Error); isErr {
		return errors.New(errObj.Message)
	}
	return vm.push(result)
}

func (vm *VM) executeMemberOperation(op code.Opcode) error {
	right := vm.pop()
	left := vm.pop()

	return vm.pushMember(left, right.String())
}

func (vm *VM) pushMember(obj object.Object, name string) error {
	result := obj.GetMember(name)
	if errObj, isErr := result.(*object.Error); isErr {
		// A missing hash key is null, as it is with `hash["key"]`
		if obj.Type() == object.HashObj {
			return vm.push(Null)
		}
		return errors.New(errObj.Message)
	}
	return vm.push(result)
}

func (vm *VM) executeMemberSetOperation(op code.Opcode) error {
	left := vm.pop()
	member := vm.pop()
	right := vm.pop()

	result := left.SetMember(member.String(), right)
	if errObj, isErr := result.(*object.Error); isErr {
		return errors.New(errObj.Message)
	}
	return vm.push(result)
}

func (vm *VM) executeComparison(op string) error {
	right := vm.pop()
	left := vm.pop()

	// Every type can be tested for equality
	if op == "==" || op == "!=" {
		equal := left.Equals(right)
		// NaN is the one value that is not equal to itself
		if left == right && left.Type() != object.FloatObj {
			equal = true
		}
		return vm.push(object.NativeBoolToBooleanObject(equal == (op == "==")))
	}

	leftOp, ok := left.(object.InfixOperatorObject)
	if !ok {
		return fmt.Errorf("unknownOperatorError: %s %s %s", left.Type(), op, right.Type())
	}

	result := leftOp.InfixOperation(op, right)
	if errObj, isErr := result.(*object.Error); isErr {
		return errors.New(errObj.Message)
	}
	return vm.push(result)
}

func (vm *VM) executeBangOperator() error {
	operand := vm.pop()

	switch operand {
	case True:
		return vm.push(False)
	case False:
		return vm.push(True)
	case Null:
		return vm.push(True)
	default:
		return vm.push(False)
	}
}

func (vm *VM) executeMinusOperator() error {
	operand := vm.pop()

	switch val := operand.(type) {
	case *object.Integer:
		return vm.push(&object.Integer{Value: -val.Value})
	case *object.Float:
		return vm.push(&object.Float{Value: -val.Value})
	}

	return fmt.Errorf("unsupported type for negation: %s", operand.Type())
}

func (vm *VM) executeIndexExpression(left, index, indexUpper, indexSkip, hasUpper, hasSkip object.Object) error {
	switch left := left.(type) {
	case *object.Array:
		if !isTruthy(hasUpper) {
			i, ok, err := elementIndex(index, len(left.Elements))
			if err != nil {
				return err
			}
			if !ok {
				return vm.push(Null)
			}
			return vm.push(left.Elements[i])
		}

		positions, err := slicePositions(index, indexUpper, indexSkip, hasSkip, len(left.Elements))
		if err != nil {
			return err
		}
		elements := make([]object.Object, len(positions))
		for n, i := range positions {
			elements[n] = left.Elements[i]
		}
		return vm.push(&object.Array{Elements: elements})

	case *object.String:
		if !isTruthy(hasUpper) {
			i, ok, err := elementIndex(index, len(left.Value))
			if err != nil {
				return err
			}
			if !ok {
				return vm.push(Null)
			}
			return vm.push(&object.String{Value: left.Value[i : i+1]})
		}

		positions, err := slicePositions(index, indexUpper, indexSkip, hasSkip, len(left.Value))
		if err != nil {
			return err
		}
		chars := make([]byte, len(positions))
		for n, i := range positions {
			chars[n] = left.Value[i]
		}
		return vm.push(&object.String{Value: string(chars)})

	case *object.Hash:
		if isTruthy(hasUpper) {
			return fmt.Errorf("cannot slice a hash")
		}
		return vm.executeHashIndex(left, index)

	default:
		return fmt.Errorf("index operator not supported: %s", left.Type())
	}
}

func intValue(o object.Object) (int64, error) {
	i, ok := o.(*object.Integer)
	if !ok {
		return 0, fmt.Errorf("index must be an Integer, got %s", o.Type())
	}
	return i.Value, nil
}

// elementIndex resolves a possibly negative index; ok is false when out of range
func elementIndex(index object.Object, length int) (int64, bool, error) {
	i, err := intValue(index)
	if err != nil {
		return 0, false, err
	}
	if i < 0 {
		i += int64(length)
	}
	return i, i >= 0 && i < int64(length), nil
}

// slicePositions lists the positions selected by [start, end, step]
func slicePositions(start, end, step, hasStep object.Object, length int) ([]int64, error) {
	max := int64(length)
	bound := func(o object.Object) (int64, error) {
		i, err := intValue(o)
		if err != nil {
			return 0, err
		}
		if i < 0 {
			i += max
		}
		if i < 0 {
			return 0, nil
		}
		if i > max {
			return max, nil
		}
		return i, nil
	}

	from, err := bound(start)
	if err != nil {
		return nil, err
	}
	to := max
	if end != object.NullObject {
		if to, err = bound(end); err != nil {
			return nil, err
		}
	}

	inc := int64(1)
	if isTruthy(hasStep) {
		if inc, err = intValue(step); err != nil {
			return nil, err
		}
		if inc <= 0 {
			return nil, fmt.Errorf("slice step must be positive, got %d", inc)
		}
	}

	positions := []int64{}
	for i := from; i < to; i += inc {
		positions = append(positions, i)
		if inc >= max {
			break // also avoids overflow on a huge step
		}
	}
	return positions, nil
}

func (vm *VM) executeIndexSetExpression(left, index, indexUpper, indexSkip, hasUpper, hasSkip, right object.Object) error {
	switch left := left.(type) {
	case *object.Array:
		if isTruthy(hasUpper) {
			return fmt.Errorf("Cannot assign range!")
		}
		i, ok, err := elementIndex(index, len(left.Elements))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("index out of bounds")
		}
		left.Elements[i] = right
		return nil

	case *object.Hash:
		if isTruthy(hasUpper) {
			return fmt.Errorf("Cannot assign range!")
		}
		return vm.executeHashIndexSet(left, index, right)

	default:
		return fmt.Errorf("index set operator not supported: %s", left.Type())
	}
}

func (vm *VM) executeHashIndex(hash, index object.Object) error {
	hashObject := hash.(*object.Hash)

	key, ok := index.(object.Hashable)
	if !ok {
		return fmt.Errorf("unusable as hash key: %s", index.Type())
	}

	pair, ok := hashObject.Pairs[key.HashKey()]
	if !ok {
		return vm.push(Null)
	}

	return vm.push(pair.Value)
}

func (vm *VM) executeHashIndexSet(hash, index, right object.Object) error {
	hashObject := hash.(*object.Hash)

	key, ok := index.(object.Hashable)
	if !ok {
		return fmt.Errorf("unusable as hash key: %s", index.Type())
	}

	hashObject.Pairs[key.HashKey()] = object.HashPair{
		Key:   index,
		Value: right,
	}
	return nil
}

func (vm *VM) buildArray(startIndex, endIndex int) object.Object {
	elements := make([]object.Object, endIndex-startIndex)

	for i := startIndex; i < endIndex; i++ {
		elements[i-startIndex] = vm.stack[i]
	}

	return &object.Array{Elements: elements}
}

func (vm *VM) buildHash(startIndex, endIndex int) (object.Object, error) {
	hashedPairs := make(map[object.HashKey]object.HashPair)

	for i := startIndex; i < endIndex; i += 2 {
		key := vm.stack[i]
		value := vm.stack[i+1]

		pair := object.HashPair{Key: key, Value: value}

		hashKey, ok := key.(object.Hashable)
		if !ok {
			return nil, fmt.Errorf("unusable as hash key: %s", key.Type())
		}

		hashedPairs[hashKey.HashKey()] = pair
	}

	return &object.Hash{Pairs: hashedPairs}, nil
}

func (vm *VM) currentFrame() *Frame {
	return vm.frames[vm.framesIndex-1]
}

func (vm *VM) pushFrame(f *Frame) error {
	if vm.framesIndex >= MaxFrames {
		return frameOverflowErr
	}
	vm.frames[vm.framesIndex] = f
	vm.framesIndex++

	vm.curFrame = vm.currentFrame()
	return nil
}

func (vm *VM) popFrame() *Frame {
	vm.framesIndex--
	vm.curFrame = vm.currentFrame()

	return vm.frames[vm.framesIndex]
}

func (vm *VM) executeCall(numArgs int) error {
	callee := vm.stack[vm.sp-1-numArgs]
	switch callee := callee.(type) {
	case *object.Closure:
		return vm.callClosure(callee, numArgs)
	case *object.Builtin:
		return vm.callBuiltin(callee, numArgs)
	case *object.MemberFn:
		return vm.callMember(callee, numArgs)
	default:
		return fmt.Errorf("calling non-function and non-built-in")
	}
}

func (vm *VM) callClosure(cl *object.Closure, numArgs int) error {
	if numArgs != cl.Fn.NumParameters {
		return fmt.Errorf("wrong number of arguments: want=%d, got=%d",
			cl.Fn.NumParameters, numArgs)
	}

	frame := NewFrame(cl, vm.sp-numArgs)
	top := frame.basePointer + cl.Fn.NumLocals
	if top >= StackSize {
		return stackOverflowErr
	}
	err := vm.pushFrame(frame)
	if err != nil {
		return err
	}

	// Clear the non-parameter locals: a stale cell here would still be shared
	for i := vm.sp; i < top; i++ {
		vm.stack[i] = Null
	}
	vm.sp = top

	return nil
}

func (vm *VM) callBuiltin(builtin *object.Builtin, numArgs int) error {
	args := vm.stack[vm.sp-numArgs : vm.sp]

	result := builtin.Fn(args...)
	vm.sp = vm.sp - numArgs - 1

	return vm.pushResult(result)
}

func (vm *VM) callMember(memberfn *object.MemberFn, numArgs int) error {
	args := vm.stack[vm.sp-numArgs : vm.sp]

	result := memberfn.Fn(memberfn.Obj, args...)
	vm.sp = vm.sp - numArgs - 1

	return vm.pushResult(result)
}

// pushResult pushes what a native function returned; an Error stops execution
func (vm *VM) pushResult(result object.Object) error {
	if errObj, isErr := result.(*object.Error); isErr {
		return errors.New(errObj.Message)
	}
	if result == nil {
		return vm.push(Null)
	}
	return vm.push(result)
}

func (vm *VM) pushClosure(constIndex, numFree int) error {
	constant := vm.constants[constIndex]
	function := constant.(*object.CompiledFunction)

	free := make([]object.Object, numFree)
	for i := 0; i < numFree; i++ {
		free[i] = vm.stack[vm.sp-numFree+i]
	}
	vm.sp = vm.sp - numFree

	closure := &object.Closure{Fn: function, Free: free, Exports: map[string]object.Object{}}
	return vm.push(closure)
}

func (vm *VM) ExecClosure(closure *object.Closure, args ...object.Object) object.Object {
	nvm := NewWithGlobalsStore(
		&compiler.Bytecode{
			Instructions: code.Instructions{},
			Constants:    vm.constants,
		},
		vm.globals,
	)
	nvm.push(Null)
	for _, arg := range args {
		nvm.push(arg)
	}
	err := nvm.callClosure(closure, len(args))

	if err != nil {
		return object.NewError("Error calling closure: %s", err)
	}

	if err := nvm.Run(); err != nil {
		return object.NewError("Error calling closure: %s", err)
	}
	if nvm.sp > 0 {
		return nvm.stack[nvm.sp-1]
	}
	return Null
}

func isTruthy(obj object.Object) bool {
	switch obj := obj.(type) {
	case *object.Boolean:
		return obj.Value
	case *object.Null:
		return false
	default:
		return true
	}
}
