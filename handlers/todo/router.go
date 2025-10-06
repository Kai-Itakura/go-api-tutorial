package todo

import (
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Todo struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Completed bool   `json:"completed"`
}

var todos []*Todo

func SetupRoutes(app *fiber.App) {
	todoGroup := app.Group("/todos")

	todoGroup.Get("/", getAllTodos)
	todoGroup.Post("/", createTodo)
	todoGroup.Patch("/:id", updateTodo)
	todoGroup.Delete("/:id", deleteTodo)
}

func getAllTodos(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(todos)
}

func createTodo(c *fiber.Ctx) error {
	todo := &Todo{}

	if err := c.BodyParser(todo); err != nil {
		return err
	}

	if todo.Title == "" {
		return c.Status(fiber.ErrBadRequest.Code).JSON("error: Title is required!")
	}

	if todo.Body == "" {
		return c.Status(fiber.ErrBadRequest.Code).JSON("error: Body is required!")
	}

	todo.Id = len(todos) + 1
	todos = append(todos, todo)

	return c.Status(fiber.StatusCreated).JSON(todo)
}

func updateTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	for _, todo := range todos {
		if strconv.Itoa(todo.Id) == id {
			todo.Completed = true
			return c.Status(fiber.StatusOK).JSON(todo)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error": fmt.Sprintf(`id "%s" is not found`, id),
	})
}

func deleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	for i := range todos {
		if strconv.Itoa(todos[i].Id) == id {
			todos = append(todos[:i], todos[i+1:]...)
			return c.Status(fiber.StatusOK).JSON(fiber.Map{
				"success": true,
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error": fmt.Sprintf(`id "%s" is not found`, id),
	})
}
