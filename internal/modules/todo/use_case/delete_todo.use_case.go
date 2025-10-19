package use_case

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type DeleteTodoUseCase struct {
	repository domain.TodoRepository
}

func NewDeleteTodoUseCase(db domain.TodoRepository) *DeleteTodoUseCase {
	return &DeleteTodoUseCase{db}
}

func (u *DeleteTodoUseCase) Exec(id string) *custom_error.DomainError {
	return u.repository.Delete(id)
}
