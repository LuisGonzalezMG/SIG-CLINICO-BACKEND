package dto

type AlertaSuscripcionResponse struct {
	IDSuscripcion  uint32 `json:"id_suscripcion"`
	IDConfigAlerta uint32 `json:"id_config_alerta"`
	IDUsuario      uint32 `json:"id_usuario"`
}
