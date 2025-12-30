package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)
func TestHealthEndpoint(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("URL Shortener api is working....!!")})
	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req, 10)
	assert.Nil(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()
	assert.Nil(t, err)
	assert.Equal(t, "URL Shortener api is working....!!", string(body))

}