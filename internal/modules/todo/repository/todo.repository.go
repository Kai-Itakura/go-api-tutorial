package repository

import (
	"github.com/kai-itakura/go-react-tutorial/internal/database"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
)

type todoRepository struct {
	*database.MySqlDB
}

func NewTodoRepository(db *database.MySqlDB) domain.TodoRepository {
	return &todoRepository{db}
}

func (r *todoRepository) Create(todo *domain.Todo) error {
	query := "INSERT INTO todos (title, description) VALUES (?, ?)"
	result, err := r.DB.Exec(query, todo.Title, todo.Description)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	todo.ID = int(id)
	return nil
}

func (r *todoRepository) GetAll() ([]*domain.Todo, error) {
	query := "SELECT * from todos"
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}

	var todos []*domain.Todo
	for rows.Next() {
		todo := &domain.Todo{}
		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, nil
}

func (r *todoRepository) Delete(id string) error {
	query := "DELETE FROM todos WHERE id = ?"
	if _, err := r.DB.Exec(query, id); err != nil {
		return err
	}
	return nil
}
