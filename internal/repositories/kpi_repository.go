package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type KPIRepository interface {
	Create(kpi *models.KPI) error
	FindAll() ([]models.KPI, error)
	FindByID(id uint32) (*models.KPI, error)
	Update(kpi *models.KPI) error
	Delete(id uint32) error
}

type kpiRepository struct {
	db *gorm.DB
}

func NewKPIRepository(db *gorm.DB) KPIRepository {
	return &kpiRepository{db: db}
}

func (r *kpiRepository) Create(kpi *models.KPI) error {
	return r.db.Create(kpi).Error
}

func (r *kpiRepository) FindAll() ([]models.KPI, error) {
	var kpis []models.KPI
	if err := r.db.Order(`"kpi_id"`).Find(&kpis).Error; err != nil {
		return nil, err
	}
	return kpis, nil
}

func (r *kpiRepository) FindByID(id uint32) (*models.KPI, error) {
	var kpi models.KPI
	if err := r.db.Where(map[string]interface{}{"kpi_id": id}).First(&kpi).Error; err != nil {
		return nil, err
	}
	return &kpi, nil
}

func (r *kpiRepository) Update(kpi *models.KPI) error {
	return r.db.Save(kpi).Error
}

func (r *kpiRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"kpi_id": id}).Delete(&models.KPI{}).Error
}
