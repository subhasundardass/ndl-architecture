package parser

import (
	"testing"
	"github.com/ndl/nodra-definition-language/compiler/ast"
	"github.com/ndl/nodra-definition-language/compiler/lexer"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

func parseText(text string) (*ast.Program, int) {
	toks,ld:=lexer.Lex(source.New("test.ndl",text))
	program,pd:=Parse(toks)
	return program,len(ld)+len(pd)
}

func TestParseApprovedStarterSyntax(t *testing.T) {
	program,n:=parseText("fn main() { let message = \"Hello, NDL\"; print(message); }")
	if n!=0 { t.Fatalf("got %d diagnostics",n) }
	if len(program.Functions)!=1 || program.Functions[0].Name!="main" { t.Fatalf("unexpected program: %#v",program) }
	body:=program.Functions[0].Body
	if len(body.Statements)!=2 { t.Fatalf("got %d statements",len(body.Statements)) }
	if _,ok:=body.Statements[0].(*ast.LetStmt); !ok { t.Fatalf("first statement is %T",body.Statements[0]) }
	if _,ok:=body.Statements[1].(*ast.ExprStmt); !ok { t.Fatalf("second statement is %T",body.Statements[1]) }
}

func TestParseArithmeticPrecedence(t *testing.T) {
	program,n:=parseText("fn main() { let total = 10 + 20 * 3; }")
	if n!=0 { t.Fatalf("got %d diagnostics",n) }
	expr:=program.Functions[0].Body.Statements[0].(*ast.LetStmt).Value
	add,ok:=expr.(*ast.BinaryExpr); if !ok || add.Operator!="+" { t.Fatalf("root expression = %#v",expr) }
	mul,ok:=add.Right.(*ast.BinaryExpr); if !ok || mul.Operator!="*" { t.Fatalf("right expression = %#v",add.Right) }
}

func TestParseReportsMissingSemicolon(t *testing.T) {
	_,n:=parseText("fn main() { let x = 1 }")
	if n==0 { t.Fatal("expected syntax diagnostic") }
}
