package dto

type CrearPlantillaReporteRequest struct {
	IDRolObjetivo   uint32 `json:"id_rol_objetivo" binding:"required"`
	NombrePlantilla string `json:"nombre_plantilla" binding:"required,min=2,max=150"`
	Descripcion     string `json:"descripcion" binding:"max=300"`
	EstructuraJSON  string `json:"estructura_json"`
	FormatoSalida   string `json:"formato_salida" binding:"required,oneof=PDF EXCEL AMBOS"`
	Activo          bool   `json:"activo"`
}

type ActualizarPlantillaReporteRequest struct {
	IDRolObjetivo   uint32 `json:"id_rol_objetivo" binding:"required"`
	NombrePlantilla string `json:"nombre_plantilla" binding:"required,min=2,max=150"`
	Descripcion     string `json:"descripcion" binding:"max=300"`
	EstructuraJSON  string `json:"estructura_json"`
	FormatoSalida   string `json:"formato_salida" binding:"required,oneof=PDF EXCEL AMBOS"`
	Activo          bool   `json:"activo"`
}

type PlantillaReporteResponse struct {
	IDPlantilla     uint32 `json:"id_plantilla"`
	IDRolObjetivo   uint32 `json:"id_rol_objetivo"`
	NombrePlantilla string `json:"nombre_plantilla"`
	Descripcion     string `json:"descripcion"`
	EstructuraJSON  string `json:"estructura_json"`
	FormatoSalida   string `json:"formato_salida"`
	Activo          bool   `json:"activo"`
}
