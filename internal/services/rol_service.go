package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var (
	ErrRolNoEncontrado    = errors.New("rol no encontrado")
	ErrRolNombreDuplicado = errors.New("ya existe un rol con ese nombre")
)

type RolService struct {
	rolRepo repositories.RolRepository
}

func NewRolService(rolRepo repositories.RolRepository) *RolService {
	return &RolService{rolRepo: rolRepo}
}

func (s *RolService) Create(req dto.CrearRolRequest) (*dto.RolResponse, error) {
	rol := &models.Rol{
		NombreRol:   req.NombreRol,
		Descripcion: req.Descripcion,
	}

	if err := s.rolRepo.Create(rol); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrRolNombreDuplicado
		}
		return nil, err
	}

	return toRolResponse(rol), nil
}

func (s *RolService) FindAll() ([]dto.RolResponse, error) {
	roles, err := s.rolRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.RolResponse, 0, len(roles))
	for _, rol := range roles {
		respuestas = append(respuestas, *toRolResponse(&rol))
	}
	return respuestas, nil
}

func (s *RolService) FindByID(id uint32) (*dto.RolResponse, error) {
	rol, err := s.rolRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRolNoEncontrado
		}
		return nil, err
	}
	return toRolResponse(rol), nil
}

func (s *RolService) Update(id uint32, req dto.ActualizarRolRequest) (*dto.RolResponse, error) {
	rol, err := s.rolRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRolNoEncontrado
		}
		return nil, err
	}

	rol.NombreRol = req.NombreRol
	rol.Descripcion = req.Descripcion

	if err := s.rolRepo.Update(rol); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrRolNombreDuplicado
		}
		return nil, err
	}

	return toRolResponse(rol), nil
}

func (s *RolService) Delete(id uint32) error {
	if _, err := s.rolRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRolNoEncontrado
		}
		return err
	}
	return s.rolRepo.Delete(id)
}

func toRolResponse(rol *models.Rol) *dto.RolResponse {
	return &dto.RolResponse{
		IDRol:       rol.IDRol,
		NombreRol:   rol.NombreRol,
		Descripcion: rol.Descripcion,
	}
}
