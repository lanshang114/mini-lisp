package main

//import "strings"

func tokenize(input string) []string {
	var tokens []string
	inString := false
	current := ""

	for i := 0; i < len(input); i++ {
		c := input[i]

		if c == '"' {
			if inString {
				current += string(c)
				tokens = append(tokens, current)
				current = ""
				inString = false
			} else {
				inString = true
				current = `"`
			}
			continue
		}

		if inString {
			current += string(c)
			continue
		}

		if c == '(' || c == ')' {
			if current != "" {
				tokens = append(tokens, current)
				current = ""
			}
			tokens = append(tokens, string(c))
			continue
		}

		if c == ' ' || c == '\n' || c == '\t' {
			if current != "" {
				tokens = append(tokens, current)
				current = ""
			}
			continue
		}

		current += string(c)
	}

	if current != "" {
		tokens = append(tokens, current)
	}

	return tokens
}
