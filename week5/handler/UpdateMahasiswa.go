package handler

import (
	"github.com/gofiber/fiber/v2"
	"inibackend/model"
	"inibackend/repository"
	"strconv"
)

func UpdateMahasiswa(c *fiber.Ctx) error {
	npm := c.Params("npm")
	npmInt, err := strconv.Atoi(npm)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid NPM format",
			"message": "NPM must be a valid number",
			"status":  fiber.StatusBadRequest,
		})
	}

	var mhs model.Mahasiswa
	if err := c.BodyParser(&mhs); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid request",
			"message": "Failed to parse request body",
			"status":  fiber.StatusBadRequest,
		})
	}

	if err := mhs.Validate(); err != nil { // Assuming you have a Validate method
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation error",
			"message": err.Error(),
			"status":  fiber.StatusBadRequest,
		})
	}

	updatedNPM, err := repository.UpdateMahasiswa(c.Context(), npmInt, mhs)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Update failed",
			"message": err.Error(),
			"status":  fiber.StatusNotFound,
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Mahasiswa updated successfully",
		"npm":     updatedNPM,
		"status":  fiber.StatusOK,
	})
}
