package shortener

import (
	"github.com/gofiber/fiber/v2"
)

func ShortenerRoute(routes fiber.Router){
	router := routes.Group("/shortener")
	router.Post("/", Create)
	router.Post("/get", Get_url_by_id)
}