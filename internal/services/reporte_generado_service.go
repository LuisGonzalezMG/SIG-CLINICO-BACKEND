package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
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
}

func NewReporteGeneradoService(reporteRepo repositories.ReporteGeneradoRepository, plantillaRepo repositories.PlantillaReporteRepository) *ReporteGeneradoService {
	return &ReporteGeneradoService{reporteRepo: reporteRepo, plantillaRepo: plantillaRepo}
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
// así que arma un contenido sintético determinístico a partir de los datos del reporte y
// calcula tamaño y hash SHA-256 REALES sobre ese contenido (no son números inventados).
// También asigna el código trazable RPT-[AÑO]-[MES]-[SECUENCIAL] que pide ISO 9001 (M06).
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

	contenido := fmt.Sprintf(
		"SIG-CLINICA|plantilla=%s|periodo=%s_%s|formato=%s|generado_por=%d|generado_en=%s",
		plantilla.NombrePlantilla, req.PeriodoInicio, req.PeriodoFin, formato, idUsuario, ahora.Format(time.RFC3339Nano),
	)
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
