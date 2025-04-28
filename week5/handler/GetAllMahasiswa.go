package handler

import (
	"github.com/gofiber/fiber/v2"
	"inibackend/repository"
)

func GetAllMahasiswa(c *fiber.Ctx) error {
	data, err := repository.GetAllMahasiswa(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Database error",
			"message": "Failed to retrieve data from database",
			"status":  fiber.StatusInternalServerError,
		})
	}

	if len(data) == 0 {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "No data available",
			"data":    data,
			"status":  fiber.StatusOK,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Data retrieved successfully",
		"data":    data,
		"status":  fiber.StatusOK,
	})
}
