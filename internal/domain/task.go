package domain

import (
	"errors"
	"time"
)

// Common domain errors.
var (
	ErrTaskNotFound = errors.New("task not found")
	ErrInvalidTitle = errors.New("task title cannot be empty")
)

// Task represents a to-do item in the application.
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
}
