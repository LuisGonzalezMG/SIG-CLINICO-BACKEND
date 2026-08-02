package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type MetaPeriodicaRepository interface {
	Create(m *models.MetaPeriodica) error
	FindAll(idKPI *uint32) ([]models.MetaPeriodica, error)
	FindByID(id uint32) (*models.MetaPeriodica, error)
	FindByKPI(idKPI uint32) ([]models.MetaPeriodica, error)
	Update(m *models.MetaPeriodica) error
	Delete(id uint32) error
}

type metaPeriodicaRepository struct {
	db *gorm.DB
}

func NewMetaPeriodicaRepository(db *gorm.DB) MetaPeriodicaRepository {
	return &metaPeriodicaRepository{db: db}
}

func (r *metaPeriodicaRepository) Create(m *models.MetaPeriodica) error {
	return r.db.Create(m).Error
}

func (r *metaPeriodicaRepository) FindAll(idKPI *uint32) ([]models.MetaPeriodica, error) {
	query := r.db.Model(&models.MetaPeriodica{})
	if idKPI != nil {
		query = query.Where(map[string]interface{}{"kpi_id": *idKPI})
	}

	var metas []models.MetaPeriodica
	if err := query.Order(`"meta_id"`).Find(&metas).Error; err != nil {
		return nil, err
	}
	return metas, nil
}

func (r *metaPeriodicaRepository) FindByID(id uint32) (*models.MetaPeriodica, error) {
	var m models.MetaPeriodica
	if err := r.db.Where(map[string]interface{}{"meta_id": id}).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *metaPeriodicaRepository) FindByKPI(idKPI uint32) ([]models.MetaPeriodica, error) {
	var metas []models.MetaPeriodica
	if err := r.db.Where(map[string]interface{}{"kpi_id": idKPI}).Order(`"meta_periodo" DESC`).Find(&metas).Error; err != nil {
		return nil, err
	}
	return metas, nil
}

func (r *metaPeriodicaRepository) Update(m *models.MetaPeriodica) error {
	return r.db.Save(m).Error
}

func (r *metaPeriodicaRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"meta_id": id}).Delete(&models.MetaPeriodica{}).Error
}
