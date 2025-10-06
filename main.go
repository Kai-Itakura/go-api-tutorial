package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/kai-itakura/go-react-tutorial/handlers/todo"
)

func main() {
	app := fiber.New()

	// 環境変数
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error loading .env file")
	}

	PORT := os.Getenv("PORT")

	// Todoルーターをセットアップ
	todo.SetupRoutes(app)

	log.Fatal(app.Listen(":" + PORT))
}
