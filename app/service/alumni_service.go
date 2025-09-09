package service

import (
	"fmt"
	"github.com/go-playground/validator/v10"
	"pertemuan4/app/model"
	"pertemuan4/app/repository"
	"time"
)

var validate = validator.New()

type AlumniService struct {
	Repo *repository.AlumniRepository
}

func NewAlumniService(repo *repository.AlumniRepository) *AlumniService {
	return &AlumniService{Repo: repo}
}

func (s *AlumniService) GetAll() ([]model.Alumni, error) {
	return s.Repo.GetAll()
}

func (s *AlumniService) GetByID(id int) (*model.Alumni, error) {
	return s.Repo.GetByID(id)
}

func (s *AlumniService) Create(req model.CreateAlumniRequest) (interface{}, error) {
	if err := validate.Struct(req); err != nil {
		// return error JSON
		return map[string]string{
			"error": fmt.Sprintf("validation error: %v", err.Error()),
		}, err
	}

	// 🔍 cek apakah NIM sudah ada
	var exists bool
	err := s.Repo.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM alumni WHERE nim=$1)", req.NIM).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if exists {
		return map[string]string{
			"error": fmt.Sprintf("Alumni dengan NIM %s sudah ada", req.NIM),
		}, fmt.Errorf("duplicate nim")
	}

	// ✅ mapping request ke model
	alumni := &model.Alumni{
		NIM:        req.NIM,
		Nama:       req.Nama,
		Jurusan:    req.Jurusan,
		Angkatan:   req.Angkatan,
		TahunLulus: req.TahunLulus,
		Email:      req.Email,
		NoTelepon:  req.NoTelepon,
		Alamat:     req.Alamat,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// simpan ke DB
	id, err := s.Repo.Create(alumni)
	if err != nil {
		return nil, err
	}
	alumni.ID = id

	return alumni, nil
}

func (s *AlumniService) Update(id int, req model.UpdateAlumniRequest) error {
	oldData, err := s.Repo.GetByID(id)
	if err != nil {
		return err
	}

	// 🚫 NIM tidak boleh diupdate
	// Jadi kita abaikan req.NIM walaupun user kirim di request

	// merge data: kalau request kosong, pakai data lama
	if req.Nama != "" {
		oldData.Nama = req.Nama
	}
	if req.Jurusan != "" {
		oldData.Jurusan = req.Jurusan
	}
	if req.Angkatan != 0 {
		oldData.Angkatan = req.Angkatan
	}
	if req.TahunLulus != 0 {
		oldData.TahunLulus = req.TahunLulus
	}
	if req.Email != "" {
		oldData.Email = req.Email
	}
	if req.NoTelepon != "" {
		oldData.NoTelepon = req.NoTelepon
	}
	if req.Alamat != "" {
		oldData.Alamat = req.Alamat
	}

	oldData.UpdatedAt = time.Now()

	// simpan ke DB tanpa ubah NIM
	return s.Repo.Update(oldData)
}

func (s *AlumniService) Delete(id int) error {
	return s.Repo.Delete(id)
}
