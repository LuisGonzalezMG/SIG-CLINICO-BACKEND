package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

type RolRepository interface {
	Create(rol *models.Rol) error
	FindAll() ([]models.Rol, error)
	FindByID(id uint32) (*models.Rol, error)
	FindByName(nombreRol string) (*models.Rol, error)
	Update(rol *models.Rol) error
	Delete(id uint32) error
}

type rolRepository struct {
	db *gorm.DB
}

func NewRolRepository(db *gorm.DB) RolRepository {
	return &rolRepository{db: db}
}

func (r *rolRepository) Create(rol *models.Rol) error {
	return r.db.Create(rol).Error
}

func (r *rolRepository) FindAll() ([]models.Rol, error) {
	var roles []models.Rol
	if err := r.db.Order(`"rol_id"`).Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *rolRepository) FindByID(id uint32) (*models.Rol, error) {
	var rol models.Rol
	if err := r.db.Where(map[string]interface{}{"rol_id": id}).First(&rol).Error; err != nil {
		return nil, err
	}
	return &rol, nil
}

func (r *rolRepository) FindByName(nombreRol string) (*models.Rol, error) {
	var rol models.Rol
	if err := r.db.Where(map[string]interface{}{"rol_nombre": nombreRol}).First(&rol).Error; err != nil {
		return nil, err
	}
	return &rol, nil
}

func (r *rolRepository) Update(rol *models.Rol) error {
	return r.db.Save(rol).Error
}

func (r *rolRepository) Delete(id uint32) error {
	return r.db.Where(map[string]interface{}{"rol_id": id}).Delete(&models.Rol{}).Error
}
