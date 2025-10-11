package use_case

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
)

type DeleteTodoUseCase struct {
	repository domain.TodoRepository
}

func NewDeleteTodoUseCase(db domain.TodoRepository) *DeleteTodoUseCase {
	return &DeleteTodoUseCase{db}
}

func (u *DeleteTodoUseCase) Exec(id string) error {
	return u.repository.Delete(id)
}
