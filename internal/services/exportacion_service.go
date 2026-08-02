package services

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"backend/internal/repositories"
)

// ExportacionCSV es el resultado de una exportación: el nombre de archivo sugerido y el
// contenido ya armado (con BOM UTF-8 para que Excel abra bien los acentos).
type ExportacionCSV struct {
	NombreArchivo string
	Contenido     []byte
}

type ExportacionService struct {
	kpiService    *KPIService
	kpiRepo       repositories.KPIRepository
	historialRepo repositories.HistorialKPIRepository
}

func NewExportacionService(kpiService *KPIService, kpiRepo repositories.KPIRepository, historialRepo repositories.HistorialKPIRepository) *ExportacionService {
	return &ExportacionService{kpiService: kpiService, kpiRepo: kpiRepo, historialRepo: historialRepo}
}

// ExportarHistorialKPI arma un CSV con el historial de un KPI (CU-11). Gateado por
// KPI_PERMISO_ROL.puede_exportar con el mismo criterio deny-by-default que puede_ver
// (KPIService.PuedeExportar) — es un permiso separado: un usuario puede tener puede_ver
// sin puede_exportar.
func (s *ExportacionService) ExportarHistorialKPI(idKPI, idUsuario uint32, desdeStr, hastaStr string) (*ExportacionCSV, error) {
	kpi, err := s.kpiRepo.FindByID(idKPI)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrKPINoEncontrado
		}
		return nil, err
	}

	puede, err := s.kpiService.PuedeExportar(idKPI, idUsuario)
	if err != nil {
		return nil, err
	}
	if !puede {
		return nil, ErrSinPermisoExportacion
	}

	filtro := repositories.HistorialKPIFiltro{IDKPI: &idKPI}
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

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // BOM UTF-8, para que Excel abra bien los acentos
	writer := csv.NewWriter(&buf)
	_ = writer.Write([]string{"id_historial", "fecha_referencia", "valor_calculado", "fecha_carga"})
	for _, r := range registros {
		_ = writer.Write([]string{
			fmt.Sprintf("%d", r.IDHistorial),
			r.FechaReferencia.Format("2006-01-02"),
			fmt.Sprintf("%.4f", r.ValorCalculado),
			r.FechaCarga.Format(time.RFC3339),
		})
	}
	writer.Flush()

	return &ExportacionCSV{
		NombreArchivo: fmt.Sprintf("historial_kpi_%d_%s.csv", kpi.IDKPI, time.Now().Format("20060102_150405")),
		Contenido:     buf.Bytes(),
	}, nil
}
