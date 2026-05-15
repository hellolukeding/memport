package sync

import (
	"testing"

	"github.com/hellolukeding/memport/pkg/types"
)

func TestMergeMemoriesMergeStrategy(t *testing.T) {
	a := &types.Memory{
		ProjectName:  "projectA",
		Instructions: "instruction A",
		Context:      "context A",
		Preferences:  map[string]string{"key1": "val1"},
	}
	b := &types.Memory{
		ProjectName:  "projectB",
		Instructions: "instruction B",
		Context:      "context B",
		Preferences:  map[string]string{"key2": "val2"},
	}

	result := mergeMemories(a, b, types.MergeStrategyMerge)

	if result.ProjectName != "projectA" {
		t.Errorf("expected ProjectName projectA, got %s", result.ProjectName)
	}
	if result.Instructions == "" {
		t.Error("expected merged instructions, got empty")
	}
	if result.Context == "" {
		t.Error("expected merged context, got empty")
	}
	if _, ok := result.Preferences["key1"]; !ok {
		t.Error("expected key1 in merged preferences")
	}
	if _, ok := result.Preferences["key2"]; !ok {
		t.Error("expected key2 in merged preferences")
	}
}

func TestMergeMemoriesOverwriteStrategy(t *testing.T) {
	a := &types.Memory{
		ProjectName:  "projectA",
		Instructions: "instruction A",
		Context:      "context A",
	}
	b := &types.Memory{
		ProjectName:  "projectB",
		Instructions: "instruction B",
		Context:      "context B",
	}

	result := mergeMemories(a, b, types.MergeStrategyOverwrite)

	if result.Instructions != "instruction B" {
		t.Errorf("expected 'instruction B', got %s", result.Instructions)
	}
	if result.Context != "context B" {
		t.Errorf("expected 'context B', got %s", result.Context)
	}
}

func TestMergeMemoriesKeepBothStrategy(t *testing.T) {
	a := &types.Memory{
		ProjectName:  "projectA",
		Instructions: "instruction A",
		Context:      "context A",
	}
	b := &types.Memory{
		ProjectName:  "projectB",
		Instructions: "instruction B",
		Context:      "context B",
	}

	result := mergeMemories(a, b, types.MergeStrategyKeepBoth)

	if result.Instructions == "" {
		t.Error("expected combined instructions, got empty")
	}
	if result.Context == "" {
		t.Error("expected combined context, got empty")
	}
}

func TestDeduplicateHistory(t *testing.T) {
	entries := []types.HistoryEntry{
		{Content: "entry1", Type: "test"},
		{Content: "entry1", Type: "test"},
		{Content: "entry2", Type: "test"},
	}

	result := deduplicateHistory(entries)

	if len(result) != 2 {
		t.Errorf("expected 2 deduplicated entries, got %d", len(result))
	}
}
