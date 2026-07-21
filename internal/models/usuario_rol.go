package models

import "time"

// USUARIO_ROL: tabla de intersección N:M entre USUARIO y ROL.
type UsuarioRol struct {
	IDUsuario       uint32    `gorm:"column:user_id;primaryKey;autoIncrement:false;type:INTEGER" json:"user_id"`
	IDRol           uint32    `gorm:"column:rol_id;primaryKey;autoIncrement:false;type:INTEGER" json:"rol_id"`
	FechaAsignacion time.Time `gorm:"column:fecha_asignacion;type:DATE;not null" json:"fecha_asignacion"`
}

func (UsuarioRol) TableName() string {
	return "USUARIO_ROL"
}
