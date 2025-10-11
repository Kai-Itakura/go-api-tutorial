package domain

import (
	"fmt"
	"time"
)

type Todo struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TodoRepository interface {
	Create(todo *Todo) error
	GetAll() ([]*Todo, error)
	Delete(id string) error
}

func NewTodo(title, description string) (*Todo, error) {
	if title == "" {
		return nil, fmt.Errorf("error: title must least 1 character")
	}

	return &Todo{
		Title:       title,
		Description: description,
		Completed:   false,
	}, nil
}
