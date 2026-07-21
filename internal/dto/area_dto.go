package dto

type CrearAreaRequest struct {
	IDResponsable uint32 `json:"id_responsable" binding:"required"`
	NombreArea    string `json:"nombre_area" binding:"required,min=2,max=100"`
	Descripcion   string `json:"descripcion" binding:"max=255"`
	Activo        bool   `json:"activo"`
}

type ActualizarAreaRequest struct {
	IDResponsable uint32 `json:"id_responsable" binding:"required"`
	NombreArea    string `json:"nombre_area" binding:"required,min=2,max=100"`
	Descripcion   string `json:"descripcion" binding:"max=255"`
	Activo        bool   `json:"activo"`
}

type AreaResponse struct {
	IDArea        uint32 `json:"id_area"`
	IDResponsable uint32 `json:"id_responsable"`
	NombreArea    string `json:"nombre_area"`
	Descripcion   string `json:"descripcion"`
	Activo        bool   `json:"activo"`
}
