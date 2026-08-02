package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type PreferenciaDashboardRepository interface {
	FindByUsuario(idUsuario uint32) (*models.PreferenciaDashboard, error)
	Create(p *models.PreferenciaDashboard) error
	Update(p *models.PreferenciaDashboard) error
}

type preferenciaDashboardRepository struct {
	db *gorm.DB
}

func NewPreferenciaDashboardRepository(db *gorm.DB) PreferenciaDashboardRepository {
	return &preferenciaDashboardRepository{db: db}
}

func (r *preferenciaDashboardRepository) FindByUsuario(idUsuario uint32) (*models.PreferenciaDashboard, error) {
	var p models.PreferenciaDashboard
	if err := r.db.Where(map[string]interface{}{"user_id": idUsuario}).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *preferenciaDashboardRepository) Create(p *models.PreferenciaDashboard) error {
	return r.db.Create(p).Error
}

func (r *preferenciaDashboardRepository) Update(p *models.PreferenciaDashboard) error {
	return r.db.Save(p).Error
}
