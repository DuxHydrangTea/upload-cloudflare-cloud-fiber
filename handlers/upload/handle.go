package upload

import (
	"fmt"
	"time"
	"upload-aws/configs/r2"

	"github.com/gofiber/fiber/v2"
)

func UploadFile(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{
		"title": "Render to html",
	})
}

func HandleUploadFile(c *fiber.Ctx) error {

	file, err := c.FormFile("file")

	if err != nil {
		return c.SendString("no file")
	}

	f, err := file.Open()

	if err != nil {
		return c.SendString("can not open file")
	}

	defer f.Close()

	newName := fmt.Sprintf("uploads/%d_%s", time.Now().Unix(), file.Filename)

	if err = r2.UploadFile(f, newName); err != nil {
		return c.SendString("upload failed")
	}

	url := fmt.Sprintf("%s/%s", r2.R2.PublicURL, newName)

	return c.JSON(fiber.Map{
		"r2":  "Upload success",
		"url": url,
	})
}

func GeneratePresignUrl(c *fiber.Ctx) error {
	fileName := c.Params("fileKey")

	if fileName == "" {
		return c.SendStatus(400)
	}

	res := r2.GeneratePresignUrl(fileName)

	return c.JSON(res)
}
