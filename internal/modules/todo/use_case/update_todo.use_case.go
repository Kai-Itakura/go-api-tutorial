package use_case

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/use_case/dto"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type UpdateTodoUseCase struct {
	repository domain.TodoRepository
}

func NewUpdateTodoUseCase(repository domain.TodoRepository) *UpdateTodoUseCase {
	return &UpdateTodoUseCase{repository}
}

func (uu *UpdateTodoUseCase) Exec(id string, dto *dto.UpdateTodoDto) *custom_error.DomainError {
	todo, err := uu.repository.Get(id)
	if err != nil {
		return err
	}

	todo.Update(dto.Title, dto.Description, dto.Completed)
	return uu.repository.Update(todo)
}
