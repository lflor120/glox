package lox

type Binary struct {
	Left,Right *Expr
	Operator Token
}
type Grouping struct {
	Expression *Expr
}
type Literal struct {
	Value any
}
type Unary struct {
	Operator Token
	Right *Expr
}
