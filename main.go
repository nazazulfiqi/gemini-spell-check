package main

import (
	"log"
	"os"

	"gemini-spell-checker/ai"
	"gemini-spell-checker/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()

	ai.InitGemini()

	app := fiber.New()

	app.Post("/spell-check", handler.SpellCheck)

	log.Println("Server running on port", os.Getenv("PORT"))

	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}
