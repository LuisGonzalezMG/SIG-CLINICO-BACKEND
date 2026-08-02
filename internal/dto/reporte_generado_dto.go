package dto

import "time"

type GenerarReporteRequest struct {
	IDPlantilla   uint32 `json:"id_plantilla" binding:"required"`
	PeriodoInicio string `json:"periodo_inicio" binding:"required"` // YYYY-MM-DD
	PeriodoFin    string `json:"periodo_fin" binding:"required"`    // YYYY-MM-DD
	// Formato solo es obligatorio si la plantilla tiene formato_salida "AMBOS" — si la
	// plantilla ya tiene un formato fijo (PDF o EXCEL), se usa ese y este campo se ignora.
	Formato string `json:"formato" binding:"omitempty,oneof=PDF EXCEL"`
}

type ReporteGeneradoResponse struct {
	IDReporte       uint64    `json:"id_reporte"`
	IDPlantilla     uint32    `json:"id_plantilla"`
	IDUsuario       uint32    `json:"id_usuario"`
	CodigoReporte   string    `json:"codigo_reporte"`
	FechaGeneracion time.Time `json:"fecha_generacion"`
	PeriodoInicio   time.Time `json:"periodo_inicio"`
	PeriodoFin      time.Time `json:"periodo_fin"`
	FormatoGenerado string    `json:"formato_generado"`
	HashSHA256      string    `json:"hash_sha256"`
	TamanioBytes    int64     `json:"tamanio_bytes"`
}
