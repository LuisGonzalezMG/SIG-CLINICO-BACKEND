package repositories

import (
	"time"

	"gorm.io/gorm"

	"backend/internal/models"
)

// HistorialKPIFiltro permite acotar el listado por KPI y/o rango de fecha de referencia.
// Los punteros nil se ignoran (sin filtrar por ese campo).
type HistorialKPIFiltro struct {
	IDKPI *uint32
	Desde *time.Time
	Hasta *time.Time
}

type HistorialKPIRepository interface {
	Create(h *models.HistorialKPI) error
	CreateBatch(hs []models.HistorialKPI) error
	FindAll(filtro HistorialKPIFiltro) ([]models.HistorialKPI, error)
	FindByID(id uint64) (*models.HistorialKPI, error)
	Delete(id uint64) error
	// FindUltimos devuelve hasta n registros de un KPI, del más reciente al más antiguo
	// según fecha_referencia. Lo usa el motor de evaluación de alertas para comparar el
	// último valor (y, en umbrales de variación porcentual, el anterior) sin traer todo
	// el historial.
	FindUltimos(idKPI uint32, n int) ([]models.HistorialKPI, error)
}

type historialKPIRepository struct {
	db *gorm.DB
}

func NewHistorialKPIRepository(db *gorm.DB) HistorialKPIRepository {
	return &historialKPIRepository{db: db}
}

func (r *historialKPIRepository) Create(h *models.HistorialKPI) error {
	return r.db.Create(h).Error
}

func (r *historialKPIRepository) CreateBatch(hs []models.HistorialKPI) error {
	return r.db.Create(&hs).Error
}

func (r *historialKPIRepository) FindAll(filtro HistorialKPIFiltro) ([]models.HistorialKPI, error) {
	query := r.db.Model(&models.HistorialKPI{})

	if filtro.IDKPI != nil {
		query = query.Where(map[string]interface{}{"kpi_id": *filtro.IDKPI})
	}
	if filtro.Desde != nil {
		query = query.Where(`"historial_fecha_ref" >= ?`, *filtro.Desde)
	}
	if filtro.Hasta != nil {
		// Bug confirmado del driver: bindear un time.Time UTC exacto a medianoche contra
		// "<=" recorta el propio día límite (ver README, sección de convenciones) — la
		// hora efectiva que llega a Oracle queda desplazada hacia atrás según la zona
		// horaria del proceso. Fix robusto: sumar un día al límite y comparar con "<"
		// (exclusivo del día siguiente), así no depende de cuánto se desplace la hora.
		hastaExclusiva := filtro.Hasta.AddDate(0, 0, 1)
		query = query.Where(`"historial_fecha_ref" < ?`, hastaExclusiva)
	}

	var registros []models.HistorialKPI
	if err := query.Order(`"historial_fecha_ref" DESC`).Find(&registros).Error; err != nil {
		return nil, err
	}
	return registros, nil
}

func (r *historialKPIRepository) FindByID(id uint64) (*models.HistorialKPI, error) {
	var h models.HistorialKPI
	if err := r.db.Where(map[string]interface{}{"historial_id": id}).First(&h).Error; err != nil {
		return nil, err
	}
	return &h, nil
}

func (r *historialKPIRepository) Delete(id uint64) error {
	return r.db.Where(map[string]interface{}{"historial_id": id}).Delete(&models.HistorialKPI{}).Error
}

func (r *historialKPIRepository) FindUltimos(idKPI uint32, n int) ([]models.HistorialKPI, error) {
	var registros []models.HistorialKPI
	err := r.db.
		Where(map[string]interface{}{"kpi_id": idKPI}).
		Order(`"historial_fecha_ref" DESC`).
		Limit(n).
		Find(&registros).Error
	if err != nil {
		return nil, err
	}
	return registros, nil
}
