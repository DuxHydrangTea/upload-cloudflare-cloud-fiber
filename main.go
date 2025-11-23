package main

import (
	"upload-aws/routes"

	"upload-aws/configs/r2"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

// Here, you can choose the region of your bucket
func main() {

	godotenv.Load()

	app := fiber.New(fiber.Config{
		Views: html.New("./views", ".html"),
	})

	r2.LoadR2()

	routes.InitRoutes(app)

	app.Listen(":8080")
}
