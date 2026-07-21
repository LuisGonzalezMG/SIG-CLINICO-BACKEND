package services

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
	"backend/internal/utils"
)

var (
	ErrUsuarioNoEncontrado = errors.New("usuario no encontrado")
	ErrCorreoDuplicado     = errors.New("ya existe un usuario con ese correo electrónico")
)

type UsuarioService struct {
	usuarioRepo    repositories.UsuarioRepository
	usuarioRolRepo repositories.UsuarioRolRepository
}

func NewUsuarioService(usuarioRepo repositories.UsuarioRepository, usuarioRolRepo repositories.UsuarioRolRepository) *UsuarioService {
	return &UsuarioService{usuarioRepo: usuarioRepo, usuarioRolRepo: usuarioRolRepo}
}

func (s *UsuarioService) Create(req dto.CrearUsuarioRequest) (*dto.UsuarioResponse, error) {
	if _, err := s.usuarioRepo.FindByEmail(req.CorreoElectronico); err == nil {
		return nil, ErrCorreoDuplicado
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// El secreto MFA NO se genera aquí: el propio usuario lo enrola en su primer login
	// (ver internal/services/auth_service.go), así el QR se muestra a quien realmente
	// tiene el dispositivo, no al administrador que crea la cuenta.
	usuario := &models.Usuario{
		Nombre:            req.Nombre,
		Apellido:          req.Apellido,
		CorreoElectronico: req.CorreoElectronico,
		HashContrasena:    hashedPassword,
		Activo:            true,
		FechaCreacion:     time.Now(),
	}

	if err := s.usuarioRepo.Create(usuario); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrCorreoDuplicado
		}
		return nil, err
	}

	return toUsuarioResponse(usuario), nil
}

func (s *UsuarioService) FindAll() ([]dto.UsuarioResponse, error) {
	usuarios, err := s.usuarioRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.UsuarioResponse, 0, len(usuarios))
	for _, usuario := range usuarios {
		respuestas = append(respuestas, *toUsuarioResponse(&usuario))
	}
	return respuestas, nil
}

func (s *UsuarioService) FindByID(id uint32) (*dto.UsuarioResponse, error) {
	usuario, err := s.usuarioRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUsuarioNoEncontrado
		}
		return nil, err
	}
	return toUsuarioResponse(usuario), nil
}

func (s *UsuarioService) Update(id uint32, req dto.ActualizarUsuarioRequest) (*dto.UsuarioResponse, error) {
	usuario, err := s.usuarioRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUsuarioNoEncontrado
		}
		return nil, err
	}

	usuario.Nombre = req.Nombre
	usuario.Apellido = req.Apellido
	usuario.CorreoElectronico = req.CorreoElectronico

	if err := s.usuarioRepo.Update(usuario); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrCorreoDuplicado
		}
		return nil, err
	}

	return toUsuarioResponse(usuario), nil
}

func (s *UsuarioService) SetActivo(id uint32, activo bool) error {
	if _, err := s.usuarioRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUsuarioNoEncontrado
		}
		return err
	}
	return s.usuarioRepo.SetActivo(id, activo)
}

func (s *UsuarioService) AsignarRol(idUsuario, idRol uint32) error {
	if _, err := s.usuarioRepo.FindByID(idUsuario); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUsuarioNoEncontrado
		}
		return err
	}
	return s.usuarioRolRepo.Assign(idUsuario, idRol)
}

func (s *UsuarioService) RevocarRol(idUsuario, idRol uint32) error {
	return s.usuarioRolRepo.Revoke(idUsuario, idRol)
}

func (s *UsuarioService) ListarRoles(idUsuario uint32) ([]dto.RolResponse, error) {
	roles, err := s.usuarioRolRepo.ListRolesByUsuario(idUsuario)
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.RolResponse, 0, len(roles))
	for _, rol := range roles {
		respuestas = append(respuestas, *toRolResponse(&rol))
	}
	return respuestas, nil
}

func toUsuarioResponse(usuario *models.Usuario) *dto.UsuarioResponse {
	return &dto.UsuarioResponse{
		IDUsuario:         usuario.IDUsuario,
		Nombre:            usuario.Nombre,
		Apellido:          usuario.Apellido,
		CorreoElectronico: usuario.CorreoElectronico,
		Activo:            usuario.Activo,
		FechaCreacion:     usuario.FechaCreacion,
		UltimoAcceso:      usuario.UltimoAcceso,
	}
}
