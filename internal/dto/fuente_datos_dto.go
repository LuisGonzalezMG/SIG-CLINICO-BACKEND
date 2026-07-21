package dto

type CrearFuenteDatosRequest struct {
	NombreFuente string `json:"nombre_fuente" binding:"required,min=2,max=100"`
	TipoFuente   string `json:"tipo_fuente" binding:"required,max=50"`
	Descripcion  string `json:"descripcion" binding:"max=255"`
	Activo       bool   `json:"activo"`
}

type ActualizarFuenteDatosRequest struct {
	NombreFuente string `json:"nombre_fuente" binding:"required,min=2,max=100"`
	TipoFuente   string `json:"tipo_fuente" binding:"required,max=50"`
	Descripcion  string `json:"descripcion" binding:"max=255"`
	Activo       bool   `json:"activo"`
}

type FuenteDatosResponse struct {
	IDFuente     uint32 `json:"id_fuente"`
	NombreFuente string `json:"nombre_fuente"`
	TipoFuente   string `json:"tipo_fuente"`
	Descripcion  string `json:"descripcion"`
	Activo       bool   `json:"activo"`
}
