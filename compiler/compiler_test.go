package compiler
import("bytes";"testing";"github.com/ndl/nodra-definition-language/compiler/source";"github.com/ndl/nodra-definition-language/runtime/stdlib";"github.com/ndl/nodra-definition-language/runtime/vm")
func TestCompileAndRunApprovedExamples(t *testing.T){
 cases:=[]struct{name,program,want string}{
  {"string","fn main() { let message = \"Hello, NDL\"; print(message); }","Hello, NDL\n"},
  {"arithmetic","fn main() { let total = 10 + 20 * 3; print(total); }","70\n"},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  result:=Compile(source.New("test.ndl",tc.program));if result.HasErrors(){t.Fatalf("diagnostics: %#v",result.Diagnostics)}
  var output bytes.Buffer;machine,err:=vm.New(result.Bytecode,stdlib.Hosts(&output));if err!=nil{t.Fatal(err)}
  if _,err=machine.Run("main");err!=nil{t.Fatal(err)};if output.String()!=tc.want{t.Fatalf("got %q want %q",output.String(),tc.want)}
 })}
}
func TestCompileReportsSemanticError(t *testing.T){
 result:=Compile(source.New("bad.ndl","fn main() { print(missing); }"));if !result.HasErrors(){t.Fatal("expected undefined-variable diagnostic")}
}
