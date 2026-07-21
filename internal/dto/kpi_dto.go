package dto

import "time"

type CrearKPIRequest struct {
	IDArea            uint32 `json:"id_area" binding:"required"`
	IDCategoria       uint32 `json:"id_categoria" binding:"required"`
	IDFuente          uint32 `json:"id_fuente" binding:"required"`
	NombreKPI         string `json:"nombre_kpi" binding:"required,min=2,max=150"`
	Descripcion       string `json:"descripcion" binding:"max=500"`
	FormulaCalculo    string `json:"formula_calculo"`
	UnidadMedida      string `json:"unidad_medida" binding:"max=50"`
	FrecuenciaCalculo string `json:"frecuencia_calculo" binding:"required,oneof=DIARIA SEMANAL MENSUAL TRIMESTRAL"`
	Activo            bool   `json:"activo"`
}

type ActualizarKPIRequest struct {
	IDArea            uint32 `json:"id_area" binding:"required"`
	IDCategoria       uint32 `json:"id_categoria" binding:"required"`
	IDFuente          uint32 `json:"id_fuente" binding:"required"`
	NombreKPI         string `json:"nombre_kpi" binding:"required,min=2,max=150"`
	Descripcion       string `json:"descripcion" binding:"max=500"`
	FormulaCalculo    string `json:"formula_calculo"`
	UnidadMedida      string `json:"unidad_medida" binding:"max=50"`
	FrecuenciaCalculo string `json:"frecuencia_calculo" binding:"required,oneof=DIARIA SEMANAL MENSUAL TRIMESTRAL"`
	Activo            bool   `json:"activo"`
}

type KPIResponse struct {
	IDKPI             uint32    `json:"id_kpi"`
	IDArea            uint32    `json:"id_area"`
	IDCategoria       uint32    `json:"id_categoria"`
	IDFuente          uint32    `json:"id_fuente"`
	NombreKPI         string    `json:"nombre_kpi"`
	Descripcion       string    `json:"descripcion"`
	FormulaCalculo    string    `json:"formula_calculo"`
	UnidadMedida      string    `json:"unidad_medida"`
	FrecuenciaCalculo string    `json:"frecuencia_calculo"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
}

type AsignarPermisoRolRequest struct {
	PuedeVer      bool `json:"puede_ver"`
	PuedeExportar bool `json:"puede_exportar"`
}

type KPIPermisoRolResponse struct {
	IDKPI         uint32 `json:"id_kpi"`
	IDRol         uint32 `json:"id_rol"`
	PuedeVer      bool   `json:"puede_ver"`
	PuedeExportar bool   `json:"puede_exportar"`
}
