package bytecode

import (
	"encoding/json"
	"fmt"
	"io"
)

const ArtifactFormat = "NDLBC"
const ArtifactVersion = 1

type Artifact struct {
	Format  string  `json:"format"`
	Version int     `json:"version"`
	Module  *Module `json:"module"`
}

// WriteArtifact writes a versioned, deterministic JSON representation of bytecode.
func WriteArtifact(w io.Writer, module *Module) error {
	if w == nil {
		return fmt.Errorf("artifact writer is required")
	}
	if module == nil {
		return fmt.Errorf("bytecode module is required")
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(Artifact{
		Format: ArtifactFormat, Version: ArtifactVersion, Module: module,
	})
}
