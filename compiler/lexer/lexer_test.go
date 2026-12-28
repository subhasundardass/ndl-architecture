package lexer

import (
	"testing"
	"github.com/ndl/nodra-definition-language/compiler/source"
	"github.com/ndl/nodra-definition-language/compiler/token"
)

func TestLexBasicTokens(t *testing.T) {
	tokens,diags:=Lex(source.New("test.ndl","total = 12 + 3"))
	if len(diags)!=0 { t.Fatalf("unexpected diagnostics: %#v",diags) }
	want:=[]token.Kind{token.Identifier,token.Assign,token.Integer,token.Plus,token.Integer,token.EOF}
	if len(tokens)!=len(want) { t.Fatalf("got %d tokens, want %d",len(tokens),len(want)) }
	for i,k:=range want { if tokens[i].Kind!=k { t.Errorf("token %d: got %s, want %s",i,tokens[i].Kind,k) } }
	if tokens[2].Value!="12" { t.Errorf("integer value = %q",tokens[2].Value) }
}

func TestLexStringEscapesAndUnicode(t *testing.T) {
	tokens,diags:=Lex(source.New("unicode.ndl","greeting = \"hé\\n\""))
	if len(diags)!=0 { t.Fatalf("unexpected diagnostics: %#v",diags) }
	if tokens[2].Kind!=token.String || tokens[2].Value!="hé\n" { t.Fatalf("unexpected string token: %#v",tokens[2]) }
	if tokens[2].Span.Start.Column!=12 { t.Errorf("start column = %d, want 12",tokens[2].Span.Start.Column) }
}

func TestLexReportsUnterminatedString(t *testing.T) {
	tokens,diags:=Lex(source.New("bad.ndl", "\"oops"))
	if len(diags)!=1 || diags[0].Code!="LEX001" { t.Fatalf("unexpected diagnostics: %#v",diags) }
	if tokens[0].Kind!=token.Invalid || tokens[len(tokens)-1].Kind!=token.EOF { t.Fatalf("unexpected tokens: %#v",tokens) }
}

func TestLexReportsInvalidCharacter(t *testing.T) {
	_,diags:=Lex(source.New("bad.ndl","@"))
	if len(diags)!=1 || diags[0].Code!="LEX004" { t.Fatalf("unexpected diagnostics: %#v",diags) }
}
