package use_case

import "github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"

type GetAllTodosUseCase struct {
	repository domain.TodoRepository
}

func NewGetAllTodosUseCase(repository domain.TodoRepository) *GetAllTodosUseCase {
	return &GetAllTodosUseCase{repository}
}

func (u *GetAllTodosUseCase) Exec() ([]*domain.Todo, error) {
	return u.repository.GetAll()
}
