package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"task-management-api/internal/apperr"
	"task-management-api/internal/model"
	"task-management-api/internal/repository"
	"task-management-api/internal/service"
)

func newService() service.TaskService {
	return service.NewTaskService(repository.NewMemoryTaskRepository())
}

func TestCreate_DefaultsToPendingAndTrimsText(t *testing.T) {
	svc := newService()

	task, err := svc.Create(context.Background(), service.TaskInput{Title: "  Write docs  ", Description: " draft "})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != 1 || task.Title != "Write docs" || task.Description != "draft" {
		t.Errorf("unexpected task: %+v", task)
	}
	if task.Status != model.StatusPending {
		t.Errorf("status = %q, want pending", task.Status)
	}
	if task.CreatedAt.IsZero() {
		t.Error("created_at was not set")
	}
}

func TestCreate_InvalidInput(t *testing.T) {
	svc := newService()
	tests := map[string]service.TaskInput{
		"blank title": {Title: "   "},
		"long title":  {Title: strings.Repeat("a", 101)},
		"bad status":  {Title: "ok", Status: "done"},
		"long desc":   {Title: "ok", Description: strings.Repeat("a", 501)},
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), in)
			var invalid *apperr.InvalidInputError
			if !errors.As(err, &invalid) {
				t.Fatalf("want InvalidInputError, got %v", err)
			}
		})
	}
}

func TestCreate_DuplicateTitleIsRejectedIgnoringCase(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	if _, err := svc.Create(ctx, service.TaskInput{Title: "Buy milk"}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Create(ctx, service.TaskInput{Title: "buy MILK"})
	if !errors.Is(err, apperr.ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
}

func TestUpdate_KeepsIDAndCreatedAt(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, service.TaskInput{Title: "Old"})
	updated, err := svc.Update(ctx, created.ID, service.TaskInput{Title: "New", Status: model.StatusCompleted})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Error("id or created_at changed during update")
	}
	if updated.Title != "New" || updated.Status != model.StatusCompleted {
		t.Errorf("unexpected task: %+v", updated)
	}
}

func TestUpdate_StatusIsRequiredAndTaskMustExist(t *testing.T) {
	svc := newService()
	ctx := context.Background()
	created, _ := svc.Create(ctx, service.TaskInput{Title: "A"})

	if _, err := svc.Update(ctx, created.ID, service.TaskInput{Title: "A"}); err == nil {
		t.Error("expected an error when status is missing")
	}
	if _, err := svc.Update(ctx, 999, service.TaskInput{Title: "A", Status: model.StatusPending}); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestUpdate_CannotTakeAnotherTasksTitle(t *testing.T) {
	svc := newService()
	ctx := context.Background()
	svc.Create(ctx, service.TaskInput{Title: "First"})
	second, _ := svc.Create(ctx, service.TaskInput{Title: "Second"})

	_, err := svc.Update(ctx, second.ID, service.TaskInput{Title: "first", Status: model.StatusPending})
	if !errors.Is(err, apperr.ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	// Keeping its own title must still be allowed.
	if _, err := svc.Update(ctx, second.ID, service.TaskInput{Title: "Second", Status: model.StatusCompleted}); err != nil {
		t.Fatalf("keeping own title failed: %v", err)
	}
}

func TestDelete(t *testing.T) {
	svc := newService()
	ctx := context.Background()
	created, _ := svc.Create(ctx, service.TaskInput{Title: "Temp"})

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, created.ID); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("want ErrNotFound on second delete, got %v", err)
	}
}
