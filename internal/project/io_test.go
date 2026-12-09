package project

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeAndReadFile(t *testing.T) {
	t.Parallel()
	want := Default()
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "project.json")
	if writeErr := os.WriteFile(path, data, 0o600); writeErr != nil {
		t.Fatal(writeErr)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != want.Name || got.Version != want.Version {
		t.Fatalf("ReadFile = %q v%d, want %q v%d", got.Name, got.Version, want.Name, want.Version)
	}
	if _, trailErr := DecodeBytes(append(bytes.Clone(data), []byte(" {}")...)); trailErr == nil || !strings.Contains(trailErr.Error(), "expected one JSON value") {
		t.Fatalf("trailing value err = %v", trailErr)
	}
	if _, caseErr := DecodeBytes([]byte(`{"Version":1}`)); caseErr == nil {
		t.Fatal("accepted wrong-case member name")
	}
	if _, sizeErr := Decode(strings.NewReader(strings.Repeat(" ", MaxFileBytes+1))); !errors.Is(sizeErr, ErrFileTooLarge) {
		t.Fatalf("oversized err = %v, want ErrFileTooLarge", sizeErr)
	}
	readErr := errors.New("read fault")
	if _, syntaxErr := Decode(io.MultiReader(strings.NewReader("{]"), failedReader{err: readErr})); syntaxErr == nil || errors.Is(syntaxErr, readErr) {
		t.Fatalf("syntax error before read error: got %v", syntaxErr)
	}
}
