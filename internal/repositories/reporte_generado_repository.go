package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

// ReporteGeneradoFiltro permite acotar el listado por plantilla y/o usuario que lo generó.
// Los punteros nil se ignoran (sin filtrar por ese campo).
type ReporteGeneradoFiltro struct {
	IDPlantilla *uint32
	IDUsuario   *uint32
}

type ReporteGeneradoRepository interface {
	Create(r *models.ReporteGenerado) error
	FindAll(filtro ReporteGeneradoFiltro) ([]models.ReporteGenerado, error)
	FindByID(id uint64) (*models.ReporteGenerado, error)
	// CountByAnioMes cuenta cuántos reportes ya se generaron en un año-mes dado, para
	// calcular el siguiente secuencial del código RPT-[AÑO]-[MES]-[SECUENCIAL] (ISO 9001).
	CountByAnioMes(anio, mes int) (int64, error)
}

type reporteGeneradoRepository struct {
	db *gorm.DB
}

func NewReporteGeneradoRepository(db *gorm.DB) ReporteGeneradoRepository {
	return &reporteGeneradoRepository{db: db}
}

func (r *reporteGeneradoRepository) Create(rep *models.ReporteGenerado) error {
	return r.db.Create(rep).Error
}

func (r *reporteGeneradoRepository) FindAll(filtro ReporteGeneradoFiltro) ([]models.ReporteGenerado, error) {
	query := r.db.Model(&models.ReporteGenerado{})

	if filtro.IDPlantilla != nil {
		query = query.Where(map[string]interface{}{"plant_id": *filtro.IDPlantilla})
	}
	if filtro.IDUsuario != nil {
		query = query.Where(map[string]interface{}{"user_id": *filtro.IDUsuario})
	}

	var reportes []models.ReporteGenerado
	if err := query.Order(`"rep_fecha_gen" DESC`).Find(&reportes).Error; err != nil {
		return nil, err
	}
	return reportes, nil
}

func (r *reporteGeneradoRepository) FindByID(id uint64) (*models.ReporteGenerado, error) {
	var rep models.ReporteGenerado
	if err := r.db.Where(map[string]interface{}{"rep_id": id}).First(&rep).Error; err != nil {
		return nil, err
	}
	return &rep, nil
}

func (r *reporteGeneradoRepository) CountByAnioMes(anio, mes int) (int64, error) {
	var count int64
	err := r.db.Model(&models.ReporteGenerado{}).
		Where(`EXTRACT(YEAR FROM "rep_fecha_gen") = ? AND EXTRACT(MONTH FROM "rep_fecha_gen") = ?`, anio, mes).
		Count(&count).Error
	return count, err
}
