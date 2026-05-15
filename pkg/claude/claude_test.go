package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hellolukeding/memport/pkg/types"
)

func TestReadMemoryFromClaudeMd(t *testing.T) {
	dir := t.TempDir()
	claudeDir := filepath.Join(dir, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := `# myproject

## Instructions

Always use Go.

## Context

This is a Go project.
`
	if err := os.WriteFile(filepath.Join(claudeDir, "CLAUDE.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	mem, err := ReadMemory(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(mem.Instructions, "Always use Go") {
		t.Errorf("expected instructions to contain 'Always use Go', got: %s", mem.Instructions)
	}
	if !strings.Contains(mem.Context, "Go project") {
		t.Errorf("expected context to contain 'Go project', got: %s", mem.Context)
	}
}

func TestReadMemoryFallbackToRoot(t *testing.T) {
	dir := t.TempDir()

	content := `# rootproject

## Instructions

Use root CLAUDE.md.
`
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	mem, err := ReadMemory(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(mem.Instructions, "Use root CLAUDE.md") {
		t.Errorf("expected instructions from root CLAUDE.md, got: %s", mem.Instructions)
	}
}

func TestReadMemoryNoFiles(t *testing.T) {
	dir := t.TempDir()

	mem, err := ReadMemory(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mem == nil {
		t.Fatal("expected non-nil memory")
	}
	if mem.Instructions != "" {
		t.Errorf("expected empty instructions, got: %s", mem.Instructions)
	}
}

func TestExportAndReimport(t *testing.T) {
	dir := t.TempDir()
	claudeDir := filepath.Join(dir, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		t.Fatal(err)
	}

	mem := &types.Memory{
		ProjectName:  "testproject",
		Instructions: "Do this",
		Context:      "Some context",
		Preferences:  map[string]string{"lang": "go"},
	}

	if err := WriteMemory(dir, mem); err != nil {
		t.Fatalf("WriteMemory failed: %v", err)
	}

	reimported, err := ReadMemory(dir)
	if err != nil {
		t.Fatalf("ReadMemory failed: %v", err)
	}

	if !strings.Contains(reimported.Instructions, "Do this") {
		t.Errorf("expected 'Do this' in instructions, got: %s", reimported.Instructions)
	}
	if !strings.Contains(reimported.Context, "Some context") {
		t.Errorf("expected 'Some context' in context, got: %s", reimported.Context)
	}
}
