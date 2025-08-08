package main

import (
	"fmt"
	"inibackend/config"
	"inibackend/router"
	"log"
	"os"
	"strings"

	"github.com/gofiber/swagger" // swagger middleware
	_ "inibackend/docs"          // hasil swag init

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func init() {
	// Load file .env
	if err := godotenv.Load(); err != nil {
		fmt.Println("Gagal memuat file .env")
	}
}

// @title TES SWAGGER PEMROGRAMAN III
// @version 1.0
// @description Dokumentasi API menggunakan Fiber + Swagger
// @contact.name API Support
// @contact.url https://github.com/indrariksa
// @contact.email indra@ulbi.ac.id
// @host localhost:8088
// @BasePath /api
// @schemes http
func main() {
	app := fiber.New()

	// Logging
	app.Use(logger.New())

	// CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Join(config.GetAllowedOrigins(), ","),
		AllowCredentials: true,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
	}))

	// Router utama
	router.SetupRoutes(app)

	// Swagger docs route (sebelum handler 404)
	app.Get("/docs/*", swagger.HandlerDefault)

	// Handler 404
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Endpoint not found",
		})
	})

	// Baca port dari .env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8088"
	}

	log.Printf("Server is running at http://localhost:%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
