package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/use_case"
)

type todoInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type todoHandler struct {
	createTodoUseCase  *use_case.CreateTodoUseCase
	getAllTodosUseCase *use_case.GetAllTodosUseCase
}

func NewTodoHandler(createTodoUseCase *use_case.CreateTodoUseCase, getAllTodosUseCase *use_case.GetAllTodosUseCase) *todoHandler {
	return &todoHandler{createTodoUseCase, getAllTodosUseCase}
}

func (t *todoHandler) SetupRoutes(app *fiber.App) {
	todoGroup := app.Group("/todos")

	todoGroup.Post("/", t.createTodo)
	todoGroup.Get("/", t.getAllTodos)
}

func (t *todoHandler) createTodo(c *fiber.Ctx) error {
	input := &todoInput{}

	err := c.BodyParser(input)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	customErr := t.createTodoUseCase.Exec(input.Title, input.Description)
	if customErr != nil {
		return c.Status(customErr.Status).JSON(fiber.Map{
			"error": customErr.Message,
		})
	}

	return c.SendStatus(201)
}

func (t *todoHandler) getAllTodos(c *fiber.Ctx) error {
	todos, err := t.getAllTodosUseCase.Exec()
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(todos)
}
