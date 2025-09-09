package repository

import (
	"database/sql"
	"fmt"
	"pertemuan4/app/model"
)

type PekerjaanRepository struct {
	DB *sql.DB
}

func NewPekerjaanRepository(db *sql.DB) *PekerjaanRepository {
	return &PekerjaanRepository{DB: db}
}

func (r *PekerjaanRepository) GetAll() ([]model.PekerjaanResponse, error) {
	rows, err := r.DB.Query(`
		SELECT p.id, a.nim, pr.nama_perusahaan, p.status_pekerjaan, p.created_at, p.updated_at
		FROM pekerjaan_alumni p
		JOIN alumni a ON a.nim = p.nim
		JOIN perusahaan pr ON pr.id = p.perusahaan_id
		ORDER BY p.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.PekerjaanResponse
	for rows.Next() {
		var pekerjaan model.PekerjaanResponse
		if err := rows.Scan(
			&pekerjaan.ID,
			&pekerjaan.NIM,
			&pekerjaan.NamaPerusahaan,
			&pekerjaan.StatusPekerjaan,
			&pekerjaan.CreatedAt,
			&pekerjaan.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, pekerjaan)
	}
	return list, nil
}

func (r *PekerjaanRepository) GetByID(id int) (*model.PekerjaanResponse, error) {
	row := r.DB.QueryRow(`
		SELECT p.id, a.nim, pr.nama_perusahaan, p.status_pekerjaan, p.created_at, p.updated_at
		FROM pekerjaan_alumni p
		JOIN alumni a ON a.nim = p.nim
		JOIN perusahaan pr ON pr.id = p.perusahaan_id
		WHERE p.id = $1
	`, id)

	var pekerjaan model.PekerjaanResponse
	err := row.Scan(
		&pekerjaan.ID,
		&pekerjaan.NIM,
		&pekerjaan.NamaPerusahaan,
		&pekerjaan.StatusPekerjaan,
		&pekerjaan.CreatedAt,
		&pekerjaan.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &pekerjaan, nil
}

func (r *PekerjaanRepository) Create(req model.CreatePekerjaanRequest) (int, error) {
	var perusahaanID int

	// Cari ID perusahaan dari nama
	err := r.DB.QueryRow(
		"SELECT id FROM perusahaan WHERE nama_perusahaan=$1",
		req.NamaPerusahaan,
	).Scan(&perusahaanID)
	if err != nil {
		return 0, fmt.Errorf("perusahaan not found: %v", err)
	}

	var id int
	err = r.DB.QueryRow(`
		INSERT INTO pekerjaan_alumni (nim, perusahaan_id, status_pekerjaan, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id
	`, req.NIM, perusahaanID, req.StatusPekerjaan).Scan(&id)

	return id, err
}

func (r *PekerjaanRepository) Update(id int, req model.UpdatePekerjaanRequest) error {
	var perusahaanID int
	err := r.DB.QueryRow("SELECT id FROM perusahaan WHERE nama_perusahaan=$1", req.NamaPerusahaan).Scan(&perusahaanID)
	if err != nil {
		return fmt.Errorf("perusahaan not found: %v", err)
	}

	_, err = r.DB.Exec(`
		UPDATE pekerjaan_alumni
		SET nim=$1, perusahaan_id=$2, status_pekerjaan=$3, updated_at=NOW()
		WHERE id=$4
	`, req.NIM, perusahaanID, req.StatusPekerjaan, id)
	return err
}

func (r *PekerjaanRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM pekerjaan_alumni WHERE id=$1", id)
	return err
}

