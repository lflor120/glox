package lox

import (
	"fmt"
)

type Token struct {
	TokenType TokenType
	Lexeme    string
	Literal   any
	Line      int
}

func (t *Token) String() string {
	return fmt.Sprintf("Token type: %s Lexeme: %s Literal: %v", t.TokenType.String(), t.Lexeme, t.Literal)
}
