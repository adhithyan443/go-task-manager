package repository

import "github.com/adhithyan443/go-task-manager/internal/domain"

// TaskRepository defines the persistence contract for tasks.
type TaskRepository interface {
	Create(task *domain.Task) error
	GetByID(id string) (*domain.Task, error)
	GetAll() ([]*domain.Task, error)
	Update(task *domain.Task) error
	Delete(id string) error
}
