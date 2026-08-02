package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var (
	ErrReporteNoEncontrado = errors.New("reporte no encontrado")
	ErrPlantillaInactiva   = errors.New("la plantilla no está activa")
	ErrPeriodoInvalido     = errors.New("periodo_inicio debe ser anterior o igual a periodo_fin")
	ErrFormatoRequerido    = errors.New("la plantilla admite ambos formatos, especifica \"formato\": \"PDF\" o \"EXCEL\"")
	ErrFormatoNoPermitido  = errors.New("el formato solicitado no coincide con el formato de la plantilla")
)

type ReporteGeneradoService struct {
	reporteRepo   repositories.ReporteGeneradoRepository
	plantillaRepo repositories.PlantillaReporteRepository
	kpiService    *KPIService
	historialRepo repositories.HistorialKPIRepository
	configRepo    repositories.ConfiguracionAlertaRepository
	alertaRepo    repositories.AlertaGeneradaRepository
}

func NewReporteGeneradoService(
	reporteRepo repositories.ReporteGeneradoRepository,
	plantillaRepo repositories.PlantillaReporteRepository,
	kpiService *KPIService,
	historialRepo repositories.HistorialKPIRepository,
	configRepo repositories.ConfiguracionAlertaRepository,
	alertaRepo repositories.AlertaGeneradaRepository,
) *ReporteGeneradoService {
	return &ReporteGeneradoService{
		reporteRepo:   reporteRepo,
		plantillaRepo: plantillaRepo,
		kpiService:    kpiService,
		historialRepo: historialRepo,
		configRepo:    configRepo,
		alertaRepo:    alertaRepo,
	}
}

func (s *ReporteGeneradoService) FindAll(idPlantilla, idUsuario *uint32) ([]dto.ReporteGeneradoResponse, error) {
	reportes, err := s.reporteRepo.FindAll(repositories.ReporteGeneradoFiltro{
		IDPlantilla: idPlantilla,
		IDUsuario:   idUsuario,
	})
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.ReporteGeneradoResponse, 0, len(reportes))
	for _, r := range reportes {
		respuestas = append(respuestas, *toReporteGeneradoResponse(&r))
	}
	return respuestas, nil
}

func (s *ReporteGeneradoService) FindByID(id uint64) (*dto.ReporteGeneradoResponse, error) {
	reporte, err := s.reporteRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReporteNoEncontrado
		}
		return nil, err
	}
	return toReporteGeneradoResponse(reporte), nil
}

// Generar simula la emisión de un reporte: no hay motor real de PDF/Excel en este backend,
// así que arma un contenido consolidando datos reales (CU-09: "consolida la información más
// relevante del sistema") — no es un string fijo, es un resumen real de HISTORIAL_KPI y
// ALERTA_GENERADA del periodo pedido — y calcula tamaño y hash SHA-256 REALES sobre ese
// contenido. También asigna el código trazable RPT-[AÑO]-[MES]-[SECUENCIAL] que pide ISO
// 9001 (M06). Sigue sin ser un PDF/Excel real: es el mismo tipo de simulación que el resto
// del proyecto usa donde no hay motor real (igual que el generador sintético de
// HISTORIAL_KPI), pero ahora el contenido reflejamos datos de verdad, no un placeholder.
func (s *ReporteGeneradoService) Generar(req dto.GenerarReporteRequest, idUsuario uint32) (*dto.ReporteGeneradoResponse, error) {
	plantilla, err := s.plantillaRepo.FindByID(req.IDPlantilla)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlantillaNoEncontrada
		}
		return nil, err
	}
	if !plantilla.Activo {
		return nil, ErrPlantillaInactiva
	}

	periodoInicio, err := time.Parse(fechaLayout, req.PeriodoInicio)
	if err != nil {
		return nil, ErrFechaInvalida
	}
	periodoFin, err := time.Parse(fechaLayout, req.PeriodoFin)
	if err != nil {
		return nil, ErrFechaInvalida
	}
	if periodoInicio.After(periodoFin) {
		return nil, ErrPeriodoInvalido
	}

	formato := req.Formato
	if plantilla.FormatoSalida == "AMBOS" {
		if formato == "" {
			return nil, ErrFormatoRequerido
		}
	} else {
		if formato != "" && formato != plantilla.FormatoSalida {
			return nil, ErrFormatoNoPermitido
		}
		formato = plantilla.FormatoSalida
	}

	ahora := time.Now()
	secuencial, err := s.reporteRepo.CountByAnioMes(ahora.Year(), int(ahora.Month()))
	if err != nil {
		return nil, err
	}
	codigo := fmt.Sprintf("RPT-%04d-%02d-%04d", ahora.Year(), int(ahora.Month()), secuencial+1)

	contenido, err := s.construirContenido(plantilla, periodoInicio, periodoFin, formato, idUsuario, ahora)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256([]byte(contenido))

	reporte := &models.ReporteGenerado{
		IDPlantilla:     req.IDPlantilla,
		IDUsuario:       idUsuario,
		CodigoReporte:   codigo,
		FechaGeneracion: ahora,
		PeriodoInicio:   periodoInicio,
		PeriodoFin:      periodoFin,
		FormatoGenerado: formato,
		HashSHA256:      hex.EncodeToString(hash[:]),
		TamanioBytes:    int64(len(contenido)),
	}

	if err := s.reporteRepo.Create(reporte); err != nil {
		return nil, err
	}

	return toReporteGeneradoResponse(reporte), nil
}

// construirContenido arma el resumen real que reemplaza al placeholder sintético (CU-09):
// por cada KPI visible para idUsuario (mismo criterio que GET /kpis, vía KPIService.FindAll)
// resume su HISTORIAL_KPI dentro del periodo (cantidad, promedio, mínimo, máximo) y cuenta
// las ALERTA_GENERADA de ese KPI cuya fecha_generacion cae en el periodo. No es un PDF real,
// es el texto sobre el que se calculan tamaño y hash — pero ahora tiene datos de verdad.
func (s *ReporteGeneradoService) construirContenido(plantilla *models.PlantillaReporte, periodoInicio, periodoFin time.Time, formato string, idUsuario uint32, ahora time.Time) (string, error) {
	kpis, err := s.kpiService.FindAll(idUsuario)
	if err != nil {
		return "", err
	}

	configs, err := s.configRepo.FindAll()
	if err != nil {
		return "", err
	}
	configsPorKPI := make(map[uint32][]uint32) // idKPI -> idsConfigAlerta
	for _, cfg := range configs {
		configsPorKPI[cfg.IDKPI] = append(configsPorKPI[cfg.IDKPI], cfg.IDConfigAlerta)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "SIG-CLINICA - REPORTE EJECUTIVO\n")
	fmt.Fprintf(&sb, "Plantilla: %s (%s)\n", plantilla.NombrePlantilla, formato)
	fmt.Fprintf(&sb, "Periodo: %s a %s\n", periodoInicio.Format("2006-01-02"), periodoFin.Format("2006-01-02"))
	fmt.Fprintf(&sb, "Generado por usuario %d el %s\n\n", idUsuario, ahora.Format(time.RFC3339Nano))
	sb.WriteString("KPIs incluidos:\n")

	if len(kpis) == 0 {
		sb.WriteString("(el usuario que generó este reporte no tiene KPIs visibles según KPI_PERMISO_ROL)\n")
	}

	periodoFinExclusivo := periodoFin.AddDate(0, 0, 1)
	for _, kpi := range kpis {
		historial, err := s.historialRepo.FindAll(repositories.HistorialKPIFiltro{
			IDKPI: &kpi.IDKPI,
			Desde: &periodoInicio,
			Hasta: &periodoFin,
		})
		if err != nil {
			return "", err
		}

		var suma, minimo, maximo float64
		for i, h := range historial {
			if i == 0 || h.ValorCalculado < minimo {
				minimo = h.ValorCalculado
			}
			if i == 0 || h.ValorCalculado > maximo {
				maximo = h.ValorCalculado
			}
			suma += h.ValorCalculado
		}
		promedio := 0.0
		if len(historial) > 0 {
			promedio = suma / float64(len(historial))
		}

		alertasEnPeriodo := 0
		for _, idConfig := range configsPorKPI[kpi.IDKPI] {
			idConfigLocal := idConfig
			alertas, err := s.alertaRepo.FindAll(repositories.AlertaGeneradaFiltro{IDConfigAlerta: &idConfigLocal})
			if err != nil {
				return "", err
			}
			for _, a := range alertas {
				if !a.FechaGeneracion.Before(periodoInicio) && a.FechaGeneracion.Before(periodoFinExclusivo) {
					alertasEnPeriodo++
				}
			}
		}

		fmt.Fprintf(&sb, "- %s: %d registros, promedio=%.4f, minimo=%.4f, maximo=%.4f, alertas_generadas=%d\n",
			kpi.NombreKPI, len(historial), promedio, minimo, maximo, alertasEnPeriodo)
	}

	return sb.String(), nil
}

func toReporteGeneradoResponse(r *models.ReporteGenerado) *dto.ReporteGeneradoResponse {
	return &dto.ReporteGeneradoResponse{
		IDReporte:       r.IDReporte,
		IDPlantilla:     r.IDPlantilla,
		IDUsuario:       r.IDUsuario,
		CodigoReporte:   r.CodigoReporte,
		FechaGeneracion: r.FechaGeneracion,
		PeriodoInicio:   r.PeriodoInicio,
		PeriodoFin:      r.PeriodoFin,
		FormatoGenerado: r.FormatoGenerado,
		HashSHA256:      r.HashSHA256,
		TamanioBytes:    r.TamanioBytes,
	}
}
