package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	root := t.TempDir()
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	err := Validate("keel add")
	if err == nil || !strings.Contains(err.Error(), "keel add must be executed inside a Keel project (missing go.mod)") {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := os.WriteFile("go.mod", []byte("module example.com/app\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Validate("keel add"); err == nil || !strings.Contains(err.Error(), "missing cmd/main.go") {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := os.MkdirAll("cmd", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("cmd", "main.go"), []byte("package main\nfunc main(){}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A project created with --without-starter-module has no internal/ directory.
	if err := Validate("keel add"); err != nil {
		t.Fatalf("project without internal/ rejected: %v", err)
	}
}
