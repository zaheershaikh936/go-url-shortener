package shortener

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/schema"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/shortener/utils/helper"
	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/shortener/utils/validation"
)

func Create_url_shortener(ctx *fiber.Ctx, url_dto *validation.Create_short_url) error {
	base_url := os.Getenv("BASE_URL")
	short_url := helper.Create_short_url(15)
	expired_date := helper.Get_expire_date(60)
	body := schema.Url{
		Url: url_dto.Url,
		ShortUrl: base_url + short_url,
		ShortId: short_url,
		ExpiresAt: expired_date,
	}
	insertedData, err := Insert_short_url(&body); if err != nil { return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"data": insertedData})
}

func Get_url(ctx *fiber.Ctx, url string) error {
	id := helper.Get_url_id(url)
	urlData, err := Get_by_short_id(id); if err != nil { return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"data": urlData})
}
