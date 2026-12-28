package parser

import (
	"fmt"
	"strconv"

	"github.com/ndl/nodra-definition-language/compiler/ast"
	"github.com/ndl/nodra-definition-language/compiler/diagnostics"
	"github.com/ndl/nodra-definition-language/compiler/source"
	"github.com/ndl/nodra-definition-language/compiler/token"
)

type Parser struct {
	tokens []token.Token
	current int
	diagnostics []diagnostics.Diagnostic
}

func New(tokens []token.Token) *Parser { return &Parser{tokens:tokens} }

func Parse(tokens []token.Token) (*ast.Program, []diagnostics.Diagnostic) {
	p:=New(tokens)
	program:=p.parseProgram()
	return program,p.diagnostics
}

func (p *Parser) parseProgram() *ast.Program {
	start:=p.peek().Span.Start
	program:=&ast.Program{}
	for !p.check(token.EOF) {
		before:=p.current
		fn:=p.parseFunction()
		if fn!=nil { program.Functions=append(program.Functions,fn) }
		if p.current==before { p.advance() }
	}
	program.Span=source.Span{Start:start,End:p.peek().Span.End}
	return program
}

func (p *Parser) parseFunction() *ast.FunctionDecl {
	start:=p.peek().Span.Start
	if !p.expectWord("fn","expected 'fn' to begin a function") { p.synchronize(); return nil }
	name:=p.expect(token.Identifier,"expected function name")
	p.expect(token.LeftParen,"expected '(' after function name")
	var params []ast.Parameter
	if !p.check(token.RightParen) {
		for {
			param:=p.expect(token.Identifier,"expected parameter name")
			typeName:=""
			if p.match(token.Colon) { t:=p.expect(token.Identifier,"expected parameter type"); typeName=t.Lexeme }
			params=append(params,ast.Parameter{Name:param.Lexeme,TypeName:typeName})
			if !p.match(token.Comma) { break }
		}
	}
	p.expect(token.RightParen,"expected ')' after parameters")
	body:=p.parseBlock()
	end:=body.Span.End
	return &ast.FunctionDecl{BaseNode:ast.BaseNode{Span:source.Span{Start:start,End:end}},Name:name.Lexeme,Parameters:params,Body:body}
}

func (p *Parser) parseBlock() *ast.BlockStmt {
	start:=p.peek().Span.Start
	p.expect(token.LeftBrace,"expected '{' to begin function body")
	block:=&ast.BlockStmt{}
	for !p.check(token.RightBrace) && !p.check(token.EOF) {
		before:=p.current
		if stmt:=p.parseStatement(); stmt!=nil { block.Statements=append(block.Statements,stmt) }
		if before==p.current { p.advance() }
	}
	end:=p.peek().Span.End
	p.expect(token.RightBrace,"expected '}' after block")
	block.Span=source.Span{Start:start,End:end}
	return block
}

func (p *Parser) parseStatement() ast.Stmt {
	if p.word("let") { return p.parseLet() }
	start:=p.peek().Span.Start
	expr:=p.parseExpression(0)
	end:=expr.GetSpan().End
	p.expect(token.Semicolon,"expected ';' after expression")
	return &ast.ExprStmt{BaseNode:ast.BaseNode{Span:source.Span{Start:start,End:end}},Expression:expr}
}

func (p *Parser) parseLet() ast.Stmt {
	start:=p.advance().Span.Start
	name:=p.expect(token.Identifier,"expected variable name")
	typeName:=""
	if p.match(token.Colon) { t:=p.expect(token.Identifier,"expected type name"); typeName=t.Lexeme }
	p.expect(token.Assign,"expected '=' in variable declaration")
	value:=p.parseExpression(0)
	end:=value.GetSpan().End
	p.expect(token.Semicolon,"expected ';' after variable declaration")
	return &ast.LetStmt{BaseNode:ast.BaseNode{Span:source.Span{Start:start,End:end}},Name:name.Lexeme,TypeName:typeName,Value:value}
}

func (p *Parser) parseExpression(minPrec int) ast.Expr {
	left:=p.parsePrefix()
	for {
		prec:=precedence(p.peek().Kind)
		if prec<minPrec { break }
		if p.match(token.LeftParen) {
			args:=[]ast.Expr{}
			if !p.check(token.RightParen) {
				for { args=append(args,p.parseExpression(0)); if !p.match(token.Comma) { break } }
			}
			end:=p.expect(token.RightParen,"expected ')' after arguments").Span.End
			left=&ast.CallExpr{BaseNode:ast.BaseNode{Span:source.Span{Start:left.GetSpan().Start,End:end}},Callee:left,Arguments:args}
			continue
		}
		op:=p.advance()
		right:=p.parseExpression(prec+1)
		left=&ast.BinaryExpr{BaseNode:ast.BaseNode{Span:source.Span{Start:left.GetSpan().Start,End:right.GetSpan().End}},Left:left,Operator:op.Lexeme,Right:right}
	}
	return left
}

func (p *Parser) parsePrefix() ast.Expr {
	t:=p.advance()
	switch t.Kind {
	case token.Integer:
		if _,err:=strconv.ParseInt(t.Value,10,64); err!=nil { p.error("PARSE002","integer literal is outside the supported 64-bit range",t.Span) }
		return &ast.IntegerExpr{BaseNode:ast.BaseNode{Span:t.Span},Value:t.Value}
	case token.String: return &ast.StringExpr{BaseNode:ast.BaseNode{Span:t.Span},Value:t.Value}
	case token.Identifier:
		if t.Lexeme=="true" || t.Lexeme=="false" { return &ast.BoolExpr{BaseNode:ast.BaseNode{Span:t.Span},Value:t.Lexeme=="true"} }
		return &ast.IdentifierExpr{BaseNode:ast.BaseNode{Span:t.Span},Name:t.Lexeme}
	case token.Minus,token.Bang:
		right:=p.parseExpression(7)
		return &ast.UnaryExpr{BaseNode:ast.BaseNode{Span:source.Span{Start:t.Span.Start,End:right.GetSpan().End}},Operator:t.Lexeme,Right:right}
	case token.LeftParen:
		expr:=p.parseExpression(0)
		end:=p.expect(token.RightParen,"expected ')' after expression").Span.End
		_ = end
		return expr
	default:
		p.error("PARSE001",fmt.Sprintf("expected expression, found %s",t.Kind),t.Span)
		return &ast.IntegerExpr{BaseNode:ast.BaseNode{Span:t.Span},Value:"0"}
	}
}

func precedence(k token.Kind) int {
	switch k {
	case token.Or: return 1
	case token.And: return 2
	case token.Equal,token.NotEqual: return 3
	case token.Less,token.LessEqual,token.Greater,token.GreaterEqual: return 4
	case token.Plus,token.Minus: return 5
	case token.Star,token.Slash,token.Percent: return 6
	case token.LeftParen: return 8
	default: return -1
	}
}

func (p *Parser) word(w string) bool { return p.check(token.Identifier) && p.peek().Lexeme==w }
func (p *Parser) expectWord(w,msg string) bool { if p.word(w) { p.advance(); return true }; p.error("PARSE001",msg,p.peek().Span); return false }
func (p *Parser) expect(k token.Kind,msg string) token.Token {
	if p.check(k) { return p.advance() }
	p.error("PARSE001",msg,p.peek().Span)
	return token.Token{Kind:k,Span:p.peek().Span}
}
func (p *Parser) match(k token.Kind) bool { if p.check(k) { p.advance(); return true }; return false }
func (p *Parser) check(k token.Kind) bool { return p.peek().Kind==k }
func (p *Parser) peek() token.Token { if len(p.tokens)==0 { return token.Token{Kind:token.EOF} }; i:=p.current; if i>=len(p.tokens) { i=len(p.tokens)-1 }; return p.tokens[i] }
func (p *Parser) advance() token.Token { t:=p.peek(); if p.current<len(p.tokens) { p.current++ }; return t }
func (p *Parser) error(code,msg string,span source.Span) { p.diagnostics=append(p.diagnostics,diagnostics.NewError(code,msg,span)) }
func (p *Parser) synchronize() { for !p.check(token.EOF) { if p.current>0 && p.tokens[p.current-1].Kind==token.Semicolon { return }; if p.word("fn") { return }; p.advance() } }
