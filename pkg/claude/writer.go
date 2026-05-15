package claude

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hellolukeding/memport/pkg/types"
)

func WriteMemory(projectPath string, mem *types.Memory) error {
	claudeDir := filepath.Join(projectPath, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return fmt.Errorf("failed to create .claude directory: %w", err)
	}

	filePath := filepath.Join(claudeDir, "CLAUDE.md")
	content := generateClaudeMd(mem)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write CLAUDE.md: %w", err)
	}
	return nil
}

func generateClaudeMd(mem *types.Memory) string {
	var sb strings.Builder

	if mem.ProjectName != "" {
		sb.WriteString(fmt.Sprintf("# %s\n\n", mem.ProjectName))
	}

	if mem.Context != "" {
		sb.WriteString(fmt.Sprintf("## Context\n\n%s\n\n", mem.Context))
	}

	if mem.Instructions != "" {
		sb.WriteString(fmt.Sprintf("## Instructions\n\n%s\n\n", mem.Instructions))
	}

	if len(mem.Preferences) > 0 {
		sb.WriteString("## Preferences\n\n")
		for k, v := range mem.Preferences {
			sb.WriteString(fmt.Sprintf("- **%s**: %s\n", k, v))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
