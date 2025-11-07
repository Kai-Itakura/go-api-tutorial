package use_case

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type GetTodoUseCase struct {
	repository domain.TodoRepository
}

func NewGetTodoUseCase(repository domain.TodoRepository) *GetTodoUseCase {
	return &GetTodoUseCase{repository}
}

func (gu *GetTodoUseCase) Exec(id string) (*domain.Todo, *custom_error.DomainError) {
	return gu.repository.Get(id)
}
