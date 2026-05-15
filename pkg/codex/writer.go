package codex

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Writer struct {
	projectPath string
}

func NewWriter(projectPath string) *Writer {
	return &Writer{projectPath: projectPath}
}

// WriteMemory writes memory to Codex files
func (w *Writer) WriteMemory(memory map[string]interface{}) error {
	// Write AGENTS.md
	if content, ok := memory["agents_md"].(string); ok {
		agentsMdPath := filepath.Join(w.projectPath, "AGENTS.md")
		if err := os.WriteFile(agentsMdPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write AGENTS.md: %w", err)
		}
	}

	// Write MEMORY.md
	if content, ok := memory["memory_md"].(string); ok {
		memoryMdPath := filepath.Join(w.projectPath, "MEMORY.md")
		if err := os.WriteFile(memoryMdPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write MEMORY.md: %w", err)
		}
	}

	// Write MEM.md
	if content, ok := memory["mem_md"].(string); ok {
		memMdPath := filepath.Join(w.projectPath, "MEM.md")
		if err := os.WriteFile(memMdPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write MEM.md: %w", err)
		}
	}

	return nil
}

// Import imports memory from JSON file
func (w *Writer) Import(inputPath string) error {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var memory map[string]interface{}
	if err := json.Unmarshal(data, &memory); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	if err := w.WriteMemory(memory); err != nil {
		return err
	}

	fmt.Printf("✓ Imported memory to Codex\n")
	return nil
}
