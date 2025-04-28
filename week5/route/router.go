package route

import (
	"github.com/gofiber/fiber/v2"
	"inibackend/handler" // Make sure to import the handler package
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// Define the API routes and associate them with the handler functions
	api.Get("/", handler.Homepage)
	api.Get("/mahasiswa", handler.GetAllMahasiswa)
	api.Get("/mahasiswa/:npm", handler.GetMahasiswaByNPM)
	api.Post("/mahasiswa", handler.InsertMahasiswa)
	api.Put("/mahasiswa/:npm", handler.UpdateMahasiswa)
	api.Delete("/mahasiswa/:npm", handler.DeleteMahasiswa)
}
