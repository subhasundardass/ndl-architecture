package source

import (
	"fmt"
	"os"
)

// Source is an immutable snapshot of a source file or in-memory program.
type Source struct { Name string; Text string }

// New creates an in-memory source snapshot.
func New(name, text string) *Source { return &Source{Name:name, Text:text} }

// ReadFile loads a source file from disk.
func ReadFile(path string) (*Source, error) {
	data, err := os.ReadFile(path)
	if err != nil { return nil, fmt.Errorf("read source %q: %w", path, err) }
	return New(path, string(data)), nil
}
