package bytecode

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestWriteArtifact(t *testing.T) {
	module := &Module{Functions: []Function{{Name: "main", Instructions: []Instruction{{Op: OpReturn}}}}}
	var output bytes.Buffer
	if err := WriteArtifact(&output, module); err != nil {
		t.Fatalf("WriteArtifact() error = %v", err)
	}

	var artifact Artifact
	if err := json.Unmarshal(output.Bytes(), &artifact); err != nil {
		t.Fatalf("artifact is not valid JSON: %v", err)
	}
	if artifact.Format != ArtifactFormat || artifact.Version != ArtifactVersion {
		t.Fatalf("unexpected artifact header: format=%q version=%d", artifact.Format, artifact.Version)
	}
	if artifact.Module == nil || len(artifact.Module.Functions) != 1 || artifact.Module.Functions[0].Name != "main" {
		t.Fatalf("bytecode module was not preserved: %#v", artifact.Module)
	}
}

func TestWriteArtifactRejectsNilModule(t *testing.T) {
	if err := WriteArtifact(&bytes.Buffer{}, nil); err == nil {
		t.Fatal("expected an error for a nil module")
	}
}

func TestWriteArtifactRejectsNilWriter(t *testing.T) {
	module := &Module{}
	if err := WriteArtifact(nil, module); err == nil {
		t.Fatal("expected an error for a nil writer")
	}
}
