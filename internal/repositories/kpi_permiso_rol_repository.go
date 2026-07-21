package repositories

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/models"
)

type KPIPermisoRolRepository interface {
	Find(idKPI, idRol uint32) (*models.KPIPermisoRol, error)
	Upsert(permiso *models.KPIPermisoRol) error
	Revoke(idKPI, idRol uint32) error
	ListByKPI(idKPI uint32) ([]models.KPIPermisoRol, error)
}

type kpiPermisoRolRepository struct {
	db *gorm.DB
}

func NewKPIPermisoRolRepository(db *gorm.DB) KPIPermisoRolRepository {
	return &kpiPermisoRolRepository{db: db}
}

func (r *kpiPermisoRolRepository) Find(idKPI, idRol uint32) (*models.KPIPermisoRol, error) {
	var permiso models.KPIPermisoRol
	if err := r.db.Where(map[string]interface{}{"kpi_id": idKPI, "rol_id": idRol}).First(&permiso).Error; err != nil {
		return nil, err
	}
	return &permiso, nil
}

func (r *kpiPermisoRolRepository) Upsert(permiso *models.KPIPermisoRol) error {
	existente, err := r.Find(permiso.IDKPI, permiso.IDRol)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return r.db.Create(permiso).Error
	}

	existente.PuedeVer = permiso.PuedeVer
	existente.PuedeExportar = permiso.PuedeExportar
	return r.db.Save(existente).Error
}

func (r *kpiPermisoRolRepository) Revoke(idKPI, idRol uint32) error {
	return r.db.Where(map[string]interface{}{"kpi_id": idKPI, "rol_id": idRol}).Delete(&models.KPIPermisoRol{}).Error
}

func (r *kpiPermisoRolRepository) ListByKPI(idKPI uint32) ([]models.KPIPermisoRol, error) {
	var permisos []models.KPIPermisoRol
	if err := r.db.Where(map[string]interface{}{"kpi_id": idKPI}).Order(`"rol_id"`).Find(&permisos).Error; err != nil {
		return nil, err
	}
	return permisos, nil
}
