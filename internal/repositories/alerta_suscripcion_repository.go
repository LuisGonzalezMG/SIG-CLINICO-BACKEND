package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type AlertaSuscripcionRepository interface {
	Create(s *models.AlertaSuscripcion) error
	FindByConfigAndUsuario(idConfigAlerta, idUsuario uint32) (*models.AlertaSuscripcion, error)
	DeleteByConfigAndUsuario(idConfigAlerta, idUsuario uint32) error
	ListByConfig(idConfigAlerta uint32) ([]models.AlertaSuscripcion, error)
	ListByUsuario(idUsuario uint32) ([]models.AlertaSuscripcion, error)
}

type alertaSuscripcionRepository struct {
	db *gorm.DB
}

func NewAlertaSuscripcionRepository(db *gorm.DB) AlertaSuscripcionRepository {
	return &alertaSuscripcionRepository{db: db}
}

func (r *alertaSuscripcionRepository) Create(s *models.AlertaSuscripcion) error {
	return r.db.Create(s).Error
}

func (r *alertaSuscripcionRepository) FindByConfigAndUsuario(idConfigAlerta, idUsuario uint32) (*models.AlertaSuscripcion, error) {
	var s models.AlertaSuscripcion
	err := r.db.Where(map[string]interface{}{
		"config_alerta_id": idConfigAlerta,
		"user_id":          idUsuario,
	}).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *alertaSuscripcionRepository) DeleteByConfigAndUsuario(idConfigAlerta, idUsuario uint32) error {
	return r.db.Where(map[string]interface{}{
		"config_alerta_id": idConfigAlerta,
		"user_id":          idUsuario,
	}).Delete(&models.AlertaSuscripcion{}).Error
}

func (r *alertaSuscripcionRepository) ListByConfig(idConfigAlerta uint32) ([]models.AlertaSuscripcion, error) {
	var suscripciones []models.AlertaSuscripcion
	if err := r.db.Where(map[string]interface{}{"config_alerta_id": idConfigAlerta}).Find(&suscripciones).Error; err != nil {
		return nil, err
	}
	return suscripciones, nil
}

func (r *alertaSuscripcionRepository) ListByUsuario(idUsuario uint32) ([]models.AlertaSuscripcion, error) {
	var suscripciones []models.AlertaSuscripcion
	if err := r.db.Where(map[string]interface{}{"user_id": idUsuario}).Find(&suscripciones).Error; err != nil {
		return nil, err
	}
	return suscripciones, nil
}
