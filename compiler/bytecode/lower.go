package bytecode

import (
 "fmt"
 "github.com/ndl/nodra-definition-language/compiler/diagnostics"
 "github.com/ndl/nodra-definition-language/compiler/ir"
 "github.com/ndl/nodra-definition-language/compiler/source"
)

func Lower(module *ir.Module) (*Module, []diagnostics.Diagnostic) {
 if module == nil { return nil, []diagnostics.Diagnostic{diagnostics.NewError("BC001","IR module is required",source.Span{})} }
 if issues:=ir.Verify(module); len(issues)>0 { return nil,issues }
 out:=&Module{}
 for _,ext:=range module.Externals { out.Externals=append(out.Externals,ExternalFunction{Name:ext.Name,ParameterCount:len(ext.Signature.Parameters),ReturnsValue:ext.Signature.Return!=ir.TypeVoid}) }
 for _,fn:=range module.Functions {
  if len(fn.Blocks)!=1 { return nil,[]diagnostics.Diagnostic{diagnostics.NewError("BC002","Phase 1 bytecode supports exactly one basic block per function",fn.Span)} }
  ids:=map[ir.ValueID]int{}; next:=0
  for _,p:=range fn.Parameters { ids[p.Value]=next; next++ }
  compiled:=Function{Name:fn.Name,ParameterCount:len(fn.Parameters)}
  for _,ins:=range fn.Blocks[0].Instructions {
   bc:=Instruction{Dst:-1,A:-1,B:-1,Target:ins.Target,Operator:ins.Operator,IntValue:ins.IntValue,StringValue:ins.StringValue,BoolValue:ins.BoolValue}
   if len(ins.Operands)>0 { bc.A=ids[ins.Operands[0]] }; if len(ins.Operands)>1 { bc.B=ids[ins.Operands[1]] }
   for _,operand:=range ins.Operands { bc.Args=append(bc.Args,ids[operand]) }
   switch ins.Op { case ir.OpConstInt:bc.Op=OpConstInt;case ir.OpConstString:bc.Op=OpConstString;case ir.OpConstBool:bc.Op=OpConstBool;case ir.OpUnary:bc.Op=OpUnary;case ir.OpBinary:bc.Op=OpBinary;case ir.OpCall:bc.Op=OpCall;default:return nil,[]diagnostics.Diagnostic{diagnostics.NewError("BC003",fmt.Sprintf("unsupported IR opcode %d",ins.Op),ins.Span)} }
   if ins.Result!=ir.NoValue { ids[ins.Result]=next;bc.Dst=next;next++ }
   compiled.Instructions=append(compiled.Instructions,bc)
  }
  compiled.Instructions=append(compiled.Instructions,Instruction{Op:OpReturn,Dst:-1,A:-1,B:-1})
  compiled.RegisterCount=next;out.Functions=append(out.Functions,compiled)
 }
 return out,nil
}
