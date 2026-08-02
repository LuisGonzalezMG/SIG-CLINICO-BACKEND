package config

import (
	"fmt"

	"gorm.io/gorm"
)

// foreignKey describe una FK del modelo E-R (ver "Matriz de Relaciones y Cardinalidades"
// del documento SIG-CLINICA-Modelo E-R.pdf). Se crean con SQL explícito en vez de dejarlo
// en manos del generador automático de FKs del driver de Oracle, que falla con nombres
// de PK compuestas (ver AutoMigrate en cmd/migrate).
type foreignKey struct {
	Name      string
	Table     string
	Column    string
	RefTable  string
	RefColumn string
}

var foreignKeys = []foreignKey{
	{"FK_USUROL_USUARIO", "USUARIO_ROL", "user_id", "USUARIO", "user_id"},
	{"FK_USUROL_ROL", "USUARIO_ROL", "rol_id", "ROL", "rol_id"},
	{"FK_SESION_USUARIO", "SESION", "usuario_id", "USUARIO", "user_id"},
	{"FK_AREA_RESPONSABLE", "AREA", "responsable_id", "USUARIO", "user_id"},
	{"FK_KPI_AREA", "KPI", "area_id", "AREA", "area_id"},
	{"FK_KPI_CATEGORIA", "KPI", "catkpi_id", "CATEGORIA_KPI", "catkpi_id"},
	{"FK_KPI_FUENTE", "KPI", "fdata_id", "FUENTE_DATOS", "fdata_id"},
	{"FK_KPIPERM_KPI", "KPI_PERMISO_ROL", "kpi_id", "KPI", "kpi_id"},
	{"FK_KPIPERM_ROL", "KPI_PERMISO_ROL", "rol_id", "ROL", "rol_id"},
	{"FK_METAPERIOD_KPI", "META_PERIODICA", "kpi_id", "KPI", "kpi_id"},
	{"FK_HISTKPI_KPI", "HISTORIAL_KPI", "kpi_id", "KPI", "kpi_id"},
	{"FK_CONFALERTA_KPI", "CONFIGURACION_ALERTA", "kpi_id", "KPI", "kpi_id"},
	{"FK_ALERTASUSC_CONF", "ALERTA_SUSCRIPCION", "config_alerta_id", "CONFIGURACION_ALERTA", "config_alerta_id"},
	{"FK_ALERTASUSC_USUARIO", "ALERTA_SUSCRIPCION", "user_id", "USUARIO", "user_id"},
	{"FK_ALERTAGEN_CONF", "ALERTA_GENERADA", "config_alerta_id", "CONFIGURACION_ALERTA", "config_alerta_id"},
	{"FK_ALERTAGEN_HISTKPI", "ALERTA_GENERADA", "historial_id", "HISTORIAL_KPI", "historial_id"},
	{"FK_ALERTAGEN_USUARIO", "ALERTA_GENERADA", "alerta_reconocido_por", "USUARIO", "user_id"},
	{"FK_PLANTREP_ROL", "PLANTILLA_REPORTE", "rol_id", "ROL", "rol_id"},
	{"FK_REPGEN_PLANTILLA", "REPORTE_GENERADO", "plant_id", "PLANTILLA_REPORTE", "plant_id"},
	{"FK_REPGEN_USUARIO", "REPORTE_GENERADO", "user_id", "USUARIO", "user_id"},
	{"FK_PREFDASH_USUARIO", "PREFERENCIA_DASHBOARD", "user_id", "USUARIO", "user_id"},
}

// ApplyForeignKeys crea las FKs del modelo E-R si todavía no existen (idempotente).
func ApplyForeignKeys(db *gorm.DB) error {
	for _, fk := range foreignKeys {
		var count int64
		if err := db.Raw(
			`SELECT COUNT(*) FROM USER_CONSTRAINTS WHERE CONSTRAINT_NAME = ?`,
			fk.Name,
		).Scan(&count).Error; err != nil {
			return fmt.Errorf("verificando FK %s: %w", fk.Name, err)
		}
		if count > 0 {
			continue
		}

		ddl := fmt.Sprintf(
			`ALTER TABLE "%s" ADD CONSTRAINT %s FOREIGN KEY ("%s") REFERENCES "%s" ("%s")`,
			fk.Table, fk.Name, fk.Column, fk.RefTable, fk.RefColumn,
		)
		if err := db.Exec(ddl).Error; err != nil {
			return fmt.Errorf("creando FK %s: %w", fk.Name, err)
		}
	}
	return nil
}
