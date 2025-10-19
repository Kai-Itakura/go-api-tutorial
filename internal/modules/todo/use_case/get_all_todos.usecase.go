package use_case

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type GetAllTodosUseCase struct {
	repository domain.TodoRepository
}

func NewGetAllTodosUseCase(repository domain.TodoRepository) *GetAllTodosUseCase {
	return &GetAllTodosUseCase{repository}
}

func (u *GetAllTodosUseCase) Exec() ([]*domain.Todo, *custom_error.DomainError) {
	return u.repository.GetAll()
}
