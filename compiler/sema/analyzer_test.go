package sema

import (
	"testing"

	"github.com/ndl/nodra-definition-language/compiler/lexer"
	"github.com/ndl/nodra-definition-language/compiler/parser"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

func analyzeText(t *testing.T, text string, builtins []BuiltinFunction) []string {
	t.Helper()
	tokens, lexDiagnostics := lexer.Lex(source.New("test.ndl", text))
	program, parseDiagnostics := parser.Parse(tokens)
	if len(lexDiagnostics)+len(parseDiagnostics) != 0 {
		t.Fatalf("unexpected frontend diagnostics: lexer=%v parser=%v", lexDiagnostics, parseDiagnostics)
	}
	_, diagnostics := Analyze(program, Options{Builtins: builtins})
	codes := make([]string, len(diagnostics))
	for i, diagnostic := range diagnostics {
		codes[i] = diagnostic.Code
	}
	return codes
}

func TestAnalyzeStarterProgramsWithInjectedPrintOverloads(t *testing.T) {
	prints := []BuiltinFunction{
		{Name: "print", Signature: FunctionSignature{Parameters: []Type{TypeString}, Return: TypeVoid}},
		{Name: "print", Signature: FunctionSignature{Parameters: []Type{TypeInt}, Return: TypeVoid}},
	}
	for _, input := range []string{
		`fn main() { let message = "Hello, NDL"; print(message); }`,
		`fn main() { let total = 10 + 20 * 3; print(total); }`,
	} {
		if codes := analyzeText(t, input, prints); len(codes) != 0 {
			t.Fatalf("unexpected semantic diagnostics: %v", codes)
		}
	}
}

func TestAnalyzeReportsUndefinedNamesAndTypeMismatch(t *testing.T) {
	codes := analyzeText(t, `fn main() { let count: Int = "wrong"; print(missing); }`, []BuiltinFunction{
		{Name: "print", Signature: FunctionSignature{Parameters: []Type{TypeString}, Return: TypeVoid}},
	})
	if len(codes) != 2 || codes[0] != "SEMA005" || codes[1] != "SEMA007" {
		t.Fatalf("diagnostic codes = %v", codes)
	}
}

func TestAnalyzeReportsDuplicateDeclarations(t *testing.T) {
	codes := analyzeText(t, "fn main() { let x = 1; let x = 2; } fn main() {}", nil)
	if len(codes) != 2 || codes[0] != "SEMA001" || codes[1] != "SEMA006" {
		t.Fatalf("diagnostic codes = %v", codes)
	}
}

func TestAnalyzeRequiresTypedParametersAndChecksCalls(t *testing.T) {
	codes := analyzeText(t, "fn add(a, b: Int) { } fn main() { add(1, 2); add(1); }", nil)
	if len(codes) != 2 || codes[0] != "SEMA003" || codes[1] != "SEMA014" {
		t.Fatalf("diagnostic codes = %v", codes)
	}
}

func TestAnalyzeUnknownAnnotation(t *testing.T) {
	codes := analyzeText(t, "fn main() { let x: Decimal = 1; }", nil)
	if len(codes) != 1 || codes[0] != "SEMA016" {
		t.Fatalf("diagnostic codes = %v", codes)
	}
}


func TestAnalyzeRejectsVoidLocalInitializer(t *testing.T) {
	codes := analyzeText(t, "fn main() { let result = emit(); }", []BuiltinFunction{
		{Name: "emit", Signature: FunctionSignature{Return: TypeVoid}},
	})
	if len(codes) != 1 || codes[0] != "SEMA017" {
		t.Fatalf("diagnostic codes = %v", codes)
	}
}
