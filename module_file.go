package main

import "os"

func loadFileModule(name string, env *Env) {
	path := "libs/" + name + ".ml"

	content, err := os.ReadFile(path)
	if err != nil {
		panic("cannot import module: " + name)
	}

	tokens := tokenize(string(content))
	exprs := parseAll(tokens)

	moduleEnv := NewEnv(nil)
	exports := map[string]Value{}

	for _, e := range exprs {
		if l, ok := e.(List); ok {
			if s, ok := l[0].(Symbol); ok && s == "export" {
				for _, x := range l[1:] {
					n := string(x.(Symbol))
					exports[n] = moduleEnv.vars[n]
				}
				continue
			}
		}
		eval(e, moduleEnv)
	}

	for k, v := range exports {
		env.Set(k, v)
	}
}
