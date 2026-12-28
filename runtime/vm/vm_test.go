package vm

import (
 "testing"
 "github.com/ndl/nodra-definition-language/compiler/bytecode"
)
func TestRunArithmeticAndHostCall(t *testing.T) {
 module:=&bytecode.Module{Functions:[]bytecode.Function{{Name:"main",RegisterCount:4,Instructions:[]bytecode.Instruction{
  {Op:bytecode.OpConstInt,Dst:0,IntValue:10},{Op:bytecode.OpConstInt,Dst:1,IntValue:20},{Op:bytecode.OpConstInt,Dst:2,IntValue:3},
  {Op:bytecode.OpBinary,Dst:3,A:1,B:2,Operator:"*"},{Op:bytecode.OpBinary,Dst:1,A:0,B:3,Operator:"+"},
  {Op:bytecode.OpCall,Dst:-1,Target:"print",Args:[]int{1}},{Op:bytecode.OpReturn},
 }}}}
 printed:=false
 machine,err:=New(module,map[string]HostFunction{"print":func(args []Value)(Value,error){printed=true;if len(args)!=1||args[0].Data!=int64(70){t.Fatalf("unexpected print args: %#v",args)};return Value{},nil}})
 if err!=nil{t.Fatal(err)};if _,err=machine.Run("main");err!=nil{t.Fatal(err)};if !printed{t.Fatal("host print was not called")}
}
func TestRunRejectsWrongArgumentCount(t *testing.T) {
 machine,err:=New(&bytecode.Module{Functions:[]bytecode.Function{{Name:"main",ParameterCount:1,RegisterCount:1}}},nil);if err!=nil{t.Fatal(err)}
 if _,err=machine.Run("main");err==nil{t.Fatal("expected argument count error")}
}
