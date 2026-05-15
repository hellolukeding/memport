package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/hellolukeding/memport/pkg/claude"
	"github.com/hellolukeding/memport/pkg/codex"
	"github.com/hellolukeding/memport/pkg/types"
	"github.com/spf13/cobra"
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import memory from JSON file",
	RunE:  runImport,
}

var (
	importTo    string
	importInput string
)

func init() {
	importCmd.Flags().StringVarP(&importTo, "to", "t", "codex", "Target (claude|codex)")
	importCmd.Flags().StringVarP(&importInput, "input", "i", "memory.json", "Input file path")
	importCmd.MarkFlagRequired("to")
}

func runImport(cmd *cobra.Command, args []string) error {
	data, err := os.ReadFile(importInput)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var memory types.Memory
	if err := json.Unmarshal(data, &memory); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	switch importTo {
	case "claude":
		if err := claude.WriteMemory(projectPath, &memory); err != nil {
			return fmt.Errorf("failed to write Claude memory: %w", err)
		}
		fmt.Println("Imported memory to Claude Code")
	case "codex":
		if err := codex.WriteMemory(projectPath, &memory); err != nil {
			return fmt.Errorf("failed to write Codex memory: %w", err)
		}
		fmt.Println("Imported memory to Codex")
	default:
		return fmt.Errorf("invalid target: %s", importTo)
	}
	return nil
}
