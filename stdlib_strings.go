package main

//import "strings"
import "math"

type StrModule struct{}

func (m *StrModule) Name() string { return "strings" }

func (m *StrModule) Load(env *Env) {
	env.Set("ascii_strs", String("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz1234567890"))

	env.Set("sqrt", Value{
		Type: NativeFuncType,
		Value: NativeFunc(func(args []Value) Value {
			return Number(math.Sqrt(args[0].Value.(float64)))
		}),
	})
}