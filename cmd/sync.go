package cmd

import (
	"fmt"

	"github.com/hellolukeding/memport/pkg/sync"
	"github.com/spf13/cobra"
)

var projectPath string
var strategy string
var dryRun bool

var syncCmd = &cobra.Command{
	Use:   "sync [claude-to-codex|codex-to-claude|bidirectional]",
	Short: "Sync memory between Claude Code and Codex",
	Long: `Sync project memory between Claude Code and Codex.

Directions:
  claude-to-codex  Copy Claude's memory to Codex format (AGENTS.md)
  codex-to-claude  Copy Codex's memory to Claude format (CLAUDE.md)
  bidirectional    Merge memory from both tools (default strategy: merge)

Examples:
  memport sync claude-to-codex
  memport sync bidirectional --strategy merge
  memport sync bidirectional --strategy overwrite
  memport sync bidirectional --strategy keep-both
  memport sync bidirectional --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: runSync,
}

func init() {
	syncCmd.Flags().StringVarP(&projectPath, "project", "p", ".", "Path to the project directory")
	syncCmd.Flags().StringVarP(&strategy, "strategy", "s", "merge", "Merge strategy: merge, overwrite, keep-both")
	syncCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview what would be synced without writing files")
}

func runSync(cmd *cobra.Command, args []string) error {
	direction := args[0]
	if direction != "claude-to-codex" && direction != "codex-to-claude" && direction != "bidirectional" {
		return fmt.Errorf("invalid direction: %s (use: claude-to-codex, codex-to-claude, bidirectional)", direction)
	}

	syncer := sync.NewSyncer(projectPath)

	if dryRun {
		return syncer.DryRun(direction, strategy)
	}

	switch direction {
	case "claude-to-codex":
		return syncer.ClaudeToCodex()
	case "codex-to-claude":
		return syncer.CodexToClaude()
	case "bidirectional":
		return syncer.Bidirectional(strategy)
	}

	return nil
}
