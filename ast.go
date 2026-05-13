package main

type Expr interface {
	Eval() float64
}

type NumberExpr struct {
	Value float64
}

func (n *NumberExpr) Eval() float64 {
	return n.Value
}

type BinaryExpr struct {
	Left  Expr
	Op    TokenType
	Right Expr
}

func (b *BinaryExpr) Eval() float64 {
	left := b.Left.Eval()
	right := b.Right.Eval()

	switch b.Op {
	case PLUS:
		return left + right
	case MINUS:
		return left - right
	case MULTIPLICATION:
		return left * right
	case DIVISION:
		return left / right
	default:
		panic("unkown binary operator")
	}
}
