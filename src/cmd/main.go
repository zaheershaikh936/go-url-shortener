package main

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/bootstrap"
)

func main() {
	app := fiber.New(fiber.Config{
		AppName: "URL Shortener",
		ServerHeader: "URL Shortener",
	})
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("URL Shortener api is working....!!");
	})
	bootstrap.Bootstrap(app)
	port := os.Getenv("PORT")
	app.Listen(port)
}