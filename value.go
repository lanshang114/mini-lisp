package main

type ValueType int

const (
	NumberType ValueType = iota
	StringType
	BoolType
	NilType
	FunctionType
	NativeFuncType
	ModuleType
)

type Value struct {
	Type  ValueType
	Value interface{}
}

func Number(v float64) Value { return Value{NumberType, v} }
func String(v string) Value  { return Value{StringType, v} }
func Bool(v bool) Value      { return Value{BoolType, v} }
func Nil() Value             { return Value{NilType, nil} }

type Function struct {
	Params []string
	Body   []Expr
	Env    *Env
}

type NativeFunc func(args []Value) Value

type ModuleValue struct {
	Env *Env
}
