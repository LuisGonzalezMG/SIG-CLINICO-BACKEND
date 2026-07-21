package dto

import "time"

type ReconocerAlertaRequest struct {
	Nota string `json:"nota" binding:"max=500"`
}

type AlertaGeneradaResponse struct {
	IDAlerta            uint64     `json:"id_alerta"`
	IDConfigAlerta      uint32     `json:"id_config_alerta"`
	IDHistorialKPI      uint64     `json:"id_historial_kpi"`
	FechaGeneracion     time.Time  `json:"fecha_generacion"`
	ValorDisparador     float64    `json:"valor_disparador"`
	Estado              string     `json:"estado"`
	Reconocida          bool       `json:"reconocida"`
	IDUsuarioReconocio  *uint32    `json:"id_usuario_reconocio"`
	FechaReconocimiento *time.Time `json:"fecha_reconocimiento"`
	NotaReconocimiento  string     `json:"nota_reconocimiento"`
}
