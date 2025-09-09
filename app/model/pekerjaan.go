package model

import "time"

type Pekerjaan struct {
	ID              int       `json:"id"`
	NIM             string    `json:"nim"`
	NamaPerusahaan  string    `json:"nama_perusahaan"`
	StatusPekerjaan string    `json:"status_pekerjaan"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreatePekerjaanRequest struct {
	NIM             string `json:"nim" validate:"required"`
	NamaPerusahaan  string `json:"nama_perusahaan" validate:"required"`
	StatusPekerjaan string `json:"status_pekerjaan" validate:"required,oneof=bekerja"`
}

type PekerjaanResponse struct {
	ID              int       `json:"id"`
	NIM             string    `json:"nim"`
	NamaPerusahaan  string    `json:"nama_perusahaan"`
	StatusPekerjaan string    `json:"status_pekerjaan"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpdatePekerjaanRequest struct {
	NIM            string `json:"nim" validate:"required"`
	NamaPerusahaan string `json:"nama_perusahaan" validate:"required"`
	StatusPekerjaan string `json:"status_pekerjaan" validate:"required,oneof=bekerja resigned"`
}