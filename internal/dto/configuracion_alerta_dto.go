package dto

type CrearConfiguracionAlertaRequest struct {
	IDKPI       uint32  `json:"id_kpi" binding:"required"`
	TipoUmbral  string  `json:"tipo_umbral" binding:"required,oneof=SUPERIOR INFERIOR VARIACION_PORCENTUAL"`
	ValorUmbral float64 `json:"valor_umbral" binding:"required"`
	Activo      bool    `json:"activo"`
}

type ActualizarConfiguracionAlertaRequest struct {
	IDKPI       uint32  `json:"id_kpi" binding:"required"`
	TipoUmbral  string  `json:"tipo_umbral" binding:"required,oneof=SUPERIOR INFERIOR VARIACION_PORCENTUAL"`
	ValorUmbral float64 `json:"valor_umbral" binding:"required"`
	Activo      bool    `json:"activo"`
}

type ConfiguracionAlertaResponse struct {
	IDConfigAlerta uint32  `json:"id_config_alerta"`
	IDKPI          uint32  `json:"id_kpi"`
	TipoUmbral     string  `json:"tipo_umbral"`
	ValorUmbral    float64 `json:"valor_umbral"`
	Activo         bool    `json:"activo"`
}
