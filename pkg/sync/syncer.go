package sync

import (
	"fmt"

	"github.com/hellolukeding/memport/pkg/claude"
	"github.com/hellolukeding/memport/pkg/codex"
)

type Syncer struct {
	projectPath string
}

func NewSyncer(projectPath string) *Syncer {
	return &Syncer{projectPath: projectPath}
}

// ClaudeToCodex syncs memory from Claude Code to Codex
func (s *Syncer) ClaudeToCodex() error {
	fmt.Println("🔄 Syncing Claude Code → Codex...")

	// Read from Claude
	claudeReader := claude.NewReader(s.projectPath)
	memory, err := claudeReader.ReadMemory()
	if err != nil {
		return fmt.Errorf("failed to read Claude memory: %w", err)
	}

	// Transform memory format (Claude → Codex)
	codexMemory := s.transformClaudeToCodex(memory)

	// Write to Codex
	codexWriter := codex.NewWriter(s.projectPath)
	if err := codexWriter.WriteMemory(codexMemory); err != nil {
		return fmt.Errorf("failed to write Codex memory: %w", err)
	}

	fmt.Println("✓ Sync completed successfully")
	return nil
}

// CodexToClaude syncs memory from Codex to Claude Code
func (s *Syncer) CodexToClaude() error {
	fmt.Println("🔄 Syncing Codex → Claude Code...")

	// Read from Codex
	codexReader := codex.NewReader(s.projectPath)
	memory, err := codexReader.ReadMemory()
	if err != nil {
		return fmt.Errorf("failed to read Codex memory: %w", err)
	}

	// Transform memory format (Codex → Claude)
	claudeMemory := s.transformCodexToClaude(memory)

	// Write to Claude
	claudeWriter := claude.NewWriter(s.projectPath)
	if err := claudeWriter.WriteMemory(claudeMemory); err != nil {
		return fmt.Errorf("failed to write Claude memory: %w", err)
	}

	fmt.Println("✓ Sync completed successfully")
	return nil
}

// Bidirectional performs bidirectional sync with conflict resolution
func (s *Syncer) Bidirectional(strategy string) error {
	fmt.Printf("🔄 Bidirectional sync (strategy: %s)...\n", strategy)

	// Read from both sources
	claudeReader := claude.NewReader(s.projectPath)
	claudeMemory, err := claudeReader.ReadMemory()
	if err != nil {
		return fmt.Errorf("failed to read Claude memory: %w", err)
	}

	codexReader := codex.NewReader(s.projectPath)
	codexMemory, err := codexReader.ReadMemory()
	if err != nil {
		return fmt.Errorf("failed to read Codex memory: %w", err)
	}

	// Merge memories based on strategy
	mergedClaude, mergedCodex := s.mergeMemories(claudeMemory, codexMemory, strategy)

	// Write back to both
	claudeWriter := claude.NewWriter(s.projectPath)
	if err := claudeWriter.WriteMemory(mergedClaude); err != nil {
		return fmt.Errorf("failed to write Claude memory: %w", err)
	}

	codexWriter := codex.NewWriter(s.projectPath)
	if err := codexWriter.WriteMemory(mergedCodex); err != nil {
		return fmt.Errorf("failed to write Codex memory: %w", err)
	}

	fmt.Println("✓ Bidirectional sync completed")
	return nil
}

// transformClaudeToCodex transforms Claude memory format to Codex format
func (s *Syncer) transformClaudeToCodex(claudeMemory map[string]interface{}) map[string]interface{} {
	codexMemory := make(map[string]interface{})

	// Map CLAUDE.md → AGENTS.md
	if content, ok := claudeMemory["claude_md"].(string); ok {
		codexMemory["agents_md"] = content
	} else if content, ok := claudeMemory["root_claude_md"].(string); ok {
		codexMemory["agents_md"] = content
	}

	return codexMemory
}

// transformCodexToClaude transforms Codex memory format to Claude format
func (s *Syncer) transformCodexToClaude(codexMemory map[string]interface{}) map[string]interface{} {
	claudeMemory := make(map[string]interface{})

	// Map AGENTS.md → CLAUDE.md
	if content, ok := codexMemory["agents_md"].(string); ok {
		claudeMemory["claude_md"] = content
	}

	return claudeMemory
}

// mergeMemories merges memories from both sources
func (s *Syncer) mergeMemories(claudeMemory, codexMemory map[string]interface{}, strategy string) (map[string]interface{}, map[string]interface{}) {
	// TODO: Implement smart merge logic
	// For now, just return as-is
	return claudeMemory, codexMemory
}
