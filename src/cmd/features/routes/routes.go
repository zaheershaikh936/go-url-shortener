package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/shortener"
)

func Routes(routes fiber.Router) {
	router := routes.Group("/v1")
	shortener.ShortenerRoute(router)
}