package services

import (
	"errors"

	"gorm.io/gorm"

	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrFuenteNoEncontrada = errors.New("fuente de datos no encontrada")

type FuenteDatosService struct {
	fuenteRepo repositories.FuenteDatosRepository
}

func NewFuenteDatosService(fuenteRepo repositories.FuenteDatosRepository) *FuenteDatosService {
	return &FuenteDatosService{fuenteRepo: fuenteRepo}
}

func (s *FuenteDatosService) Create(req dto.CrearFuenteDatosRequest) (*dto.FuenteDatosResponse, error) {
	fuente := &models.FuenteDatos{
		NombreFuente: req.NombreFuente,
		TipoFuente:   req.TipoFuente,
		Descripcion:  req.Descripcion,
		Activo:       req.Activo,
	}

	if err := s.fuenteRepo.Create(fuente); err != nil {
		return nil, err
	}

	return toFuenteDatosResponse(fuente), nil
}

func (s *FuenteDatosService) FindAll() ([]dto.FuenteDatosResponse, error) {
	fuentes, err := s.fuenteRepo.FindAll()
	if err != nil {
		return nil, err
	}

	respuestas := make([]dto.FuenteDatosResponse, 0, len(fuentes))
	for _, fuente := range fuentes {
		respuestas = append(respuestas, *toFuenteDatosResponse(&fuente))
	}
	return respuestas, nil
}

func (s *FuenteDatosService) FindByID(id uint32) (*dto.FuenteDatosResponse, error) {
	fuente, err := s.fuenteRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFuenteNoEncontrada
		}
		return nil, err
	}
	return toFuenteDatosResponse(fuente), nil
}

func (s *FuenteDatosService) Update(id uint32, req dto.ActualizarFuenteDatosRequest) (*dto.FuenteDatosResponse, error) {
	fuente, err := s.fuenteRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFuenteNoEncontrada
		}
		return nil, err
	}

	fuente.NombreFuente = req.NombreFuente
	fuente.TipoFuente = req.TipoFuente
	fuente.Descripcion = req.Descripcion
	fuente.Activo = req.Activo

	if err := s.fuenteRepo.Update(fuente); err != nil {
		return nil, err
	}

	return toFuenteDatosResponse(fuente), nil
}

func (s *FuenteDatosService) Delete(id uint32) error {
	if _, err := s.fuenteRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrFuenteNoEncontrada
		}
		return err
	}
	return s.fuenteRepo.Delete(id)
}

func toFuenteDatosResponse(fuente *models.FuenteDatos) *dto.FuenteDatosResponse {
	return &dto.FuenteDatosResponse{
		IDFuente:     fuente.IDFuente,
		NombreFuente: fuente.NombreFuente,
		TipoFuente:   fuente.TipoFuente,
		Descripcion:  fuente.Descripcion,
		Activo:       fuente.Activo,
	}
}
