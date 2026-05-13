package main

type TokenType int

const (
	NUMBER TokenType = iota
	PLUS
	MINUS
	MULTIPLICATION
	DIVISION
	NIL
	EOF
)

type Token struct {
	token      []byte
	token_type TokenType
	position   uint
}

func NewToken(token []byte, token_type TokenType) Token {
	return Token{
		token:      token,
		token_type: token_type,
	}
}
