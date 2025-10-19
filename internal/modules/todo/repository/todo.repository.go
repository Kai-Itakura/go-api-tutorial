package repository

import (
	"database/sql"
	"errors"

	"github.com/kai-itakura/go-react-tutorial/internal/database"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type todoRepository struct {
	*database.MySqlDB
}

func NewTodoRepository(db *database.MySqlDB) domain.TodoRepository {
	return &todoRepository{db}
}

func (r *todoRepository) Create(todo *domain.Todo) *custom_error.DomainError {
	query := "INSERT INTO todos (title, description) VALUES (?, ?)"
	_, err := r.DB.Exec(query, todo.Title, todo.Description)
	if err != nil {
		return custom_error.NewInternalServerError(err)
	}

	return nil
}

func (r *todoRepository) Get(id string) (*domain.Todo, *custom_error.DomainError) {
	query := "SELECT * FROM todos WHERE id = ?"
	rows := r.DB.QueryRow(query, id)
	todo := &domain.Todo{}
	if err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, custom_error.NewNotFoundError(err)
		} else {
			return nil, custom_error.NewInternalServerError(err)
		}
	}
	return todo, nil
}

func (r *todoRepository) GetAll() ([]*domain.Todo, *custom_error.DomainError) {
	query := "SELECT * FROM todos"
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, custom_error.NewInternalServerError(err)
	}

	defer rows.Close()

	var todos []*domain.Todo
	for rows.Next() {
		todo := &domain.Todo{}
		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
			return nil, custom_error.NewInternalServerError(err)
		}
		todos = append(todos, todo)
	}

	return todos, nil
}

func (r *todoRepository) Update(todo *domain.Todo) *custom_error.DomainError {
	query := "UPDATE todos SET title = ?, description = ?, completed = ? WHERE id = ?"
	if _, err := r.DB.Exec(query, todo.Title, todo.Description, todo.Completed, todo.ID); err != nil {
		return custom_error.NewInternalServerError(err)
	}
	return nil
}

func (r *todoRepository) Delete(id string) *custom_error.DomainError {
	query := "DELETE FROM todos WHERE id = ?"
	if _, err := r.DB.Exec(query, id); err != nil {
		return custom_error.NewInternalServerError(err)
	}
	return nil
}
