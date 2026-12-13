package repository

import (
	"errors"

	"github.com/adhithyan443/go-task-manager/internal/domain"
)

var errNotImplemented = errors.New("not implemented")

type taskRepositoryImpl struct{}

// NewTaskRepository creates a new placeholder TaskRepository implementation.
func NewTaskRepository() TaskRepository {
	return &taskRepositoryImpl{}
}

func (r *taskRepositoryImpl) Create(task *domain.Task) error {
	return errNotImplemented
}

func (r *taskRepositoryImpl) GetByID(id string) (*domain.Task, error) {
	return nil, errNotImplemented
}

func (r *taskRepositoryImpl) GetAll() ([]*domain.Task, error) {
	return nil, errNotImplemented
}

func (r *taskRepositoryImpl) Update(task *domain.Task) error {
	return errNotImplemented
}

func (r *taskRepositoryImpl) Delete(id string) error {
	return errNotImplemented
}
