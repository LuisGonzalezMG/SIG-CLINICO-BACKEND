package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type ConfiguracionAlertaRepository interface {
	Create(c *models.ConfiguracionAlerta) error
	FindAll() ([]models.ConfiguracionAlerta, error)
	FindByID(id uint32) (*models.ConfiguracionAlerta, error)
	Update(c *models.ConfiguracionAlerta) error
	Delete(id uint32) error
}

type configuracionAlertaRepository struct {
	db *gorm.DB
}

func NewConfiguracionAlertaRepository(db *gorm.DB) ConfiguracionAlertaRepository {
	return &configuracionAlertaRepository{db: db}
}

func (r *configuracionAlertaRepository) Create(c *models.ConfiguracionAlerta) error {
	return r.db.Create(c).Error
}

func (r *configuracionAlertaRepository) FindAll() ([]models.ConfiguracionAlerta, error) {
	var configs []models.ConfiguracionAlerta
	if err := r.db.Order(`"config_alerta_id"`).Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

func (r *configuracionAlertaRepository) FindByID(id uint32) (*models.ConfiguracionAlerta, error) {
	var c models.ConfiguracionAlerta
	if err := r.db.Where(map[string]interface{}{"config_alerta_id": id}).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *configuracionAlertaRepository) Update(c *models.ConfiguracionAlerta) error {
	return r.db.Save(c).Error
}

func (r *configuracionAlertaRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"config_alerta_id": id}).Delete(&models.ConfiguracionAlerta{}).Error
}
