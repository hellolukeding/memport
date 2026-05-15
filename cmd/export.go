package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/hellolukeding/memport/pkg/claude"
	"github.com/hellolukeding/memport/pkg/codex"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export memory to JSON file",
	RunE:  runExport,
}

var (
	exportFrom   string
	exportOutput string
)

func init() {
	exportCmd.Flags().StringVarP(&exportFrom, "from", "f", "claude", "Source (claude|codex)")
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "memory.json", "Output file path")
	exportCmd.MarkFlagRequired("from")
}

func runExport(cmd *cobra.Command, args []string) error {
	var mem interface{ MarshalJSON() ([]byte, error) }
	_ = mem

	switch exportFrom {
	case "claude":
		memory, err := claude.ReadMemory(projectPath)
		if err != nil {
			return fmt.Errorf("failed to read Claude memory: %w", err)
		}
		return writeJSON(exportOutput, memory)
	case "codex":
		memory, err := codex.ReadMemory(projectPath)
		if err != nil {
			return fmt.Errorf("failed to read Codex memory: %w", err)
		}
		return writeJSON(exportOutput, memory)
	default:
		return fmt.Errorf("invalid source: %s", exportFrom)
	}
}

func writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	fmt.Printf("Exported memory to %s\n", path)
	return nil
}
