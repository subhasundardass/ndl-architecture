// Package sema resolves names and checks the starter language's types.
package sema

import "github.com/ndl/nodra-definition-language/compiler/ast"

// Type is a provisional type in the Phase 1 executable subset.
// The language-wide type naming and inference rules remain undecided.
type Type string

const (
	TypeUnknown Type = "<unknown>"
	TypeInt     Type = "Int"
	TypeString  Type = "String"
	TypeBool    Type = "Bool"
	TypeVoid    Type = "Void"
)

// FunctionSignature describes a callable symbol visible to semantic analysis.
type FunctionSignature struct {
	Parameters []Type
	Return     Type
}

// BuiltinFunction makes a standard-library/runtime function visible to the
// frontend without coupling compiler/sema to the runtime or framework packages.
// Multiple entries with the same name represent overloads.
type BuiltinFunction struct {
	Name      string
	Signature FunctionSignature
}

// Options supplies externally defined callable symbols. In particular, the
// standard library should provide print overloads here when wiring the compiler.
type Options struct {
	Builtins []BuiltinFunction
}

// Result contains semantic facts for later compiler phases.
type Result struct {
	ExpressionTypes map[ast.Expr]Type
	Functions       map[string]FunctionSignature
	Builtins         map[string][]FunctionSignature
}
