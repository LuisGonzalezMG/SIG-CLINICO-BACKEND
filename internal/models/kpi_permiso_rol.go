package models

// KPI_PERMISO_ROL: controla el acceso de la información gerencial por rol.
type KPIPermisoRol struct {
	IDKPI         uint32 `gorm:"column:kpi_id;primaryKey;autoIncrement:false;type:INTEGER" json:"kpi_id"`
	IDRol         uint32 `gorm:"column:rol_id;primaryKey;autoIncrement:false;type:INTEGER" json:"rol_id"`
	PuedeVer      bool   `gorm:"column:puede_ver;type:BOOLEAN;not null;default:false" json:"puede_ver"`
	PuedeExportar bool   `gorm:"column:puede_exportar;type:BOOLEAN;not null;default:false" json:"puede_exportar"`
}

func (KPIPermisoRol) TableName() string {
	return "KPI_PERMISO_ROL"
}
