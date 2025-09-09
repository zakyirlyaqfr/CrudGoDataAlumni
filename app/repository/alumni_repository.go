package repository

import (
	"database/sql"
	"pertemuan4/app/model"
)

type AlumniRepository struct {
	DB *sql.DB
}

func NewAlumniRepository(db *sql.DB) *AlumniRepository {
	return &AlumniRepository{DB: db}
}

func (r *AlumniRepository) GetAll() ([]model.Alumni, error) {
	rows, err := r.DB.Query(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, 
		       status_pekerjaan, created_at, updated_at
		FROM alumni
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alumnis []model.Alumni
	for rows.Next() {
		var a model.Alumni
		if err := rows.Scan(
			&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus,
			&a.Email, &a.NoTelepon, &a.Alamat, &a.StatusPekerjaan, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		alumnis = append(alumnis, a)
	}
	return alumnis, nil
}

func (r *AlumniRepository) GetByID(id int) (*model.Alumni, error) {
	var a model.Alumni
	err := r.DB.QueryRow(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, 
		       status_pekerjaan, created_at, updated_at
		FROM alumni
		WHERE id=$1
	`, id).Scan(
		&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus,
		&a.Email, &a.NoTelepon, &a.Alamat, &a.StatusPekerjaan, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AlumniRepository) Create(a *model.Alumni) (int, error) {
	var id int
	err := r.DB.QueryRow(
		"INSERT INTO alumni (nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id",
		a.NIM, a.Nama, a.Jurusan, a.Angkatan, a.TahunLulus, a.Email, a.NoTelepon, a.Alamat, a.CreatedAt, a.UpdatedAt,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *AlumniRepository) Update(a *model.Alumni) error {
    _, err := r.DB.Exec(`
        UPDATE alumni 
        SET nama=$1, jurusan=$2, angkatan=$3, tahun_lulus=$4, 
            email=$5, no_telepon=$6, alamat=$7, updated_at=$8
        WHERE id=$9`,
        a.Nama, a.Jurusan, a.Angkatan, a.TahunLulus,
        a.Email, a.NoTelepon, a.Alamat, a.UpdatedAt, a.ID,
    )
    return err
}


func (r *AlumniRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM alumni WHERE id = $1", id)
	return err
}
