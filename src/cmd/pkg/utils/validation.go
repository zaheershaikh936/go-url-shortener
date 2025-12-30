package utils

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func CommonValidation(ctx *fiber.Ctx, body interface{}) error {
	if err := BodyValidation(ctx, body); err != nil { return err }
	if err := Validate(body); err != nil { return err }
	return nil
}

func BodyValidation(ctx *fiber.Ctx, body interface{}) error { 
	return ctx.BodyParser(body)
}

func Validate(schema interface{}) error{
	var validate = validator.New()
	if err := validate.Struct(schema); err != nil { return err }
	return nil
}