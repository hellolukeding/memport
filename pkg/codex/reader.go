package codex

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Reader struct {
	projectPath string
}

func NewReader(projectPath string) *Reader {
	return &Reader{projectPath: projectPath}
}

// ReadMemory reads Codex memory files
func (r *Reader) ReadMemory() (map[string]interface{}, error) {
	memory := make(map[string]interface{})

	// Read AGENTS.md
	agentsMdPath := filepath.Join(r.projectPath, "AGENTS.md")
	if content, err := os.ReadFile(agentsMdPath); err == nil {
		memory["agents_md"] = string(content)
	}

	// Read MEMORY.md
	memoryMdPath := filepath.Join(r.projectPath, "MEMORY.md")
	if content, err := os.ReadFile(memoryMdPath); err == nil {
		memory["memory_md"] = string(content)
	}

	// Read MEM.md
	memMdPath := filepath.Join(r.projectPath, "MEM.md")
	if content, err := os.ReadFile(memMdPath); err == nil {
		memory["mem_md"] = string(content)
	}

	return memory, nil
}

// Export exports memory to JSON file
func (r *Reader) Export(outputPath string) error {
	memory, err := r.ReadMemory()
	if err != nil {
		return fmt.Errorf("failed to read memory: %w", err)
	}

	data, err := json.MarshalIndent(memory, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("✓ Exported Codex memory to %s\n", outputPath)
	return nil
}
