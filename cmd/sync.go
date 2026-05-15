package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/hellolukeding/memport/pkg/sync"
)

var syncCmd = &cobra.Command{
	Use:   "sync [claude-to-codex|codex-to-claude|bidirectional]",
	Short: "Sync memory between Claude Code and Codex",
	Args:  cobra.ExactArgs(1),
	RunE:  runSync,
}

var (
	projectPath string
	strategy    string
)

func init() {
	syncCmd.Flags().StringVarP(&projectPath, "project", "p", ".", "Project directory path")
	syncCmd.Flags().StringVarP(&strategy, "strategy", "s", "merge", "Conflict resolution strategy (merge|overwrite)")
}

func runSync(cmd *cobra.Command, args []string) error {
	direction := args[0]

	syncer := sync.NewSyncer(projectPath)

	switch direction {
	case "claude-to-codex":
		return syncer.ClaudeToCodex()
	case "codex-to-claude":
		return syncer.CodexToClaude()
	case "bidirectional":
		return syncer.Bidirectional(strategy)
	default:
		return fmt.Errorf("invalid sync direction: %s", direction)
	}
}
