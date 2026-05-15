package codex

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hellolukeding/memport/pkg/types"
)

func ReadMemory(projectPath string) (*types.Memory, error) {
	mem := &types.Memory{
		Preferences: make(map[string]string),
		Metadata:    make(map[string]interface{}),
	}

	agentsPath := filepath.Join(projectPath, "AGENTS.md")
	if data, err := os.ReadFile(agentsPath); err == nil {
		parseAgentsMd(mem, string(data))
	}

	memoryPath := filepath.Join(projectPath, "MEMORY.md")
	if data, err := os.ReadFile(memoryPath); err == nil {
		mem.History = append(mem.History, types.HistoryEntry{
			Timestamp: time.Now(),
			Content:   string(data),
			Type:      "project-history",
		})
	}

	memPath := filepath.Join(projectPath, "MEM.md")
	if data, err := os.ReadFile(memPath); err == nil {
		mem.History = append(mem.History, types.HistoryEntry{
			Timestamp: time.Now(),
			Content:   string(data),
			Type:      "session-state",
		})
	}

	return mem, nil
}

func parseAgentsMd(mem *types.Memory, content string) {
	lines := strings.Split(content, "\n")
	var currentSection string
	var sectionContent strings.Builder

	flushSection := func() {
		if currentSection == "" {
			return
		}
		text := strings.TrimSpace(sectionContent.String())
		applySection(mem, currentSection, text)
		sectionContent.Reset()
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "# ") {
			flushSection()
			mem.ProjectName = strings.TrimPrefix(line, "# ")
			currentSection = ""
		} else if strings.HasPrefix(line, "## ") {
			flushSection()
			currentSection = strings.TrimPrefix(line, "## ")
		} else {
			sectionContent.WriteString(line + "\n")
		}
	}
	flushSection()
}

func applySection(mem *types.Memory, section, content string) {
	switch strings.ToLower(section) {
	case "instructions", "guidelines", "rules", "behavioral guidelines":
		mem.Instructions = content
	case "context", "project overview", "overview", "about":
		mem.Context = content
	default:
		if mem.Context == "" {
			mem.Context = content
		}
	}
}
