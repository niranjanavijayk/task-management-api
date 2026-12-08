// Package repository handles data storage and retrieval.
// It knows nothing about HTTP or business rules.
package repository

import (
	"context"

	"task-management-api/internal/model"
)

// TaskRepository is the contract the service layer depends on.
// Any storage (in-memory, PostgreSQL, ...) can implement it.
type TaskRepository interface {
	// Create stores a new task and assigns its ID.
	Create(ctx context.Context, task *model.Task) error
	// FindAll returns every task, ordered by ID.
	FindAll(ctx context.Context) ([]model.Task, error)
	// FindByID returns the task or apperr.ErrNotFound.
	FindByID(ctx context.Context, id int) (*model.Task, error)
	// Update replaces a stored task or returns apperr.ErrNotFound.
	Update(ctx context.Context, task *model.Task) error
	// Delete removes a task or returns apperr.ErrNotFound.
	Delete(ctx context.Context, id int) error
	// ExistsByTitle reports whether another task (ID != excludeID) has this title,
	// ignoring letter case. Pass excludeID 0 to check against all tasks.
	ExistsByTitle(ctx context.Context, title string, excludeID int) (bool, error)
}
