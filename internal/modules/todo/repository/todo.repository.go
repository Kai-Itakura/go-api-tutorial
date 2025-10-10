package repository

import (
	"github.com/kai-itakura/go-react-tutorial/internal/database"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
)

type mySqlTodoRepository struct {
	*database.MySqlDB
}

func NewTodoRepository(db *database.MySqlDB) domain.TodoRepository {
	return &mySqlTodoRepository{db}
}

func (r *mySqlTodoRepository) Create(todo *domain.Todo) error {
	query := `INSERT INTO todos (title, description) VALUES (?, ?)`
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
