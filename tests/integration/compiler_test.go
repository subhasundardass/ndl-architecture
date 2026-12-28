package integration

import (
	"bytes"
	"testing"

	"github.com/ndl/nodra-definition-language/compiler"
	"github.com/ndl/nodra-definition-language/compiler/source"
	"github.com/ndl/nodra-definition-language/runtime/stdlib"
	"github.com/ndl/nodra-definition-language/runtime/vm"
)

func TestCompilerRunsProgramEndToEnd(t *testing.T) {
	src := source.New("integration.ndl", `fn main() {
		let message = "Hello from integration";
		print(message);
	}`)
	result := compiler.Compile(src)
	if result.HasErrors() {
		t.Fatalf("compile diagnostics: %#v", result.Diagnostics)
	}

	var output bytes.Buffer
	machine, err := vm.New(result.Bytecode, stdlib.Hosts(&output))
	if err != nil {
		t.Fatalf("create VM: %v", err)
	}
	if _, err := machine.Run("main"); err != nil {
		t.Fatalf("run main: %v", err)
	}
	if got, want := output.String(), "Hello from integration\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
