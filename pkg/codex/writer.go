package codex

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hellolukeding/memport/pkg/types"
)

func WriteMemory(projectPath string, mem *types.Memory) error {
	agentsPath := filepath.Join(projectPath, "AGENTS.md")
	content := generateAgentsMd(mem)

	if err := os.WriteFile(agentsPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write AGENTS.md: %w", err)
	}

	if len(mem.History) > 0 {
		memoryPath := filepath.Join(projectPath, "MEMORY.md")
		memoryContent := generateMemoryMd(mem)
		if err := os.WriteFile(memoryPath, []byte(memoryContent), 0644); err != nil {
			return fmt.Errorf("failed to write MEMORY.md: %w", err)
		}
	}

	return nil
}

func generateAgentsMd(mem *types.Memory) string {
	var sb strings.Builder

	if mem.ProjectName != "" {
		sb.WriteString(fmt.Sprintf("# %s\n\n", mem.ProjectName))
	}

	if mem.Context != "" {
		sb.WriteString(fmt.Sprintf("## Project Overview\n\n%s\n\n", mem.Context))
	}

	if mem.Instructions != "" {
		sb.WriteString(fmt.Sprintf("## Instructions\n\n%s\n\n", mem.Instructions))
	}

	if len(mem.Preferences) > 0 {
		sb.WriteString("## Preferences\n\n")
		keys := make([]string, 0, len(mem.Preferences))
		for k := range mem.Preferences {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("- **%s**: %s\n", k, mem.Preferences[k]))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func generateMemoryMd(mem *types.Memory) string {
	var sb strings.Builder
	sb.WriteString("# Project History\n\n")

	for _, entry := range mem.History {
		if entry.Type == "project-history" || entry.Type == "" {
			if !entry.Timestamp.IsZero() {
				sb.WriteString(fmt.Sprintf("## %s\n\n", entry.Timestamp.Format("2006-01-02 15:04:05")))
			}
			sb.WriteString(entry.Content)
			sb.WriteString("\n\n")
		}
	}

	return sb.String()
}
