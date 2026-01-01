package main

var builtinModules = map[string]Module{}

func registerModule(m Module) {
	builtinModules[m.Name()] = m
}

func loadBuiltinModule(name string, env *Env) bool {
	m, ok := builtinModules[name]
	if !ok {
		return false
	}
	m.Load(env)
	return true
}
