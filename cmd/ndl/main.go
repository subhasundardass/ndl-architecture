package main
import(
 "fmt";"os"
 "github.com/ndl/nodra-definition-language/compiler"
 "github.com/ndl/nodra-definition-language/compiler/diagnostics"
 "github.com/ndl/nodra-definition-language/compiler/source"
 "github.com/ndl/nodra-definition-language/runtime/stdlib"
 "github.com/ndl/nodra-definition-language/runtime/vm"
)
func main(){os.Exit(run(os.Args[1:]))}
func run(args []string)int{
 if len(args)!=2||args[0]!="run"{fmt.Fprintln(os.Stderr,"usage: ndl run <file.ndl>");return 2}
 src,err:=source.ReadFile(args[1]);if err!=nil{fmt.Fprintln(os.Stderr,err);return 1}
 result:=compiler.Compile(src);if result.HasErrors(){printDiagnostics(result.Diagnostics);return 1}
 machine,err:=vm.New(result.Bytecode,stdlib.Hosts(os.Stdout));if err!=nil{fmt.Fprintln(os.Stderr,err);return 1}
 if _,err=machine.Run("main");err!=nil{fmt.Fprintln(os.Stderr,"runtime error:",err);return 1};return 0
}
func printDiagnostics(items []diagnostics.Diagnostic){for _,d:=range items{fmt.Fprintf(os.Stderr,"%s: %s (source:%d:%d)\n",d.Code,d.Message,d.Span.Start.Line,d.Span.Start.Column)}}
