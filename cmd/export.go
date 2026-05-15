package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/hellolukeding/memport/pkg/claude"
	"github.com/hellolukeding/memport/pkg/codex"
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
	switch exportFrom {
	case "claude":
		reader := claude.NewReader(projectPath)
		return reader.Export(exportOutput)
	case "codex":
		reader := codex.NewReader(projectPath)
		return reader.Export(exportOutput)
	default:
		return fmt.Errorf("invalid source: %s", exportFrom)
	}
}
