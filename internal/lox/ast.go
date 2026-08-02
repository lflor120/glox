package lox

type Expr struct {
	Left, Right *Expr
	Operator Token
}