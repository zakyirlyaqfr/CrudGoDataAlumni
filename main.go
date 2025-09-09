package main

import (
	"log"

	"pertemuan4/config"
	"pertemuan4/database"
	"pertemuan4/middleware"
	"pertemuan4/route"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load env file
	config.LoadEnv()

	// Init DB
	database.ConnectDB()
	defer database.DB.Close()

	// Init Fiber
	app := fiber.New()
	app.Use(middleware.Logger())

	// Register routes (alumni & pekerjaan)
	route.RegisterRoutes(app)

	// Run pakai APP_PORT dari .env (default 3000 kalau kosong)
	port := config.GetEnv("APP_PORT", "3000")
	log.Println("🚀 Server running at http://localhost:" + port)
	log.Fatal(app.Listen(":" + port))
}
