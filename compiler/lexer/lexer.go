package lexer

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ndl/nodra-definition-language/compiler/diagnostics"
	"github.com/ndl/nodra-definition-language/compiler/source"
	"github.com/ndl/nodra-definition-language/compiler/token"
)

type Lexer struct {
	src *source.Source
	runes []rune
	index int
	offset int
	line int
	column int
}

func New(src *source.Source) *Lexer { return &Lexer{src:src, runes:[]rune(src.Text), line:1, column:1} }

// Lex converts source text to tokens and structured lexical diagnostics.
// The final EOF token is always present.
func Lex(src *source.Source) ([]token.Token, []diagnostics.Diagnostic) { return New(src).Scan() }

func (l *Lexer) Scan() ([]token.Token, []diagnostics.Diagnostic) {
	var tokens []token.Token
	var diags []diagnostics.Diagnostic
	for {
		l.skipWhitespace()
		start := l.position()
		if l.atEnd() {
			tokens = append(tokens, token.Token{Kind:token.EOF, Span:source.Span{Start:start, End:start}})
			return tokens, diags
		}
		switch r:=l.peek(); {
		case isIdentifierStart(r): tokens=append(tokens,l.identifier())
		case unicode.IsDigit(r): tokens=append(tokens,l.number())
		case r=='"':
			tok, diag:=l.stringLiteral(); tokens=append(tokens,tok)
			if diag!=nil { diags=append(diags,*diag) }
		default:
			tok, diag:=l.operatorOrPunctuation(); tokens=append(tokens,tok)
			if diag!=nil { diags=append(diags,*diag) }
		}
	}
}

func (l *Lexer) skipWhitespace() { for !l.atEnd() && unicode.IsSpace(l.peek()) { l.advance() } }

func (l *Lexer) identifier() token.Token {
	start,index:=l.position(),l.index
	l.advance()
	for !l.atEnd() && isIdentifierContinue(l.peek()) { l.advance() }
	lexeme:=string(l.runes[index:l.index])
	return token.Token{Kind:token.Identifier,Lexeme:lexeme,Value:lexeme,Span:source.Span{Start:start,End:l.position()}}
}

func (l *Lexer) number() token.Token {
	start,index:=l.position(),l.index
	for !l.atEnd() && unicode.IsDigit(l.peek()) { l.advance() }
	lexeme:=string(l.runes[index:l.index])
	return token.Token{Kind:token.Integer,Lexeme:lexeme,Value:lexeme,Span:source.Span{Start:start,End:l.position()}}
}

func (l *Lexer) stringLiteral() (token.Token,*diagnostics.Diagnostic) {
	start,index:=l.position(),l.index
	l.advance()
	var value strings.Builder
	for !l.atEnd() && l.peek()!='"' {
		if l.peek()=='\n' || l.peek()=='\r' {
			l.advance(); span:=source.Span{Start:start,End:l.position()}
			d:=diagnostics.NewError("LEX002","newline in string literal",span)
			return token.Token{Kind:token.Invalid,Lexeme:string(l.runes[index:l.index]),Span:span},&d
		}
		if l.peek()=='\\' {
			l.advance()
			if l.atEnd() { break }
			escaped:=l.advance()
			switch escaped {
			case 'n': value.WriteByte('\n')
			case 'r': value.WriteByte('\r')
			case 't': value.WriteByte('\t')
			case '"': value.WriteRune('"')
			case '\\': value.WriteRune('\\')
			default:
				span:=source.Span{Start:start,End:l.position()}
				d:=diagnostics.NewError("LEX003","unsupported escape sequence",span)
				return token.Token{Kind:token.Invalid,Lexeme:string(l.runes[index:l.index]),Span:span},&d
			}
			continue
		}
		value.WriteRune(l.advance())
	}
	if l.atEnd() {
		span:=source.Span{Start:start,End:l.position()}
		d:=diagnostics.NewError("LEX001","unterminated string literal",span)
		return token.Token{Kind:token.Invalid,Lexeme:string(l.runes[index:l.index]),Span:span},&d
	}
	l.advance()
	return token.Token{Kind:token.String,Lexeme:string(l.runes[index:l.index]),Value:value.String(),Span:source.Span{Start:start,End:l.position()}},nil
}

func (l *Lexer) operatorOrPunctuation() (token.Token,*diagnostics.Diagnostic) {
	start,index:=l.position(),l.index
	r:=l.advance()
	kind:=token.Invalid
	switch r {
	case '(': kind=token.LeftParen
	case ')': kind=token.RightParen
	case '{': kind=token.LeftBrace
	case '}': kind=token.RightBrace
	case '[': kind=token.LeftBracket
	case ']': kind=token.RightBracket
	case ',': kind=token.Comma
	case ':': kind=token.Colon
	case ';': kind=token.Semicolon
	case '.': kind=token.Dot
	case '+': kind=token.Plus
	case '*': kind=token.Star
	case '/': kind=token.Slash
	case '%': kind=token.Percent
	case '-': kind=token.Minus; if l.match('>') { kind=token.Arrow }
	case '=': kind=token.Assign; if l.match('=') { kind=token.Equal }
	case '!': kind=token.Bang; if l.match('=') { kind=token.NotEqual }
	case '<': kind=token.Less; if l.match('=') { kind=token.LessEqual }
	case '>': kind=token.Greater; if l.match('=') { kind=token.GreaterEqual }
	case '&': if l.match('&') { kind=token.And }
	case '|': if l.match('|') { kind=token.Or }
	}
	lexeme:=string(l.runes[index:l.index])
	span:=source.Span{Start:start,End:l.position()}
	if kind!=token.Invalid { return token.Token{Kind:kind,Lexeme:lexeme,Value:lexeme,Span:span},nil }
	d:=diagnostics.NewError("LEX004","unexpected character "+strconv.Quote(lexeme),span)
	return token.Token{Kind:token.Invalid,Lexeme:lexeme,Span:span},&d
}

func (l *Lexer) match(want rune) bool { if l.atEnd() || l.peek()!=want { return false }; l.advance(); return true }
func (l *Lexer) peek() rune { return l.runes[l.index] }
func (l *Lexer) atEnd() bool { return l.index>=len(l.runes) }
func (l *Lexer) position() source.Position { return source.Position{Offset:l.offset,Line:l.line,Column:l.column} }
func (l *Lexer) advance() rune {
	r:=l.runes[l.index]; l.index++; l.offset+=utf8.RuneLen(r)
	if r=='\n' { l.line++; l.column=1 } else { l.column++ }
	return r
}
func isIdentifierStart(r rune) bool { return r=='_' || unicode.IsLetter(r) }
func isIdentifierContinue(r rune) bool { return isIdentifierStart(r) || unicode.IsDigit(r) }
