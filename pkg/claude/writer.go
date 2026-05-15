package claude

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

// WriteMemory writes memory to Claude Code files
func (w *Writer) WriteMemory(memory map[string]interface{}) error {
	// Ensure .claude directory exists
	claudeDir := filepath.Join(w.projectPath, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return fmt.Errorf("failed to create .claude directory: %w", err)
	}

	// Write .claude/CLAUDE.md
	if content, ok := memory["claude_md"].(string); ok {
		claudeMdPath := filepath.Join(claudeDir, "CLAUDE.md")
		if err := os.WriteFile(claudeMdPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write CLAUDE.md: %w", err)
		}
	}

	// Write root CLAUDE.md
	if content, ok := memory["root_claude_md"].(string); ok {
		rootClaudeMdPath := filepath.Join(w.projectPath, "CLAUDE.md")
		if err := os.WriteFile(rootClaudeMdPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write root CLAUDE.md: %w", err)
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

	fmt.Printf("✓ Imported memory to Claude Code\n")
	return nil
}
