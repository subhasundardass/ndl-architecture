package ir

import (
	"testing"

	"github.com/ndl/nodra-definition-language/compiler/lexer"
	"github.com/ndl/nodra-definition-language/compiler/parser"
	"github.com/ndl/nodra-definition-language/compiler/sema"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

func compileToIR(t *testing.T, input string) *Module {
	t.Helper()
	tokens, lexDiagnostics := lexer.Lex(source.New("test.ndl", input))
	program, parseDiagnostics := parser.Parse(tokens)
	if len(lexDiagnostics)+len(parseDiagnostics) != 0 {
		t.Fatalf("frontend diagnostics: lexer=%v parser=%v", lexDiagnostics, parseDiagnostics)
	}
	options := sema.Options{Builtins: []sema.BuiltinFunction{
		{Name: "print", Signature: sema.FunctionSignature{Parameters: []sema.Type{sema.TypeString}, Return: sema.TypeVoid}},
		{Name: "print", Signature: sema.FunctionSignature{Parameters: []sema.Type{sema.TypeInt}, Return: sema.TypeVoid}},
	}}
	semantic, semanticDiagnostics := sema.Analyze(program, options)
	if len(semanticDiagnostics) != 0 {
		t.Fatalf("semantic diagnostics: %v", semanticDiagnostics)
	}
	module, lowerDiagnostics := Lower(program, semantic)
	if len(lowerDiagnostics) != 0 {
		t.Fatalf("lowering diagnostics: %v", lowerDiagnostics)
	}
	if verifyDiagnostics := Verify(module); len(verifyDiagnostics) != 0 {
		t.Fatalf("IR verification diagnostics: %v", verifyDiagnostics)
	}
	return module
}

func TestLowerApprovedStringStarter(t *testing.T) {
	module := compileToIR(t, `fn main() { let message = "Hello, NDL"; print(message); }`)
	if len(module.Functions) != 1 || module.Functions[0].Name != "main" {
		t.Fatalf("unexpected IR functions: %#v", module.Functions)
	}
	instructions := module.Functions[0].Blocks[0].Instructions
	if len(instructions) != 2 || instructions[0].Op != OpConstString || instructions[1].Op != OpCall {
		t.Fatalf("unexpected IR instructions: %#v", instructions)
	}
	if len(module.Externals) != 2 {
		t.Fatalf("expected injected print overloads, got %d", len(module.Externals))
	}
}

func TestLowerArithmeticPrecedence(t *testing.T) {
	module := compileToIR(t, `fn main() { let total = 10 + 20 * 3; print(total); }`)
	instructions := module.Functions[0].Blocks[0].Instructions
	if len(instructions) != 6 {
		t.Fatalf("got %d instructions: %#v", len(instructions), instructions)
	}
	if instructions[3].Op != OpBinary || instructions[3].Operator != "*" {
		t.Fatalf("expected multiplication before addition, got %#v", instructions[3])
	}
	if instructions[4].Op != OpBinary || instructions[4].Operator != "+" {
		t.Fatalf("expected addition after multiplication, got %#v", instructions[4])
	}
}

func TestLowerParametersAndInternalCalls(t *testing.T) {
	module := compileToIR(t, `fn greet(name: String) { print(name); } fn main() { greet("hello"); }`)
	if len(module.Functions) != 2 {
		t.Fatalf("expected two functions, got %d", len(module.Functions))
	}
	if len(module.Functions[0].Parameters) != 1 || module.Functions[0].Parameters[0].Type != TypeString {
		t.Fatalf("unexpected parameter lowering: %#v", module.Functions[0].Parameters)
	}
}

func TestVerifyRejectsUndefinedValue(t *testing.T) {
	module := &Module{Functions: []Function{{
		Name: "main",
		Signature: Signature{Return: TypeVoid},
		Blocks: []BasicBlock{{
			Name: "entry",
			Terminator: TermReturn,
			Instructions: []Instruction{{
				Op: OpBinary, Result: 1, Type: TypeInt, Operator: "+",
				Operands: []ValueID{99, 100},
			}},
		}},
	}}}
	if issues := Verify(module); len(issues) == 0 {
		t.Fatal("expected verifier to reject undefined values")
	}
}
