package shortener

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/shortener/utils/validation"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/pkg/utils"
)

func Create(ctx *fiber.Ctx) error{
	url_dto := new(validation.Create_short_url)
	if err := utils.CommonValidation(ctx, url_dto); err != nil { 
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{ "error": err.Error() })
	}
	if !strings.HasPrefix(url_dto.Url, "http://") && !strings.HasPrefix(url_dto.Url, "https://") {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{ "error": "Invalid URL format" })
	}
	return Create_url_shortener(ctx, url_dto)
}

func Get_url_by_id(ctx *fiber.Ctx) error {
	get_url_dto := new(validation.Get_short_url)
	if err := utils.CommonValidation(ctx, get_url_dto); err != nil { 
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{ "error": err.Error() })
	}
	return Get_url(ctx, get_url_dto.Url)
}