package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hellolukeding/memport/pkg/types"
)

func TestReadMemoryFromAgentsMd(t *testing.T) {
	dir := t.TempDir()

	content := `# myproject

## Instructions

Always write tests.

## Context

This is a testing project.
`
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	mem, err := ReadMemory(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(mem.Instructions, "Always write tests") {
		t.Errorf("expected instructions to contain 'Always write tests', got: %s", mem.Instructions)
	}
	if !strings.Contains(mem.Context, "testing project") {
		t.Errorf("expected context to contain 'testing project', got: %s", mem.Context)
	}
}

func TestReadMemoryWithHistoryFiles(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("# proj\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "MEMORY.md"), []byte("## history\n\nold stuff"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "MEM.md"), []byte("current session"), 0644); err != nil {
		t.Fatal(err)
	}

	mem, err := ReadMemory(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mem.History) != 2 {
		t.Errorf("expected 2 history entries, got %d", len(mem.History))
	}
}

func TestWriteMemoryCreatesAgentsMd(t *testing.T) {
	dir := t.TempDir()

	mem := &types.Memory{
		ProjectName:  "testproject",
		Instructions: "Follow the rules",
		Context:      "A test context",
		Preferences:  make(map[string]string),
	}

	if err := WriteMemory(dir, mem); err != nil {
		t.Fatalf("WriteMemory failed: %v", err)
	}

	agentsPath := filepath.Join(dir, "AGENTS.md")
	content, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("AGENTS.md not created: %v", err)
	}

	if !strings.Contains(string(content), "testproject") {
		t.Errorf("AGENTS.md missing project name, got:\n%s", string(content))
	}
	if !strings.Contains(string(content), "Follow the rules") {
		t.Errorf("AGENTS.md missing instructions, got:\n%s", string(content))
	}
}

func TestWriteMemoryWithHistoryCreatesMemoryMd(t *testing.T) {
	dir := t.TempDir()

	mem := &types.Memory{
		ProjectName:  "histproject",
		Instructions: "Do stuff",
		Preferences:  make(map[string]string),
		History: []types.HistoryEntry{
			{Content: "old entry", Type: "project-history"},
		},
	}

	if err := WriteMemory(dir, mem); err != nil {
		t.Fatalf("WriteMemory failed: %v", err)
	}

	memoryPath := filepath.Join(dir, "MEMORY.md")
	if _, err := os.Stat(memoryPath); os.IsNotExist(err) {
		t.Fatal("MEMORY.md was not created")
	}
}
