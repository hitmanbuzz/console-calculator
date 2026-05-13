package main

import (
	"slices"
	"strconv"
)

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens, pos: 0}
}

func (p *Parser) ParseExpression() Expr {
	expr := p.parseTerm()

	for p.match(PLUS, MINUS) {
		op := p.previous().token_type
		right := p.parseTerm()
		expr = &BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: right,
		}
	}

	return expr
}

// parses * and / with higher precedence.
func (p *Parser) parseTerm() Expr {
	expr := p.parseFactor()

	for p.match(MULTIPLICATION, DIVISION) {
		op := p.previous().token_type
		right := p.parseFactor()
		expr = &BinaryExpr{
			Left:  expr,
			Op:    op,
			Right: right,
		}
	}

	return expr
}

// parse number
func (p *Parser) parseFactor() Expr {
	tok := p.advance()
	switch tok.token_type {
	case NUMBER:
		val, err := strconv.ParseFloat(string(tok.token), 64)
		if err != nil {
			panic("invalid number: " + string(tok.token))
		}
		return &NumberExpr{Value: val}
	default:
		panic("unexpected token in factor")
	}
}

func (p *Parser) isAtEnd() bool {
	return p.pos >= len(p.tokens)
}

func (p *Parser) peek() Token {
	if p.isAtEnd() {
		return Token{token_type: EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	if !p.isAtEnd() {
		p.pos++
	}
	return p.previous()
}

func (p *Parser) previous() Token {
	return p.tokens[p.pos-1]
}

// match checks if the current token type matches any of the given types;
// if so, it consumes the token (advance) and returns true.
func (p *Parser) match(types ...TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	currType := p.peek().token_type
	if slices.Contains(types, currType) {
		p.advance()
		return true
	}
	return false
}
