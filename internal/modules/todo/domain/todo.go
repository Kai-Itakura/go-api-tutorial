package domain

import (
	"errors"
	"fmt"
	"time"

	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type Todo struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TodoRepository interface {
	Create(todo *Todo) *custom_error.DomainError
	Get(id string) (*Todo, *custom_error.DomainError)
	GetAll() ([]*Todo, *custom_error.DomainError)
	Update(todo *Todo) *custom_error.DomainError
	Delete(id string) *custom_error.DomainError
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

func (t *Todo) Update(title string, description string, completed bool) *custom_error.DomainError {
	if title == "" {
		return custom_error.NewBadRequestError(errors.New("error: title must least 1 character"))
	}

	t.Title = title
	t.Description = description
	t.Completed = completed
	return nil
}
