package sync

import (
	"fmt"
	"time"

	"github.com/hellolukeding/memport/pkg/claude"
	"github.com/hellolukeding/memport/pkg/codex"
	"github.com/hellolukeding/memport/pkg/types"
)

type Syncer struct {
	projectPath string
}

func NewSyncer(projectPath string) *Syncer {
	return &Syncer{projectPath: projectPath}
}

func (s *Syncer) ClaudeToCodex() error {
	fmt.Println("Reading Claude memory...")
	mem, err := claude.ReadMemory(s.projectPath)
	if err != nil {
		return fmt.Errorf("failed to read Claude memory: %w", err)
	}

	fmt.Println("Writing to Codex...")
	if err := codex.WriteMemory(s.projectPath, mem); err != nil {
		return fmt.Errorf("failed to write Codex memory: %w", err)
	}

	fmt.Println("Done: Claude -> Codex sync complete")
	return nil
}

func (s *Syncer) CodexToClaude() error {
	fmt.Println("Reading Codex memory...")
	mem, err := codex.ReadMemory(s.projectPath)
	if err != nil {
		return fmt.Errorf("failed to read Codex memory: %w", err)
	}

	fmt.Println("Writing to Claude...")
	if err := claude.WriteMemory(s.projectPath, mem); err != nil {
		return fmt.Errorf("failed to write Claude memory: %w", err)
	}

	fmt.Println("Done: Codex -> Claude sync complete")
	return nil
}

func (s *Syncer) Bidirectional(strategy string) error {
	fmt.Println("Reading Claude memory...")
	claudeMem, err := claude.ReadMemory(s.projectPath)
	if err != nil {
		return fmt.Errorf("failed to read Claude memory: %w", err)
	}

	fmt.Println("Reading Codex memory...")
	codexMem, err := codex.ReadMemory(s.projectPath)
	if err != nil {
		return fmt.Errorf("failed to read Codex memory: %w", err)
	}

	fmt.Println("Merging memories...")
	merged := mergeMemories(claudeMem, codexMem, types.MergeStrategy(strategy))

	fmt.Println("Writing merged memory to Claude...")
	if err := claude.WriteMemory(s.projectPath, merged); err != nil {
		return fmt.Errorf("failed to write Claude memory: %w", err)
	}

	fmt.Println("Writing merged memory to Codex...")
	if err := codex.WriteMemory(s.projectPath, merged); err != nil {
		return fmt.Errorf("failed to write Codex memory: %w", err)
	}

	fmt.Println("Done: bidirectional sync complete")
	return nil
}

func (s *Syncer) DryRun(direction, strategy string) error {
	fmt.Printf("[DRY RUN] Direction: %s, Strategy: %s\n\n", direction, strategy)

	claudeMem, err := claude.ReadMemory(s.projectPath)
	if err != nil {
		return fmt.Errorf("failed to read Claude memory: %w", err)
	}

	codexMem, err := codex.ReadMemory(s.projectPath)
	if err != nil {
		return fmt.Errorf("failed to read Codex memory: %w", err)
	}

	fmt.Println("=== Claude Memory ===")
	printMemorySummary(claudeMem)

	fmt.Println("\n=== Codex Memory ===")
	printMemorySummary(codexMem)

	switch direction {
	case "claude-to-codex":
		fmt.Println("\n=== Would write to Codex ===")
		printMemorySummary(claudeMem)
	case "codex-to-claude":
		fmt.Println("\n=== Would write to Claude ===")
		printMemorySummary(codexMem)
	case "bidirectional":
		merged := mergeMemories(claudeMem, codexMem, types.MergeStrategy(strategy))
		fmt.Println("\n=== Would write merged memory ===")
		printMemorySummary(merged)
	}

	fmt.Println("\n[DRY RUN] No files were written")
	return nil
}

func printMemorySummary(mem *types.Memory) {
	fmt.Printf("  Project: %s\n", mem.ProjectName)
	fmt.Printf("  Instructions: %d chars\n", len(mem.Instructions))
	fmt.Printf("  Context: %d chars\n", len(mem.Context))
	fmt.Printf("  Preferences: %d entries\n", len(mem.Preferences))
	fmt.Printf("  History entries: %d\n", len(mem.History))
}

func mergeMemories(a, b *types.Memory, strategy types.MergeStrategy) *types.Memory {
	result := &types.Memory{
		ProjectName: a.ProjectName,
		Preferences: make(map[string]string),
		Metadata:    make(map[string]interface{}),
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   time.Now(),
	}

	switch strategy {
	case types.MergeStrategyOverwrite:
		result.Instructions = b.Instructions
		result.Context = b.Context
		result.Preferences = mergePreferences(a.Preferences, b.Preferences)
		result.History = append(a.History, b.History...)
	case types.MergeStrategyKeepBoth:
		result.Instructions = combineInstructions(a.Instructions, b.Instructions)
		result.Context = combineContext(a.Context, b.Context)
		result.Preferences = mergePreferences(a.Preferences, b.Preferences)
		result.History = deduplicateHistory(append(a.History, b.History...))
	default: // merge
		if a.Instructions != "" && b.Instructions != "" {
			result.Instructions = combineInstructions(a.Instructions, b.Instructions)
		} else if b.Instructions != "" {
			result.Instructions = b.Instructions
		} else {
			result.Instructions = a.Instructions
		}
		if a.Context != "" && b.Context != "" {
			result.Context = combineContext(a.Context, b.Context)
		} else if b.Context != "" {
			result.Context = b.Context
		} else {
			result.Context = a.Context
		}
		result.Preferences = mergePreferences(a.Preferences, b.Preferences)
		result.History = deduplicateHistory(append(a.History, b.History...))
	}

	return result
}

func combineInstructions(a, b string) string {
	if a == b {
		return a
	}
	return a + "\n\n" + b
}

func combineContext(a, b string) string {
	if a == b {
		return a
	}
	return a + "\n\n" + b
}

func mergePreferences(a, b map[string]string) map[string]string {
	result := make(map[string]string)
	for k, v := range a {
		result[k] = v
	}
	for k, v := range b {
		result[k] = v
	}
	return result
}

func deduplicateHistory(entries []types.HistoryEntry) []types.HistoryEntry {
	seen := make(map[string]bool)
	result := make([]types.HistoryEntry, 0, len(entries))
	for _, e := range entries {
		if !seen[e.Content] {
			seen[e.Content] = true
			result = append(result, e)
		}
	}
	return result
}
