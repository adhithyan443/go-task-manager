package usecase

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/adhithyan443/go-task-manager/internal/domain"
	"github.com/adhithyan443/go-task-manager/internal/repository"
)

var errNotImplemented = errors.New("not implemented")

// TaskUsecase defines the business logic contract for managing tasks.
type TaskUsecase interface {
	CreateTask(title, description string) (*domain.Task, error)
	GetTask(id string) (*domain.Task, error)
	ListTasks() ([]*domain.Task, error)
	UpdateTask(task *domain.Task) error
	DeleteTask(id string) error
}

type taskUsecase struct {
	repo repository.TaskRepository
}

// NewTaskUsecase creates a new TaskUsecase with the given repository.
func NewTaskUsecase(repo repository.TaskRepository) TaskUsecase {
	return &taskUsecase{repo: repo}
}

func (u *taskUsecase) CreateTask(title, description string) (*domain.Task, error) {
	// 1. Validate title
	title = strings.TrimSpace(title)

	if title == "" {
		return nil, domain.ErrInvalidTitle
	}

	// 2. Generate a unique ID
	idBytes := make([]byte, 16)

	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("generate task ID: %w", err)
	}

	// 3. Create task
	task := &domain.Task{
		ID:          hex.EncodeToString(idBytes),
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	// 4. Save task through repository
	if err := u.repo.Create(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (u *taskUsecase) GetTask(id string) (*domain.Task, error) {
	return nil, errNotImplemented
}

func (u *taskUsecase) ListTasks() ([]*domain.Task, error) {
	return nil, errNotImplemented
}

func (u *taskUsecase) UpdateTask(task *domain.Task) error {
	return errNotImplemented
}

func (u *taskUsecase) DeleteTask(id string) error {
	return errNotImplemented
}
