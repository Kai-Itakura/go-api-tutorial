package use_case

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/use_case/dto"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type CreateTodoUseCase struct {
	todoRepository domain.TodoRepository
}

func NewCreateTodoUseCase(todoRepository domain.TodoRepository) *CreateTodoUseCase {
	return &CreateTodoUseCase{todoRepository}
}

func (u *CreateTodoUseCase) Exec(input *dto.CreateTodoDto) *custom_error.DomainError {
	todo, err := domain.NewTodo(input.Title, input.Description)
	if err != nil {
		return custom_error.NewBadRequestError(err)
	}

	return u.todoRepository.Create(todo)
}
