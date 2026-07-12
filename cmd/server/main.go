package main

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/rs/zerolog/log"

	"url-shortener/internal/config"
	"url-shortener/internal/database"
	"url-shortener/internal/handler"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"
)

func main() {
	cfg := config.LoadConfig() // choose environment dynamically

	// Run DB migrations first
	database.RunMigrations("db/migrations", cfg.DatabaseUrl)

	// Initialize DB pool
	databaseConnection, err := database.NewDb(cfg.DatabaseUrl)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// Set up repository, service, handlers
	repo := repository.NewURLRepository(databaseConnection)
	service := service.NewURLService(repo)
	handler := handler.NewURLHandler(service)

	// Start Fiber app
	app := fiber.New()
	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	app.Post("/shorten", handler.Create)
	app.Get("/:code", handler.Resolve)

	log.Info().Msg("Starting server on :" + cfg.Port)
	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}
