// Package model defines the data shapes shared by every layer.
package model

import "time"

// Status is the state of a task.
type Status string

const (
	StatusPending   Status = "pending"
	StatusCompleted Status = "completed"
)

// IsValid reports whether s is one of the allowed statuses.
func (s Status) IsValid() bool {
	return s == StatusPending || s == StatusCompleted
}

// Task is the core resource of the API.
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
