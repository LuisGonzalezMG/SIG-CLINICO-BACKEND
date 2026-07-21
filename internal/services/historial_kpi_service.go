package services

import (
	"errors"
	"math/rand"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

const fechaLayout = "2006-01-02"

// maxRegistrosPorGeneracion evita que un rango de fechas mal cargado (ej. años en vez de
// meses) dispare una inserción masiva accidental desde el generador sintético.
const maxRegistrosPorGeneracion = 5000

var (
	ErrHistorialNoEncontrado = errors.New("registro de historial no encontrado")
	ErrFechaInvalida         = errors.New("fecha inválida, formato esperado YYYY-MM-DD")
	ErrRangoFechasInvalido   = errors.New("fecha_desde debe ser anterior o igual a fecha_hasta")
	ErrRangoValorInvalido    = errors.New("valor_min debe ser menor o igual a valor_max")
	ErrRangoDemasiadoAmplio  = errors.New("el rango de fechas genera demasiados registros, acórtalo")
)

type HistorialKPIService struct {
	historialRepo repositories.HistorialKPIRepository
	kpiRepo       repositories.KPIRepository
}

func NewHistorialKPIService(historialRepo repositories.HistorialKPIRepository, kpiRepo repositories.KPIRepository) *HistorialKPIService {
	return &HistorialKPIService{historialRepo: historialRepo, kpiRepo: kpiRepo}
}

func (s *HistorialKPIService) Create(req dto.CrearHistorialRequest) (*dto.HistorialKPIResponse, error) {
	fechaRef, err := time.Parse(fechaLayout, req.FechaReferencia)
	if err != nil {
		return nil, ErrFechaInvalida
	}

	h := &models.HistorialKPI{
		IDKPI:           req.IDKPI,
		FechaReferencia: fechaRef,
		ValorCalculado:  req.ValorCalculado,
		FechaCarga:      time.Now(),
	}

	if err := s.historialRepo.Create(h); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toHistorialKPIResponse(h), nil
}

func (s *HistorialKPIService) FindAll(idKPI *uint32, desdeStr, hastaStr string) ([]dto.HistorialKPIResponse, error) {
	filtro := repositories.HistorialKPIFiltro{IDKPI: idKPI}

	if desdeStr != "" {
		desde, err := time.Parse(fechaLayout, desdeStr)
		if err != nil {
			return nil, ErrFechaInvalida
		}
		filtro.Desde = &desde
	}
	if hastaStr != "" {
		hasta, err := time.Parse(fechaLayout, hastaStr)
		if err != nil {
			return nil, ErrFechaInvalida
		}
		filtro.Hasta = &hasta
	}

	registros, err := s.historialRepo.FindAll(filtro)
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.HistorialKPIResponse, 0, len(registros))
	for _, r := range registros {
		respuestas = append(respuestas, *toHistorialKPIResponse(&r))
	}
	return respuestas, nil
}

func (s *HistorialKPIService) FindByID(id uint64) (*dto.HistorialKPIResponse, error) {
	h, err := s.historialRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrHistorialNoEncontrado
		}
		return nil, err
	}
	return toHistorialKPIResponse(h), nil
}

func (s *HistorialKPIService) Delete(id uint64) error {
	if _, err := s.historialRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrHistorialNoEncontrado
		}
		return err
	}
	if err := s.historialRepo.Delete(id); err != nil {
		if isForeignKeyChildExists(err) {
			return ErrTieneDependencias
		}
		return err
	}
	return nil
}

// GenerarSintetico es el "ETL" del proyecto: como los sistemas transaccionales reales de la
// clínica (MediSoft, Fenix, LIS) no están disponibles, este método genera un registro de
// HISTORIAL_KPI por cada periodo entre fecha_desde y fecha_hasta —según la frecuencia_calculo
// propia del KPI— con un valor aleatorio dentro de [valor_min, valor_max].
func (s *HistorialKPIService) GenerarSintetico(req dto.GenerarHistorialSinteticoRequest) ([]dto.HistorialKPIResponse, error) {
	kpi, err := s.kpiRepo.FindByID(req.IDKPI)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKPINoEncontrado
		}
		return nil, err
	}

	desde, err := time.Parse(fechaLayout, req.FechaDesde)
	if err != nil {
		return nil, ErrFechaInvalida
	}
	hasta, err := time.Parse(fechaLayout, req.FechaHasta)
	if err != nil {
		return nil, ErrFechaInvalida
	}
	if desde.After(hasta) {
		return nil, ErrRangoFechasInvalido
	}
	if req.ValorMin > req.ValorMax {
		return nil, ErrRangoValorInvalido
	}

	fechas := periodosEntre(desde, hasta, kpi.FrecuenciaCalculo)
	if len(fechas) > maxRegistrosPorGeneracion {
		return nil, ErrRangoDemasiadoAmplio
	}

	ahora := time.Now()
	registros := make([]models.HistorialKPI, 0, len(fechas))
	for _, fecha := range fechas {
		valor := req.ValorMin + rand.Float64()*(req.ValorMax-req.ValorMin)
		registros = append(registros, models.HistorialKPI{
			IDKPI:           req.IDKPI,
			FechaReferencia: fecha,
			ValorCalculado:  valor,
			FechaCarga:      ahora,
		})
	}

	if err := s.historialRepo.CreateBatch(registros); err != nil {
		return nil, err
	}

	respuestas := make([]dto.HistorialKPIResponse, 0, len(registros))
	for _, r := range registros {
		respuestas = append(respuestas, *toHistorialKPIResponse(&r))
	}
	return respuestas, nil
}

// periodosEntre devuelve una fecha por cada paso de frecuencia entre desde y hasta, ambos
// inclusive.
func periodosEntre(desde, hasta time.Time, frecuencia string) []time.Time {
	var fechas []time.Time
	for fecha := desde; !fecha.After(hasta); fecha = siguientePeriodo(fecha, frecuencia) {
		fechas = append(fechas, fecha)
	}
	return fechas
}

func siguientePeriodo(fecha time.Time, frecuencia string) time.Time {
	switch frecuencia {
	case "SEMANAL":
		return fecha.AddDate(0, 0, 7)
	case "MENSUAL":
		return fecha.AddDate(0, 1, 0)
	case "TRIMESTRAL":
		return fecha.AddDate(0, 3, 0)
	default: // DIARIA
		return fecha.AddDate(0, 0, 1)
	}
}

func toHistorialKPIResponse(h *models.HistorialKPI) *dto.HistorialKPIResponse {
	return &dto.HistorialKPIResponse{
		IDHistorial:     h.IDHistorial,
		IDKPI:           h.IDKPI,
		FechaReferencia: h.FechaReferencia,
		ValorCalculado:  h.ValorCalculado,
		FechaCarga:      h.FechaCarga,
	}
}
