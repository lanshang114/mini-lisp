package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func callBuiltin(name string, args []Expr, env *Env) Value {
	switch name {
	case "+":
		sum := 0.0
		for _, a := range args {
			sum += eval(a, env).Value.(float64)
		}
		return Number(sum)
	case "-":
		if len(args) == 1 {
			return Number(-eval(args[0], env).Value.(float64))
		}
		res := eval(args[0], env).Value.(float64)
		for _, a := range args[1:] {
			res -= eval(a, env).Value.(float64)
		}
		return Number(res)
	case "*":
		prod := 1.0
		for _, a := range args {
			prod *= eval(a, env).Value.(float64)
		}
		return Number(prod)
	case "/":
		res := eval(args[0], env).Value.(float64)
		for _, a := range args[1:] {
			res /= eval(a, env).Value.(float64)
		}
		return Number(res)
	case "<":
		return Bool(eval(args[0], env).Value.(float64) < eval(args[1], env).Value.(float64))
	case "=":
		return Bool(eval(args[0], env).Value == eval(args[1], env).Value)
	case "print":
		for _, a := range args {
			fmt.Println(eval(a, env).Value)
		}
		return Nil()
	case "input":
		fmt.Print(eval(args[0], env).Value)
		in := bufio.NewReader(os.Stdin)
		text, _ := in.ReadString('\n')
		return String(strings.TrimSpace(text))
	case "getcwd":
		dir, err := os.Getwd()
		if err != nil {
			fmt.Println("Error: An error occurred while retrieving data")
			return Nil()
		}
		fmt.Println(dir)
		return String(dir)
	case "load":
		filename := eval(args[0], env).Value.(string)
		content, err := os.ReadFile(filename)
		if err != nil {
			panic("cannot read file: " + filename)
		}
		tokens := tokenize(string(content))
		exprs := parseAll(tokens)
		var result Value
		for _, e := range exprs {
			result = eval(e, env)
		}
		return result
	}
	panic("unknown function: " + name)
}
