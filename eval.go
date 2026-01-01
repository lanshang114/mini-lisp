package main

import (
	"fmt"
	"strings"
)

type BreakSignal struct{}
type ContinueSignal struct{}

func eval(expr Expr, env *Env) Value {
	switch v := expr.(type) {
	case float64:
		return Number(v)
	case StringLiteral:
		return String(string(v))
	case Symbol:
		name := string(v)

		// module access: m.sqrt
		if strings.Contains(name, ".") {
			parts := strings.Split(name, ".")
			mod, ok := env.Get(parts[0])
			if !ok || mod.Type != ModuleType {
				panic("unknown module: " + parts[0])
			}
			val, ok := mod.Value.(*ModuleValue).Env.Get(parts[1])
			if !ok {
				panic("unknown symbol: " + name)
			}
			return val
		}

		val, ok := env.Get(name)
		if !ok {
			panic("undefined symbol: " + name)
		}
		return val
	case List:
		if len(v) == 0 {
			return Nil()
		}

		op := v[0]

		// 函数定义
		if sym, ok := op.(Symbol); ok && string(sym) == "crfu" {
			name := string(v[1].(Symbol))
			paramsList := v[2].(List)
			params := []string{}
			for _, p := range paramsList {
				params = append(params, string(p.(Symbol)))
			}
			body := v[3:]
			env.Set(name, Value{Type: FunctionType, Value: &Function{
				Params: params,
				Body:   body,
				Env:    env,
			}})
			return Nil()
		}
		// import
		if sym, ok := op.(Symbol); ok && string(sym) == "import" {
			modName := eval(v[1], env).Value.(string)

			alias := modName
			if len(v) == 4 && v[2].(Symbol) == "as" {
				alias = string(v[3].(Symbol))
			}

			moduleEnv := NewEnv(nil)

			if !loadBuiltinModule(modName, moduleEnv) {
				loadFileModule(modName, moduleEnv)
			}

			env.Set(alias, Value{
				Type:  ModuleType,
				Value: &ModuleValue{Env: moduleEnv},
			})
			return Nil()
		}
		// if
		if sym, ok := op.(Symbol); ok && string(sym) == "if" {
			cond := eval(v[1], env)
			if cond.Value.(bool) {
				return eval(v[2], env)
			}
			return eval(v[3], env)
		}

		// while
		if sym, ok := op.(Symbol); ok && string(sym) == "while" {
			for {
				cond := eval(v[1], env)
				if !cond.Value.(bool) {
					break
				}
				func() {
					defer func() {
						if r := recover(); r != nil {
							switch r.(type) {
							case BreakSignal:
								panic(r)
							case ContinueSignal:
							default:
								panic(r)
							}
						}
					}()
					for _, e := range v[2:] {
						eval(e, env)
					}
				}()
			}
			return Nil()
		}

		// break / continue
		if sym, ok := op.(Symbol); ok {
			switch string(sym) {
			case "break":
				panic(BreakSignal{})
			case "continue":
				panic(ContinueSignal{})
			}
		}

		// 调用函数
		// 函数 / 内置 / native 调用（统一入口）
		if sym, ok := op.(Symbol); ok {
			name := string(sym)

			// 先查环境（用户函数 / native / module）
			if val, ok := env.Get(name); ok {
				switch val.Type {

				case FunctionType:
					fn := val.Value.(*Function)
					if len(fn.Params) != len(v[1:]) {
						panic("wrong number of arguments")
					}
					local := NewEnv(fn.Env)
					for i, param := range fn.Params {
						local.Set(param, eval(v[i+1], env))
					}
					var result Value
					for _, expr := range fn.Body {
						result = eval(expr, local)
					}
					return result

				case NativeFuncType:
					var args []Value
					for _, a := range v[1:] {
						args = append(args, eval(a, env))
					}
					return val.Value.(NativeFunc)(args)
				}
			}

			// 否则当作 builtin
			return callBuiltin(name, v[1:], env)
		}

		panic(fmt.Sprintf("unknown expr: %v", expr))
	}
	panic(fmt.Sprintf("unknown expr type: %T", expr))
}
