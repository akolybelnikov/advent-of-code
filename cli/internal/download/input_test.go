package download

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestInputWithOverwritePreservesExistingFile(t *testing.T) {
	root := t.TempDir()
	dest := InputPath(root, 2)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("existing input"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := InputWithOverwrite(2026, 2, "", root, false); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing-file error, got %v", err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "existing input" {
		t.Fatalf("input changed: %v", err)
	}
}
