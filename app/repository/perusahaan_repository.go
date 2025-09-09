package repository

import (
	"database/sql"
	"pertemuan4/app/model"
	"strings"
)

type PerusahaanRepository struct {
	DB *sql.DB
}

func NewPerusahaanRepository(db *sql.DB) *PerusahaanRepository {
	return &PerusahaanRepository{DB: db}
}

func (r *PerusahaanRepository) GetAll() ([]model.Perusahaan, error) {
	rows, err := r.DB.Query(`
		SELECT p.id, p.nama_perusahaan, 
		       COALESCE(string_agg(pa.nim, ','), '') AS alumni_nim,
		       p.created_at, p.updated_at
		FROM perusahaan p
		LEFT JOIN pekerjaan_alumni pa 
		       ON p.id = pa.perusahaan_id 
		       AND pa.status_pekerjaan = 'bekerja'   -- ✅ hanya ambil yg masih bekerja
		GROUP BY p.id, p.nama_perusahaan, p.created_at, p.updated_at
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perusahaan []model.Perusahaan
	for rows.Next() {
		var p model.Perusahaan
		var alumniStr string
		if err := rows.Scan(&p.ID, &p.Nama, &alumniStr, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if alumniStr != "" {
			p.AlumniNIM = strings.Split(alumniStr, ",")
		} else {
			p.AlumniNIM = []string{}
		}
		perusahaan = append(perusahaan, p)
	}
	return perusahaan, nil
}

func (r *PerusahaanRepository) GetByID(id int) (*model.Perusahaan, error) {
	var p model.Perusahaan
	var alumniStr string
	err := r.DB.QueryRow(`
		SELECT p.id, p.nama_perusahaan,
		       COALESCE(string_agg(pa.nim, ','), '') AS alumni_nim,
		       p.created_at, p.updated_at
		FROM perusahaan p
		LEFT JOIN pekerjaan_alumni pa 
		       ON p.id = pa.perusahaan_id 
		       AND pa.status_pekerjaan = 'bekerja'   -- ✅ filter yang masih aktif
		WHERE p.id = $1
		GROUP BY p.id, p.nama_perusahaan, p.created_at, p.updated_at
	`, id).Scan(&p.ID, &p.Nama, &alumniStr, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, err
	}

	if alumniStr != "" {
		p.AlumniNIM = strings.Split(alumniStr, ",")
	} else {
		p.AlumniNIM = []string{}
	}

	return &p, nil
}

func (r *PerusahaanRepository) Create(req model.CreatePerusahaanRequest) (int, error) {
	var id int
	err := r.DB.QueryRow(`
		INSERT INTO perusahaan (nama_perusahaan, created_at, updated_at)
		VALUES ($1, NOW(), NOW())
		RETURNING id`,
		req.Nama).Scan(&id)
	return id, err
}

func (r *PerusahaanRepository) Update(id int, req model.UpdatePerusahaanRequest) error {
	_, err := r.DB.Exec(`
		UPDATE perusahaan
		SET nama_perusahaan=$1, updated_at=NOW()
		WHERE id=$2`,
		req.Nama, id)
	return err
}

func (r *PerusahaanRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM perusahaan WHERE id=$1", id)
	return err
}
