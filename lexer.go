package main

import "fmt"

type Lexer struct {
	tokens []Token
	idx    int
	input  string
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		tokens: []Token{},
		idx:    0,
		input:  input,
	}
}

func (l *Lexer) ReadInput() {
	for {
		if l.isAtEnd() || l.Peek() == '\n' {
			return
		}

		if l.Peek() == ' ' {
			l.idx++
		} else if IsNum(l.Peek()) {
			num := l.ScanNumber()
			l.tokens = append(l.tokens, NewToken(num, NUMBER))
		} else if IsOperator(l.Peek()) {
			op, op_type := l.ScanOperator()
			switch op_type {
			case PLUS:
				l.tokens = append(l.tokens, NewToken(ToByteArr(op), PLUS))
			case MINUS:
				l.tokens = append(l.tokens, NewToken(ToByteArr(op), MINUS))
			case MULTIPLICATION:
				l.tokens = append(l.tokens, NewToken(ToByteArr(op), MULTIPLICATION))
			case DIVISION:
				l.tokens = append(l.tokens, NewToken(ToByteArr(op), DIVISION))
			}
		} else {
			panic(fmt.Sprintf("Error at index: %v", l.idx))
		}
	}
}

func (l *Lexer) ScanNumber() []byte {
	var nums []byte

	for !l.isAtEnd() {
		curr := l.Peek()

		if curr == '\n' || (!IsNum(curr) && curr != '.') {
			break
		}

		nums = append(nums, curr)
		l.Skip(1)
	}

	return nums
}

func (l *Lexer) ScanOperator() (byte, TokenType) {
	var op byte
	var op_type TokenType

	switch l.Peek() {
	case '+':
		op = '+'
		op_type = PLUS
	case '-':
		op = '-'
		op_type = MINUS
	case '*':
		op = '*'
		op_type = MULTIPLICATION
	case '/':
		op = '/'
		op_type = DIVISION
	default:
		op = '0'
		op_type = NIL
	}

	l.Skip(1)
	return op, op_type
}

func (l *Lexer) Peek() byte {
	if l.isAtEnd() {
		return 0
	}
	return l.input[l.idx]
}

func (l *Lexer) isAtEnd() bool {
	return l.idx >= len(l.input)
}

func (l *Lexer) Skip(value int) {
	l.idx += value
}

func (l *Lexer) Print() {
	for _, token := range l.tokens {
		var token_type string

		switch token.token_type {
		case NUMBER:
			token_type = "NUMBER"
		case PLUS:
			token_type = "PLUS"
		case MINUS:
			token_type = "MINUS"
		case MULTIPLICATION:
			token_type = "MULTIPLICATION"
		case DIVISION:
			token_type = "DIVISION"
		}

		fmt.Printf("TOKEN: %v | TYPE: %v\n", string(token.token), token_type)
	}
}
