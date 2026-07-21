package dto

import "time"

type CrearHistorialRequest struct {
	IDKPI           uint32  `json:"id_kpi" binding:"required"`
	FechaReferencia string  `json:"fecha_referencia" binding:"required"` // YYYY-MM-DD
	ValorCalculado  float64 `json:"valor_calculado" binding:"required"`
}

// GenerarHistorialSinteticoRequest dispara el "ETL" sintético: genera un registro por cada
// periodo entre fecha_desde y fecha_hasta según la frecuencia_calculo del KPI, con un valor
// aleatorio dentro de [valor_min, valor_max].
type GenerarHistorialSinteticoRequest struct {
	IDKPI      uint32  `json:"id_kpi" binding:"required"`
	FechaDesde string  `json:"fecha_desde" binding:"required"` // YYYY-MM-DD
	FechaHasta string  `json:"fecha_hasta" binding:"required"` // YYYY-MM-DD
	ValorMin   float64 `json:"valor_min" binding:"required"`
	ValorMax   float64 `json:"valor_max" binding:"required"`
}

type HistorialKPIResponse struct {
	IDHistorial     uint64    `json:"id_historial"`
	IDKPI           uint32    `json:"id_kpi"`
	FechaReferencia time.Time `json:"fecha_referencia"`
	ValorCalculado  float64   `json:"valor_calculado"`
	FechaCarga      time.Time `json:"fecha_carga"`
}
