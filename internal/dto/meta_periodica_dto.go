package dto

import "time"

type CrearMetaPeriodicaRequest struct {
	IDKPI     uint32  `json:"id_kpi" binding:"required"`
	Periodo   string  `json:"periodo" binding:"required,max=20"`
	ValorMeta float64 `json:"valor_meta" binding:"required"`
}

type ActualizarMetaPeriodicaRequest struct {
	IDKPI     uint32  `json:"id_kpi" binding:"required"`
	Periodo   string  `json:"periodo" binding:"required,max=20"`
	ValorMeta float64 `json:"valor_meta" binding:"required"`
}

type MetaPeriodicaResponse struct {
	IDMeta        uint32    `json:"id_meta"`
	IDKPI         uint32    `json:"id_kpi"`
	Periodo       string    `json:"periodo"`
	ValorMeta     float64   `json:"valor_meta"`
	FechaCreacion time.Time `json:"fecha_creacion"`
}
