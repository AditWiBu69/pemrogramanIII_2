package handler

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"strconv"
	"week4/repository"
)

func DeleteMahasiswa(c *fiber.Ctx) error {
	npm := c.Params("npm")
	npmInt, err := strconv.Atoi(npm)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid NPM format",
			"message": "NPM must be a valid number",
			"status":  fiber.StatusBadRequest,
		})
	}

	deletedNPM, err := repository.DeleteMahasiswa(c.Context(), npmInt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Mahasiswa not found",
			"message": fmt.Sprintf("Mahasiswa with NPM %s not found", npm),
			"status":  fiber.StatusNotFound,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Mahasiswa deleted successfully",
		"npm":     deletedNPM,
		"status":  fiber.StatusOK,
	})
}
