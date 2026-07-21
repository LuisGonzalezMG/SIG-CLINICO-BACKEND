package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var (
	ErrAreaNoEncontrada   = errors.New("área no encontrada")
	ErrReferenciaInvalida = errors.New("uno de los datos referenciados no existe")
)

type AreaService struct {
	areaRepo repositories.AreaRepository
}

func NewAreaService(areaRepo repositories.AreaRepository) *AreaService {
	return &AreaService{areaRepo: areaRepo}
}

func (s *AreaService) Create(req dto.CrearAreaRequest) (*dto.AreaResponse, error) {
	area := &models.Area{
		IDResponsable: req.IDResponsable,
		NombreArea:    req.NombreArea,
		Descripcion:   req.Descripcion,
		Activo:        req.Activo,
	}

	if err := s.areaRepo.Create(area); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toAreaResponse(area), nil
}

func (s *AreaService) FindAll() ([]dto.AreaResponse, error) {
	areas, err := s.areaRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.AreaResponse, 0, len(areas))
	for _, area := range areas {
		respuestas = append(respuestas, *toAreaResponse(&area))
	}
	return respuestas, nil
}

func (s *AreaService) FindByID(id uint32) (*dto.AreaResponse, error) {
	area, err := s.areaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAreaNoEncontrada
		}
		return nil, err
	}
	return toAreaResponse(area), nil
}

func (s *AreaService) Update(id uint32, req dto.ActualizarAreaRequest) (*dto.AreaResponse, error) {
	area, err := s.areaRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAreaNoEncontrada
		}
		return nil, err
	}

	area.IDResponsable = req.IDResponsable
	area.NombreArea = req.NombreArea
	area.Descripcion = req.Descripcion
	area.Activo = req.Activo

	if err := s.areaRepo.Update(area); err != nil {
		if isForeignKeyViolation(err) {
			return nil, ErrReferenciaInvalida
		}
		return nil, err
	}

	return toAreaResponse(area), nil
}

func (s *AreaService) Delete(id uint32) error {
	if _, err := s.areaRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrAreaNoEncontrada
		}
		return err
	}
	return s.areaRepo.Delete(id)
}

func toAreaResponse(area *models.Area) *dto.AreaResponse {
	return &dto.AreaResponse{
		IDArea:        area.IDArea,
		IDResponsable: area.IDResponsable,
		NombreArea:    area.NombreArea,
		Descripcion:   area.Descripcion,
		Activo:        area.Activo,
	}
}
