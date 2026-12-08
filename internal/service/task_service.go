// Package service holds the business rules and validations.
// It never imports gin: no HTTP, no status codes, only rules.
package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"task-management-api/internal/apperr"
	"task-management-api/internal/model"
	"task-management-api/internal/repository"
)

const (
	maxTitleLength       = 100
	maxDescriptionLength = 500
)

// TaskInput is the data the service needs to create or update a task.
type TaskInput struct {
	Title       string
	Description string
	Status      model.Status
}

// TaskService is the contract the handler layer depends on.
type TaskService interface {
	Create(ctx context.Context, in TaskInput) (*model.Task, error)
	List(ctx context.Context) ([]model.Task, error)
	GetByID(ctx context.Context, id int) (*model.Task, error)
	Update(ctx context.Context, id int, in TaskInput) (*model.Task, error)
	Delete(ctx context.Context, id int) error
}

type taskService struct {
	repo repository.TaskRepository
}

// NewTaskService builds a TaskService on top of any TaskRepository.
func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

// Create validates the input, applies business rules and stores a new task.
func (s *taskService) Create(ctx context.Context, in TaskInput) (*model.Task, error) {
	// Business rule: a new task is "pending" unless stated otherwise.
	clean, err := validate(in, model.StatusPending)
	if err != nil {
		return nil, err
	}

	// Business rule: titles must be unique (case-insensitive).
	exists, err := s.repo.ExistsByTitle(ctx, clean.Title, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.ErrDuplicate
	}

	task := &model.Task{
		Title:       clean.Title,
		Description: clean.Description,
		Status:      clean.Status,
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *taskService) List(ctx context.Context) ([]model.Task, error) {
	return s.repo.FindAll(ctx)
}

func (s *taskService) GetByID(ctx context.Context, id int) (*model.Task, error) {
	return s.repo.FindByID(ctx, id)
}

// Update fully replaces the editable fields of an existing task (PUT semantics).
func (s *taskService) Update(ctx context.Context, id int, in TaskInput) (*model.Task, error) {
	existing, err := s.repo.FindByID(ctx, id) // returns ErrNotFound if missing
	if err != nil {
		return nil, err
	}

	// On update the status is mandatory: there is no default.
	clean, err := validate(in, "")
	if err != nil {
		return nil, err
	}

	exists, err := s.repo.ExistsByTitle(ctx, clean.Title, id)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.ErrDuplicate
	}

	existing.Title = clean.Title
	existing.Description = clean.Description
	existing.Status = clean.Status // ID and CreatedAt are never changed
	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *taskService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

// validate trims text fields and checks the rules every task must follow.
// defaultStatus is used when no status is given; "" means status is required.
func validate(in TaskInput, defaultStatus model.Status) (TaskInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)

	if in.Title == "" {
		return in, apperr.NewInvalidInput("title must not be blank")
	}
	if utf8.RuneCountInString(in.Title) > maxTitleLength {
		return in, apperr.NewInvalidInput("title must be at most 100 characters")
	}
	if utf8.RuneCountInString(in.Description) > maxDescriptionLength {
		return in, apperr.NewInvalidInput("description must be at most 500 characters")
	}

	if in.Status == "" {
		in.Status = defaultStatus
	}
	if in.Status == "" {
		return in, apperr.NewInvalidInput("status is required")
	}
	if !in.Status.IsValid() {
		return in, apperr.NewInvalidInput("status must be one of: pending, completed")
	}
	return in, nil
}
