package repositories

import (
	"time"

	"gorm.io/gorm"

	"backend/internal/models"
)

type UsuarioRepository interface {
	Create(usuario *models.Usuario) error
	FindAll() ([]models.Usuario, error)
	FindByID(id uint32) (*models.Usuario, error)
	FindByEmail(correoElectronico string) (*models.Usuario, error)
	Update(usuario *models.Usuario) error
	SetActivo(id uint32, activo bool) error
	UpdateUltimoAcceso(id uint32) error
}

type usuarioRepository struct {
	db *gorm.DB
}

func NewUsuarioRepository(db *gorm.DB) UsuarioRepository {
	return &usuarioRepository{db: db}
}

func (r *usuarioRepository) Create(usuario *models.Usuario) error {
	return r.db.Create(usuario).Error
}

func (r *usuarioRepository) FindAll() ([]models.Usuario, error) {
	var usuarios []models.Usuario
	if err := r.db.Order(`"user_id"`).Find(&usuarios).Error; err != nil {
		return nil, err
	}
	return usuarios, nil
}

func (r *usuarioRepository) FindByID(id uint32) (*models.Usuario, error) {
	var usuario models.Usuario
	if err := r.db.Where(map[string]interface{}{"user_id": id}).First(&usuario).Error; err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r *usuarioRepository) FindByEmail(correoElectronico string) (*models.Usuario, error) {
	var usuario models.Usuario
	if err := r.db.Where(map[string]interface{}{"user_email": correoElectronico}).First(&usuario).Error; err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r *usuarioRepository) Update(usuario *models.Usuario) error {
	return r.db.Save(usuario).Error
}

func (r *usuarioRepository) SetActivo(id uint32, activo bool) error {
	return r.db.Model(&models.Usuario{}).Where(map[string]interface{}{"user_id": id}).Update("user_activo", activo).Error
}

func (r *usuarioRepository) UpdateUltimoAcceso(id uint32) error {
	return r.db.Model(&models.Usuario{}).Where(map[string]interface{}{"user_id": id}).Update("user_ultimo_acceso", time.Now()).Error
}
