package claude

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

// ReadMemory reads Claude Code memory files
func (r *Reader) ReadMemory() (map[string]interface{}, error) {
	memory := make(map[string]interface{})

	// Read .claude/CLAUDE.md
	claudeMdPath := filepath.Join(r.projectPath, ".claude", "CLAUDE.md")
	if content, err := os.ReadFile(claudeMdPath); err == nil {
		memory["claude_md"] = string(content)
	}

	// Read CLAUDE.md (root level)
	rootClaudeMdPath := filepath.Join(r.projectPath, "CLAUDE.md")
	if content, err := os.ReadFile(rootClaudeMdPath); err == nil {
		memory["root_claude_md"] = string(content)
	}

	// TODO: Read auto memory from ~/.claude/projects/{project}/memory/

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

	fmt.Printf("✓ Exported Claude Code memory to %s\n", outputPath)
	return nil
}
