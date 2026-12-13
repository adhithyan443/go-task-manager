package usecase

import (
	"errors"
	"testing"

	"github.com/adhithyan443/go-task-manager/internal/domain"
)

type mockTaskRepository struct {
	createCalled bool
	createErr    error
	createdTask  *domain.Task
}

func (m *mockTaskRepository) Create(task *domain.Task) error {
	m.createCalled = true
	m.createdTask = task
	return m.createErr
}

func (m *mockTaskRepository) GetByID(id string) (*domain.Task, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTaskRepository) GetAll() ([]*domain.Task, error) {
	return nil, errors.New("not implemented")
}

func (m *mockTaskRepository) Update(task *domain.Task) error {
	return errors.New("not implemented")
}

func (m *mockTaskRepository) Delete(id string) error {
	return errors.New("not implemented")
}

func TestCreateTask_EmptyTitle(t *testing.T) {

	//Arrange
	mockRepo := &mockTaskRepository{}
	usecase := NewTaskUsecase(mockRepo)

	//Act
	task, err := usecase.CreateTask("", "Learn Go testing")

	//Assert
	if !errors.Is(err, domain.ErrInvalidTitle) {
		t.Errorf("expected error %v, got %v", domain.ErrInvalidTitle, err)
	}

	if task != nil {
		t.Errorf("expected nil task, got %v", task)
	}

	if mockRepo.createCalled {
		t.Error("repository Create should not be called")
	}
}

func TestCreateTask_Success(t *testing.T) {

	//Arrange
	mockRepo := &mockTaskRepository{}
	usecase := NewTaskUsecase(mockRepo)

	title := "Learn Go Testing"
	description := "Understand unit testing and mocking"

	//Act
	task, err := usecase.CreateTask(title, description)

	//Assert
	if err != nil {
		t.Fatal("expected task, got nil")
	}

	if task.ID == "" {
		t.Error("expected task ID, got empty string")
	}

	if task.Title != title {
		t.Errorf("expected title %q, got %q", title, task.Title)
	}

	if task.Description != description {
		t.Errorf("expected description %q, got %q", description, task.Description)
	}

	if task.Completed {
		t.Error("expected Completed to be false")
	}

	if task.CreatedAt.IsZero() {
		t.Error("expected Created to be set")
	}

}

func TestCreateTask_RepositoryError(t *testing.T) {
	// Arrange
	dbErr := errors.New("database connection failed")

	mockRepo := &mockTaskRepository{
		createErr: dbErr,
	}

	usecase := NewTaskUsecase(mockRepo)

	// Act
	task, err := usecase.CreateTask(
		"Learn Go testing",
		"Practice unit testing",
	)

	// Assert
	if !errors.Is(err, dbErr) {
		t.Errorf("expected error %v, got %v", dbErr, err)
	}

	if task != nil {
		t.Error("expected nil task when repository fails")
	}

	if !mockRepo.createCalled {
		t.Error("expected repository Create to be called")
	}
}

func TestCreateTask_InvalidTitle(t *testing.T) {
	testCases := []struct {
		name  string
		title string
	}{
		{
			name:  "empty title",
			title: "",
		},
		{
			name:  "whitespace title",
			title: "   ",
		},
		{
			name:  "tab and newline title",
			title: "\t\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			mockRepo := &mockTaskRepository{}
			usecase := NewTaskUsecase(mockRepo)

			// Act
			task, err := usecase.CreateTask(tc.title, "Learn Go testing")

			// Assert
			if !errors.Is(err, domain.ErrInvalidTitle) {
				t.Errorf("expected %v, got %v", domain.ErrInvalidTitle, err)
			}

			if task != nil {
				t.Error("expected nil task")
			}

			if mockRepo.createCalled {
				t.Error("repository Create should not be called")
			}
		})
	}
}
