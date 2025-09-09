package database

import (
	"database/sql"
	"log"
	"pertemuan4/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	var err error

	// Ambil DSN langsung dari .env
	dsn := config.GetEnv("DB_DSN", "")
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Gagal koneksi DB:", err)
	}
	if err = DB.Ping(); err != nil {
		log.Fatal("DB tidak bisa di-ping:", err)
	}
	log.Println("✅ Database connected")
}
