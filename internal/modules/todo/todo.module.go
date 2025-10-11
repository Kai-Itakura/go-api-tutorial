package todo

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kai-itakura/go-react-tutorial/internal/database"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/handler"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/repository"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/use_case"
)

func Module(app *fiber.App, db *database.MySqlDB) {
	todoRepository := repository.NewTodoRepository(db)
	createTodoUseCase := use_case.NewCreateTodoUseCase(todoRepository)
	getAllTodosUseCase := use_case.NewGetAllTodosUseCase(todoRepository)
	deleteTodoUseCase := use_case.NewDeleteTodoUseCase(todoRepository)
	todoHandler := handler.NewTodoHandler(createTodoUseCase, getAllTodosUseCase, deleteTodoUseCase)
	todoHandler.SetupRoutes(app)
}
