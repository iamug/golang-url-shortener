package handler

import (
	"context"
	"url-shortener/internal/service"
	"url-shortener/internal/validation"

	"github.com/gofiber/fiber/v2"
)

type URLHandler struct {
	service *service.URLService
}

func NewURLHandler(service *service.URLService) *URLHandler {
	return &URLHandler{service: service}
}

func (h *URLHandler) Create(c *fiber.Ctx) error {
	type request struct {
		Url string `json:"url"`
	}

	var body request
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "Invalid request"})
	}

	if !validation.IsValidUrl(body.Url) {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "invalid URL"})
	}

	shortCode, err := h.service.Create(context.Background(), body.Url)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create short URL"})
	}

	return c.JSON(fiber.Map{"short_code": shortCode})
}

func (h *URLHandler) Resolve(c *fiber.Ctx) error {
	shortCode := c.Params("code")

	originalURL, err := h.service.Resolve(context.Background(), shortCode)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Short code not found"})
	}

	return c.Redirect(originalURL, fiber.StatusMovedPermanently)
}
