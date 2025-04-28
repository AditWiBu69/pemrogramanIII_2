package handler

import (
	"github.com/gofiber/fiber/v2"
	"inibackend/repository"
	"strconv"
)

func GetMahasiswaByNPM(c *fiber.Ctx) error {
	npmStr := c.Params("npm")
	npm, err := strconv.Atoi(npmStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid NPM format",
			"message": "NPM must be a valid number",
			"status":  fiber.StatusBadRequest,
		})
	}

	mhs, err := repository.GetMahasiswaByNPM(c.Context(), npm)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Not found",
			"message": err.Error(),
			"status":  fiber.StatusNotFound,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Mahasiswa data found",
		"data":    mhs,
		"status":  fiber.StatusOK,
	})
}
