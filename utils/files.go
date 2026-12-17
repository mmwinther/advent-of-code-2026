package utils

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// ReadFile reads the named file from the calling test's directory and
// returns its contents with surrounding whitespace trimmed.
func ReadFile(t *testing.T, name string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		t.Fatal("failed to determine caller directory")
	}
	content, err := os.ReadFile(filepath.Join(filepath.Dir(file), name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(bytes.TrimSpace(content))
}
