package main

type Module interface {
	Name() string
	Load(env *Env)
}
