// Package token defines lexical tokens shared by compiler frontend stages.
package token

import "github.com/ndl/nodra-definition-language/compiler/source"

type Kind uint8
const (
	Invalid Kind = iota
	EOF
	Identifier
	Integer
	String
	LeftParen
	RightParen
	LeftBrace
	RightBrace
	LeftBracket
	RightBracket
	Comma
	Colon
	Semicolon
	Dot
	Plus
	Minus
	Star
	Slash
	Percent
	Assign
	Equal
	Bang
	NotEqual
	Less
	LessEqual
	Greater
	GreaterEqual
	And
	Or
	Arrow
)

func (k Kind) String() string {
	names := [...]string{"invalid","eof","identifier","integer","string","(",")","{","}","[","]",",",":",";",".","+","-","*","/","%","=","==","!","!=","<","<=",">",">=","&&","||","->"}
	if int(k) >= len(names) { return "unknown" }
	return names[k]
}

type Token struct {
	Kind Kind
	Lexeme string
	Value string
	Span source.Span
}
