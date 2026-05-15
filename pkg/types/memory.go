package types

import "time"

// Memory represents a unified memory structure
type Memory struct {
	ProjectName  string                 `json:"project_name"`
	Instructions string                 `json:"instructions"`
	Context      string                 `json:"context"`
	Preferences  map[string]string      `json:"preferences"`
	History      []HistoryEntry         `json:"history"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// HistoryEntry represents a single history item
type HistoryEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Content   string    `json:"content"`
	Type      string    `json:"type"` // "session", "feedback", "note"
}

// MergeStrategy defines how to handle conflicts
type MergeStrategy string

const (
	MergeStrategyOverwrite MergeStrategy = "overwrite"
	MergeStrategyMerge     MergeStrategy = "merge"
	MergeStrategyKeepBoth  MergeStrategy = "keep-both"
)
