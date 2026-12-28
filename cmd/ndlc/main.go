package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ndl/nodra-definition-language/compiler"
	"github.com/ndl/nodra-definition-language/compiler/bytecode"
	"github.com/ndl/nodra-definition-language/compiler/diagnostics"
	"github.com/ndl/nodra-definition-language/compiler/source"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 || args[0] != "build" {
		fmt.Fprintln(os.Stderr, "usage: ndlc build [-o output.ndlb] <file.ndl>")
		return 2
	}

	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	output := flags.String("o", "", "output bytecode artifact")
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ndlc build [-o output.ndlb] <file.ndl>")
		return 2
	}

	input := flags.Arg(0)
	src, err := source.ReadFile(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	result := compiler.Compile(src)
	if result.HasErrors() {
		printDiagnostics(result.Diagnostics)
		return 1
	}

	destination := *output
	if destination == "" {
		destination = strings.TrimSuffix(input, filepath.Ext(input)) + ".ndlb"
	}
	file, err := os.Create(destination)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := bytecode.WriteArtifact(file, result.Bytecode); err != nil {
		_ = file.Close()
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := file.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("built %s\n", destination)
	return 0
}

func printDiagnostics(items []diagnostics.Diagnostic) {
	for _, d := range items {
		fmt.Fprintf(os.Stderr, "%s: %s (source:%d:%d)\n",
			d.Code, d.Message, d.Span.Start.Line, d.Span.Start.Column)
	}
}
