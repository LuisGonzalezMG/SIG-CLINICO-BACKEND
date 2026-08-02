package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type PlantillaReporteRepository interface {
	Create(p *models.PlantillaReporte) error
	FindAll() ([]models.PlantillaReporte, error)
	FindByID(id uint32) (*models.PlantillaReporte, error)
	Update(p *models.PlantillaReporte) error
	Delete(id uint32) error
}

type plantillaReporteRepository struct {
	db *gorm.DB
}

func NewPlantillaReporteRepository(db *gorm.DB) PlantillaReporteRepository {
	return &plantillaReporteRepository{db: db}
}

func (r *plantillaReporteRepository) Create(p *models.PlantillaReporte) error {
	return r.db.Create(p).Error
}

func (r *plantillaReporteRepository) FindAll() ([]models.PlantillaReporte, error) {
	var plantillas []models.PlantillaReporte
	if err := r.db.Order(`"plant_id"`).Find(&plantillas).Error; err != nil {
		return nil, err
	}
	return plantillas, nil
}

func (r *plantillaReporteRepository) FindByID(id uint32) (*models.PlantillaReporte, error) {
	var p models.PlantillaReporte
	if err := r.db.Where(map[string]interface{}{"plant_id": id}).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *plantillaReporteRepository) Update(p *models.PlantillaReporte) error {
	return r.db.Save(p).Error
}

func (r *plantillaReporteRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"plant_id": id}).Delete(&models.PlantillaReporte{}).Error
}
