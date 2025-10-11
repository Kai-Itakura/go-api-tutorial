package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/kai-itakura/go-react-tutorial/internal/database"
	"github.com/kai-itakura/go-react-tutorial/internal/modules/todo"
)

func main() {
	app := fiber.New()

	// 環境変数
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error loading .env file", err)
	}

	// DB接続
	db, dbErr := database.NewConnection()
	if dbErr != nil {
		panic(dbErr)
	}
	defer db.Close()

	todo.Module(app, db)

	PORT := os.Getenv("PORT")
	log.Fatal(app.Listen(":" + PORT))
}
