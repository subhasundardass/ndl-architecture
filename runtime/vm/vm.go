package vm

import (
 "fmt"
 "github.com/ndl/nodra-definition-language/compiler/bytecode"
)
type Value struct { Data any }
type HostFunction func([]Value)(Value,error)
type VM struct { hosts map[string]HostFunction; functions map[string]bytecode.Function }
func New(module *bytecode.Module,hosts map[string]HostFunction)(*VM,error) {
 if module==nil{return nil,fmt.Errorf("bytecode module is nil")}
 v:=&VM{hosts:hosts,functions:map[string]bytecode.Function{}}
 for _,fn:=range module.Functions { if _,ok:=v.functions[fn.Name];ok{return nil,fmt.Errorf("duplicate bytecode function %q",fn.Name)};v.functions[fn.Name]=fn }
 return v,nil
}
func (v *VM) Run(name string,args ...Value)(Value,error){return v.call(name,args)}
func (v *VM) call(name string,args []Value)(Value,error) {
 fn,ok:=v.functions[name];if !ok { host,exists:=v.hosts[name];if !exists{return Value{},fmt.Errorf("unknown function %q",name)};return host(args) }
 if len(args)!=fn.ParameterCount{return Value{},fmt.Errorf("%s expects %d arguments, got %d",name,fn.ParameterCount,len(args))}
 regs:=make([]Value,fn.RegisterCount);copy(regs,args)
 for pc,ins:=range fn.Instructions {
  get:=func(i int)(Value,error){if i<0||i>=len(regs){return Value{},fmt.Errorf("%s instruction %d: invalid register %d",name,pc,i)};return regs[i],nil}
  switch ins.Op {
  case bytecode.OpConstInt:regs[ins.Dst]=Value{ins.IntValue}
  case bytecode.OpConstString:regs[ins.Dst]=Value{ins.StringValue}
  case bytecode.OpConstBool:regs[ins.Dst]=Value{ins.BoolValue}
  case bytecode.OpUnary:
   a,e:=get(ins.A);if e!=nil{return Value{},e}
   switch ins.Operator {case "-":n,ok:=a.Data.(int64);if !ok{return Value{},fmt.Errorf("unary - expects Int")};regs[ins.Dst]=Value{-n};case "!":b,ok:=a.Data.(bool);if !ok{return Value{},fmt.Errorf("unary ! expects Bool")};regs[ins.Dst]=Value{!b};default:return Value{},fmt.Errorf("unknown unary operator %q",ins.Operator)}
  case bytecode.OpBinary:
   a,e:=get(ins.A);if e!=nil{return Value{},e};b,e:=get(ins.B);if e!=nil{return Value{},e};r,e:=binary(ins.Operator,a,b);if e!=nil{return Value{},e};regs[ins.Dst]=r
  case bytecode.OpCall:
   callArgs:=make([]Value,len(ins.Args));for i,r:=range ins.Args{var e error;callArgs[i],e=get(r);if e!=nil{return Value{},e}}
   result,e:=v.call(ins.Target,callArgs);if e!=nil{return Value{},e};if ins.Dst>=0{regs[ins.Dst]=result}
  case bytecode.OpReturn:return Value{},nil
  default:return Value{},fmt.Errorf("unknown bytecode opcode %d",ins.Op)
  }
 }
 return Value{},nil
}
func binary(op string,a,b Value)(Value,error) {
 switch x:=a.Data.(type) {
 case int64:
  y,ok:=b.Data.(int64);if !ok{return Value{},fmt.Errorf("binary operands have different types")}
  switch op {case "+":return Value{x+y},nil;case "-":return Value{x-y},nil;case "*":return Value{x*y},nil;case "/":if y==0{return Value{},fmt.Errorf("division by zero")};return Value{x/y},nil;case "%":if y==0{return Value{},fmt.Errorf("division by zero")};return Value{x%y},nil;case "<":return Value{x<y},nil;case "<=":return Value{x<=y},nil;case ">":return Value{x>y},nil;case ">=":return Value{x>=y},nil;case "==":return Value{x==y},nil;case "!=":return Value{x!=y},nil}
 case bool:
  y,ok:=b.Data.(bool);if !ok{return Value{},fmt.Errorf("binary operands have different types")}
  switch op {case "&&":return Value{x&&y},nil;case "||":return Value{x||y},nil;case "==":return Value{x==y},nil;case "!=":return Value{x!=y},nil}
 case string:
  y,ok:=b.Data.(string);if !ok{return Value{},fmt.Errorf("binary operands have different types")}
  switch op {case "==":return Value{x==y},nil;case "!=":return Value{x!=y},nil}
 }
 return Value{},fmt.Errorf("unsupported binary operation %q",op)
}
