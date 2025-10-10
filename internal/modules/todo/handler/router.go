package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo/usecase"
)

type todoInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type todoHandler struct {
	createTodoUsecase *usecase.CreateTodoUsecase
}

func NewTodoHandler(createTodoUsecase *usecase.CreateTodoUsecase) *todoHandler {
	return &todoHandler{createTodoUsecase}
}

func (t *todoHandler) SetupRoutes(app *fiber.App) {
	todoGroup := app.Group("/todos")

	todoGroup.Post("/", t.createTodo)
}

func (t *todoHandler) createTodo(c *fiber.Ctx) error {
	input := &todoInput{}

	err := c.BodyParser(input)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	customErr := t.createTodoUsecase.Exec(input.Title, input.Description)
	if customErr != nil {
		return c.Status(customErr.Status).JSON(fiber.Map{
			"error": customErr.Message,
		})
	}

	return c.SendStatus(201)
}
