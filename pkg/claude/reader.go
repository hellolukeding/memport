package claude

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hellolukeding/memport/pkg/types"
)

func ReadMemory(projectPath string) (*types.Memory, error) {
	claudeDir := filepath.Join(projectPath, ".claude")
	primaryPath := filepath.Join(claudeDir, "CLAUDE.md")
	fallbackPath := filepath.Join(projectPath, "CLAUDE.md")

	var filePath string
	if _, err := os.Stat(primaryPath); err == nil {
		filePath = primaryPath
	} else if _, err := os.Stat(fallbackPath); err == nil {
		filePath = fallbackPath
	} else {
		return &types.Memory{}, nil
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	return parseClaudeMd(string(data)), nil
}

func parseClaudeMd(content string) *types.Memory {
	mem := &types.Memory{
		Preferences: make(map[string]string),
		Metadata:    make(map[string]interface{}),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	lines := strings.Split(content, "\n")
	var currentSection string
	var sectionContent strings.Builder

	for _, line := range lines {
		if strings.HasPrefix(line, "# ") {
			if currentSection != "" {
				applySection(mem, currentSection, strings.TrimSpace(sectionContent.String()))
				sectionContent.Reset()
			}
			mem.ProjectName = strings.TrimPrefix(line, "# ")
			currentSection = ""
		} else if strings.HasPrefix(line, "## ") {
			if currentSection != "" {
				applySection(mem, currentSection, strings.TrimSpace(sectionContent.String()))
				sectionContent.Reset()
			}
			currentSection = strings.TrimPrefix(line, "## ")
		} else {
			sectionContent.WriteString(line + "\n")
		}
	}

	if currentSection != "" {
		applySection(mem, currentSection, strings.TrimSpace(sectionContent.String()))
	}

	return mem
}

func applySection(mem *types.Memory, section, content string) {
	switch strings.ToLower(section) {
	case "instructions", "guidelines", "rules":
		if mem.Instructions == "" {
			mem.Instructions = content
		} else {
			mem.Instructions += "\n\n" + content
		}
	case "context", "project overview", "overview", "about":
		if mem.Context == "" {
			mem.Context = content
		} else {
			mem.Context += "\n\n" + content
		}
	default:
		if mem.Context == "" {
			mem.Context = content
		} else {
			mem.Context += "\n\n" + content
		}
	}
}
