package repositories

import (
	"time"

	"gorm.io/gorm"

	"backend/internal/models"
)

type UsuarioRolRepository interface {
	Assign(idUsuario, idRol uint32) error
	Revoke(idUsuario, idRol uint32) error
	ListRolesByUsuario(idUsuario uint32) ([]models.Rol, error)
}

type usuarioRolRepository struct {
	db *gorm.DB
}

func NewUsuarioRolRepository(db *gorm.DB) UsuarioRolRepository {
	return &usuarioRolRepository{db: db}
}

func (r *usuarioRolRepository) Assign(idUsuario, idRol uint32) error {
	usuarioRol := models.UsuarioRol{
		IDUsuario:       idUsuario,
		IDRol:           idRol,
		FechaAsignacion: time.Now(),
	}
	return r.db.Create(&usuarioRol).Error
}

func (r *usuarioRolRepository) Revoke(idUsuario, idRol uint32) error {
	return r.db.Where(map[string]interface{}{"user_id": idUsuario, "rol_id": idRol}).Delete(&models.UsuarioRol{}).Error
}

func (r *usuarioRolRepository) ListRolesByUsuario(idUsuario uint32) ([]models.Rol, error) {
	var roles []models.Rol
	err := r.db.
		Joins(`JOIN "USUARIO_ROL" ON "USUARIO_ROL"."rol_id" = "ROL"."rol_id"`).
		Where(`"USUARIO_ROL"."user_id" = ?`, idUsuario).
		Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}
