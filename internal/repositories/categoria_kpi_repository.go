package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type CategoriaKPIRepository interface {
	Create(categoria *models.CategoriaKPI) error
	FindAll() ([]models.CategoriaKPI, error)
	FindByID(id uint32) (*models.CategoriaKPI, error)
	Update(categoria *models.CategoriaKPI) error
	Delete(id uint32) error
}

type categoriaKPIRepository struct {
	db *gorm.DB
}

func NewCategoriaKPIRepository(db *gorm.DB) CategoriaKPIRepository {
	return &categoriaKPIRepository{db: db}
}

func (r *categoriaKPIRepository) Create(categoria *models.CategoriaKPI) error {
	return r.db.Create(categoria).Error
}

func (r *categoriaKPIRepository) FindAll() ([]models.CategoriaKPI, error) {
	var categorias []models.CategoriaKPI
	if err := r.db.Order(`"catkpi_id"`).Find(&categorias).Error; err != nil {
		return nil, err
	}
	return categorias, nil
}

func (r *categoriaKPIRepository) FindByID(id uint32) (*models.CategoriaKPI, error) {
	var categoria models.CategoriaKPI
	if err := r.db.Where(map[string]interface{}{"catkpi_id": id}).First(&categoria).Error; err != nil {
		return nil, err
	}
	return &categoria, nil
}

func (r *categoriaKPIRepository) Update(categoria *models.CategoriaKPI) error {
	return r.db.Save(categoria).Error
}

func (r *categoriaKPIRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"catkpi_id": id}).Delete(&models.CategoriaKPI{}).Error
}
