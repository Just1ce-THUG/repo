package main

import (
	"fmt"
	"math"
)

const (
	PLUS  = '+'
	MINUS = '-'
	MUL   = '*'
	DIV   = '/'
)

type Expression interface {
	Evaluate() float64
	Transform(t Transformer) Expression
}

type Transformer interface {
	TransformNumber(n *Number) Expression
	TransformVariable(v *Variable) Expression
	TransformBinaryOperation(b *BinaryOperation) Expression
	TransformFunctionCall(f *FunctionCall) Expression
}

// Number
type Number struct {
	value float64
}

func (n *Number) Evaluate() float64 {
	return n.value
}

func (n *Number) Transform(t Transformer) Expression {
	return t.TransformNumber(n)
}

// Variable
type Variable struct {
	name string
}

func (v *Variable) Evaluate() float64 {
	return 0.0
}

func (v *Variable) Transform(t Transformer) Expression {
	return t.TransformVariable(v)
}

// BinaryOperation
type BinaryOperation struct {
	left      Expression
	right     Expression
	operation rune
}

func (b *BinaryOperation) Evaluate() float64 {
	left := b.left.Evaluate()
	right := b.right.Evaluate()
	var result float64

	switch b.operation {
	case '+':
		result = left + right
	case '-':
		result = left - right
	case '*':
		result = left * right
	case '/':
		result = left / right
	}

	return result
}

func (b *BinaryOperation) Transform(t Transformer) Expression {
	return t.TransformBinaryOperation(b)
}

// FunctionCall
type FunctionCall struct {
	function string
	argument Expression
}

func (f *FunctionCall) Evaluate() float64 {
	argument := f.argument.Evaluate()
	var result float64

	switch f.function {
	case "sqrt":
		result = math.Sqrt(argument)
	case "abs":
		result = math.Abs(argument)
	}

	return result
}

func (f *FunctionCall) Transform(t Transformer) Expression {
	return t.TransformFunctionCall(f)
}

// Transformer structs

// CopySyntaxTree
type CopySyntaxTree struct {
}

func (c *CopySyntaxTree) TransformNumber(n *Number) Expression {
	cNum := Number{value: n.value}

	return &cNum
}

func (c *CopySyntaxTree) TransformVariable(v *Variable) Expression {
	cVariable := Variable{name: v.name}

	return &cVariable
}

func (c *CopySyntaxTree) TransformBinaryOperation(b *BinaryOperation) Expression {
	cLeft := b.left.Transform(c)
	cRight := b.right.Transform(c)
	cBinaryOperation := BinaryOperation{
		left:      cLeft,
		right:     cRight,
		operation: b.operation,
	}

	return &cBinaryOperation
}

func (c *CopySyntaxTree) TransformFunctionCall(f *FunctionCall) Expression {
	cArgument := f.argument.Transform(c)
	cFunctionCall := FunctionCall{
		function: f.function,
		argument: cArgument,
	}

	return &cFunctionCall
}

// FoldConstants
type FoldConstants struct {
}

func (fc *FoldConstants) TransformNumber(n *Number) Expression {
	return &Number{value: n.value}
}

func (fc *FoldConstants) TransformVariable(v *Variable) Expression {
	return &Variable{name: v.name}
}

func (fc *FoldConstants) TransformBinaryOperation(b *BinaryOperation) Expression {
	fLeft := b.left.Transform(fc)
	fRight := b.right.Transform(fc)

	fBinaryOperation := BinaryOperation{
		left:      fLeft,
		right:     fRight,
		operation: b.operation,
	}

	_, ok1 := fLeft.(*Number)
	_, ok2 := fRight.(*Number)

	if ok1 && ok2 {
		return &Number{value: fBinaryOperation.Evaluate()}
	} else {
		return &fBinaryOperation
	}
}

func (fc *FoldConstants) TransformFunctionCall(f *FunctionCall) Expression {
	fArgument := f.argument.Transform(fc)
	fFunctionCall := FunctionCall{
		function: f.function,
		argument: fArgument,
	}

	if _, ok := fArgument.(*Number); ok {
		return &Number{value: fArgument.Evaluate()}
	} else {
		return &fFunctionCall
	}
}

func main() {
	n25 := &Number{16}
	sqrtF := &FunctionCall{function: "sqrt", argument: n25}
	n5 := &Number{5}
	mOperation := &BinaryOperation{
		left:      sqrtF,
		right:     n5,
		operation: '*',
	}

	copier := &CopySyntaxTree{}
	newExpr := mOperation.Transform(copier)

	fmt.Println("Оригинал Evaluate:", mOperation.Evaluate()) // 20
	fmt.Println("Копия    Evaluate:", newExpr.Evaluate())    // 20

	// Проверяем, что это действительно другая структура в памяти
	fmt.Printf("Оригинал: %p\n", mOperation)
	fmt.Printf("Копия:    %p\n", newExpr)

	fc := &FoldConstants{}

	fmt.Println("=== Тесты FoldConstants ===")

	// Тест 1: Простое число
	n := &Number{42}
	res1 := n.Transform(fc)
	fmt.Printf("1. Number(42) → %v (%.0f)\n", res1, res1.Evaluate())

	// Тест 2: Переменная (не сворачивается)
	v := &Variable{name: "x"}
	res2 := v.Transform(fc)
	fmt.Printf("2. Variable('x') → %T\n", res2)

	// Тест 3: Бинарная операция с двумя константами
	n32 := &Number{32}
	n16 := &Number{16}
	minus := &BinaryOperation{left: n32, right: n16, operation: '-'}
	res3 := minus.Transform(fc)
	fmt.Printf("3. 32 - 16 → %v (%.0f)\n", res3, res3.Evaluate())

	// Тест 4: sqrt(32 - 16)
	sqrt := &FunctionCall{function: "sqrt", argument: minus}
	res4 := sqrt.Transform(fc)
	fmt.Printf("4. sqrt(32-16) → %v (%.0f)\n", res4, res4.Evaluate())

	// Тест 5: выражение из лабораторной
	n2 := &Number{2}
	mult := &BinaryOperation{left: n2, right: sqrt, operation: '*'} // 2 * sqrt(16) = 8
	callAbs := &FunctionCall{function: "abs", argument: mult}
	res5 := callAbs.Transform(fc)
	fmt.Printf("5. abs(2 * sqrt(32-16)) → %v (%.0f)\n", res5, res5.Evaluate())

	// Тест 6: Выражение с переменной (не должно сворачиваться полностью)
	varExpr := &Variable{name: "var"}
	multWithVar := &BinaryOperation{left: varExpr, right: sqrt, operation: '*'}
	res6 := multWithVar.Transform(fc)
	fmt.Printf("6. var * sqrt(32-16) → %T (Evaluate = %.0f)\n", res6, res6.Evaluate())
}
