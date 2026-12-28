package ir

import (
	"fmt"

	"github.com/ndl/nodra-definition-language/compiler/diagnostics"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

type valueInfo struct { typeOf Type }

func Verify(module *Module) []diagnostics.Diagnostic {
	if module == nil {
		return []diagnostics.Diagnostic{diagnostics.NewError("IRV001", "cannot verify a nil IR module", source.Span{})}
	}
	var issues []diagnostics.Diagnostic
	functions := make(map[string]Signature)
	externals := make(map[string][]Signature)
	for _, fn := range module.Functions {
		if _, exists := functions[fn.Name]; exists {
			issues = append(issues, diagnostics.NewError("IRV002", fmt.Sprintf("duplicate IR function %q", fn.Name), fn.Span))
			continue
		}
		functions[fn.Name] = fn.Signature
	}
	for _, external := range module.Externals {
		externals[external.Name] = append(externals[external.Name], external.Signature)
	}
	for _, fn := range module.Functions {
		issues = append(issues, verifyFunction(fn, functions, externals)...)
	}
	return issues
}

func verifyFunction(fn Function, functions map[string]Signature, externals map[string][]Signature) []diagnostics.Diagnostic {
	var issues []diagnostics.Diagnostic
	values := make(map[ValueID]valueInfo)
	for i, param := range fn.Parameters {
		if param.Value == NoValue {
			issues = append(issues, diagnostics.NewError("IRV003", "function parameter has invalid value ID", fn.Span))
			continue
		}
		if _, exists := values[param.Value]; exists {
			issues = append(issues, diagnostics.NewError("IRV004", "duplicate parameter value ID", fn.Span))
			continue
		}
		values[param.Value] = valueInfo{typeOf: param.Type}
		if i >= len(fn.Signature.Parameters) || fn.Signature.Parameters[i] != param.Type {
			issues = append(issues, diagnostics.NewError("IRV005", "parameter type does not match function signature", fn.Span))
		}
	}
	if len(fn.Parameters) != len(fn.Signature.Parameters) {
		issues = append(issues, diagnostics.NewError("IRV006", "parameter count does not match function signature", fn.Span))
	}
	if fn.Signature.Return != TypeVoid {
		issues = append(issues, diagnostics.NewError("IRV028", "non-Void function results are not supported by the Phase 1 IR", fn.Span))
	}
	if len(fn.Blocks) == 0 {
		return append(issues, diagnostics.NewError("IRV007", "function has no basic blocks", fn.Span))
	}
	if fn.Blocks[0].Name != "entry" {
		issues = append(issues, diagnostics.NewError("IRV008", "first basic block must be named entry", fn.Blocks[0].Span))
	}
	for blockIndex, block := range fn.Blocks {
		if block.Terminator != TermReturn {
			issues = append(issues, diagnostics.NewError("IRV009", "basic block is missing a return terminator", block.Span))
		}
		if blockIndex != 0 {
			issues = append(issues, diagnostics.NewError("IRV010", "multiple blocks are not supported by the Phase 1 IR verifier", block.Span))
		}
		for _, instruction := range block.Instructions {
			issues = append(issues, verifyInstruction(instruction, values, functions, externals)...)
		}
	}
	return issues
}

func verifyInstruction(instruction Instruction, values map[ValueID]valueInfo, functions map[string]Signature, externals map[string][]Signature) []diagnostics.Diagnostic {
	var issues []diagnostics.Diagnostic
	for _, operand := range instruction.Operands {
		if _, exists := values[operand]; !exists || operand == NoValue {
			issues = append(issues, diagnostics.NewError("IRV011", fmt.Sprintf("instruction uses undefined value %d", operand), instruction.Span))
		}
	}
	switch instruction.Op {
	case OpConstInt:
		if instruction.Type != TypeInt || instruction.Result == NoValue || len(instruction.Operands) != 0 {
			issues = append(issues, diagnostics.NewError("IRV012", "invalid integer constant instruction", instruction.Span))
		}
	case OpConstString:
		if instruction.Type != TypeString || instruction.Result == NoValue || len(instruction.Operands) != 0 {
			issues = append(issues, diagnostics.NewError("IRV013", "invalid string constant instruction", instruction.Span))
		}
	case OpConstBool:
		if instruction.Type != TypeBool || instruction.Result == NoValue || len(instruction.Operands) != 0 {
			issues = append(issues, diagnostics.NewError("IRV014", "invalid boolean constant instruction", instruction.Span))
		}
	case OpUnary:
		if len(instruction.Operands) != 1 {
			issues = append(issues, diagnostics.NewError("IRV015", "unary instruction must have one operand", instruction.Span))
			break
		}
		operand, ok := values[instruction.Operands[0]]
		if !ok { break }
		expected := TypeInt
		switch instruction.Operator {
		case "-":
			expected = TypeInt
		case "!":
			expected = TypeBool
		default:
			issues = append(issues, diagnostics.NewError("IRV029", "unknown unary operator", instruction.Span))
		}
		if operand.typeOf != expected || instruction.Type != expected || instruction.Result == NoValue {
			issues = append(issues, diagnostics.NewError("IRV016", "unary instruction has incompatible types", instruction.Span))
		}
	case OpBinary:
		if len(instruction.Operands) != 2 {
			issues = append(issues, diagnostics.NewError("IRV017", "binary instruction must have two operands", instruction.Span))
			break
		}
		left, lok := values[instruction.Operands[0]]
		right, rok := values[instruction.Operands[1]]
		if !lok || !rok { break }
		if left.typeOf != right.typeOf {
			issues = append(issues, diagnostics.NewError("IRV018", "binary instruction operands have different types", instruction.Span))
			break
		}
		expectedResult := TypeInt
		switch instruction.Operator {
		case "+", "-", "*", "/", "%":
			if left.typeOf != TypeInt { issues = append(issues, diagnostics.NewError("IRV019", "arithmetic instruction requires Int operands", instruction.Span)) }
		case "<", "<=", ">", ">=":
			if left.typeOf != TypeInt { issues = append(issues, diagnostics.NewError("IRV020", "comparison instruction requires Int operands", instruction.Span)) }
			expectedResult = TypeBool
		case "==", "!=":
			expectedResult = TypeBool
		case "&&", "||":
			if left.typeOf != TypeBool { issues = append(issues, diagnostics.NewError("IRV021", "logical instruction requires Bool operands", instruction.Span)) }
			expectedResult = TypeBool
		default:
			issues = append(issues, diagnostics.NewError("IRV022", "unknown binary operator", instruction.Span))
		}
		if instruction.Type != expectedResult || instruction.Result == NoValue {
			issues = append(issues, diagnostics.NewError("IRV023", "binary instruction result type is incorrect", instruction.Span))
		}
	case OpCall:
		signature, found := functions[instruction.Target]
		if !found {
			for _, candidate := range externals[instruction.Target] {
				if callMatches(instruction, candidate, values) {
					signature, found = candidate, true
					break
				}
			}
		}
		if !found {
			issues = append(issues, diagnostics.NewError("IRV024", fmt.Sprintf("call to unknown or incompatible function %q", instruction.Target), instruction.Span))
			break
		}
		if !callMatches(instruction, signature, values) {
			issues = append(issues, diagnostics.NewError("IRV025", fmt.Sprintf("call to %q does not match its signature", instruction.Target), instruction.Span))
		}
	default:
		issues = append(issues, diagnostics.NewError("IRV026", "unknown IR instruction", instruction.Span))
	}
	if instruction.Result != NoValue {
		if _, exists := values[instruction.Result]; exists {
			issues = append(issues, diagnostics.NewError("IRV027", "IR value ID is defined more than once", instruction.Span))
		} else {
			values[instruction.Result] = valueInfo{typeOf: instruction.Type}
		}
	}
	return issues
}

func callMatches(instruction Instruction, signature Signature, values map[ValueID]valueInfo) bool {
	if len(instruction.Operands) != len(signature.Parameters) || instruction.Type != signature.Return {
		return false
	}
	for i, operand := range instruction.Operands {
		value, ok := values[operand]
		if !ok || value.typeOf != signature.Parameters[i] {
			return false
		}
	}
	if signature.Return == TypeVoid {
		return instruction.Result == NoValue
	}
	return instruction.Result != NoValue
}
