package dto

type CrearCategoriaKPIRequest struct {
	NombreCategoria string `json:"nombre_categoria" binding:"required,min=2,max=80"`
	Descripcion     string `json:"descripcion" binding:"max=200"`
}

type ActualizarCategoriaKPIRequest struct {
	NombreCategoria string `json:"nombre_categoria" binding:"required,min=2,max=80"`
	Descripcion     string `json:"descripcion" binding:"max=200"`
}

type CategoriaKPIResponse struct {
	IDCategoria     uint32 `json:"id_categoria"`
	NombreCategoria string `json:"nombre_categoria"`
	Descripcion     string `json:"descripcion"`
}
