package sema

import (
	"fmt"

	"github.com/ndl/nodra-definition-language/compiler/ast"
	"github.com/ndl/nodra-definition-language/compiler/diagnostics"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

type variable struct {
	typeOf Type
	span   source.Span
}

type Analyzer struct {
	diagnostics []diagnostics.Diagnostic
	functions   map[string]FunctionSignature
	builtins    map[string][]FunctionSignature
	exprTypes   map[ast.Expr]Type
	scopes      []map[string]variable
}

func Analyze(program *ast.Program, options Options) (*Result, []diagnostics.Diagnostic) {
	a := &Analyzer{
		functions: make(map[string]FunctionSignature),
		builtins:  make(map[string][]FunctionSignature),
		exprTypes: make(map[ast.Expr]Type),
	}
	a.registerBuiltins(options.Builtins)
	a.collectFunctions(program)
	for _, fn := range program.Functions {
		a.checkFunction(fn)
	}
	return &Result{
		ExpressionTypes: a.exprTypes,
		Functions:       a.functions,
		Builtins:         a.builtins,
	}, a.diagnostics
}

func (a *Analyzer) registerBuiltins(items []BuiltinFunction) {
	for _, item := range items {
		if item.Name == "" {
			continue
		}
		a.builtins[item.Name] = append(a.builtins[item.Name], item.Signature)
	}
}

func (a *Analyzer) collectFunctions(program *ast.Program) {
	for _, fn := range program.Functions {
		if _, exists := a.functions[fn.Name]; exists {
			a.report("SEMA001", fmt.Sprintf("duplicate function %q", fn.Name), fn.GetSpan())
			continue
		}
		if len(a.builtins[fn.Name]) > 0 {
			a.report("SEMA002", fmt.Sprintf("function %q conflicts with a built-in function", fn.Name), fn.GetSpan())
			continue
		}
		params := make([]Type, len(fn.Parameters))
		for i, param := range fn.Parameters {
			if param.TypeName == "" {
				a.report("SEMA003", fmt.Sprintf("parameter %q requires a type annotation in this compiler subset", param.Name), fn.GetSpan())
				params[i] = TypeUnknown
				continue
			}
			params[i] = a.resolveType(param.TypeName, fn.GetSpan())
		}
		a.functions[fn.Name] = FunctionSignature{Parameters: params, Return: TypeVoid}
	}
}

func (a *Analyzer) checkFunction(fn *ast.FunctionDecl) {
	a.pushScope()
	for i, param := range fn.Parameters {
		if _, exists := a.lookupCurrent(param.Name); exists {
			a.report("SEMA004", fmt.Sprintf("duplicate parameter %q", param.Name), fn.GetSpan())
			continue
		}
		sig, ok := a.functions[fn.Name]
		if !ok || i >= len(sig.Parameters) {
			continue
		}
		a.define(param.Name, variable{typeOf: sig.Parameters[i], span: fn.GetSpan()})
	}
	if fn.Body != nil {
		a.checkBlock(fn.Body, false)
	}
	a.popScope()
}

func (a *Analyzer) checkBlock(block *ast.BlockStmt, nested bool) {
	if nested {
		a.pushScope()
		defer a.popScope()
	}
	for _, stmt := range block.Statements {
		switch node := stmt.(type) {
		case *ast.LetStmt:
			valueType := a.checkExpr(node.Value)
			declaredType := valueType
			if node.TypeName != "" {
				declaredType = a.resolveType(node.TypeName, node.GetSpan())
				if valueType != TypeUnknown && declaredType != TypeUnknown && valueType != declaredType {
					a.report("SEMA005", fmt.Sprintf("cannot assign %s to variable of type %s", valueType, declaredType), node.GetSpan())
				}
			} else if valueType == TypeVoid {
				a.report("SEMA017", "a Void expression cannot initialize a local variable", node.GetSpan())
			}
			if _, exists := a.lookupCurrent(node.Name); exists {
				a.report("SEMA006", fmt.Sprintf("variable %q is already declared in this scope", node.Name), node.GetSpan())
				continue
			}
			a.define(node.Name, variable{typeOf: declaredType, span: node.GetSpan()})
		case *ast.ExprStmt:
			a.checkExpr(node.Expression)
		case *ast.BlockStmt:
			a.checkBlock(node, true)
		}
	}
}

func (a *Analyzer) checkExpr(expr ast.Expr) Type {
	if expr == nil {
		return TypeUnknown
	}
	var result Type
	switch node := expr.(type) {
	case *ast.IntegerExpr:
		result = TypeInt
	case *ast.StringExpr:
		result = TypeString
	case *ast.BoolExpr:
		result = TypeBool
	case *ast.IdentifierExpr:
		if value, ok := a.lookup(node.Name); ok {
			result = value.typeOf
		} else {
			a.report("SEMA007", fmt.Sprintf("undefined variable %q", node.Name), node.GetSpan())
			result = TypeUnknown
		}
	case *ast.UnaryExpr:
		right := a.checkExpr(node.Right)
		switch node.Operator {
		case "-":
			result = a.requireOperand(node.GetSpan(), "unary '-' requires Int", right, TypeInt, TypeInt)
		case "!":
			result = a.requireOperand(node.GetSpan(), "unary '!' requires Bool", right, TypeBool, TypeBool)
		default:
			result = TypeUnknown
		}
	case *ast.BinaryExpr:
		left, right := a.checkExpr(node.Left), a.checkExpr(node.Right)
		result = a.checkBinary(node, left, right)
	case *ast.CallExpr:
		result = a.checkCall(node)
	default:
		result = TypeUnknown
	}
	a.exprTypes[expr] = result
	return result
}

func (a *Analyzer) checkBinary(node *ast.BinaryExpr, left, right Type) Type {
	if left == TypeUnknown || right == TypeUnknown {
		return TypeUnknown
	}
	switch node.Operator {
	case "+", "-", "*", "/", "%":
		if left != TypeInt || right != TypeInt {
			a.report("SEMA008", fmt.Sprintf("operator %q requires Int operands, got %s and %s", node.Operator, left, right), node.GetSpan())
			return TypeUnknown
		}
		return TypeInt
	case "<", "<=", ">", ">=":
		if left != TypeInt || right != TypeInt {
			a.report("SEMA009", fmt.Sprintf("operator %q requires Int operands, got %s and %s", node.Operator, left, right), node.GetSpan())
			return TypeUnknown
		}
		return TypeBool
	case "==", "!=":
		if left != right {
			a.report("SEMA010", fmt.Sprintf("cannot compare %s with %s", left, right), node.GetSpan())
			return TypeUnknown
		}
		return TypeBool
	case "&&", "||":
		if left != TypeBool || right != TypeBool {
			a.report("SEMA011", fmt.Sprintf("operator %q requires Bool operands", node.Operator), node.GetSpan())
			return TypeUnknown
		}
		return TypeBool
	default:
		return TypeUnknown
	}
}

func (a *Analyzer) checkCall(node *ast.CallExpr) Type {
	identifier, ok := node.Callee.(*ast.IdentifierExpr)
	if !ok {
		a.report("SEMA012", "only named functions can be called in this compiler subset", node.GetSpan())
		for _, arg := range node.Arguments {
			a.checkExpr(arg)
		}
		return TypeUnknown
	}
	argTypes := make([]Type, len(node.Arguments))
	for i, arg := range node.Arguments {
		argTypes[i] = a.checkExpr(arg)
	}
	var candidates []FunctionSignature
	if signatures, ok := a.builtins[identifier.Name]; ok {
		candidates = signatures
	} else if signature, ok := a.functions[identifier.Name]; ok {
		candidates = []FunctionSignature{signature}
	} else {
		a.report("SEMA013", fmt.Sprintf("undefined function %q", identifier.Name), identifier.GetSpan())
		return TypeUnknown
	}
	for _, candidate := range candidates {
		if len(candidate.Parameters) != len(argTypes) {
			continue
		}
		matches := true
		for i := range argTypes {
			if argTypes[i] != TypeUnknown && candidate.Parameters[i] != TypeUnknown && argTypes[i] != candidate.Parameters[i] {
				matches = false
				break
			}
		}
		if matches {
			return candidate.Return
		}
	}
	a.report("SEMA014", fmt.Sprintf("no overload of %q accepts argument types (%s)", identifier.Name, joinTypes(argTypes)), node.GetSpan())
	return TypeUnknown
}

func (a *Analyzer) requireOperand(span source.Span, message string, actual, expected, result Type) Type {
	if actual == TypeUnknown {
		return TypeUnknown
	}
	if actual != expected {
		a.report("SEMA015", message, span)
		return TypeUnknown
	}
	return result
}

func (a *Analyzer) resolveType(name string, span source.Span) Type {
	switch name {
	case "Int":
		return TypeInt
	case "String":
		return TypeString
	case "Bool":
		return TypeBool
	default:
		a.report("SEMA016", fmt.Sprintf("unknown type %q in the Phase 1 subset", name), span)
		return TypeUnknown
	}
}

func (a *Analyzer) pushScope() {
	a.scopes = append(a.scopes, make(map[string]variable))
}

func (a *Analyzer) popScope() {
	if len(a.scopes) > 0 {
		a.scopes = a.scopes[:len(a.scopes)-1]
	}
}

func (a *Analyzer) define(name string, value variable) {
	if len(a.scopes) == 0 {
		a.pushScope()
	}
	a.scopes[len(a.scopes)-1][name] = value
}

func (a *Analyzer) lookupCurrent(name string) (variable, bool) {
	if len(a.scopes) == 0 {
		return variable{}, false
	}
	value, ok := a.scopes[len(a.scopes)-1][name]
	return value, ok
}

func (a *Analyzer) lookup(name string) (variable, bool) {
	for i := len(a.scopes) - 1; i >= 0; i-- {
		if value, ok := a.scopes[i][name]; ok {
			return value, true
		}
	}
	return variable{}, false
}

func (a *Analyzer) report(code, message string, span source.Span) {
	a.diagnostics = append(a.diagnostics, diagnostics.NewError(code, message, span))
}

func joinTypes(items []Type) string {
	values := make([]string, len(items))
	for i, item := range items {
		values[i] = string(item)
	}
	return fmt.Sprint(values)
}
