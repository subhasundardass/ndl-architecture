package ir

import (
	"sort"
	"strconv"

	"github.com/ndl/nodra-definition-language/compiler/ast"
	"github.com/ndl/nodra-definition-language/compiler/diagnostics"
	"github.com/ndl/nodra-definition-language/compiler/sema"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

type lowerer struct {
	semantic *sema.Result
	diagnostics []diagnostics.Diagnostic
	nextValue ValueID
	scopes []map[string]ValueID
	block *BasicBlock
}

func Lower(program *ast.Program, semantic *sema.Result) (*Module, []diagnostics.Diagnostic) {
	if program == nil {
		return nil, []diagnostics.Diagnostic{diagnostics.NewError("IR001", "AST program is required before IR lowering", source.Span{})}
	}
	if semantic == nil {
		return nil, []diagnostics.Diagnostic{diagnostics.NewError("IR001", "semantic analysis result is required before IR lowering", program.GetSpan())}
	}
	module := &Module{}
	var allDiagnostics []diagnostics.Diagnostic
	loweredFunctions := make(map[string]bool)
	builtinNames := make([]string, 0, len(semantic.Builtins))
	for name := range semantic.Builtins {
		builtinNames = append(builtinNames, name)
	}
	sort.Strings(builtinNames)
	for _, name := range builtinNames {
		for _, signature := range semantic.Builtins[name] {
			module.Externals = append(module.Externals, ExternalFunction{
				Name: name,
				Signature: convertSignature(signature),
			})
		}
	}
	for _, fn := range program.Functions {
		signature, ok := semantic.Functions[fn.Name]
		if !ok {
			continue
		}
		if loweredFunctions[fn.Name] {
			allDiagnostics = append(allDiagnostics, diagnostics.NewError("IR006", "duplicate function reached IR lowering: "+fn.Name, fn.GetSpan()))
			continue
		}
		loweredFunctions[fn.Name] = true
		l := &lowerer{semantic: semantic}
		l.pushScope()
		var bodySpan source.Span
		if fn.Body != nil {
			bodySpan = fn.Body.GetSpan()
		}
		block := &BasicBlock{Name: "entry", Terminator: TermReturn, Span: bodySpan}
		l.block = block
		params := make([]Parameter, 0, len(fn.Parameters))
		for i, param := range fn.Parameters {
			if i >= len(signature.Parameters) {
				continue
			}
			id := l.newValue()
			typ := convertType(signature.Parameters[i])
			params = append(params, Parameter{Name: param.Name, Value: id, Type: typ})
			l.define(param.Name, id)
		}
		if fn.Body != nil {
			l.lowerBlock(fn.Body, false)
		}
		l.popScope()
		allDiagnostics = append(allDiagnostics, l.diagnostics...)
		module.Functions = append(module.Functions, Function{
			Name: fn.Name,
			Parameters: params,
			Signature: convertSignature(signature),
			Blocks: []BasicBlock{*block},
			Span: fn.GetSpan(),
		})
	}
	return module, allDiagnostics
}

func convertType(t sema.Type) Type {
	return Type(t)
}

func convertSignature(s sema.FunctionSignature) Signature {
	params := make([]Type, len(s.Parameters))
	for i, param := range s.Parameters {
		params[i] = convertType(param)
	}
	return Signature{Parameters: params, Return: convertType(s.Return)}
}

func (l *lowerer) lowerBlock(block *ast.BlockStmt, nested bool) {
	if nested {
		l.pushScope()
		defer l.popScope()
	}
	for _, stmt := range block.Statements {
		switch node := stmt.(type) {
		case *ast.LetStmt:
			value := l.lowerExpr(node.Value)
			l.define(node.Name, value)
		case *ast.ExprStmt:
			l.lowerExpr(node.Expression)
		case *ast.BlockStmt:
			l.lowerBlock(node, true)
		}
	}
}

func (l *lowerer) lowerExpr(expr ast.Expr) ValueID {
	switch node := expr.(type) {
	case *ast.IntegerExpr:
		value, err := strconv.ParseInt(node.Value, 10, 64)
		if err != nil {
			l.report("IR002", "integer literal is outside the supported 64-bit range", node.GetSpan())
			return NoValue
		}
		return l.emit(Instruction{Op: OpConstInt, Type: TypeInt, IntValue: value, Span: node.GetSpan()})
	case *ast.StringExpr:
		return l.emit(Instruction{Op: OpConstString, Type: TypeString, StringValue: node.Value, Span: node.GetSpan()})
	case *ast.BoolExpr:
		return l.emit(Instruction{Op: OpConstBool, Type: TypeBool, BoolValue: node.Value, Span: node.GetSpan()})
	case *ast.IdentifierExpr:
		if value, ok := l.lookup(node.Name); ok {
			return value
		}
		l.report("IR003", "unresolved identifier reached IR lowering: "+node.Name, node.GetSpan())
		return NoValue
	case *ast.UnaryExpr:
		right := l.lowerExpr(node.Right)
		typ := l.expressionType(expr)
		return l.emit(Instruction{Op: OpUnary, Type: typ, Operator: node.Operator, Operands: []ValueID{right}, Span: node.GetSpan()})
	case *ast.BinaryExpr:
		left := l.lowerExpr(node.Left)
		right := l.lowerExpr(node.Right)
		typ := l.expressionType(expr)
		return l.emit(Instruction{Op: OpBinary, Type: typ, Operator: node.Operator, Operands: []ValueID{left, right}, Span: node.GetSpan()})
	case *ast.CallExpr:
		identifier, ok := node.Callee.(*ast.IdentifierExpr)
		if !ok {
			l.report("IR004", "only named function calls can be lowered in this compiler subset", node.GetSpan())
			return NoValue
		}
		args := make([]ValueID, len(node.Arguments))
		for i, arg := range node.Arguments {
			args[i] = l.lowerExpr(arg)
		}
		typ := l.expressionType(expr)
		result := NoValue
		if typ != TypeVoid && typ != TypeUnknown {
			result = l.newValue()
		}
		l.block.Instructions = append(l.block.Instructions, Instruction{
			Op: OpCall, Result: result, Type: typ, Operands: args,
			Target: identifier.Name, Span: node.GetSpan(),
		})
		return result
	default:
		l.report("IR005", "unsupported AST expression reached IR lowering", expr.GetSpan())
		return NoValue
	}
}

func (l *lowerer) expressionType(expr ast.Expr) Type {
	if l.semantic == nil {
		return TypeUnknown
	}
	if typ, ok := l.semantic.ExpressionTypes[expr]; ok {
		return convertType(typ)
	}
	return TypeUnknown
}

func (l *lowerer) emit(instruction Instruction) ValueID {
	instruction.Result = l.newValue()
	l.block.Instructions = append(l.block.Instructions, instruction)
	return instruction.Result
}

func (l *lowerer) newValue() ValueID {
	l.nextValue++
	return l.nextValue
}

func (l *lowerer) pushScope() {
	l.scopes = append(l.scopes, make(map[string]ValueID))
}

func (l *lowerer) popScope() {
	if len(l.scopes) > 0 {
		l.scopes = l.scopes[:len(l.scopes)-1]
	}
}

func (l *lowerer) define(name string, value ValueID) {
	if len(l.scopes) == 0 {
		l.pushScope()
	}
	l.scopes[len(l.scopes)-1][name] = value
}

func (l *lowerer) lookup(name string) (ValueID, bool) {
	for i := len(l.scopes)-1; i >= 0; i-- {
		if value, ok := l.scopes[i][name]; ok {
			return value, true
		}
	}
	return NoValue, false
}

func (l *lowerer) report(code, message string, span source.Span) {
	l.diagnostics = append(l.diagnostics, diagnostics.NewError(code, message, span))
}
