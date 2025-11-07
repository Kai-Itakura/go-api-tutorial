package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/handler/interfaces"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/use_case"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/use_case/dto"
)

type todoHandler struct {
	createTodoUseCase  *use_case.CreateTodoUseCase
	getTodoUseCase     *use_case.GetTodoUseCase
	getAllTodosUseCase *use_case.GetAllTodosUseCase
	UpdateTodoUseCase  *use_case.UpdateTodoUseCase
	DeleteTodoUseCase  *use_case.DeleteTodoUseCase
}

func NewTodoHandler(createTodoUseCase *use_case.CreateTodoUseCase, getTodoUseCase *use_case.GetTodoUseCase, getAllTodosUseCase *use_case.GetAllTodosUseCase, updateTodoUseCase *use_case.UpdateTodoUseCase, deleteTodoUseCase *use_case.DeleteTodoUseCase) *todoHandler {
	return &todoHandler{createTodoUseCase, getTodoUseCase, getAllTodosUseCase, updateTodoUseCase, deleteTodoUseCase}
}

func (t *todoHandler) SetupRoutes(app *fiber.App) {
	todoGroup := app.Group("/todos")

	todoGroup.Post("/", t.createTodo)
	todoGroup.Get("/", t.getAllTodos)
	todoGroup.Get("/:id", t.getTodo)
	todoGroup.Patch("/:id", t.updateTodo)
	todoGroup.Delete("/:id", t.deleteTodo)
}

func (t *todoHandler) createTodo(c *fiber.Ctx) error {
	input := &dto.CreateTodoDto{}

	err := c.BodyParser(input)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	customErr := t.createTodoUseCase.Exec(input)
	if customErr != nil {
		return c.Status(customErr.Status).JSON(fiber.Map{
			"error": customErr.Message,
		})
	}

	return c.SendStatus(fiber.StatusCreated)
}

func (t *todoHandler) getTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	todo, err := t.getTodoUseCase.Exec(id)
	if err != nil {
		return c.Status(err.Status).JSON(fiber.Map{
			"message": err.Message,
		})
	}
	result := interfaces.ToResponse(todo.ID, todo.Title, todo.Description, todo.Completed, todo.CreatedAt, todo.UpdatedAt)
	return c.Status(fiber.StatusOK).JSON(result)
}

func (t *todoHandler) getAllTodos(c *fiber.Ctx) error {
	todos, err := t.getAllTodosUseCase.Exec()
	if err != nil {
		return c.Status(err.Status).JSON(fiber.Map{
			"massage": err.Message,
		})
	}

	var result []*interfaces.GetTodoResponse
	for _, todo := range todos {
		dto := interfaces.ToResponse(todo.ID, todo.Title, todo.Description, todo.Completed, todo.CreatedAt, todo.UpdatedAt)
		result = append(result, dto)
	}
	return c.Status(fiber.StatusOK).JSON(result)
}

func (t *todoHandler) updateTodo(c *fiber.Ctx) error {
	dto := &dto.UpdateTodoDto{}
	id := c.Params("id")
	if err := c.BodyParser(dto); err != nil {
		return c.Status(fiber.ErrBadRequest.Code).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	err := t.UpdateTodoUseCase.Exec(id, dto)
	if err != nil {
		return c.Status(err.Status).JSON(fiber.Map{
			"message": err.Message,
		})
	}
	return c.SendStatus(fiber.StatusOK)
}

func (t *todoHandler) deleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	err := t.DeleteTodoUseCase.Exec(id)
	if err != nil {
		return c.Status(err.Status).JSON(fiber.Map{
			"message": err.Message,
		})
	}
	return c.SendStatus(fiber.StatusOK)
}
