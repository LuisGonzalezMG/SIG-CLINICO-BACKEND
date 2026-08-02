package repositories

import (
	"gorm.io/gorm"

	"backend/internal/models"
)

// AlertaGeneradaFiltro permite acotar el listado por configuración y/o estado de
// reconocimiento. Los punteros nil se ignoran (sin filtrar por ese campo).
type AlertaGeneradaFiltro struct {
	IDConfigAlerta *uint32
	Reconocida     *bool
	// IDUsuarioSuscrito: si viene, solo trae alertas cuya configuración tiene al usuario
	// suscrito (ALERTA_SUSCRIPCION) — CU-07: "alertas pendientes asociadas al usuario".
	IDUsuarioSuscrito *uint32
}

type AlertaGeneradaRepository interface {
	Create(a *models.AlertaGenerada) error
	FindAll(filtro AlertaGeneradaFiltro) ([]models.AlertaGenerada, error)
	FindByID(id uint64) (*models.AlertaGenerada, error)
	Update(a *models.AlertaGenerada) error
	ExisteParaHistorial(idConfigAlerta uint32, idHistorial uint64) (bool, error)
}

type alertaGeneradaRepository struct {
	db *gorm.DB
}

func NewAlertaGeneradaRepository(db *gorm.DB) AlertaGeneradaRepository {
	return &alertaGeneradaRepository{db: db}
}

func (r *alertaGeneradaRepository) Create(a *models.AlertaGenerada) error {
	return r.db.Create(a).Error
}

func (r *alertaGeneradaRepository) FindAll(filtro AlertaGeneradaFiltro) ([]models.AlertaGenerada, error) {
	query := r.db.Model(&models.AlertaGenerada{})

	if filtro.IDConfigAlerta != nil {
		query = query.Where(map[string]interface{}{"config_alerta_id": *filtro.IDConfigAlerta})
	}
	if filtro.Reconocida != nil {
		query = query.Where(map[string]interface{}{"alerta_reconocida": *filtro.Reconocida})
	}
	if filtro.IDUsuarioSuscrito != nil {
		query = query.Where(
			`"config_alerta_id" IN (SELECT "config_alerta_id" FROM "ALERTA_SUSCRIPCION" WHERE "user_id" = ?)`,
			*filtro.IDUsuarioSuscrito,
		)
	}

	var alertas []models.AlertaGenerada
	if err := query.Order(`"alerta_fecha_generacion" DESC`).Find(&alertas).Error; err != nil {
		return nil, err
	}
	return alertas, nil
}

func (r *alertaGeneradaRepository) FindByID(id uint64) (*models.AlertaGenerada, error) {
	var a models.AlertaGenerada
	if err := r.db.Where(map[string]interface{}{"alerta_id": id}).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *alertaGeneradaRepository) Update(a *models.AlertaGenerada) error {
	return r.db.Save(a).Error
}

func (r *alertaGeneradaRepository) ExisteParaHistorial(idConfigAlerta uint32, idHistorial uint64) (bool, error) {
	var count int64
	err := r.db.Model(&models.AlertaGenerada{}).Where(map[string]interface{}{
		"config_alerta_id": idConfigAlerta,
		"historial_id":     idHistorial,
	}).Count(&count).Error
	return count > 0, err
}
