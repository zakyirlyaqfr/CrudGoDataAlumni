package model

import "time"

type Perusahaan struct {
	ID        int       `json:"id"`
	Nama      string    `json:"nama_perusahaan"`
	AlumniNIM []string  `json:"alumni_nim"` // semua NIM yang kerja di sini
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreatePerusahaanRequest struct {
	Nama string `json:"nama" validate:"required"`
}

type UpdatePerusahaanRequest struct {
	Nama string `json:"nama" validate:"required"`
}
