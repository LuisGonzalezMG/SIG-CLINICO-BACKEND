package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type FuenteDatosRepository interface {
	Create(fuente *models.FuenteDatos) error
	FindAll() ([]models.FuenteDatos, error)
	FindByID(id uint32) (*models.FuenteDatos, error)
	Update(fuente *models.FuenteDatos) error
	Delete(id uint32) error
}

type fuenteDatosRepository struct {
	db *gorm.DB
}

func NewFuenteDatosRepository(db *gorm.DB) FuenteDatosRepository {
	return &fuenteDatosRepository{db: db}
}

func (r *fuenteDatosRepository) Create(fuente *models.FuenteDatos) error {
	return r.db.Create(fuente).Error
}

func (r *fuenteDatosRepository) FindAll() ([]models.FuenteDatos, error) {
	var fuentes []models.FuenteDatos
	if err := r.db.Order(`"fdata_id"`).Find(&fuentes).Error; err != nil {
		return nil, err
	}
	return fuentes, nil
}

func (r *fuenteDatosRepository) FindByID(id uint32) (*models.FuenteDatos, error) {
	var fuente models.FuenteDatos
	if err := r.db.Where(map[string]interface{}{"fdata_id": id}).First(&fuente).Error; err != nil {
		return nil, err
	}
	return &fuente, nil
}

func (r *fuenteDatosRepository) Update(fuente *models.FuenteDatos) error {
	return r.db.Save(fuente).Error
}

func (r *fuenteDatosRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"fdata_id": id}).Delete(&models.FuenteDatos{}).Error
}
