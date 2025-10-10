package usecase

import (
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/domain"
	custom_error "github.com/kai-itakura/go-react-tutorial/internal/shared/error"
)

type CreateTodoUsecase struct {
	todoRepository domain.TodoRepository
}

func NewCreateTodoUsecase(todoRepository domain.TodoRepository) *CreateTodoUsecase {
	return &CreateTodoUsecase{todoRepository}
}

func (u *CreateTodoUsecase) Exec(title, description string) *custom_error.DomainError {
	todo, err := domain.NewTodo(title, description)
	if err != nil {
		return custom_error.NewBadRequestError(err)
	}

	err = u.todoRepository.Create(todo)
	if err != nil {
		return custom_error.NewInternalServerError(err)
	}

	return nil
}
