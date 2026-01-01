package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/chzyer/readline"
)

func init() {
	registerModule(&StrModule{})
}

func main() {
	env := NewEnv(nil)

	// 文件执行
	if len(os.Args) > 1 {
		filename := os.Args[1]
		content, err := os.ReadFile(filename)
		if err != nil {
			fmt.Println("Cannot read file:", filename, err)
			return
		}
		tokens := tokenize(string(content))
		exprs := parseAll(tokens)

		var result Value
		for _, expr := range exprs {
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Println("error:", r)
					}
				}()
				result = eval(expr, env)
			}()
		}
		_ = result
		return
	}

	// 使用 readline 改进 REPL
	rl, err := readline.NewEx(&readline.Config{
		Prompt:            ">>> ",
		HistoryFile:       "/tmp/minilisp_history",
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
	})
	if err != nil {
		fmt.Println("Failed to initialize readline:", err)
		return
	}
	defer rl.Close()

	fmt.Println("Mini Lisp Interpreter v1 with functions (Enhanced with readline)")

	var buffer string
	openParens := 0
	continuationPrompt := "... "

	for {
		if openParens > 0 {
			rl.SetPrompt(continuationPrompt)
		} else {
			rl.SetPrompt(">>> ")
		}

		line, err := rl.Readline()
		if err != nil { // EOF 或 Ctrl+C
			if err == readline.ErrInterrupt {
				if buffer != "" {
					buffer = ""
					openParens = 0
					continue
				}
			}
			break
		}

		buffer += line + "\n"
		openParens += countParens(line)

		if openParens > 0 {
			continue
		}

		tokens := tokenize(buffer)
		exprs := parseAll(tokens)

		for _, expr := range exprs {
			func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Println("error:", r)
					}
				}()
				val := eval(expr, env)
				if val.Type != NilType {
					// 使用 readline 的打印方法，避免与输入提示冲突
					rl.Write([]byte(fmt.Sprintln(val.Value)))
				}
			}()
		}

		buffer = ""
		openParens = 0
	}
}

// countParens 用于判断 REPL 多行输入
func countParens(line string) int {
	count := 0
	for _, c := range line {
		if c == '(' {
			count++
		} else if c == ')' {
			count--
		}
	}
	return count
}