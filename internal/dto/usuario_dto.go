package dto

import "time"

type CrearUsuarioRequest struct {
	Nombre            string `json:"nombre" binding:"required,min=2,max=100"`
	Apellido          string `json:"apellido" binding:"required,min=2,max=100"`
	CorreoElectronico string `json:"correo_electronico" binding:"required,email,max=150"`
	Password          string `json:"password" binding:"required,min=6"`
}

type ActualizarUsuarioRequest struct {
	Nombre            string `json:"nombre" binding:"required,min=2,max=100"`
	Apellido          string `json:"apellido" binding:"required,min=2,max=100"`
	CorreoElectronico string `json:"correo_electronico" binding:"required,email,max=150"`
}

type ActivoRequest struct {
	Activo bool `json:"activo"`
}

type AsignarRolRequest struct {
	IDRol uint32 `json:"id_rol" binding:"required"`
}

type UsuarioResponse struct {
	IDUsuario         uint32     `json:"id_usuario"`
	Nombre            string     `json:"nombre"`
	Apellido          string     `json:"apellido"`
	CorreoElectronico string     `json:"correo_electronico"`
	Activo            bool       `json:"activo"`
	FechaCreacion     time.Time  `json:"fecha_creacion"`
	UltimoAcceso      *time.Time `json:"ultimo_acceso"`
}
