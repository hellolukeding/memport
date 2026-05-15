package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/hellolukeding/memport/pkg/claude"
	"github.com/hellolukeding/memport/pkg/codex"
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
	switch importTo {
	case "claude":
		writer := claude.NewWriter(projectPath)
		return writer.Import(importInput)
	case "codex":
		writer := codex.NewWriter(projectPath)
		return writer.Import(importInput)
	default:
		return fmt.Errorf("invalid target: %s", importTo)
	}
}
