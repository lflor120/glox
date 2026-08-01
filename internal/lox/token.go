package lox

import (
	"fmt"
)

type Token struct {
	TokenType TokenType
	// raw blob of characters
	Lexeme    string
	// the token's value, which can be nil at times
	Literal   any
	// the line this token occured on
	Line      int
}

func (t *Token) String() string {
	return fmt.Sprintf("Token type: %s Lexeme: %s Literal: %v", t.TokenType.String(), t.Lexeme, t.Literal)
}
