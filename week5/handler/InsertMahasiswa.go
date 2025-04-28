package handler

import (
	"github.com/gofiber/fiber/v2"
	"inibackend/model"
	"inibackend/repository"
)

func InsertMahasiswa(c *fiber.Ctx) error {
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

	insertedID, err := repository.InsertMahasiswa(c.Context(), mhs)
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error":   "Insert failed",
			"message": err.Error(),
			"status":  fiber.StatusConflict,
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Mahasiswa created successfully",
		"id":      insertedID,
		"status":  fiber.StatusCreated,
	})
}
