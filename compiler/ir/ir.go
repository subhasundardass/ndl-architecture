// Package ir defines a typed, backend-neutral intermediate representation.
package ir

import "github.com/ndl/nodra-definition-language/compiler/source"

// Type is the starter IR's scalar type identifier.
type Type string

const (
	TypeUnknown Type = "<unknown>"
	TypeInt     Type = "Int"
	TypeString  Type = "String"
	TypeBool    Type = "Bool"
	TypeVoid    Type = "Void"
)

// ValueID identifies an SSA-like value within one function. Zero is reserved
// to mean that an instruction does not produce a value.
type ValueID uint32

const NoValue ValueID = 0

type Op uint8

const (
	OpConstInt Op = iota
	OpConstString
	OpConstBool
	OpUnary
	OpBinary
	OpCall
)

type Instruction struct {
	Op          Op
	Result      ValueID
	Type        Type
	Operands    []ValueID
	Operator    string
	Target      string
	IntValue    int64
	StringValue string
	BoolValue   bool
	Span        source.Span
}

type Parameter struct {
	Name  string
	Value ValueID
	Type  Type
}

type Terminator uint8

const (
	TermInvalid Terminator = iota
	TermReturn
)

// BasicBlock is a straight-line sequence in the current language subset.
// Control-flow constructs will introduce multiple blocks in a later IR revision.
type BasicBlock struct {
	Name         string
	Instructions []Instruction
	Terminator   Terminator
	Span         source.Span
}

type Signature struct {
	Parameters []Type
	Return     Type
}

type ExternalFunction struct {
	Name      string
	Signature Signature
}

type Function struct {
	Name       string
	Parameters []Parameter
	Signature  Signature
	Blocks     []BasicBlock
	Span       source.Span
}

type Module struct {
	Functions []Function
	Externals []ExternalFunction
}
