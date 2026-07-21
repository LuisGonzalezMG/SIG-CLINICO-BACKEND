package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type AreaRepository interface {
	Create(area *models.Area) error
	FindAll() ([]models.Area, error)
	FindByID(id uint32) (*models.Area, error)
	Update(area *models.Area) error
	Delete(id uint32) error
}

type areaRepository struct {
	db *gorm.DB
}

func NewAreaRepository(db *gorm.DB) AreaRepository {
	return &areaRepository{db: db}
}

func (r *areaRepository) Create(area *models.Area) error {
	return r.db.Create(area).Error
}

func (r *areaRepository) FindAll() ([]models.Area, error) {
	var areas []models.Area
	if err := r.db.Order(`"area_id"`).Find(&areas).Error; err != nil {
		return nil, err
	}
	return areas, nil
}

func (r *areaRepository) FindByID(id uint32) (*models.Area, error) {
	var area models.Area
	if err := r.db.Where(map[string]interface{}{"area_id": id}).First(&area).Error; err != nil {
		return nil, err
	}
	return &area, nil
}

func (r *areaRepository) Update(area *models.Area) error {
	return r.db.Save(area).Error
}

func (r *areaRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"area_id": id}).Delete(&models.Area{}).Error
}
