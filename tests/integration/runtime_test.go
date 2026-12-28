package integration

import (
	"testing"

	"github.com/ndl/nodra-definition-language/compiler/bytecode"
	"github.com/ndl/nodra-definition-language/runtime/vm"
)

func TestRuntimeRejectsUnknownEntryPoint(t *testing.T) {
	machine, err := vm.New(&bytecode.Module{}, nil)
	if err != nil {
		t.Fatalf("create VM: %v", err)
	}
	if _, err := machine.Run("missing"); err == nil {
		t.Fatal("expected unknown-function error")
	}
}
