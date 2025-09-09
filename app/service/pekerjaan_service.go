package service

import (
	"fmt"
	"pertemuan4/app/model"
	"pertemuan4/app/repository"
)

type PekerjaanService struct {
	Repo *repository.PekerjaanRepository
}

func NewPekerjaanService(repo *repository.PekerjaanRepository) *PekerjaanService {
	return &PekerjaanService{Repo: repo}
}

func (s *PekerjaanService) GetAll() ([]model.PekerjaanResponse, error) {
	return s.Repo.GetAll()
}

func (s *PekerjaanService) GetByID(id int) (*model.PekerjaanResponse, error) {
	return s.Repo.GetByID(id)
}

func (s *PekerjaanService) Create(req model.CreatePekerjaanRequest) (interface{}, error) {
	// Validasi input
	if err := validate.Struct(req); err != nil {
		return map[string]string{
			"error": fmt.Sprintf("validation error: %v", err.Error()),
		}, err
	}

	// Simpan pekerjaan
	id, err := s.Repo.Create(req)
	if err != nil {
		return nil, err
	}

	// Kalau pekerjaan baru "bekerja", update status alumni
	if req.StatusPekerjaan == "bekerja" {
		_, err = s.Repo.DB.Exec(`
			UPDATE alumni
			SET status_pekerjaan='bekerja', updated_at=NOW()
			WHERE nim=$1
		`, req.NIM)
		if err != nil {
			return nil, err
		}
	}

	// Return ID pekerjaan yang baru dibuat
	return map[string]interface{}{
		"id": id,
	}, nil
}

func (s *PekerjaanService) Update(id int, req model.UpdatePekerjaanRequest) error {
	if err := validate.Struct(req); err != nil {
		return fmt.Errorf("validation error: %v", err)
	}

	// cek apakah perusahaan ada
	var perusahaanID int
	err := s.Repo.DB.QueryRow("SELECT id FROM perusahaan WHERE nama_perusahaan=$1", req.NamaPerusahaan).Scan(&perusahaanID)
	if err != nil {
		return fmt.Errorf("perusahaan not found: %v", err)
	}

	if req.StatusPekerjaan == "resigned" {
		// pastikan nim dan perusahaan cocok dengan data yang sedang "bekerja"
		var count int
		err := s.Repo.DB.QueryRow(`
			SELECT COUNT(*) FROM pekerjaan_alumni 
			WHERE id=$1 AND nim=$2 AND perusahaan_id=$3 AND status_pekerjaan='bekerja'
		`, id, req.NIM, perusahaanID).Scan(&count)
		if err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("data pekerjaan tidak cocok: nim dan perusahaan tidak saling terhubung atau status bukan 'bekerja'")
		}

		// update pekerjaan jadi histori
		_, err = s.Repo.DB.Exec(`
			UPDATE pekerjaan_alumni
			SET status_pekerjaan=$1, updated_at=NOW()
			WHERE id=$2
		`, fmt.Sprintf("Pernah bekerja di %s", req.NamaPerusahaan), id)
		if err != nil {
			return err
		}

		// update alumni jadi "belum bekerja"
		_, err = s.Repo.DB.Exec(`
			UPDATE alumni 
			SET status_pekerjaan='belum bekerja', updated_at=NOW()
			WHERE nim=$1
		`, req.NIM)
		if err != nil {
			return err
		}

		return nil
	}

	if req.StatusPekerjaan == "bekerja" {
		// pastikan nim tidak sedang bekerja di perusahaan lain
		var count int
		err := s.Repo.DB.QueryRow(`
			SELECT COUNT(*) FROM pekerjaan_alumni 
			WHERE nim=$1 AND status_pekerjaan='bekerja' AND id<>$2
		`, req.NIM, id).Scan(&count)
		if err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("nim %s sudah terikat dengan perusahaan lain, hanya boleh 1 pekerjaan aktif", req.NIM)
		}
	}

	// kalau status masih "bekerja", update normal
	err = s.Repo.Update(id, req)
	if err != nil {
		return err
	}

	// pastikan alumni juga "bekerja"
	_, err = s.Repo.DB.Exec(`
		UPDATE alumni 
		SET status_pekerjaan='bekerja', updated_at=NOW()
		WHERE nim=$1
	`, req.NIM)

	return err
}


func (s *PekerjaanService) Delete(id int) error {
	// ambil nim dulu sebelum hapus
	var nim string
	err := s.Repo.DB.QueryRow(`
		SELECT nim FROM pekerjaan_alumni WHERE id=$1
	`, id).Scan(&nim)
	if err != nil {
		return fmt.Errorf("pekerjaan tidak ditemukan: %v", err)
	}

	// hapus pekerjaan
	err = s.Repo.Delete(id)
	if err != nil {
		return err
	}

	// update alumni jadi "belum bekerja"
	_, err = s.Repo.DB.Exec(`
		UPDATE alumni 
		SET status_pekerjaan='belum bekerja', updated_at=NOW()
		WHERE nim=$1
	`, nim)
	if err != nil {
		return err
	}

	return nil
}
