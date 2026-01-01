package main

import "strconv"

func parse(tokens []string) (Expr, []string) {
	token := tokens[0]
	tokens = tokens[1:]

	if token == "(" {
		var list List
		for tokens[0] != ")" {
			var expr Expr
			expr, tokens = parse(tokens)
			list = append(list, expr)
		}
		return list, tokens[1:]
	}

	// string literal
	if token[0] == '"' && token[len(token)-1] == '"' {
		return StringLiteral(token[1 : len(token)-1]), tokens
	}

	if n, err := strconv.ParseFloat(token, 64); err == nil {
		return n, tokens
	}

	return Symbol(token), tokens
}

// parseAll 解析所有 token 为多个表达式
func parseAll(tokens []string) []Expr {
	var exprs []Expr
	for len(tokens) > 0 {
		var expr Expr
		expr, tokens = parse(tokens)
		exprs = append(exprs, expr)
	}
	return exprs
}
