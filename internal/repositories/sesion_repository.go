package repositories

import (
	"time"

	"gorm.io/gorm"

	"backend/internal/models"
)

type SesionRepository interface {
	Create(idUsuario uint32) (*models.Sesion, error)
	Close(idSesion uint64) error
}

type sesionRepository struct {
	db *gorm.DB
}

func NewSesionRepository(db *gorm.DB) SesionRepository {
	return &sesionRepository{db: db}
}

func (r *sesionRepository) Create(idUsuario uint32) (*models.Sesion, error) {
	sesion := models.Sesion{
		IDUsuario:   idUsuario,
		FechaInicio: time.Now(),
	}
	if err := r.db.Create(&sesion).Error; err != nil {
		return nil, err
	}
	return &sesion, nil
}

func (r *sesionRepository) Close(idSesion uint64) error {
	return r.db.Model(&models.Sesion{}).
		Where(map[string]interface{}{"sesion_id": idSesion}).
		Update("sesion_fecha_fin", time.Now()).Error
}
