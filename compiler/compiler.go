package compiler
import (
 "github.com/ndl/nodra-definition-language/compiler/bytecode"
 "github.com/ndl/nodra-definition-language/compiler/diagnostics"
 "github.com/ndl/nodra-definition-language/compiler/ir"
 "github.com/ndl/nodra-definition-language/compiler/lexer"
 "github.com/ndl/nodra-definition-language/compiler/parser"
 "github.com/ndl/nodra-definition-language/compiler/sema"
 "github.com/ndl/nodra-definition-language/compiler/source"
 "github.com/ndl/nodra-definition-language/compiler/token"
)
type Result struct { Tokens []token.Token; IR *ir.Module; Bytecode *bytecode.Module; Diagnostics []diagnostics.Diagnostic }
func(r *Result)HasErrors()bool{for _,d:=range r.Diagnostics{if d.Severity==diagnostics.Error{return true}};return false}
func Compile(src *source.Source)*Result{
 r:=&Result{}
 if src==nil{r.Diagnostics=append(r.Diagnostics,diagnostics.NewError("COMP001","source input is required",source.Span{}));return r}
 toks,ds:=lexer.Lex(src);r.Tokens=toks;r.Diagnostics=append(r.Diagnostics,ds...);if len(ds)>0{return r}
 program,ds:=parser.Parse(toks);r.Diagnostics=append(r.Diagnostics,ds...);if len(ds)>0{return r}
 sem,ds:=sema.Analyze(program,sema.Options{Builtins:[]sema.BuiltinFunction{
  {Name:"print",Signature:sema.FunctionSignature{Parameters:[]sema.Type{sema.TypeInt},Return:sema.TypeVoid}},
  {Name:"print",Signature:sema.FunctionSignature{Parameters:[]sema.Type{sema.TypeString},Return:sema.TypeVoid}},
  {Name:"print",Signature:sema.FunctionSignature{Parameters:[]sema.Type{sema.TypeBool},Return:sema.TypeVoid}},
 }})
 r.Diagnostics=append(r.Diagnostics,ds...);if len(ds)>0{return r}
 module,ds:=ir.Lower(program,sem);r.Diagnostics=append(r.Diagnostics,ds...);if len(ds)>0{return r}
 if ds=ir.Verify(module);len(ds)>0{r.Diagnostics=append(r.Diagnostics,ds...);return r}
 code,ds:=bytecode.Lower(module);r.Diagnostics=append(r.Diagnostics,ds...);if len(ds)>0{return r}
 r.IR=module;r.Bytecode=code;return r
}
