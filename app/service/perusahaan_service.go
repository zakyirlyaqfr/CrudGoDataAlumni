package service

import (
	"pertemuan4/app/model"
	"pertemuan4/app/repository"
	"fmt"
)

type PerusahaanService struct {
	Repo *repository.PerusahaanRepository
}

func NewPerusahaanService(repo *repository.PerusahaanRepository) *PerusahaanService {
	return &PerusahaanService{Repo: repo}
}

func (s *PerusahaanService) GetAll() ([]model.Perusahaan, error) {
	return s.Repo.GetAll()
}

func (s *PerusahaanService) GetByID(id int) (*model.Perusahaan, error) {
	return s.Repo.GetByID(id)
}

func (s *PerusahaanService) Create(req model.CreatePerusahaanRequest) (interface{}, error) {
	if err := validate.Struct(req); err != nil {
		return map[string]string{
			"error": fmt.Sprintf("validation error: %v", err.Error()),
		}, err
	}
	id, err := s.Repo.Create(req)
	if err != nil {
		return nil, err
	}
	return id, nil
}


func (s *PerusahaanService) Update(id int, req model.UpdatePerusahaanRequest) error {
	oldData, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	if req.Nama != "" {
		oldData.Nama = req.Nama
	}

	return s.Repo.Update(id, model.UpdatePerusahaanRequest{
		Nama: oldData.Nama,
	})
}


func (s *PerusahaanService) Delete(id int) error {
	// cari semua nim yang bekerja di perusahaan ini (sebelum data pekerjaan hilang)
	rows, err := s.Repo.DB.Query("SELECT nim FROM pekerjaan_alumni WHERE perusahaan_id=$1", id)
	if err != nil {
		return err
	}
	defer rows.Close()

	var nims []string
	for rows.Next() {
		var nim string
		if err := rows.Scan(&nim); err == nil {
			nims = append(nims, nim)
		}
	}

	// update status alumni jadi "belum bekerja"
	for _, nim := range nims {
		_, err := s.Repo.DB.Exec("UPDATE alumni SET status_pekerjaan=$1 WHERE nim=$2", "belum bekerja", nim)
		if err != nil {
			return err
		}
	}

	// terakhir hapus perusahaan (pekerjaan_alumni ikut hilang karena FK cascade)
	_, err = s.Repo.DB.Exec("DELETE FROM perusahaan WHERE id=$1", id)
	return err
}
