package route

import (
	"pertemuan4/app/model"
	"pertemuan4/app/repository"
	"pertemuan4/app/service"
	"pertemuan4/database"
	"strconv"
	// "time"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App) {
	api := app.Group("/api")

	// ================= Alumni Routes =================
	alumniRepo := repository.NewAlumniRepository(database.DB)
	alumniService := service.NewAlumniService(alumniRepo)
	alumni := api.Group("/alumni")

	alumni.Get("/", func(c *fiber.Ctx) error {
		data, err := alumniService.GetAll()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(data)
	})

	alumni.Get("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		data, err := alumniService.GetByID(id)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "alumni not found"})
		}
		return c.JSON(data)
	})

	alumni.Post("/", func(c *fiber.Ctx) error {
		var req model.CreateAlumniRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		id, err := alumniService.Create(req)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(fiber.Map{"message": "alumni created", "id": id})
	})

	alumni.Put("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		var req model.UpdateAlumniRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		// service akan atur UpdatedAt
		if err := alumniService.Update(id, req); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "alumni updated"})
	})

	alumni.Delete("/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "invalid ID"})
		}
		if err := alumniService.Delete(id); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "alumni deleted"})
	})

	// ================= Pekerjaan Routes =================
	pekerjaanRepo := repository.NewPekerjaanRepository(database.DB)
	pekerjaanService := service.NewPekerjaanService(pekerjaanRepo)
	pekerjaan := api.Group("/pekerjaan")

	pekerjaan.Get("/", func(c *fiber.Ctx) error {
		data, err := pekerjaanService.GetAll()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(data)
	})

	pekerjaan.Get("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		data, err := pekerjaanService.GetByID(id)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "pekerjaan not found"})
		}
		return c.JSON(data)
	})

	pekerjaan.Post("/", func(c *fiber.Ctx) error {
		var req model.CreatePekerjaanRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		id, err := pekerjaanService.Create(req)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(fiber.Map{"message": "pekerjaan created", "id": id})
	})

	pekerjaan.Put("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		var req model.UpdatePekerjaanRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		if err := pekerjaanService.Update(id, req); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "pekerjaan updated"})
	})

	pekerjaan.Delete("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		// Provide a second argument as required by the Delete method, e.g., an empty string or user/context
		if err := pekerjaanService.Delete(id); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "pekerjaan deleted"})
	})

	// ================= Perusahaan Routes =================
	perusahaanRepo := repository.NewPerusahaanRepository(database.DB)
	perusahaanService := service.NewPerusahaanService(perusahaanRepo)
	perusahaan := api.Group("/perusahaan")

	perusahaan.Get("/", func(c *fiber.Ctx) error {
		data, err := perusahaanService.GetAll()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(data)
	})

	perusahaan.Get("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		data, err := perusahaanService.GetByID(id)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "perusahaan not found"})
		}
		return c.JSON(data)
	})

	// ✅ Create perusahaan
	perusahaan.Post("/", func(c *fiber.Ctx) error {
		var req model.CreatePerusahaanRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		id, err := perusahaanService.Create(req)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(fiber.Map{"message": "perusahaan created", "id": id})
	})

	// ✅ Update perusahaan
	perusahaan.Put("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		var req model.UpdatePerusahaanRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		if err := perusahaanService.Update(id, req); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "perusahaan updated"})
	})

	// ✅ Delete perusahaan
	perusahaan.Delete("/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))
		if err := perusahaanService.Delete(id); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "perusahaan deleted"})
	})

}

// GET all alumni → GET http://localhost:3000/api/alumni

// Create alumni → POST http://localhost:3000/api/alumni (pakai JSON body)

// Update alumni → PUT http://localhost:3000/api/alumni/1

// Delete alumni → DELETE http://localhost:3000/api/alumni/1

// Sama juga untuk pekerjaan: /api/pekerjaan
