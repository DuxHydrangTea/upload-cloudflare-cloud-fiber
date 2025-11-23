package routes

import (
	"upload-aws/handlers/upload"

	"github.com/gofiber/fiber/v2"
)

func InitRoutes(app *fiber.App) {
	app.Get("/", upload.UploadFile)
	app.Post("/", upload.HandleUploadFile)
	app.Get("/generate-presign-url/:fileKey", upload.GeneratePresignUrl)
}
