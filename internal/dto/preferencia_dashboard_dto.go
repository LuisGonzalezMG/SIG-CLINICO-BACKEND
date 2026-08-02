package dto

import "time"

type GuardarPreferenciasDashboardRequest struct {
	// PreferenciasJSON: blob libre definido por el frontend (widgets, orden, favoritos).
	// El backend no valida su estructura interna, solo que no venga vacío.
	PreferenciasJSON string `json:"preferencias_json" binding:"required"`
}

type PreferenciaDashboardResponse struct {
	IDUsuario          uint32    `json:"id_usuario"`
	PreferenciasJSON   string    `json:"preferencias_json"`
	FechaActualizacion time.Time `json:"fecha_actualizacion"`
}
