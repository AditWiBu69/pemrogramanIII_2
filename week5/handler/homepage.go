package handler

import "github.com/gofiber/fiber/v2"

func Homepage(c *fiber.Ctx) error { // Changed to uppercase for exported function
	return c.JSON(fiber.Map{
		"message": "Welcome to the API",
		"status":  fiber.StatusOK,
	})
}
