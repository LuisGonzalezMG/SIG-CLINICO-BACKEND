package dto

type CrearRolRequest struct {
	NombreRol   string `json:"nombre_rol" binding:"required,min=2,max=50"`
	Descripcion string `json:"descripcion" binding:"max=255"`
}

type ActualizarRolRequest struct {
	NombreRol   string `json:"nombre_rol" binding:"required,min=2,max=50"`
	Descripcion string `json:"descripcion" binding:"max=255"`
}

type RolResponse struct {
	IDRol       uint32 `json:"id_rol"`
	NombreRol   string `json:"nombre_rol"`
	Descripcion string `json:"descripcion"`
}
