package main

type Env struct {
	vars  map[string]Value
	outer *Env
}

func NewEnv(outer *Env) *Env {
	return &Env{
		vars:  make(map[string]Value),
		outer: outer,
	}
}

func (e *Env) Get(name string) (Value, bool) {
	v, ok := e.vars[name]
	if ok {
		return v, true
	}
	if e.outer != nil {
		return e.outer.Get(name)
	}
	return Nil(), false
}

func (e *Env) Set(name string, v Value) {
	e.vars[name] = v
}
