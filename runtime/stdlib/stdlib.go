package stdlib
import("fmt";"io";"github.com/ndl/nodra-definition-language/runtime/vm")
func Hosts(output io.Writer)map[string]vm.HostFunction{
 if output==nil{output=io.Discard}
 return map[string]vm.HostFunction{"print":func(args []vm.Value)(vm.Value,error){
  if len(args)!=1{return vm.Value{},fmt.Errorf("print expects exactly one argument")}
  _,err:=fmt.Fprintln(output,args[0].Data);return vm.Value{},err
 }}
}
