package domain

import "time"

type UserRequest struct {
	Prompt    string `json:"prompt"`
	UseMemory bool   `json:"use_memory"`
}

type AIResponse struct {
	Answer string `json:"answer"`
	Source string `json:"source,omitempty"` // "memory" or "llm"
}

type TaskResponse struct {
	HasTask  bool   `json:"has_task"`
	TaskType string `json:"task_type"` // "vocab", "insight"
	Summary  string `json:"summary"`
	Payload  string `json:"payload"` // JSON string of quiz content
}

type VocabItem struct {
	ID       string    `json:"id"`
	Word     string    `json:"word"`
	Context  string    `json:"context"`
	DueAt    time.Time `json:"due_at"`
	Interval int       `json:"interval"` // Minutes
}
