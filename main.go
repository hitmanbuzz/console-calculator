package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("Enter Expression: ")
	scanner.Scan()
	input := scanner.Text()
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	lexer := NewLexer(input)
	lexer.ReadInput()

	parser := NewParser(lexer.tokens)
	expr := parser.ParseExpression()

	result := expr.Eval()

	fmt.Println("Result:", result)
}
